package storage

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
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

type CalendarPastStats struct {
	NotesLast7d          int `json:"notes_last_7d"`
	ActiveDaysLast7d     int `json:"active_days_last_7d"`
	CompletedTodosLast7d int `json:"completed_todos_last_7d"`
}

type OverviewNoteItem struct {
	ID                      string   `json:"id"`
	Date                    string   `json:"date"`
	CreatedAt               string   `json:"created_at"`
	Preview                 string   `json:"preview"`
	Tags                    []string `json:"tags"`
	Mood                    string   `json:"mood"`
	IsLockedCapsule         bool     `json:"is_locked_capsule"`
	CompletedRemindersCount int      `json:"completed_reminders_count"`
	PendingRemindersCount   int      `json:"pending_reminders_count"`
}

type OverviewReminderItem struct {
	NoteID      string   `json:"note_id"`
	RemID       string   `json:"rem_id"`
	Title       string   `json:"title"`
	RemindAt    string   `json:"remind_at"`
	StartAt     string   `json:"start_at,omitempty"`
	EndAt       string   `json:"end_at,omitempty"`
	Date        string   `json:"date"`
	IsOverdue   bool     `json:"is_overdue"`
	Tags        []string `json:"tags"`
	NotePreview string   `json:"note_preview"`
}

type CalendarEventNote struct {
	ID              string   `json:"id"`
	Date            string   `json:"date"`
	CreatedAt       string   `json:"created_at"`
	Preview         string   `json:"preview"`
	Tags            []string `json:"tags"`
	Mood            string   `json:"mood"`
	IsLockedCapsule bool     `json:"is_locked_capsule"`
	PendingTodos    int      `json:"pending_todos"`
	CompletedTodos  int      `json:"completed_todos"`
}

type CalendarEventTodo struct {
	NoteID      string   `json:"note_id"`
	RemID       string   `json:"rem_id"`
	Title       string   `json:"title"`
	RemindAt    string   `json:"remind_at"`
	StartAt     string   `json:"start_at"`
	EndAt       string   `json:"end_at,omitempty"`
	StartDate   string   `json:"start_date"`
	EndDate     string   `json:"end_date"`
	IsMultiDay  bool     `json:"is_multi_day"`
	IsTimeRange bool     `json:"is_time_range"`
	Status      string   `json:"status"`
	IsOverdue   bool     `json:"is_overdue"`
	Reason      string   `json:"reason,omitempty"`
	Tags        []string `json:"tags"`
	NotePreview string   `json:"note_preview"`
}

type CalendarEventsResult struct {
	StartDate string              `json:"start_date"`
	EndDate   string              `json:"end_date"`
	Notes     []CalendarEventNote `json:"notes"`
	Todos     []CalendarEventTodo `json:"todos"`
}

type CalendarOverviewResult struct {
	Today             string                 `json:"today"`
	RecentDays        int                    `json:"recent_days"`
	PastStats         CalendarPastStats      `json:"past_stats"`
	RecentNotes       []OverviewNoteItem     `json:"recent_notes"`
	UpcomingReminders []OverviewReminderItem `json:"upcoming_reminders"`
	PendingTotal      int                    `json:"pending_total"`
	OverdueCount      int                    `json:"overdue_count"`
}

type DateAnalyticsSummary struct {
	TotalNotes           int     `json:"total_notes"`
	ActiveDays           int     `json:"active_days"`
	ActivityRate         float64 `json:"activity_rate"`
	AvgNotesPerActiveDay float64 `json:"avg_notes_per_active_day"`
	TotalWords           int     `json:"total_words"`
	AvgWordsPerNote      int     `json:"avg_words_per_note"`
	RemindersTotal       int     `json:"reminders_total"`
	RemindersCompleted   int     `json:"reminders_completed"`
	RemindersPending     int     `json:"reminders_pending"`
	RemindersCancelled   int     `json:"reminders_cancelled"`
	CompletionRate       float64 `json:"completion_rate"`
	CapsuleCount         int     `json:"capsule_count"`
	PeakHour             int     `json:"peak_hour"`
}

type DailyAnalyticsPoint struct {
	Date               string         `json:"date"`
	Weekday            int            `json:"weekday"`
	NotesCount         int            `json:"notes_count"`
	WordsCount         int            `json:"words_count"`
	RemindersTotal     int            `json:"reminders_total"`
	RemindersCompleted int            `json:"reminders_completed"`
	RemindersPending   int            `json:"reminders_pending"`
	RemindersCancelled int            `json:"reminders_cancelled"`
	Moods              map[string]int `json:"moods"`
	TopTags            []TagCount     `json:"top_tags"`
	PeakHour           int            `json:"peak_hour"`
}

type WeekdayAnalyticsItem struct {
	Weekday            int    `json:"weekday"`
	Label              string `json:"label"`
	NotesCount         int    `json:"notes_count"`
	WordsCount         int    `json:"words_count"`
	RemindersCompleted int    `json:"reminders_completed"`
}

type MoodAnalyticsItem struct {
	Mood  string `json:"mood"`
	Count int    `json:"count"`
}

type DateAnalyticsResult struct {
	StartDate           string                 `json:"start_date"`
	EndDate             string                 `json:"end_date"`
	SpanDays            int                    `json:"span_days"`
	Summary             DateAnalyticsSummary   `json:"summary"`
	DailySeries         []DailyAnalyticsPoint  `json:"daily_series"`
	WeekdayDistribution []WeekdayAnalyticsItem `json:"weekday_distribution"`
	MoodDistribution    []MoodAnalyticsItem    `json:"mood_distribution"`
	TagDistribution     []TagCount             `json:"tag_distribution"`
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

	if loc == nil {
		loc = time.Local
	}
	nowInLoc := time.Now().In(loc)

	// 查询该月份具有 reminders 的分布（严格排除未解封时光胶囊）
	queryReminders := `SELECT unlock_at, reminders_json FROM notes_meta WHERE reminders_json != '[]' AND reminders_json != ''`
	rRows, err := u.db.Query(queryReminders)
	if err != nil {
		return nil, err
	}
	defer rRows.Close()

	dateMap := make(map[string]*CalendarReminderDate)
	for rRows.Next() {
		var unlockAt, remJSON string
		if err := rRows.Scan(&unlockAt, &remJSON); err != nil {
			continue
		}
		if !IsNoteUnlocked(&Note{NoteFrontMatter: NoteFrontMatter{UnlockAt: unlockAt}}, nowInLoc, loc) {
			continue
		}
		var rems []Reminder
		if err := json.Unmarshal([]byte(remJSON), &rems); err != nil {
			continue
		}

		for _, r := range rems {
			startT, endT, _, ok := ResolveReminderSpan(r, loc)
			if !ok {
				continue
			}
			spanDates := enumerateSpanDates(startT, endT, 366)
			if rt, hasRT := ParseTimestampFlexible(r.RemindAt, loc); hasRT {
				rDate := rt.In(loc).Format("2006-01-02")
				found := false
				for _, d := range spanDates {
					if d == rDate {
						found = true
						break
					}
				}
				if !found {
					spanDates = append(spanDates, rDate)
				}
			}
			for _, rDateStr := range spanDates {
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

// ResolveReminderSpan 解析待办的起止时间段（兼容仅含 remind_at 的历史单点提醒）
func ResolveReminderSpan(r Reminder, loc *time.Location) (startTime time.Time, endTime time.Time, isTimeRange bool, ok bool) {
	if loc == nil {
		loc = time.Local
	}
	var parsedStart time.Time
	var hasStart bool
	if strings.TrimSpace(r.StartAt) != "" {
		parsedStart, hasStart = ParseTimestampFlexible(r.StartAt, loc)
	}
	if !hasStart {
		parsedStart, hasStart = ParseTimestampFlexible(r.RemindAt, loc)
	}
	if !hasStart {
		return time.Time{}, time.Time{}, false, false
	}

	startTime = parsedStart.In(loc)
	endTime = startTime
	if strings.TrimSpace(r.EndAt) != "" {
		if parsedEnd, hasEnd := ParseTimestampFlexible(r.EndAt, loc); hasEnd {
			et := parsedEnd.In(loc)
			if et.After(startTime) {
				endTime = et
				isTimeRange = true
			}
		}
	}
	return startTime, endTime, isTimeRange, true
}

func enumerateSpanDates(startTime, endTime time.Time, maxDays int) []string {
	if maxDays <= 0 {
		maxDays = 366
	}
	sDate, err1 := time.Parse("2006-01-02", startTime.Format("2006-01-02"))
	eDate, err2 := time.Parse("2006-01-02", endTime.Format("2006-01-02"))
	if err1 != nil || err2 != nil {
		return nil
	}
	if eDate.Before(sDate) {
		eDate = sDate
	}
	out := make([]string, 0, 4)
	for cur := sDate; !cur.After(eDate) && len(out) < maxDays; cur = cur.AddDate(0, 0, 1) {
		out = append(out, cur.Format("2006-01-02"))
	}
	return out
}

func indexReminderDates(tx *sql.Tx, note *Note, loc *time.Location) error {
	if _, err := tx.Exec(`DELETE FROM reminder_dates WHERE note_id = ?`, note.ID); err != nil {
		return err
	}
	for _, r := range note.Reminders {
		startT, endT, _, ok := ResolveReminderSpan(r, loc)
		if !ok {
			continue
		}
		dates := enumerateSpanDates(startT, endT, 366)
		if rt, hasRT := ParseTimestampFlexible(r.RemindAt, loc); hasRT {
			rDate := rt.In(loc).Format("2006-01-02")
			found := false
			for _, d := range dates {
				if d == rDate {
					found = true
					break
				}
			}
			if !found {
				dates = append(dates, rDate)
			}
		}
		for _, ds := range dates {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO reminder_dates(note_id, date_str) VALUES (?, ?)`, note.ID, ds); err != nil {
				return err
			}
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
		if !IsNoteUnlocked(n, now.In(loc), loc) {
			continue
		}
		for _, r := range n.Reminders {
			startT, _, _, ok := ResolveReminderSpan(r, loc)
			if ok && startT.Year() == year {
				rDateStr := startT.Format("2006-01-02")
				yearReminderCounts[rDateStr]++
				if r.Status == "completed" {
					yearCompletedCounts[rDateStr]++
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

const lockedCapsuleOverviewPreview = "时光胶囊封印中（到达解锁时间后可见）"

// GetCalendarOverview 聚合首页所需的过去已记录概览与未来待办清单
func (u *UserIndex) GetCalendarOverview(recentDays, recentLimit, upcomingLimit int, now time.Time, loc *time.Location) (*CalendarOverviewResult, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if loc == nil {
		loc = time.Local
	}
	if recentDays < 1 {
		recentDays = 7
	}
	if recentLimit < 1 {
		recentLimit = 8
	}
	if upcomingLimit < 1 {
		upcomingLimit = 20
	}

	nowInLoc := now.In(loc)
	todayStr := nowInLoc.Format("2006-01-02")
	todayDate := time.Date(nowInLoc.Year(), nowInLoc.Month(), nowInLoc.Day(), 0, 0, 0, 0, time.UTC)
	windowStartStr := todayDate.AddDate(0, 0, -(recentDays - 1)).Format("2006-01-02")

	notes, err := u.listAllMetaNotesLocked()
	if err != nil {
		return nil, err
	}

	type noteWithTime struct {
		note      *Note
		createdAt time.Time
		hasTime   bool
		dateStr   string
		unlocked  bool
	}
	type reminderWithTime struct {
		item     OverviewReminderItem
		remindAt time.Time
	}

	parsedNotes := make([]noteWithTime, 0, len(notes))
	activeDays := make(map[string]bool)
	notesLast7d := 0
	completedTodosLast7d := 0
	pendingTotal := 0
	overdueCount := 0
	upcomingCandidates := make([]reminderWithTime, 0)

	for _, n := range notes {
		ct, hasCT := ParseTimestampFlexible(n.CreatedAt, loc)
		var ctInLoc time.Time
		noteDateStr := ""
		if hasCT {
			ctInLoc = ct.In(loc)
			noteDateStr = ctInLoc.Format("2006-01-02")
		}

		unlocked := IsNoteUnlocked(n, nowInLoc, loc)

		if hasCT && noteDateStr >= windowStartStr && noteDateStr <= todayStr {
			notesLast7d++
			activeDays[noteDateStr] = true
		}

		parsedNotes = append(parsedNotes, noteWithTime{
			note:      n,
			createdAt: ctInLoc,
			hasTime:   hasCT,
			dateStr:   noteDateStr,
			unlocked:  unlocked,
		})

		if !unlocked {
			continue
		}

		cleanTags := cleanNonEmptyStrings(n.Tags)
		notePreview := buildNotePreview(n, 72)

		for _, r := range n.Reminders {
			startT, endT, isRange, ok := ResolveReminderSpan(r, loc)
			if !ok {
				continue
			}
			rtInLoc := startT
			if parsedRT, hasRT := ParseTimestampFlexible(r.RemindAt, loc); hasRT {
				rtInLoc = parsedRT.In(loc)
			}
			rDateStr := startT.Format("2006-01-02")

			if r.Status == "completed" && rDateStr >= windowStartStr && rDateStr <= todayStr {
				completedTodosLast7d++
			}
			if r.Status == "pending" {
				pendingTotal++
				overdueRef := rtInLoc
				if isRange {
					overdueRef = endT
				}
				isOverdue := overdueRef.Before(nowInLoc)
				if isOverdue {
					overdueCount++
				}
				startOut := ""
				endOut := ""
				if strings.TrimSpace(r.StartAt) != "" || isRange {
					startOut = startT.Format(time.RFC3339)
				}
				if isRange {
					endOut = endT.Format(time.RFC3339)
				}
				upcomingCandidates = append(upcomingCandidates, reminderWithTime{
					item: OverviewReminderItem{
						NoteID:      n.ID,
						RemID:       r.ID,
						Title:       r.Title,
						RemindAt:    rtInLoc.Format(time.RFC3339),
						StartAt:     startOut,
						EndAt:       endOut,
						Date:        rDateStr,
						IsOverdue:   isOverdue,
						Tags:        cleanTags,
						NotePreview: notePreview,
					},
					remindAt: startT,
				})
			}
		}
	}

	sort.SliceStable(parsedNotes, func(i, j int) bool {
		if parsedNotes[i].hasTime != parsedNotes[j].hasTime {
			return parsedNotes[i].hasTime
		}
		if parsedNotes[i].hasTime && !parsedNotes[i].createdAt.Equal(parsedNotes[j].createdAt) {
			return parsedNotes[i].createdAt.After(parsedNotes[j].createdAt)
		}
		return parsedNotes[i].note.ID > parsedNotes[j].note.ID
	})

	recentCap := minInt(recentLimit, len(parsedNotes))
	recentNotes := make([]OverviewNoteItem, 0, recentCap)
	for i := 0; i < recentCap; i++ {
		entry := parsedNotes[i]
		n := entry.note
		createdAtOut := n.CreatedAt
		if entry.hasTime {
			createdAtOut = entry.createdAt.Format(time.RFC3339)
		}
		if !entry.unlocked {
			recentNotes = append(recentNotes, OverviewNoteItem{
				ID:                      n.ID,
				Date:                    entry.dateStr,
				CreatedAt:               createdAtOut,
				Preview:                 lockedCapsuleOverviewPreview,
				Tags:                    []string{},
				Mood:                    "",
				IsLockedCapsule:         true,
				CompletedRemindersCount: 0,
				PendingRemindersCount:   0,
			})
			continue
		}

		completedCount := 0
		pendingCount := 0
		for _, r := range n.Reminders {
			switch r.Status {
			case "completed":
				completedCount++
			case "pending":
				pendingCount++
			}
		}

		recentNotes = append(recentNotes, OverviewNoteItem{
			ID:                      n.ID,
			Date:                    entry.dateStr,
			CreatedAt:               createdAtOut,
			Preview:                 buildNotePreview(n, 100),
			Tags:                    cleanNonEmptyStrings(n.Tags),
			Mood:                    strings.TrimSpace(n.Mood),
			IsLockedCapsule:         false,
			CompletedRemindersCount: completedCount,
			PendingRemindersCount:   pendingCount,
		})
	}

	sort.SliceStable(upcomingCandidates, func(i, j int) bool {
		if !upcomingCandidates[i].remindAt.Equal(upcomingCandidates[j].remindAt) {
			return upcomingCandidates[i].remindAt.Before(upcomingCandidates[j].remindAt)
		}
		if upcomingCandidates[i].item.NoteID != upcomingCandidates[j].item.NoteID {
			return upcomingCandidates[i].item.NoteID < upcomingCandidates[j].item.NoteID
		}
		return upcomingCandidates[i].item.RemID < upcomingCandidates[j].item.RemID
	})

	upcomingCap := minInt(upcomingLimit, len(upcomingCandidates))
	upcomingReminders := make([]OverviewReminderItem, 0, upcomingCap)
	for i := 0; i < upcomingCap; i++ {
		upcomingReminders = append(upcomingReminders, upcomingCandidates[i].item)
	}

	return &CalendarOverviewResult{
		Today:      todayStr,
		RecentDays: recentDays,
		PastStats: CalendarPastStats{
			NotesLast7d:          notesLast7d,
			ActiveDaysLast7d:     len(activeDays),
			CompletedTodosLast7d: completedTodosLast7d,
		},
		RecentNotes:       recentNotes,
		UpcomingReminders: upcomingReminders,
		PendingTotal:      pendingTotal,
		OverdueCount:      overdueCount,
	}, nil
}

// GetCalendarEvents 查询大日历视图在 [startDate, endDate] 区间内的全部记事与跨天/时间段待办
func (u *UserIndex) GetCalendarEvents(startDate, endDate string, now time.Time, loc *time.Location) (*CalendarEventsResult, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if loc == nil {
		loc = time.Local
	}
	nowInLoc := now.In(loc)

	startUTC, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("无效的 start_date: %w", err)
	}
	endUTC, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("无效的 end_date: %w", err)
	}
	if startUTC.After(endUTC) {
		return nil, errors.New("start_date 不能晚于 end_date")
	}
	spanDays := int(endUTC.Sub(startUTC).Hours()/24) + 1
	if spanDays > 93 {
		return nil, errors.New("日历事件查询跨度不能超过 93 天")
	}

	notes, err := u.listAllMetaNotesLocked()
	if err != nil {
		return nil, err
	}

	type noteEntry struct {
		item      CalendarEventNote
		createdAt time.Time
	}
	type todoEntry struct {
		item     CalendarEventTodo
		startAt  time.Time
		duration time.Duration
	}

	noteEntries := make([]noteEntry, 0)
	todoEntries := make([]todoEntry, 0)

	for _, n := range notes {
		unlocked := IsNoteUnlocked(n, nowInLoc, loc)

		if ct, hasCT := ParseTimestampFlexible(n.CreatedAt, loc); hasCT {
			ctInLoc := ct.In(loc)
			ds := ctInLoc.Format("2006-01-02")
			if ds >= startDate && ds <= endDate {
				if !unlocked {
					noteEntries = append(noteEntries, noteEntry{
						item: CalendarEventNote{
							ID:              n.ID,
							Date:            ds,
							CreatedAt:       ctInLoc.Format(time.RFC3339),
							Preview:         lockedCapsuleOverviewPreview,
							Tags:            []string{},
							Mood:            "",
							IsLockedCapsule: true,
						},
						createdAt: ctInLoc,
					})
				} else {
					pendingCnt := 0
					completedCnt := 0
					for _, r := range n.Reminders {
						switch r.Status {
						case "pending":
							pendingCnt++
						case "completed":
							completedCnt++
						}
					}
					noteEntries = append(noteEntries, noteEntry{
						item: CalendarEventNote{
							ID:              n.ID,
							Date:            ds,
							CreatedAt:       ctInLoc.Format(time.RFC3339),
							Preview:         buildNotePreview(n, 90),
							Tags:            cleanNonEmptyStrings(n.Tags),
							Mood:            strings.TrimSpace(n.Mood),
							IsLockedCapsule: false,
							PendingTodos:    pendingCnt,
							CompletedTodos:  completedCnt,
						},
						createdAt: ctInLoc,
					})
				}
			}
		}

		if !unlocked {
			continue
		}

		cleanTags := cleanNonEmptyStrings(n.Tags)
		notePreview := buildNotePreview(n, 72)

		for _, r := range n.Reminders {
			startT, endT, isRange, ok := ResolveReminderSpan(r, loc)
			if !ok {
				continue
			}
			rStartDate := startT.Format("2006-01-02")
			rEndDate := endT.Format("2006-01-02")
			if rEndDate < startDate || rStartDate > endDate {
				continue
			}

			remindOut := startT.Format(time.RFC3339)
			if parsedRT, hasRT := ParseTimestampFlexible(r.RemindAt, loc); hasRT {
				remindOut = parsedRT.In(loc).Format(time.RFC3339)
			}
			endOut := ""
			if isRange {
				endOut = endT.Format(time.RFC3339)
			}

			isMultiDay := rEndDate > rStartDate
			overdueRef := endT
			isOverdue := r.Status == "pending" && overdueRef.Before(nowInLoc)

			todoEntries = append(todoEntries, todoEntry{
				item: CalendarEventTodo{
					NoteID:      n.ID,
					RemID:       r.ID,
					Title:       r.Title,
					RemindAt:    remindOut,
					StartAt:     startT.Format(time.RFC3339),
					EndAt:       endOut,
					StartDate:   rStartDate,
					EndDate:     rEndDate,
					IsMultiDay:  isMultiDay,
					IsTimeRange: isRange,
					Status:      r.Status,
					IsOverdue:   isOverdue,
					Reason:      strings.TrimSpace(r.Reason),
					Tags:        cleanTags,
					NotePreview: notePreview,
				},
				startAt:  startT,
				duration: endT.Sub(startT),
			})
		}
	}

	sort.SliceStable(noteEntries, func(i, j int) bool {
		if !noteEntries[i].createdAt.Equal(noteEntries[j].createdAt) {
			return noteEntries[i].createdAt.Before(noteEntries[j].createdAt)
		}
		return noteEntries[i].item.ID < noteEntries[j].item.ID
	})

	sort.SliceStable(todoEntries, func(i, j int) bool {
		if todoEntries[i].item.IsMultiDay != todoEntries[j].item.IsMultiDay {
			return todoEntries[i].item.IsMultiDay
		}
		if !todoEntries[i].startAt.Equal(todoEntries[j].startAt) {
			return todoEntries[i].startAt.Before(todoEntries[j].startAt)
		}
		if todoEntries[i].duration != todoEntries[j].duration {
			return todoEntries[i].duration > todoEntries[j].duration
		}
		if todoEntries[i].item.NoteID != todoEntries[j].item.NoteID {
			return todoEntries[i].item.NoteID < todoEntries[j].item.NoteID
		}
		return todoEntries[i].item.RemID < todoEntries[j].item.RemID
	})

	resNotes := make([]CalendarEventNote, 0, len(noteEntries))
	for _, e := range noteEntries {
		resNotes = append(resNotes, e.item)
	}
	resTodos := make([]CalendarEventTodo, 0, len(todoEntries))
	for _, e := range todoEntries {
		resTodos = append(resTodos, e.item)
	}

	return &CalendarEventsResult{
		StartDate: startDate,
		EndDate:   endDate,
		Notes:     resNotes,
		Todos:     resTodos,
	}, nil
}

// GetDateAnalytics 聚合指定日期闭区间 [startDate, endDate] 内的多维统计分析
func (u *UserIndex) GetDateAnalytics(startDate, endDate string, now time.Time, loc *time.Location) (*DateAnalyticsResult, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()

	if loc == nil {
		loc = time.Local
	}
	nowInLoc := now.In(loc)

	startUTC, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("无效的 start_date: %w", err)
	}
	endUTC, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("无效的 end_date: %w", err)
	}
	if startUTC.After(endUTC) {
		return nil, errors.New("start_date 不能晚于 end_date")
	}

	spanDays := int(endUTC.Sub(startUTC).Hours()/24) + 1
	if spanDays > 366 {
		return nil, errors.New("分析区间跨度不能超过 366 天")
	}

	notes, err := u.listAllMetaNotesLocked()
	if err != nil {
		return nil, err
	}

	type dayAcc struct {
		point      DailyAnalyticsPoint
		tagCounts  map[string]int
		hourCounts [24]int
	}

	dayBuckets := make(map[string]*dayAcc, spanDays)
	orderedDates := make([]string, 0, spanDays)
	for cur := startUTC; !cur.After(endUTC); cur = cur.AddDate(0, 0, 1) {
		ds := cur.Format("2006-01-02")
		orderedDates = append(orderedDates, ds)
		dayBuckets[ds] = &dayAcc{
			point: DailyAnalyticsPoint{
				Date:     ds,
				Weekday:  int(cur.Weekday()),
				Moods:    map[string]int{},
				TopTags:  []TagCount{},
				PeakHour: -1,
			},
			tagCounts: make(map[string]int),
		}
	}

	var weekdayBuckets [7]WeekdayAnalyticsItem
	weekdayLabels := [7]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	for w := 0; w < 7; w++ {
		weekdayBuckets[w] = WeekdayAnalyticsItem{
			Weekday: w,
			Label:   weekdayLabels[w],
		}
	}

	activeDates := make(map[string]bool)
	moodCounts := make(map[string]int)
	tagCounts := make(map[string]int)
	var hourCounts [24]int

	totalNotes := 0
	totalWords := 0
	remindersTotal := 0
	remindersCompleted := 0
	remindersPending := 0
	remindersCancelled := 0
	capsuleCount := 0

	for _, n := range notes {
		unlocked := IsNoteUnlocked(n, nowInLoc, loc)

		if ct, ok := ParseTimestampFlexible(n.CreatedAt, loc); ok {
			lt := ct.In(loc)
			ds := lt.Format("2006-01-02")
			if ds >= startDate && ds <= endDate {
				totalNotes++
				activeDates[ds] = true
				hr := lt.Hour()
				hourCounts[hr]++

				day := dayBuckets[ds]
				day.point.NotesCount++
				day.hourCounts[hr]++

				wd := int(lt.Weekday())
				weekdayBuckets[wd].NotesCount++

				if strings.TrimSpace(n.UnlockAt) != "" {
					capsuleCount++
				}

				if unlocked {
					wc := countNonSpaceRunes(n)
					totalWords += wc
					day.point.WordsCount += wc
					weekdayBuckets[wd].WordsCount += wc

					if m := strings.TrimSpace(n.Mood); m != "" {
						moodCounts[m]++
						day.point.Moods[m]++
					}
					for _, rawTag := range n.Tags {
						if t := strings.TrimSpace(rawTag); t != "" {
							tagCounts[t]++
							day.tagCounts[t]++
						}
					}
				}
			}
		}

		if !unlocked {
			continue
		}

		for _, r := range n.Reminders {
			startT, _, _, ok := ResolveReminderSpan(r, loc)
			if !ok {
				continue
			}
			rds := startT.Format("2006-01-02")
			if rds < startDate || rds > endDate {
				continue
			}

			day := dayBuckets[rds]
			remindersTotal++
			day.point.RemindersTotal++

			switch r.Status {
			case "completed":
				remindersCompleted++
				day.point.RemindersCompleted++
				weekdayBuckets[int(startT.Weekday())].RemindersCompleted++
			case "pending":
				remindersPending++
				day.point.RemindersPending++
			case "cancelled":
				remindersCancelled++
				day.point.RemindersCancelled++
			}
		}
	}

	dailySeries := make([]DailyAnalyticsPoint, 0, len(orderedDates))
	for _, ds := range orderedDates {
		acc := dayBuckets[ds]
		acc.point.TopTags = sortTagCounts(acc.tagCounts, 5)
		acc.point.PeakHour = computePeakHour(acc.hourCounts, acc.point.NotesCount)
		dailySeries = append(dailySeries, acc.point)
	}

	weekdayOrder := [7]int{1, 2, 3, 4, 5, 6, 0}
	weekdayDistribution := make([]WeekdayAnalyticsItem, 0, 7)
	for _, w := range weekdayOrder {
		weekdayDistribution = append(weekdayDistribution, weekdayBuckets[w])
	}

	moodDistribution := make([]MoodAnalyticsItem, 0, len(moodCounts))
	for m, c := range moodCounts {
		moodDistribution = append(moodDistribution, MoodAnalyticsItem{Mood: m, Count: c})
	}
	sort.Slice(moodDistribution, func(i, j int) bool {
		if moodDistribution[i].Count != moodDistribution[j].Count {
			return moodDistribution[i].Count > moodDistribution[j].Count
		}
		return moodDistribution[i].Mood < moodDistribution[j].Mood
	})

	tagDistribution := sortTagCounts(tagCounts, 20)

	activeDays := len(activeDates)
	activityRate := 0.0
	if spanDays > 0 {
		activityRate = math.Round(float64(activeDays)*1000/float64(spanDays)) / 10
	}
	avgNotesPerActiveDay := 0.0
	if activeDays > 0 {
		avgNotesPerActiveDay = math.Round(float64(totalNotes)*10/float64(activeDays)) / 10
	}
	avgWordsPerNote := 0
	if totalNotes > 0 {
		avgWordsPerNote = int(math.Round(float64(totalWords) / float64(totalNotes)))
	}
	completionRate := 0.0
	if remindersTotal > 0 {
		completionRate = math.Round(float64(remindersCompleted)*1000/float64(remindersTotal)) / 10
	}

	return &DateAnalyticsResult{
		StartDate: startDate,
		EndDate:   endDate,
		SpanDays:  spanDays,
		Summary: DateAnalyticsSummary{
			TotalNotes:           totalNotes,
			ActiveDays:           activeDays,
			ActivityRate:         activityRate,
			AvgNotesPerActiveDay: avgNotesPerActiveDay,
			TotalWords:           totalWords,
			AvgWordsPerNote:      avgWordsPerNote,
			RemindersTotal:       remindersTotal,
			RemindersCompleted:   remindersCompleted,
			RemindersPending:     remindersPending,
			RemindersCancelled:   remindersCancelled,
			CompletionRate:       completionRate,
			CapsuleCount:         capsuleCount,
			PeakHour:             computePeakHour(hourCounts, totalNotes),
		},
		DailySeries:         dailySeries,
		WeekdayDistribution: weekdayDistribution,
		MoodDistribution:    moodDistribution,
		TagDistribution:     tagDistribution,
	}, nil
}

func computePeakHour(hourCounts [24]int, totalNotes int) int {
	if totalNotes <= 0 {
		return -1
	}
	peakHour := -1
	maxCount := -1
	for h := 0; h < 24; h++ {
		if hourCounts[h] > maxCount {
			maxCount = hourCounts[h]
			peakHour = h
		}
	}
	return peakHour
}

func sortTagCounts(counts map[string]int, limit int) []TagCount {
	if len(counts) == 0 {
		return []TagCount{}
	}
	res := make([]TagCount, 0, len(counts))
	for t, c := range counts {
		res = append(res, TagCount{Tag: t, Count: c})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Count != res[j].Count {
			return res[i].Count > res[j].Count
		}
		return res[i].Tag < res[j].Tag
	})
	if limit > 0 && len(res) > limit {
		res = res[:limit]
	}
	return res
}

func countNonSpaceRunes(n *Note) int {
	if n == nil {
		return 0
	}
	content := strings.TrimSpace(n.PolishedContent)
	if content == "" {
		content = strings.TrimSpace(n.RawContent)
	}
	count := 0
	for _, r := range content {
		if !unicode.IsSpace(r) {
			count++
		}
	}
	return count
}

func cleanNonEmptyStrings(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

var (
	reMdImage       = regexp.MustCompile(`!\[([^\]]*)\]\([^)]+\)`)
	reMdLink        = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reMdHeading     = regexp.MustCompile(`(?m)^\s*#{1,6}\s+`)
	reMdBlockquote  = regexp.MustCompile(`(?m)^\s*>\s?`)
	reMdTaskList    = regexp.MustCompile(`(?m)^\s*[-*+]\s+\[[ xX]\]\s+`)
	reMdBulletList  = regexp.MustCompile(`(?m)^\s*[-*+]\s+`)
	reMdOrderedList = regexp.MustCompile(`(?m)^\s*\d+\.\s+`)
	reMdCodeFence   = regexp.MustCompile("(?m)^\\s*```[^\\n]*$")
	reMdBoldItalic  = regexp.MustCompile(`\*\*([^*]+)\*\*|__([^_]+)__|~~([^~]+)~~`)
	reMdInlineCode  = regexp.MustCompile("`([^`]+)`")
)

func stripMarkdownForPreview(raw string) string {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = reMdCodeFence.ReplaceAllString(s, " ")
	s = reMdImage.ReplaceAllString(s, "$1")
	s = reMdLink.ReplaceAllString(s, "$1")
	s = reMdHeading.ReplaceAllString(s, "")
	s = reMdBlockquote.ReplaceAllString(s, "")
	s = reMdTaskList.ReplaceAllString(s, "")
	s = reMdBulletList.ReplaceAllString(s, "")
	s = reMdOrderedList.ReplaceAllString(s, "")
	s = reMdBoldItalic.ReplaceAllStringFunc(s, func(m string) string {
		if len(m) >= 4 {
			return m[2 : len(m)-2]
		}
		return m
	})
	s = reMdInlineCode.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "*", "")
	return strings.Join(strings.Fields(s), " ")
}

func buildNotePreview(n *Note, maxRunes int) string {
	if n == nil {
		return ""
	}
	content := strings.TrimSpace(n.PolishedContent)
	if content == "" {
		content = strings.TrimSpace(n.RawContent)
	}
	if content == "" {
		return ""
	}
	normalized := stripMarkdownForPreview(content)
	if normalized == "" {
		normalized = strings.Join(strings.Fields(content), " ")
	}
	if maxRunes <= 0 {
		return normalized
	}
	runes := []rune(normalized)
	if len(runes) <= maxRunes {
		return normalized
	}
	return string(runes[:maxRunes]) + "..."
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
