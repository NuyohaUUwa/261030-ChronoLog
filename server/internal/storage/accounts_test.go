package storage

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestAccountStore_IdempotentMigrationAndQuotaAndSettings(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "accounts.db")

	// 1. 构造旧版 users 表（不含新增列）验证幂等迁移
	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacyDB.Exec(`
		CREATE TABLE users (
			email TEXT PRIMARY KEY COLLATE NOCASE,
			password_hash TEXT NOT NULL,
			ntfy_topic TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		INSERT INTO users (email, password_hash, ntfy_topic, created_at, updated_at)
		VALUES ('legacy@test.local', 'hash_1', 'old_topic', '2026-11-01T10:00:00Z', '2026-11-01T10:00:00Z');
	`)
	if err != nil {
		legacyDB.Close()
		t.Fatal(err)
	}
	legacyDB.Close()

	// 打开 NewAccountStore（应自动幂等迁移新列），再次打开也应幂等成功
	store, err := NewAccountStore(dbPath)
	if err != nil {
		t.Fatalf("迁移旧 accounts.db 失败: %v", err)
	}
	store.Close()

	store, err = NewAccountStore(dbPath)
	if err != nil {
		t.Fatalf("重复打开 accounts.db 幂等迁移失败: %v", err)
	}
	defer store.Close()

	legacyUser, err := store.GetUserByEmail("legacy@test.local")
	if err != nil {
		t.Fatalf("读取迁移后历史用户失败: %v", err)
	}
	if legacyUser.NotifyChannel != "" || legacyUser.Timezone != "Asia/Shanghai" || legacyUser.DailyAIQuota != 50 || legacyUser.IsDisabled {
		t.Fatalf("迁移默认值不符合预期（notify_channel 应为空串以继承服务端默认）: %+v", legacyUser)
	}

	createdUser, err := store.CreateUser("fresh@test.local", "hash_fresh", "topic_fresh")
	if err != nil {
		t.Fatalf("CreateUser 失败: %v", err)
	}
	if createdUser.NotifyChannel != "" {
		t.Fatalf("新用户默认 notify_channel 应为空串以继承服务端默认，得到 %q", createdUser.NotifyChannel)
	}

	// 2. 更新多渠道与个人时区设置
	if err := store.UpdateUserSettings("legacy@test.local", "new_key", "webhook", "https://hook.test/x", "notify@test.local", "America/New_York"); err != nil {
		t.Fatalf("UpdateUserSettings 失败: %v", err)
	}
	updated, err := store.GetUserByEmail("legacy@test.local")
	if err != nil {
		t.Fatal(err)
	}
	if updated.NotifyChannel != "webhook" || updated.WebhookURL != "https://hook.test/x" || updated.NotifyEmail != "notify@test.local" || updated.Timezone != "America/New_York" {
		t.Fatalf("更新设置未完整持久化: %+v", updated)
	}
	nyLoc := store.LoadUserLocation("legacy@test.local", time.UTC)
	if nyLoc.String() != "America/New_York" {
		t.Fatalf("LoadUserLocation 预期 America/New_York, 得到 %s", nyLoc.String())
	}

	// 3. 配额检查与跨日清零
	if err := store.UpdateUserQuotaAndStatus("legacy@test.local", 2, false); err != nil {
		t.Fatal(err)
	}

	ok1, used1, quota1, err := store.CheckAndConsumeAIQuota("legacy@test.local", "2026-11-19")
	if err != nil || !ok1 || used1 != 1 || quota1 != 2 {
		t.Fatalf("第 1 次扣减应成功: ok=%v used=%d quota=%d err=%v", ok1, used1, quota1, err)
	}
	ok2, used2, quota2, err := store.CheckAndConsumeAIQuota("legacy@test.local", "2026-11-19")
	if err != nil || !ok2 || used2 != 2 || quota2 != 2 {
		t.Fatalf("第 2 次扣减应成功: ok=%v used=%d quota=%d err=%v", ok2, used2, quota2, err)
	}
	ok3, used3, quota3, err := store.CheckAndConsumeAIQuota("legacy@test.local", "2026-11-19")
	if err != nil || ok3 || used3 != 2 || quota3 != 2 {
		t.Fatalf("第 3 次超额应拒绝: ok=%v used=%d quota=%d err=%v", ok3, used3, quota3, err)
	}

	// 跨日自动清零
	okNextDay, usedNextDay, _, err := store.CheckAndConsumeAIQuota("legacy@test.local", "2026-11-20")
	if err != nil || !okNextDay || usedNextDay != 1 {
		t.Fatalf("跨日应自动清零并允许调用: ok=%v used=%d err=%v", okNextDay, usedNextDay, err)
	}

	// 配额为 0 表示禁用自动 AI
	if err := store.UpdateUserQuotaAndStatus("legacy@test.local", 0, false); err != nil {
		t.Fatal(err)
	}
	okZero, _, quotaZero, err := store.CheckAndConsumeAIQuota("legacy@test.local", "2026-11-20")
	if err != nil || okZero || quotaZero != 0 {
		t.Fatalf("daily_ai_quota=0 应禁用自动 AI: ok=%v quota=%d err=%v", okZero, quotaZero, err)
	}

	// 配额为 -1 表示不限配额
	if err := store.UpdateUserQuotaAndStatus("legacy@test.local", -1, false); err != nil {
		t.Fatal(err)
	}
	okUnlim, usedUnlim, quotaUnlim, err := store.CheckAndConsumeAIQuota("legacy@test.local", "2026-11-20")
	if err != nil || !okUnlim || quotaUnlim != -1 || usedUnlim < 1 {
		t.Fatalf("daily_ai_quota=-1 应不限配额: ok=%v used=%d quota=%d err=%v", okUnlim, usedUnlim, quotaUnlim, err)
	}
}
