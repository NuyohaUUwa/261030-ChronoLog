package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrUserExists   = errors.New("用户已存在")
	ErrUserNotFound = errors.New("用户不存在")
)

const (
	DefaultNotifyChannel = "bark"
	DefaultTimezone      = "Asia/Shanghai"
	DefaultDailyAIQuota  = 50
)

type User struct {
	Email         string    `json:"email"`
	PasswordHash  string    `json:"-"`
	NtfyTopic     string    `json:"ntfy_topic"`
	NotifyChannel string    `json:"notify_channel"`
	WebhookURL    string    `json:"webhook_url"`
	NotifyEmail   string    `json:"notify_email"`
	Timezone      string    `json:"timezone"`
	DailyAIQuota  int       `json:"daily_ai_quota"`
	AICallsToday  int       `json:"ai_calls_today"`
	AIQuotaDate   string    `json:"ai_quota_date,omitempty"`
	IsDisabled    bool      `json:"is_disabled"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type AccountStore struct {
	db *sql.DB
	mu sync.Mutex
}

// NewAccountStore 初始化账号持久化库（含幂等字段迁移）
func NewAccountStore(dbPath string) (*AccountStore, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("创建账号库目录失败: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开账号数据库失败: %w", err)
	}

	// 开启 WAL 模式并设置 busy_timeout 防止并发写入触发 SQLITE_BUSY
	if _, err := db.Exec(`PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("配置 accounts.db WAL/busy_timeout 失败: %w", err)
	}

	initSQL := `
	CREATE TABLE IF NOT EXISTS users (
		email TEXT PRIMARY KEY COLLATE NOCASE,
		password_hash TEXT NOT NULL,
		ntfy_topic TEXT NOT NULL,
		notify_channel TEXT NOT NULL DEFAULT 'bark',
		webhook_url TEXT NOT NULL DEFAULT '',
		notify_email TEXT NOT NULL DEFAULT '',
		timezone TEXT NOT NULL DEFAULT 'Asia/Shanghai',
		daily_ai_quota INTEGER NOT NULL DEFAULT 50,
		ai_calls_today INTEGER NOT NULL DEFAULT 0,
		ai_quota_date TEXT NOT NULL DEFAULT '',
		is_disabled INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	`
	if _, err := db.Exec(initSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化 users 表失败: %w", err)
	}

	// 兼容旧数据库：幂等检查并补充新列
	migrations := []struct {
		column string
		def    string
	}{
		{"notify_channel", "TEXT NOT NULL DEFAULT 'bark'"},
		{"webhook_url", "TEXT NOT NULL DEFAULT ''"},
		{"notify_email", "TEXT NOT NULL DEFAULT ''"},
		{"timezone", "TEXT NOT NULL DEFAULT 'Asia/Shanghai'"},
		{"daily_ai_quota", "INTEGER NOT NULL DEFAULT 50"},
		{"ai_calls_today", "INTEGER NOT NULL DEFAULT 0"},
		{"ai_quota_date", "TEXT NOT NULL DEFAULT ''"},
		{"is_disabled", "INTEGER NOT NULL DEFAULT 0"},
	}
	if err := ensureTableColumns(db, "users", migrations); err != nil {
		db.Close()
		return nil, fmt.Errorf("迁移 users 表结构失败: %w", err)
	}

	return &AccountStore{db: db}, nil
}

// ensureTableColumns 通过 PRAGMA table_info 幂等补齐缺失列
func ensureTableColumns(db *sql.DB, tableName string, cols []struct {
	column string
	def    string
}) error {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return err
	}
	existing := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dfltValue sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			rows.Close()
			return err
		}
		existing[strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, col := range cols {
		if !existing[strings.ToLower(col.column)] {
			alterSQL := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, col.column, col.def)
			if _, err := db.Exec(alterSQL); err != nil {
				return err
			}
		}
	}
	return nil
}

// Close 关闭数据库
func (s *AccountStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

const userSelectColumns = `email, password_hash, ntfy_topic, notify_channel, webhook_url, notify_email, timezone, daily_ai_quota, ai_calls_today, ai_quota_date, is_disabled, created_at, updated_at`

func scanUserRow(scanner interface {
	Scan(dest ...any) error
}) (*User, error) {
	var u User
	var isDisabledInt int
	var createdStr, updatedStr string
	err := scanner.Scan(
		&u.Email,
		&u.PasswordHash,
		&u.NtfyTopic,
		&u.NotifyChannel,
		&u.WebhookURL,
		&u.NotifyEmail,
		&u.Timezone,
		&u.DailyAIQuota,
		&u.AICallsToday,
		&u.AIQuotaDate,
		&isDisabledInt,
		&createdStr,
		&updatedStr,
	)
	if err != nil {
		return nil, err
	}
	u.IsDisabled = isDisabledInt != 0
	if strings.TrimSpace(u.NotifyChannel) == "" {
		u.NotifyChannel = DefaultNotifyChannel
	}
	if strings.TrimSpace(u.Timezone) == "" {
		u.Timezone = DefaultTimezone
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &u, nil
}

// CreateUser 创建新用户
func (s *AccountStore) CreateUser(email, passwordHash, ntfyTopic string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	nowStr := now.Format(time.RFC3339)

	stmt := `INSERT INTO users (email, password_hash, ntfy_topic, notify_channel, webhook_url, notify_email, timezone, daily_ai_quota, ai_calls_today, ai_quota_date, is_disabled, created_at, updated_at)
	         VALUES (?, ?, ?, ?, '', '', ?, ?, 0, '', 0, ?, ?)`
	_, err := s.db.Exec(stmt, email, passwordHash, ntfyTopic, DefaultNotifyChannel, DefaultTimezone, DefaultDailyAIQuota, nowStr, nowStr)
	if err != nil {
		if existing, _ := s.GetUserByEmail(email); existing != nil {
			return nil, ErrUserExists
		}
		return nil, err
	}

	return &User{
		Email:         email,
		PasswordHash:  passwordHash,
		NtfyTopic:     ntfyTopic,
		NotifyChannel: DefaultNotifyChannel,
		Timezone:      DefaultTimezone,
		DailyAIQuota:  DefaultDailyAIQuota,
		AICallsToday:  0,
		IsDisabled:    false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// GetUserByEmail 查询用户
func (s *AccountStore) GetUserByEmail(email string) (*User, error) {
	query := `SELECT ` + userSelectColumns + ` FROM users WHERE email = ?`
	u, err := scanUserRow(s.db.QueryRow(query, email))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}

// ListUsers 查询所有用户
func (s *AccountStore) ListUsers() ([]*User, error) {
	query := `SELECT ` + userSelectColumns + ` FROM users ORDER BY created_at ASC`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// UpdateUserTopic 更新用户的通知密钥/主题
func (s *AccountStore) UpdateUserTopic(email, topic string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowStr := time.Now().Format(time.RFC3339)
	stmt := `UPDATE users SET ntfy_topic = ?, updated_at = ? WHERE email = ?`
	res, err := s.db.Exec(stmt, topic, nowStr, email)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrUserNotFound
	}
	return nil
}

// UpdateUserSettings 更新用户的通知渠道、Webhook、通知邮箱与个人时区配置
func (s *AccountStore) UpdateUserSettings(email, ntfyTopic, notifyChannel, webhookURL, notifyEmail, timezone string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowStr := time.Now().Format(time.RFC3339)
	stmt := `UPDATE users SET ntfy_topic = ?, notify_channel = ?, webhook_url = ?, notify_email = ?, timezone = ?, updated_at = ? WHERE email = ?`
	res, err := s.db.Exec(stmt, ntfyTopic, notifyChannel, webhookURL, notifyEmail, timezone, nowStr, email)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrUserNotFound
	}
	return nil
}

// UpdateUserQuotaAndStatus 更新账号每日 AI 配额及启用状态（>0 每日上限，0 禁用自动 AI，<0 如 -1 表示不限配额）
func (s *AccountStore) UpdateUserQuotaAndStatus(email string, dailyQuota int, isDisabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	nowStr := time.Now().Format(time.RFC3339)
	disabledInt := 0
	if isDisabled {
		disabledInt = 1
	}
	stmt := `UPDATE users SET daily_ai_quota = ?, is_disabled = ?, updated_at = ? WHERE email = ?`
	res, err := s.db.Exec(stmt, dailyQuota, disabledInt, nowStr, email)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrUserNotFound
	}
	return nil
}

// CheckAndConsumeAIQuota 检查并原子扣减账号每日 AI 配额：
// - 跨日（ai_quota_date != dateStr）自动将 ai_calls_today 清零；
// - daily_ai_quota > 0：当日已用次数 >= daily_ai_quota 时拒绝；
// - daily_ai_quota == 0：表示管理员明确禁用该账号自动 AI（拒绝调用）；
// - daily_ai_quota < 0（如 -1）：表示不限每日配额（仍统计今日调用次数）。
func (s *AccountStore) CheckAndConsumeAIQuota(email, dateStr string) (allowed bool, used int, quota int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.Begin()
	if err != nil {
		return false, 0, 0, err
	}
	defer tx.Rollback()

	var dailyQuota, callsToday, isDisabledInt int
	var quotaDate string
	err = tx.QueryRow(`SELECT daily_ai_quota, ai_calls_today, ai_quota_date, is_disabled FROM users WHERE email = ?`, email).
		Scan(&dailyQuota, &callsToday, &quotaDate, &isDisabledInt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, 0, 0, ErrUserNotFound
		}
		return false, 0, 0, err
	}

	dateChanged := quotaDate != dateStr
	if dateChanged {
		callsToday = 0
		quotaDate = dateStr
	}

	nowStr := time.Now().Format(time.RFC3339)
	if isDisabledInt != 0 || dailyQuota == 0 || (dailyQuota > 0 && callsToday >= dailyQuota) {
		if dateChanged {
			if _, err := tx.Exec(`UPDATE users SET ai_calls_today = 0, ai_quota_date = ?, updated_at = ? WHERE email = ?`, quotaDate, nowStr, email); err != nil {
				return false, 0, dailyQuota, err
			}
			if err := tx.Commit(); err != nil {
				return false, 0, dailyQuota, err
			}
		}
		return false, callsToday, dailyQuota, nil
	}

	callsToday++
	if _, err := tx.Exec(`UPDATE users SET ai_calls_today = ?, ai_quota_date = ?, updated_at = ? WHERE email = ?`, callsToday, quotaDate, nowStr, email); err != nil {
		return false, 0, dailyQuota, err
	}
	if err := tx.Commit(); err != nil {
		return false, 0, dailyQuota, err
	}
	return true, callsToday, dailyQuota, nil
}

// EffectiveAICallsToday 返回指定日期视角下用户的当日 AI 调用次数（跨日未触发清零时返回 0）
func EffectiveAICallsToday(u *User, dateStr string) int {
	if u == nil || u.AIQuotaDate != dateStr {
		return 0
	}
	return u.AICallsToday
}

// LoadUserLocation 解析用户的个人时区配置，不可用时安全回退至 fallback
func (s *AccountStore) LoadUserLocation(email string, fallback *time.Location) *time.Location {
	if fallback == nil {
		fallback = time.Local
	}
	if s == nil || strings.TrimSpace(email) == "" {
		return fallback
	}
	u, err := s.GetUserByEmail(email)
	if err != nil || strings.TrimSpace(u.Timezone) == "" {
		return fallback
	}
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		return fallback
	}
	return loc
}
