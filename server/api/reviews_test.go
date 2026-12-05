package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/auth"
	"chronolog/server/internal/config"
	"chronolog/server/internal/llm"
	"chronolog/server/internal/storage"
)

type spyReviewLLM struct {
	mu               sync.Mutex
	calls            int
	lastSystemPrompt string
	lastUserPrompt   string
	reply            string
	err              error
}

func (s *spyReviewLLM) ProcessNote(ctx context.Context, payload *llm.PromptPayload) (*llm.Result, error) {
	return &llm.Result{PolishedContent: payload.RawContent, Tags: []string{}, Reminders: []storage.Reminder{}}, nil
}

func (s *spyReviewLLM) GenerateMarkdown(ctx context.Context, systemPrompt, userPrompt string, temperature float64, maxTokens int) (string, error) {
	s.mu.Lock()
	s.calls++
	s.lastSystemPrompt = systemPrompt
	s.lastUserPrompt = userPrompt
	reply := s.reply
	err := s.err
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	if reply != "" {
		return reply, nil
	}
	return llm.NewMockClient().GenerateMarkdown(ctx, systemPrompt, userPrompt, temperature, maxTokens)
}

type reviewsTestEnv struct {
	router       *gin.Engine
	cfg          *config.Config
	accountStore *storage.AccountStore
	indexMgr     *storage.IndexManager
	reviewStore  *storage.ReviewStore
	llmSpy       *spyReviewLLM
	loc          *time.Location
}

func setupReviewsTestEnv(t *testing.T, aiMode string) *reviewsTestEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tempDir := t.TempDir()
	loc, _ := time.LoadLocation("Asia/Shanghai")

	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: tempDir},
		App:     config.AppConfig{Timezone: "Asia/Shanghai"},
		Auth: config.AuthConfig{
			JWTSecret:        "reviews-test-secret-key-32-chars!",
			TokenExpiryHours: 24,
		},
		AI: config.AIConfig{
			Mode:           aiMode,
			TimeoutSeconds: 5,
		},
		Location: loc,
	}

	accountStore, err := storage.NewAccountStore(tempDir + "/accounts.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = accountStore.Close() })

	indexMgr := storage.NewIndexManager(tempDir)
	t.Cleanup(func() { indexMgr.Close() })

	reviewStore := storage.NewReviewStore(tempDir)
	spy := &spyReviewLLM{}
	handler := NewReviewsHandler(cfg, reviewStore, indexMgr, accountStore, spy)

	r := gin.New()
	authRequired := r.Group("/api/v1")
	authRequired.Use(auth.AuthMiddleware(cfg.Auth.JWTSecret))
	authRequired.Use(auth.ActiveAccountMiddleware(func(email string) auth.AccountStatus {
		u, err := accountStore.GetUserByEmail(email)
		if err != nil {
			if errors.Is(err, storage.ErrUserNotFound) {
				return auth.AccountNotFound
			}
			return auth.AccountCheckError
		}
		if u.IsDisabled {
			return auth.AccountDisabled
		}
		return auth.AccountActive
	}))
	{
		authRequired.POST("/reviews/generate", handler.GenerateReview)
		authRequired.GET("/reviews", handler.ListReviews)
		authRequired.GET("/reviews/:id", handler.GetReview)
		authRequired.PUT("/reviews/:id", handler.UpdateReview)
		authRequired.DELETE("/reviews/:id", handler.DeleteReview)
		authRequired.POST("/reviews/:id/regenerate", handler.RegenerateReview)
	}

	return &reviewsTestEnv{
		router:       r,
		cfg:          cfg,
		accountStore: accountStore,
		indexMgr:     indexMgr,
		reviewStore:  reviewStore,
		llmSpy:       spy,
		loc:          loc,
	}
}

func (e *reviewsTestEnv) createUserToken(t *testing.T, email string) string {
	t.Helper()
	if _, err := e.accountStore.CreateUser(email, "hashed-pw", "topic-"+email); err != nil {
		t.Fatalf("CreateUser %s 失败: %v", email, err)
	}
	token, err := auth.GenerateToken(email, false, e.cfg.Auth.JWTSecret, 24)
	if err != nil {
		t.Fatalf("GenerateToken 失败: %v", err)
	}
	return token
}

func (e *reviewsTestEnv) doJSON(method, path, token string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func TestReviewsAPI_ValidationAndEmptyRange(t *testing.T) {
	env := setupReviewsTestEnv(t, "mock")
	token := env.createUserToken(t, "alice@test.local")

	// 初始列表必须返回空数组 [] 而非 null
	wList := env.doJSON(http.MethodGet, "/api/v1/reviews", token, nil)
	if wList.Code != http.StatusOK {
		t.Fatalf("GET /reviews 失败: %d %s", wList.Code, wList.Body.String())
	}
	if !strings.Contains(wList.Body.String(), `"reviews":[]`) {
		t.Fatalf("空复盘列表应序列化为 []: %s", wList.Body.String())
	}

	invalidPayloads := []map[string]any{
		{"template": "bad_tpl", "start_date": "2026-11-28", "end_date": "2026-12-04"},
		{"template": "weekly_report", "start_date": "2026-13-01", "end_date": "2026-12-04"},
		{"template": "weekly_report", "start_date": "2026-12-05", "end_date": "2026-12-04"},
		{"template": "weekly_report", "start_date": "2025-01-01", "end_date": "2026-01-03"}, // 368 days > 366
		{"template": "weekly_report", "start_date": "2026-11-28", "end_date": "2026-12-04", "tag": strings.Repeat("标", 81)},
		{"template": "weekly_report", "start_date": "2026-11-28", "end_date": "2026-12-04", "custom_prompt": strings.Repeat("字", 301)},
	}
	for i, p := range invalidPayloads {
		w := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", token, p)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "INVALID_PARAMS") {
			t.Errorf("用例 %d 预期 400 INVALID_PARAMS，实际: %d %s", i, w.Code, w.Body.String())
		}
	}

	// 合法 366 天闰年跨度但无笔记 -> NO_NOTES_IN_RANGE
	wEmpty := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", token, map[string]any{
		"template":   "personal_review",
		"start_date": "2024-01-01",
		"end_date":   "2024-12-31",
	})
	if wEmpty.Code != http.StatusBadRequest || !strings.Contains(wEmpty.Body.String(), "NO_NOTES_IN_RANGE") {
		t.Fatalf("空时间范围预期 400 NO_NOTES_IN_RANGE，实际: %d %s", wEmpty.Code, wEmpty.Body.String())
	}
}

func TestReviewsAPI_LockedCapsulePrivacyAndCRUDLifecycle(t *testing.T) {
	env := setupReviewsTestEnv(t, "mock")
	tokenA := env.createUserToken(t, "alice@test.local")
	tokenB := env.createUserToken(t, "bob@test.local")

	idx, err := env.indexMgr.GetUserIndex("alice@test.local")
	if err != nil {
		t.Fatal(err)
	}

	seedNotes := []*storage.Note{
		{
			NoteFrontMatter: storage.NoteFrontMatter{
				ID:               "n1",
				CreatedAt:        "2026-12-01T10:00:00+08:00",
				UpdatedAt:        "2026-12-01T10:00:00+08:00",
				RawContent:       "原始记录一",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/后端"},
				Reminders: []storage.Reminder{
					{ID: "r1", Title: "提交复盘接口", RemindAt: "2026-12-02T15:00:00+08:00", Status: "completed"},
					{ID: "r2", Title: "联调前端页面", RemindAt: "2026-12-05T10:00:00+08:00", Status: "pending"},
					{ID: "r3", Title: "已取消事项", RemindAt: "2026-12-03T10:00:00+08:00", Status: "cancelled"},
				},
			},
			PolishedContent: "完成了复盘后端存储与索引接口。",
		},
		{
			NoteFrontMatter: storage.NoteFrontMatter{
				ID:               "n2_unlocked_capsule",
				CreatedAt:        "2026-12-02T14:00:00+08:00",
				UpdatedAt:        "2026-12-02T14:00:00+08:00",
				RawContent:       "已解锁胶囊原稿",
				ProcessingStatus: "ready",
				Tags:             []string{"工作"},
				UnlockAt:         "2020-01-01T00:00:00+08:00", // 已解锁
			},
			PolishedContent: "已解锁胶囊：回顾项目初期目标。",
		},
		{
			NoteFrontMatter: storage.NoteFrontMatter{
				ID:               "n3_locked_capsule",
				CreatedAt:        "2026-12-03T16:00:00+08:00",
				UpdatedAt:        "2026-12-03T16:00:00+08:00",
				RawContent:       "TOP_SECRET_FUTURE_CAPSULE_RAW",
				ProcessingStatus: "ready",
				Tags:             []string{"工作/后端"},
				UnlockAt:         "2099-01-01T00:00:00+08:00", // 未解锁未来胶囊！
				Reminders: []storage.Reminder{
					{ID: "r_secret", Title: "SECRET_CAPSULE_TODO", RemindAt: "2099-01-01T09:00:00+08:00", Status: "pending"},
				},
			},
			PolishedContent: "TOP_SECRET_FUTURE_CAPSULE_BODY",
		},
		{
			NoteFrontMatter: storage.NoteFrontMatter{
				ID:               "n4_other_tag",
				CreatedAt:        "2026-12-03T20:00:00+08:00",
				UpdatedAt:        "2026-12-03T20:00:00+08:00",
				RawContent:       "去工作坊喝咖啡",
				ProcessingStatus: "ready",
				Tags:             []string{"工作坊"},
			},
			PolishedContent: "去工作坊喝咖啡，不应匹配工作标签。",
		},
	}
	for _, n := range seedNotes {
		if err := idx.IndexNote(n, env.loc); err != nil {
			t.Fatalf("IndexNote %s 失败: %v", n.ID, err)
		}
	}

	// 1. 生成工作周报（按父标签 "工作" 过滤），验证未解锁胶囊完全不可见
	wGen := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", tokenA, map[string]any{
		"template":      "weekly_report",
		"start_date":    "2026-11-28",
		"end_date":      "2026-12-04",
		"tag":           "工作",
		"custom_prompt": "言简意赅，突出交付",
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("POST /reviews/generate 失败: %d %s", wGen.Code, wGen.Body.String())
	}

	var rev storage.Review
	if err := json.Unmarshal(wGen.Body.Bytes(), &rev); err != nil {
		t.Fatalf("解析复盘 JSON 失败: %v", err)
	}
	if !strings.HasPrefix(rev.ID, "rev_") {
		t.Fatalf("ID 格式错误: %s", rev.ID)
	}
	if rev.Title != "工作周报 · 2026-11-28 ~ 2026-12-04 · #工作" {
		t.Fatalf("自动标题不符: %q", rev.Title)
	}
	if rev.NoteCount != 2 || rev.TodoCompletedCount != 1 || rev.TodoPendingCount != 1 {
		t.Fatalf("统计数据异常（应排除未解锁胶囊及工作坊标签）: notes=%d done=%d pending=%d", rev.NoteCount, rev.TodoCompletedCount, rev.TodoPendingCount)
	}

	// 验证送入 LLM 的 prompt 绝不包含未解锁时光胶囊，且包含正常笔记与已解锁胶囊（正序）
	promptSent := env.llmSpy.lastUserPrompt
	if strings.Contains(promptSent, "TOP_SECRET_FUTURE_CAPSULE") || strings.Contains(promptSent, "SECRET_CAPSULE_TODO") {
		t.Fatalf("严重隐私泄露：未解锁时光胶囊被送入了 AI prompt!")
	}
	if strings.Contains(promptSent, "工作坊喝咖啡") {
		t.Fatalf("标签过滤不精确：工作坊笔记不应包含在工作标签复盘中")
	}
	pos1 := strings.Index(promptSent, "完成了复盘后端存储与索引接口")
	pos2 := strings.Index(promptSent, "已解锁胶囊：回顾项目初期目标")
	if pos1 == -1 || pos2 == -1 || pos1 > pos2 {
		t.Fatalf("笔记未按时间正序送入 prompt: pos1=%d pos2=%d", pos1, pos2)
	}
	if !strings.Contains(env.llmSpy.lastSystemPrompt, "言简意赅，突出交付") {
		t.Fatalf("custom_prompt 未附加到 systemPrompt")
	}

	// 若某日期范围内只有未解锁胶囊，应返回 400 NO_NOTES_IN_RANGE
	wOnlyLocked := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", tokenA, map[string]any{
		"template":   "daily_summary",
		"start_date": "2026-12-03",
		"end_date":   "2026-12-03",
		"tag":        "工作",
	})
	if wOnlyLocked.Code != http.StatusBadRequest || !strings.Contains(wOnlyLocked.Body.String(), "NO_NOTES_IN_RANGE") {
		t.Fatalf("仅有未解锁胶囊的范围应返回 NO_NOTES_IN_RANGE，实际: %d %s", wOnlyLocked.Code, wOnlyLocked.Body.String())
	}

	// 2. 生成第二份单日总结，验证单日标题格式与列表降序排序
	time.Sleep(2 * time.Millisecond)
	wGen2 := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", tokenA, map[string]any{
		"template":   "daily_summary",
		"start_date": "2026-12-01",
		"end_date":   "2026-12-01",
	})
	if wGen2.Code != http.StatusOK {
		t.Fatalf("第二份复盘生成失败: %d %s", wGen2.Code, wGen2.Body.String())
	}
	var rev2 storage.Review
	_ = json.Unmarshal(wGen2.Body.Bytes(), &rev2)
	if rev2.Title != "每日总结 · 2026-12-01" {
		t.Fatalf("单日标题格式不符: %q", rev2.Title)
	}

	wList := env.doJSON(http.MethodGet, "/api/v1/reviews", tokenA, nil)
	if wList.Code != http.StatusOK {
		t.Fatalf("GET /reviews 失败: %d", wList.Code)
	}
	var listResp struct {
		Reviews []storage.Review `json:"reviews"`
		Total   int              `json:"total"`
	}
	_ = json.Unmarshal(wList.Body.Bytes(), &listResp)
	if listResp.Total != 2 || len(listResp.Reviews) != 2 || listResp.Reviews[0].ID != rev2.ID {
		t.Fatalf("列表排序或总数异常: %+v", listResp)
	}

	// 3. GET /reviews/:id
	wGet := env.doJSON(http.MethodGet, "/api/v1/reviews/"+rev.ID, tokenA, nil)
	if wGet.Code != http.StatusOK {
		t.Fatalf("GET /reviews/:id 失败: %d %s", wGet.Code, wGet.Body.String())
	}

	// 4. PUT /reviews/:id（校验非法参数与合法更新）
	if wBadPut := env.doJSON(http.MethodPut, "/api/v1/reviews/"+rev.ID, tokenA, map[string]any{}); wBadPut.Code != http.StatusBadRequest {
		t.Fatalf("空 PUT 应返回 400，实际: %d", wBadPut.Code)
	}
	if wBadTitle := env.doJSON(http.MethodPut, "/api/v1/reviews/"+rev.ID, tokenA, map[string]any{"title": "   "}); wBadTitle.Code != http.StatusBadRequest {
		t.Fatalf("空白标题应返回 400，实际: %d", wBadTitle.Code)
	}

	wPut := env.doJSON(http.MethodPut, "/api/v1/reviews/"+rev.ID, tokenA, map[string]any{
		"title":   "手动编辑后的标题",
		"content": "## 手动精修后的正文",
	})
	if wPut.Code != http.StatusOK {
		t.Fatalf("PUT /reviews/:id 失败: %d %s", wPut.Code, wPut.Body.String())
	}
	var updated storage.Review
	_ = json.Unmarshal(wPut.Body.Bytes(), &updated)
	if updated.Title != "手动编辑后的标题" || updated.Content != "## 手动精修后的正文" || updated.CreatedAt != rev.CreatedAt {
		t.Fatalf("PUT 更新结果异常: %+v", updated)
	}

	// 5. POST /reviews/:id/regenerate（空 body 复用原配置，保留自定义标题与 created_at）
	env.llmSpy.reply = "## 第一次重新生成的正文"
	wRegenSame := env.doJSON(http.MethodPost, "/api/v1/reviews/"+rev.ID+"/regenerate", tokenA, nil)
	if wRegenSame.Code != http.StatusOK {
		t.Fatalf("空 body regenerate 失败: %d %s", wRegenSame.Code, wRegenSame.Body.String())
	}
	var regen1 storage.Review
	_ = json.Unmarshal(wRegenSame.Body.Bytes(), &regen1)
	if regen1.ID != rev.ID || regen1.CreatedAt != rev.CreatedAt || regen1.Title != "手动编辑后的标题" || regen1.Content != "## 第一次重新生成的正文" {
		t.Fatalf("同模板 regenerate 结果异常: %+v", regen1)
	}

	// 切换模板 regenerate：自动更新标题，更新 custom_prompt，保留 id/created_at
	env.llmSpy.reply = "## 个人复盘新版正文"
	wRegenSwitch := env.doJSON(http.MethodPost, "/api/v1/reviews/"+rev.ID+"/regenerate", tokenA, map[string]any{
		"template":      "personal_review",
		"custom_prompt": "关注节奏与收获",
	})
	if wRegenSwitch.Code != http.StatusOK {
		t.Fatalf("切换模板 regenerate 失败: %d %s", wRegenSwitch.Code, wRegenSwitch.Body.String())
	}
	var regen2 storage.Review
	_ = json.Unmarshal(wRegenSwitch.Body.Bytes(), &regen2)
	if regen2.ID != rev.ID || regen2.CreatedAt != rev.CreatedAt || regen2.Template != "personal_review" || regen2.Title != "个人复盘 · 2026-11-28 ~ 2026-12-04 · #工作" || regen2.CustomPrompt != "关注节奏与收获" {
		t.Fatalf("切换模板 regenerate 结果异常: %+v", regen2)
	}

	// 6. 跨用户隔离 + 路径穿越拦截
	for _, tc := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/reviews/" + rev.ID, nil},
		{http.MethodPut, "/api/v1/reviews/" + rev.ID, map[string]any{"title": "hack"}},
		{http.MethodDelete, "/api/v1/reviews/" + rev.ID, nil},
		{http.MethodPost, "/api/v1/reviews/" + rev.ID + "/regenerate", nil},
		{http.MethodGet, "/api/v1/reviews/..%2Fevil", nil},
	} {
		w := env.doJSON(tc.method, tc.path, tokenB, tc.body)
		if w.Code != http.StatusNotFound {
			t.Errorf("隔离/穿越检查 %s %s 预期 404，实际 %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}

	// 7. DELETE /reviews/:id
	wDel := env.doJSON(http.MethodDelete, "/api/v1/reviews/"+rev.ID, tokenA, nil)
	if wDel.Code != http.StatusOK || !strings.Contains(wDel.Body.String(), `"status":"deleted"`) {
		t.Fatalf("DELETE /reviews/:id 失败: %d %s", wDel.Code, wDel.Body.String())
	}
	if wAfterDel := env.doJSON(http.MethodGet, "/api/v1/reviews/"+rev.ID, tokenA, nil); wAfterDel.Code != http.StatusNotFound {
		t.Fatalf("删除后 GET 应返回 404，实际 %d", wAfterDel.Code)
	}
}

func TestReviewsAPI_RemoteQuotaPromptCapAndSanitizedErrors(t *testing.T) {
	env := setupReviewsTestEnv(t, "remote")
	token := env.createUserToken(t, "quota@test.local")

	// 设置每日配额为 1
	if err := env.accountStore.UpdateUserQuotaAndStatus("quota@test.local", 1, false); err != nil {
		t.Fatal(err)
	}

	idx, err := env.indexMgr.GetUserIndex("quota@test.local")
	if err != nil {
		t.Fatal(err)
	}
	// 写入多条超长笔记，验证 Prompt 长度安全截断在 24000 runes 内
	longText := strings.Repeat("项目推进与技术复盘记录。", 400) // ~4400 runes per note
	for i := 0; i < 8; i++ {
		n := &storage.Note{
			NoteFrontMatter: storage.NoteFrontMatter{
				ID:               fmt.Sprintf("long_%d", i),
				CreatedAt:        fmt.Sprintf("2026-12-01T1%d:00:00+08:00", i),
				UpdatedAt:        fmt.Sprintf("2026-12-01T1%d:00:00+08:00", i),
				RawContent:       longText,
				ProcessingStatus: "ready",
			},
			PolishedContent: longText,
		}
		if err := idx.IndexNote(n, env.loc); err != nil {
			t.Fatal(err)
		}
	}

	// 第 1 次生成消耗唯一配额 -> 成功，且 prompt <= 24000 runes
	w1 := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", token, map[string]any{
		"template":   "daily_summary",
		"start_date": "2026-12-01",
		"end_date":   "2026-12-01",
	})
	if w1.Code != http.StatusOK {
		t.Fatalf("第 1 次生成应成功: %d %s", w1.Code, w1.Body.String())
	}
	if runeCount := utf8.RuneCountInString(env.llmSpy.lastUserPrompt); runeCount > maxReviewPromptRunes {
		t.Fatalf("userPrompt 超出上限: got %d > %d", runeCount, maxReviewPromptRunes)
	}
	if !strings.Contains(env.llmSpy.lastUserPrompt, "已按长度上限截断") {
		t.Fatalf("超长素材截断后应附加提示说明")
	}

	var saved storage.Review
	_ = json.Unmarshal(w1.Body.Bytes(), &saved)

	// 第 2 次生成触发配额上限 -> 429 QUOTA_EXCEEDED，不调用 LLM
	callsBefore := env.llmSpy.calls
	w2 := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", token, map[string]any{
		"template":   "daily_summary",
		"start_date": "2026-12-01",
		"end_date":   "2026-12-01",
	})
	if w2.Code != http.StatusTooManyRequests || !strings.Contains(w2.Body.String(), "QUOTA_EXCEEDED") {
		t.Fatalf("超配额应返回 429 QUOTA_EXCEEDED，实际: %d %s", w2.Code, w2.Body.String())
	}
	if env.llmSpy.calls != callsBefore {
		t.Fatalf("超配额拦截后不应调用 LLM")
	}

	// regenerate 同样受配额限制 -> 429 QUOTA_EXCEEDED
	wRegenQuota := env.doJSON(http.MethodPost, "/api/v1/reviews/"+saved.ID+"/regenerate", token, nil)
	if wRegenQuota.Code != http.StatusTooManyRequests || !strings.Contains(wRegenQuota.Body.String(), "QUOTA_EXCEEDED") {
		t.Fatalf("regenerate 超配额应返回 429 QUOTA_EXCEEDED，实际: %d %s", wRegenQuota.Code, wRegenQuota.Body.String())
	}

	// 解除配额后测试 LLM 错误脱敏
	if err := env.accountStore.UpdateUserQuotaAndStatus("quota@test.local", -1, false); err != nil {
		t.Fatal(err)
	}
	env.llmSpy.err = errors.New("upstream failed with SECRET_API_TOKEN_LEAK")
	wErr := env.doJSON(http.MethodPost, "/api/v1/reviews/generate", token, map[string]any{
		"template":   "daily_summary",
		"start_date": "2026-12-01",
		"end_date":   "2026-12-01",
	})
	if wErr.Code != http.StatusBadGateway || strings.Contains(wErr.Body.String(), "SECRET_API_TOKEN_LEAK") {
		t.Fatalf("LLM 报错应返回 502 且严格脱敏: %d %s", wErr.Code, wErr.Body.String())
	}
}
