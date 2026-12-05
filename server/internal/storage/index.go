package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	_ "modernc.org/sqlite"
)

type NoteFilter struct {
	Date    string // YYYY-MM-DD
	Tag     string
	Keyword string
	Page    int
	Limit   int
}

type CalendarReminderDate struct {
	Date       string `json:"date"`
	Count      int    `json:"count"`
	HasPending bool   `json:"has_pending"`
}

type CalendarSummary struct {
	ActiveDates   []string               `json:"active_dates"`
	ReminderDates []CalendarReminderDate `json:"reminder_dates"`
}

type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type HeatmapDay struct {
	Date           string `json:"date"`
	NotesCount     int    `json:"notes_count"`
	RemindersCount int    `json:"reminders_count"`
	CompletedCount int    `json:"completed_count"`
	Level          int    `json:"level"`
}

type HeatmapSummary struct {
	Year          int          `json:"year"`
	Days          []HeatmapDay `json:"days"`
	TotalNotes    int          `json:"total_notes"`
	ActiveDays    int          `json:"active_days"`
	CurrentStreak int          `json:"current_streak"`
	LongestStreak int          `json:"longest_streak"`
}

type InsightBadge struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Unlocked    bool   `json:"unlocked"`
	Progress    int    `json:"progress"`
	Target      int    `json:"target"`
}

type InsightsSummary struct {
	TotalNotes          int            `json:"total_notes"`
	TotalWords          int            `json:"total_words"`
	ActiveDays          int            `json:"active_days"`
	CurrentStreak       int            `json:"current_streak"`
	LongestStreak       int            `json:"longest_streak"`
	RemindersTotal      int            `json:"reminders_total"`
	RemindersCompleted  int            `json:"reminders_completed"`
	CompletionRate      float64        `json:"completion_rate"`
	TimeCapsuleTotal    int            `json:"time_capsule_total"`
	TimeCapsuleLocked   int            `json:"time_capsule_locked"`
	TimeCapsuleUnlocked int            `json:"time_capsule_unlocked"`
	MoodDistribution    map[string]int `json:"mood_distribution"`
	PeakHour            int            `json:"peak_hour"`
	PersonaTitle        string         `json:"persona_title"`
	Badges              []InsightBadge `json:"badges"`
}

type UserIndex struct {
	dbPath string
	db     *sql.DB
	mu     sync.RWMutex
}

type IndexManager struct {
	mu          sync.Mutex
	baseDataDir string
	userIndices sync.Map // email -> *UserIndex
}

func NewIndexManager(baseDataDir string) *IndexManager {
	return &IndexManager{
		baseDataDir: baseDataDir,
	}
}

func (m *IndexManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.userIndices.Range(func(key, value any) bool { _ = value.(*UserIndex).db.Close(); m.userIndices.Delete(key); return true })
}

// GetUserIndex 获取指定用户的 index.db 实例
func (m *IndexManager) GetUserIndex(email string) (*UserIndex, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	safeEmail, err := SanitizeEmail(email)
	if err != nil {
		return nil, err
	}

	if val, ok := m.userIndices.Load(safeEmail); ok {
		return val.(*UserIndex), nil
	}

	userDir := filepath.Join(m.baseDataDir, "users", safeEmail)
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return nil, fmt.Errorf("创建用户索引目录失败: %w", err)
	}

	dbPath := filepath.Join(userDir, "index.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开索引数据库失败: %w", err)
	}

	// 启用 WAL 模式并设置 busy_timeout
	if _, err := db.Exec(`PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("设置 index.db WAL/busy_timeout 失败: %w", err)
	}

	schemaSQL := `
	CREATE TABLE IF NOT EXISTS notes_meta (
		id TEXT PRIMARY KEY,
		created_at TEXT NOT NULL,
		date_str TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		processing_status TEXT NOT NULL,
		failure_reason TEXT NOT NULL DEFAULT '',
		raw_content TEXT NOT NULL,
		polished_content TEXT NOT NULL,
		tags_json TEXT NOT NULL,
		reminders_json TEXT NOT NULL,
		unlock_at TEXT NOT NULL DEFAULT '',
		mood TEXT NOT NULL DEFAULT '',
		client_request_id TEXT NOT NULL DEFAULT ''
	);

	CREATE INDEX IF NOT EXISTS idx_notes_date ON notes_meta(date_str);
	CREATE INDEX IF NOT EXISTS idx_notes_created_at ON notes_meta(created_at DESC);
	CREATE TABLE IF NOT EXISTS reminder_dates (note_id TEXT NOT NULL, date_str TEXT NOT NULL, PRIMARY KEY(note_id, date_str));

	CREATE VIRTUAL TABLE IF NOT EXISTS notes_fts USING fts5(
		id UNINDEXED,
		raw_content,
		polished_content,
		tags,
		tokenize='trigram'
	);
	`
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化 notes_meta 表与 FTS5 失败: %w", err)
	}

	migrations := []struct {
		column string
		def    string
	}{
		{"unlock_at", "TEXT NOT NULL DEFAULT ''"},
		{"mood", "TEXT NOT NULL DEFAULT ''"},
		{"client_request_id", "TEXT NOT NULL DEFAULT ''"},
	}
	if err := ensureTableColumns(db, "notes_meta", migrations); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移 notes_meta 表结构失败: %w", err)
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_notes_client_req ON notes_meta(client_request_id) WHERE client_request_id != '';`); err != nil {
		db.Close()
		return nil, fmt.Errorf("创建 client_request_id 索引失败: %w", err)
	}

	idx := &UserIndex{
		dbPath: dbPath,
		db:     db,
	}
	m.userIndices.Store(safeEmail, idx)
	return idx, nil
}

// IndexNote 同步单条笔记至 index.db
func (u *UserIndex) IndexNote(note *Note, loc *time.Location) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	parsedTime, err := time.Parse(time.RFC3339, note.CreatedAt)
	dateStr := ""
	if err == nil {
		dateStr = parsedTime.In(loc).Format("2006-01-02")
	} else {
		dateStr = time.Now().In(loc).Format("2006-01-02")
	}

	tagsJSON, _ := json.Marshal(note.Tags)
	remindersJSON, _ := json.Marshal(note.Reminders)
	tagsText := strings.Join(note.Tags, " ")

	tx, err := u.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := indexReminderDates(tx, note, loc); err != nil {
		return err
	}

	// 插入或更新元数据
	metaStmt := `
	INSERT INTO notes_meta (id, created_at, date_str, updated_at, processing_status, failure_reason, raw_content, polished_content, tags_json, reminders_json, unlock_at, mood, client_request_id)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		created_at = excluded.created_at,
		date_str = excluded.date_str,
		updated_at = excluded.updated_at,
		processing_status = excluded.processing_status,
		failure_reason = excluded.failure_reason,
		raw_content = excluded.raw_content,
		polished_content = excluded.polished_content,
		tags_json = excluded.tags_json,
		reminders_json = excluded.reminders_json,
		unlock_at = excluded.unlock_at,
		mood = excluded.mood,
		client_request_id = excluded.client_request_id;
	`
	if _, err := tx.Exec(metaStmt, note.ID, note.CreatedAt, dateStr, note.UpdatedAt, note.ProcessingStatus, note.FailureReason, note.RawContent, note.PolishedContent, string(tagsJSON), string(remindersJSON), note.UnlockAt, note.Mood, note.ClientRequestID); err != nil {
		return fmt.Errorf("写入 notes_meta 失败: %w", err)
	}

	// 更新 FTS5
	if _, err := tx.Exec(`DELETE FROM notes_fts WHERE id = ?`, note.ID); err != nil {
		return fmt.Errorf("清理 notes_fts 失败: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO notes_fts (id, raw_content, polished_content, tags) VALUES (?, ?, ?, ?)`, note.ID, note.RawContent, note.PolishedContent, tagsText); err != nil {
		return fmt.Errorf("写入 notes_fts 失败: %w", err)
	}

	return tx.Commit()
}

// DeleteNoteIndex 从 index.db 删除笔记
func (u *UserIndex) DeleteNoteIndex(noteID string) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	tx, err := u.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM reminder_dates WHERE note_id = ?`, noteID); err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM notes_meta WHERE id = ?`, noteID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM notes_fts WHERE id = ?`, noteID); err != nil {
		return err
	}

	return tx.Commit()
}

// QueryNotes 按条件检索笔记列表
func (u *UserIndex) QueryNotes(filter NoteFilter) ([]*Note, int, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	offset := (filter.Page - 1) * filter.Limit

	var conditions []string
	var args []interface{}

	if filter.Date != "" {
		// 匹配笔记创建日期 OR 笔记中提醒的触发日期 (双模日历双向聚合)
		conditions = append(conditions, "(m.date_str = ? OR EXISTS (SELECT 1 FROM reminder_dates d WHERE d.note_id = m.id AND d.date_str = ?))")
		args = append(args, filter.Date, filter.Date)
	}

	if filter.Tag != "" {
		// 检索包含指定 tag 的记录（精确标签匹配、多层级子标签前缀匹配，并保持对已有子串的兼容）
		escapedTag := escapeLikeWith(filter.Tag, "!")
		exactPattern := `%"` + escapedTag + `"%`
		prefixPattern := `%"` + escapedTag + `/%`
		compatPattern := `%` + escapedTag + `%`
		conditions = append(conditions, "(m.tags_json LIKE ? ESCAPE '!' OR m.tags_json LIKE ? ESCAPE '!' OR m.tags_json LIKE ? ESCAPE '!')")
		args = append(args, exactPattern, prefixPattern, compatPattern)
	}

	fromClause := "notes_meta m"
	kw := strings.TrimSpace(filter.Keyword)
	if kw != "" {
		runes := []rune(kw)
		if len(runes) >= 3 {
			fromClause += " JOIN notes_fts f ON m.id = f.id"
			conditions = append(conditions, "notes_fts MATCH ?")
			// 在 FTS5 中转义双引号，避免语法错误导致 500
			escapedKw := strings.ReplaceAll(kw, `"`, `""`)
			args = append(args, `"`+escapedKw+`"`)
		} else {
			// 短词（1-2字符）使用 LIKE 模糊匹配，转义特殊通配符
			escapedLike := strings.ReplaceAll(kw, "/", "//")
			escapedLike = strings.ReplaceAll(escapedLike, "%", "/%")
			escapedLike = strings.ReplaceAll(escapedLike, "_", "/_")
			conditions = append(conditions, "(m.raw_content LIKE ? ESCAPE '/' OR m.polished_content LIKE ? ESCAPE '/' OR m.tags_json LIKE ? ESCAPE '/')")
			pattern := "%" + escapedLike + "%"
			args = append(args, pattern, pattern, pattern)
		}
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// 查询总数
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", fromClause, whereClause)
	var total int
	if err := u.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("统计笔记数量失败: %w", err)
	}

	// 查询分页数据
	dataQuery := fmt.Sprintf("SELECT m.id, m.created_at, m.updated_at, m.processing_status, m.failure_reason, m.raw_content, m.polished_content, m.tags_json, m.reminders_json, m.unlock_at, m.mood, m.client_request_id FROM %s%s ORDER BY m.created_at DESC, m.id DESC LIMIT ? OFFSET ?", fromClause, whereClause)
	queryArgs := append(args, filter.Limit, offset)

	rows, err := u.db.Query(dataQuery, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("查询笔记失败: %w", err)
	}
	defer rows.Close()

	var notes []*Note
	for rows.Next() {
		n, err := scanNoteMetaRow(rows)
		if err != nil {
			return nil, 0, err
		}
		notes = append(notes, n)
	}

	return notes, total, rows.Err()
}

// QueryNotesByDateRange 按日期范围（含起止日）与可选标签查询笔记，按创建时间正序返回以供复盘综合
func (u *UserIndex) QueryNotesByDateRange(startDate, endDate, tag string, limit int) ([]Note, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if limit <= 0 {
		limit = 200
	}

	var conditions []string
	var args []interface{}

	if s := strings.TrimSpace(startDate); s != "" {
		conditions = append(conditions, "date_str >= ?")
		args = append(args, s)
	}
	if e := strings.TrimSpace(endDate); e != "" {
		conditions = append(conditions, "date_str <= ?")
		args = append(args, e)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	trimmedTag := strings.TrimSpace(tag)
	var query string
	if trimmedTag == "" {
		query = fmt.Sprintf("SELECT id, created_at, updated_at, processing_status, failure_reason, raw_content, polished_content, tags_json, reminders_json, unlock_at, mood, client_request_id FROM notes_meta%s ORDER BY created_at ASC, id ASC LIMIT ?", whereClause)
		args = append(args, limit)
	} else {
		query = fmt.Sprintf("SELECT id, created_at, updated_at, processing_status, failure_reason, raw_content, polished_content, tags_json, reminders_json, unlock_at, mood, client_request_id FROM notes_meta%s ORDER BY created_at ASC, id ASC", whereClause)
	}

	rows, err := u.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("按日期范围查询笔记失败: %w", err)
	}
	defer rows.Close()

	notes := make([]Note, 0)
	for rows.Next() {
		n, err := scanNoteMetaRow(rows)
		if err != nil {
			return nil, err
		}
		if trimmedTag != "" && !noteMatchesTagFilter(n.Tags, trimmedTag) {
			continue
		}
		notes = append(notes, *n)
		if len(notes) >= limit {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}

func noteMatchesTagFilter(tags []string, filter string) bool {
	prefix := filter + "/"
	for _, t := range tags {
		trimmed := strings.TrimSpace(t)
		if trimmed == filter || strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}
	return false
}

// FindNoteByClientRequestID 按客户端幂等请求 ID 查找当前用户已有笔记
func (u *UserIndex) FindNoteByClientRequestID(clientReqID string) (*Note, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	trimmed := strings.TrimSpace(clientReqID)
	if trimmed == "" {
		return nil, ErrNoteNotFound
	}

	row := u.db.QueryRow(`SELECT id, created_at, updated_at, processing_status, failure_reason, raw_content, polished_content, tags_json, reminders_json, unlock_at, mood, client_request_id FROM notes_meta WHERE client_request_id = ? LIMIT 1`, trimmed)
	note, err := scanNoteMetaRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoteNotFound
		}
		return nil, err
	}
	return note, nil
}

func scanNoteMetaRow(scanner interface{ Scan(dest ...any) error }) (*Note, error) {
	var n Note
	var tagsJSON, remindersJSON string
	if err := scanner.Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt, &n.ProcessingStatus, &n.FailureReason, &n.RawContent, &n.PolishedContent, &tagsJSON, &remindersJSON, &n.UnlockAt, &n.Mood, &n.ClientRequestID); err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(tagsJSON), &n.Tags)
	_ = json.Unmarshal([]byte(remindersJSON), &n.Reminders)
	if n.Tags == nil {
		n.Tags = []string{}
	}
	if n.Reminders == nil {
		n.Reminders = []Reminder{}
	}
	return &n, nil
}

// GetCalendarSummary 聚合双模日历数据
func (u *UserIndex) GetCalendarSummary(year, month int, loc *time.Location) (*CalendarSummary, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	monthPrefix := fmt.Sprintf("%04d-%02d", year, month)

	// 查询有笔记的活跃日期
	queryActive := `SELECT DISTINCT date_str FROM notes_meta WHERE date_str LIKE ? ORDER BY date_str ASC`
	rows, err := u.db.Query(queryActive, monthPrefix+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activeDates []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err == nil {
			activeDates = append(activeDates, d)
		}
	}
	if activeDates == nil {
		activeDates = []string{}
	}

	// 查询该月份具有 reminders 的分布
	// 从 notes_meta 中抽取非空 reminders_json
	queryReminders := `SELECT reminders_json FROM notes_meta WHERE reminders_json != '[]' AND reminders_json != ''`
	rRows, err := u.db.Query(queryReminders)
	if err != nil {
		return nil, err
	}
	defer rRows.Close()

	dateMap := make(map[string]*CalendarReminderDate)
	for rRows.Next() {
		var remJSON string
		if err := rRows.Scan(&remJSON); err != nil {
			continue
		}
		var rems []Reminder
		if err := json.Unmarshal([]byte(remJSON), &rems); err != nil {
			continue
		}

		for _, r := range rems {
			t, err := time.Parse(time.RFC3339, r.RemindAt)
			if err != nil {
				continue
			}
			rDateStr := t.In(loc).Format("2006-01-02")
			if strings.HasPrefix(rDateStr, monthPrefix) {
				item, exists := dateMap[rDateStr]
				if !exists {
					item = &CalendarReminderDate{
						Date:       rDateStr,
						Count:      0,
						HasPending: false,
					}
					dateMap[rDateStr] = item
				}
				item.Count++
				if r.Status == "pending" {
					item.HasPending = true
				}
			}
		}
	}

	var reminderDates []CalendarReminderDate
	for _, v := range dateMap {
		reminderDates = append(reminderDates, *v)
	}
	if reminderDates == nil {
		reminderDates = []CalendarReminderDate{}
	}

	return &CalendarSummary{
		ActiveDates:   activeDates,
		ReminderDates: reminderDates,
	}, nil
}

// GetUserTags 获取用户所有标签及出现频次
func (u *UserIndex) GetUserTags() ([]TagCount, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	rows, err := u.db.Query(`SELECT tags_json FROM notes_meta WHERE tags_json != '[]' AND tags_json != ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[string]int)
	for rows.Next() {
		var tagsJSON string
		if err := rows.Scan(&tagsJSON); err == nil {
			var tags []string
			if err := json.Unmarshal([]byte(tagsJSON), &tags); err == nil {
				for _, tag := range tags {
					trimmed := strings.TrimSpace(tag)
					if trimmed != "" {
						counts[trimmed]++
					}
				}
			}
		}
	}

	var res []TagCount
	for tag, count := range counts {
		res = append(res, TagCount{Tag: tag, Count: count})
	}
	return res, nil
}

// RebuildIndex 从 Markdown 列表全量重建索引
func (u *UserIndex) RebuildIndex(notes []*Note, loc *time.Location) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	tx, err := u.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM reminder_dates`); err != nil {
		return err
	}

	if _, err := tx.Exec(`DELETE FROM notes_meta`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM notes_fts`); err != nil {
		return err
	}

	for _, note := range notes {
		if err := indexReminderDates(tx, note, loc); err != nil {
			return err
		}
		parsedTime, err := time.Parse(time.RFC3339, note.CreatedAt)
		dateStr := ""
		if err == nil {
			dateStr = parsedTime.In(loc).Format("2006-01-02")
		} else {
			dateStr = time.Now().In(loc).Format("2006-01-02")
		}

		tagsJSON, _ := json.Marshal(note.Tags)
		remindersJSON, _ := json.Marshal(note.Reminders)
		tagsText := strings.Join(note.Tags, " ")

		metaStmt := `
		INSERT INTO notes_meta (id, created_at, date_str, updated_at, processing_status, failure_reason, raw_content, polished_content, tags_json, reminders_json, unlock_at, mood, client_request_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`
		if _, err := tx.Exec(metaStmt, note.ID, note.CreatedAt, dateStr, note.UpdatedAt, note.ProcessingStatus, note.FailureReason, note.RawContent, note.PolishedContent, string(tagsJSON), string(remindersJSON), note.UnlockAt, note.Mood, note.ClientRequestID); err != nil {
			return err
		}

		if _, err := tx.Exec(`INSERT INTO notes_fts (id, raw_content, polished_content, tags) VALUES (?, ?, ?, ?)`, note.ID, note.RawContent, note.PolishedContent, tagsText); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func indexReminderDates(tx *sql.Tx, note *Note, loc *time.Location) error {
	if _, err := tx.Exec(`DELETE FROM reminder_dates WHERE note_id = ?`, note.ID); err != nil {
		return err
	}
	for _, r := range note.Reminders {
		t, err := time.Parse(time.RFC3339, r.RemindAt)
		if err != nil {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO reminder_dates(note_id, date_str) VALUES (?, ?)`, note.ID, t.In(loc).Format("2006-01-02")); err != nil {
			return err
		}
	}
	return nil
}

// GetTotalCount 查询当前索引库中记录的总数
func (u *UserIndex) GetTotalCount() (int, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	var count int
	err := u.db.QueryRow("SELECT COUNT(*) FROM notes_meta").Scan(&count)
	return count, err
}

// ListAllMetaNotes 从索引读取全部笔记元数据（按创建时间倒序）
func (u *UserIndex) ListAllMetaNotes() ([]*Note, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.listAllMetaNotesLocked()
}

func (u *UserIndex) listAllMetaNotesLocked() ([]*Note, error) {
	rows, err := u.db.Query(`SELECT id, created_at, updated_at, processing_status, failure_reason, raw_content, polished_content, tags_json, reminders_json, unlock_at, mood, client_request_id FROM notes_meta ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := make([]*Note, 0)
	for rows.Next() {
		n, err := scanNoteMetaRow(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

// GetHeatmap 生成指定年份的每日记事与待办热力图
func (u *UserIndex) GetHeatmap(year int, loc *time.Location, now time.Time) (*HeatmapSummary, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if loc == nil {
		loc = time.Local
	}
	notes, err := u.listAllMetaNotesLocked()
	if err != nil {
		return nil, err
	}

	allActiveDates := make(map[string]bool)
	yearActiveDates := make(map[string]bool)
	yearNoteCounts := make(map[string]int)
	yearReminderCounts := make(map[string]int)
	yearCompletedCounts := make(map[string]int)
	totalNotes := 0

	for _, n := range notes {
		if t, err := time.Parse(time.RFC3339, n.CreatedAt); err == nil {
			lt := t.In(loc)
			dateStr := lt.Format("2006-01-02")
			allActiveDates[dateStr] = true
			if lt.Year() == year {
				yearActiveDates[dateStr] = true
				yearNoteCounts[dateStr]++
				totalNotes++
			}
		}
		for _, r := range n.Reminders {
			if rt, err := time.Parse(time.RFC3339, r.RemindAt); err == nil {
				lrt := rt.In(loc)
				if lrt.Year() == year {
					rDateStr := lrt.Format("2006-01-02")
					yearReminderCounts[rDateStr]++
					if r.Status == "completed" {
						yearCompletedCounts[rDateStr]++
					}
				}
			}
		}
	}

	days := make([]HeatmapDay, 0, 366)
	for cur := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC); cur.Year() == year; cur = cur.AddDate(0, 0, 1) {
		ds := cur.Format("2006-01-02")
		nc := yearNoteCounts[ds]
		days = append(days, HeatmapDay{
			Date:           ds,
			NotesCount:     nc,
			RemindersCount: yearReminderCounts[ds],
			CompletedCount: yearCompletedCounts[ds],
			Level:          heatmapLevel(nc),
		})
	}

	_, longestInYear := computeStreaks(yearActiveDates, now.In(loc))
	currentStreak := 0
	if year == now.In(loc).Year() {
		currentStreak, _ = computeStreaks(allActiveDates, now.In(loc))
	}

	return &HeatmapSummary{
		Year:          year,
		Days:          days,
		TotalNotes:    totalNotes,
		ActiveDays:    len(yearActiveDates),
		CurrentStreak: currentStreak,
		LongestStreak: longestInYear,
	}, nil
}

// GetInsights 生成当前用户的全景统计洞察与成就徽章
func (u *UserIndex) GetInsights(loc *time.Location, now time.Time) (*InsightsSummary, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if loc == nil {
		loc = time.Local
	}
	notes, err := u.listAllMetaNotesLocked()
	if err != nil {
		return nil, err
	}

	activeDates := make(map[string]bool)
	uniqueTags := make(map[string]bool)
	moodDist := make(map[string]int)
	var hourCounts [24]int

	totalWords := 0
	remindersTotal := 0
	remindersCompleted := 0
	capsuleTotal := 0
	capsuleLocked := 0
	capsuleUnlocked := 0

	for _, n := range notes {
		content := strings.TrimSpace(n.PolishedContent)
		if content == "" {
			content = strings.TrimSpace(n.RawContent)
		}
		for _, r := range content {
			if !unicode.IsSpace(r) {
				totalWords++
			}
		}

		if t, err := time.Parse(time.RFC3339, n.CreatedAt); err == nil {
			lt := t.In(loc)
			activeDates[lt.Format("2006-01-02")] = true
			hourCounts[lt.Hour()]++
		}

		for _, tag := range n.Tags {
			if trimmed := strings.TrimSpace(tag); trimmed != "" {
				uniqueTags[trimmed] = true
			}
		}

		if m := strings.TrimSpace(n.Mood); m != "" {
			moodDist[m]++
		}

		if strings.TrimSpace(n.UnlockAt) != "" {
			capsuleTotal++
			if IsNoteUnlocked(n, now, loc) {
				capsuleUnlocked++
			} else {
				capsuleLocked++
			}
		}

		for _, r := range n.Reminders {
			remindersTotal++
			if r.Status == "completed" {
				remindersCompleted++
			}
		}
	}

	currentStreak, longestStreak := computeStreaks(activeDates, now.In(loc))

	completionRate := 0.0
	if remindersTotal > 0 {
		completionRate = math.Round(float64(remindersCompleted)*1000/float64(remindersTotal)) / 10
	}

	peakHour := -1
	if len(notes) > 0 {
		maxCount := -1
		for h := 0; h < 24; h++ {
			if hourCounts[h] > maxCount {
				maxCount = hourCounts[h]
				peakHour = h
			}
		}
	}

	persona := resolvePersonaTitle(len(notes), totalWords, currentStreak, remindersCompleted, capsuleTotal, peakHour)

	badges := []InsightBadge{
		{
			ID:          "first_note",
			Name:        "初露锋芒",
			Description: "记录第 1 条随手记",
			Icon:        "sparkles",
			Unlocked:    len(notes) >= 1,
			Progress:    minInt(len(notes), 1),
			Target:      1,
		},
		{
			ID:          "streak_3",
			Name:        "三日连击",
			Description: "连续 3 天保持记录习惯",
			Icon:        "flame",
			Unlocked:    longestStreak >= 3,
			Progress:    minInt(longestStreak, 3),
			Target:      3,
		},
		{
			ID:          "tag_master",
			Name:        "标签大师",
			Description: "累计使用至少 5 个不同标签",
			Icon:        "tags",
			Unlocked:    len(uniqueTags) >= 5,
			Progress:    minInt(len(uniqueTags), 5),
			Target:      5,
		},
		{
			ID:          "todo_slayer",
			Name:        "待办终结者",
			Description: "累计完成至少 5 项待办提醒",
			Icon:        "check-circle",
			Unlocked:    remindersCompleted >= 5,
			Progress:    minInt(remindersCompleted, 5),
			Target:      5,
		},
		{
			ID:          "time_traveler",
			Name:        "时空旅人",
			Description: "封存至少 1 枚时光胶囊",
			Icon:        "hourglass",
			Unlocked:    capsuleTotal >= 1,
			Progress:    minInt(capsuleTotal, 1),
			Target:      1,
		},
		{
			ID:          "word_smith",
			Name:        "妙笔生花",
			Description: "累计记录至少 500 字",
			Icon:        "pen-tool",
			Unlocked:    totalWords >= 500,
			Progress:    minInt(totalWords, 500),
			Target:      500,
		},
	}

	return &InsightsSummary{
		TotalNotes:          len(notes),
		TotalWords:          totalWords,
		ActiveDays:          len(activeDates),
		CurrentStreak:       currentStreak,
		LongestStreak:       longestStreak,
		RemindersTotal:      remindersTotal,
		RemindersCompleted:  remindersCompleted,
		CompletionRate:      completionRate,
		TimeCapsuleTotal:    capsuleTotal,
		TimeCapsuleLocked:   capsuleLocked,
		TimeCapsuleUnlocked: capsuleUnlocked,
		MoodDistribution:    moodDist,
		PeakHour:            peakHour,
		PersonaTitle:        persona,
		Badges:              badges,
	}, nil
}

func heatmapLevel(count int) int {
	switch {
	case count <= 0:
		return 0
	case count == 1:
		return 1
	case count == 2:
		return 2
	case count <= 4:
		return 3
	default:
		return 4
	}
}

func computeStreaks(activeDates map[string]bool, nowInLoc time.Time) (currentStreak, longestStreak int) {
	if len(activeDates) == 0 {
		return 0, 0
	}

	sortedDays := make([]time.Time, 0, len(activeDates))
	for ds := range activeDates {
		if d, err := time.Parse("2006-01-02", ds); err == nil {
			sortedDays = append(sortedDays, d)
		}
	}
	sort.Slice(sortedDays, func(i, j int) bool { return sortedDays[i].Before(sortedDays[j]) })

	run := 0
	for i, d := range sortedDays {
		if i == 0 || sortedDays[i-1].AddDate(0, 0, 1).Equal(d) {
			run++
		} else {
			run = 1
		}
		if run > longestStreak {
			longestStreak = run
		}
	}

	todayUTC := time.Date(nowInLoc.Year(), nowInLoc.Month(), nowInLoc.Day(), 0, 0, 0, 0, time.UTC)
	cursor := todayUTC
	if !activeDates[cursor.Format("2006-01-02")] {
		yesterday := todayUTC.AddDate(0, 0, -1)
		if !activeDates[yesterday.Format("2006-01-02")] {
			return 0, longestStreak
		}
		cursor = yesterday
	}
	for activeDates[cursor.Format("2006-01-02")] {
		currentStreak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return currentStreak, longestStreak
}

func resolvePersonaTitle(totalNotes, totalWords, currentStreak, remindersCompleted, capsuleTotal, peakHour int) string {
	switch {
	case totalNotes == 0:
		return "初来乍到的记录者"
	case capsuleTotal >= 3:
		return "时光信使"
	case remindersCompleted >= 10:
		return "自律行动派"
	case peakHour >= 22 || (peakHour >= 0 && peakHour < 5):
		return "深夜灵感捕手"
	case peakHour >= 5 && peakHour < 9:
		return "晨光思索者"
	case currentStreak >= 7:
		return "日更坚持家"
	case totalWords >= 1000:
		return "文字织梦师"
	default:
		return "光阴记录官"
	}
}

func escapeLikeWith(s, esc string) string {
	s = strings.ReplaceAll(s, esc, esc+esc)
	s = strings.ReplaceAll(s, "%", esc+"%")
	s = strings.ReplaceAll(s, "_", esc+"_")
	return s
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
