package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"

	"chronolog/server/internal/auth"
	"chronolog/server/internal/config"
	"chronolog/server/internal/llm"
	"chronolog/server/internal/prompt"
	"chronolog/server/internal/scheduler"
	"chronolog/server/internal/storage"
	"chronolog/server/internal/version"
)

type testServerEnv struct {
	router       *gin.Engine
	cfg          *config.Config
	authHandler  *AuthHandler
	accountStore *storage.AccountStore
	mdStore      *storage.MarkdownStore
	indexMgr     *storage.IndexManager
	cleanup      func()
}

func setupTestServerFull(t *testing.T, mutateCfg func(*config.Config), prepareDir func(tempDir string)) *testServerEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tempDir, err := os.MkdirTemp("", "chronolog_api_test_*")
	if err != nil {
		t.Fatal(err)
	}
	if prepareDir != nil {
		prepareDir(tempDir)
	}

	loc, _ := time.LoadLocation("Asia/Shanghai")
	cfg := &config.Config{
		Server:  config.ServerConfig{Address: "127.0.0.1:8080"},
		Storage: config.StorageConfig{DataDir: tempDir},
		App:     config.AppConfig{Timezone: "Asia/Shanghai"},
		Auth: config.AuthConfig{
			JWTSecret:        "test-secret-key-32-chars-length!",
			TokenExpiryHours: 24,
			AdminEmails:      []string{"admin@test.local"},
			AdminSetupKey:    "test-admin-setup-key",
		},
		AI: config.AIConfig{
			Mode:           "mock",
			TimeoutSeconds: 5,
		},
		Notifications: config.NotificationsConfig{
			Mode:       "mock",
			Channel:    "bark",
			AppBaseURL: "https://chronolog.uufang.space",
		},
		Location: loc,
	}
	if mutateCfg != nil {
		mutateCfg(cfg)
	}

	promptsPath := filepath.Join(tempDir, "prompts.yaml")
	promptContent := `
version: "1.0"
model_settings:
  temperature: 0.2
  max_tokens: 1500
system_prompt: "你是测试秘书"
dynamic_context_template: "{{CURRENT_DATETIME}}\n{{USER_TAGS}}\n{{RAW_CONTENT}}"
few_shot_examples: []
constraints: ""
`
	if err := os.WriteFile(promptsPath, []byte(promptContent), 0644); err != nil {
		t.Fatal(err)
	}
	cfg.Prompts.File = promptsPath

	accountsDBPath := filepath.Join(tempDir, "accounts.db")
	accountStore, err := storage.NewAccountStore(accountsDBPath)
	if err != nil {
		t.Fatal(err)
	}

	mdStore := storage.NewMarkdownStore(tempDir)
	indexMgr := storage.NewIndexManager(tempDir)
	promptMgr, err := prompt.NewPromptManager(promptsPath)
	if err != nil {
		t.Fatal(err)
	}
	llmClient := llm.NewMockClient()
	dynamicClient := llm.NewDynamicClient(llmClient)

	dispatcher := scheduler.NewDispatcherFromConfig(cfg)
	authHandler := NewAuthHandler(cfg, accountStore, dispatcher, mdStore, indexMgr)
	notesHandler := NewNotesHandler(cfg, mdStore, indexMgr, accountStore, dynamicClient, promptMgr)
	calendarHandler := NewCalendarHandler(cfg, indexMgr, accountStore)
	promptsHandler := NewPromptsHandler(cfg, promptMgr, dynamicClient, indexMgr)
	systemHandler := NewSystemHandler(cfg, accountStore, mdStore, indexMgr, dynamicClient)

	r := gin.New()
	apiV1 := r.Group("/api/v1")
	{
		apiV1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "version": version.Version})
		})
		apiV1.POST("/auth/register", authHandler.Register)
		apiV1.POST("/auth/login", authHandler.Login)

		authRequired := apiV1.Group("")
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
			authRequired.GET("/auth/me", authHandler.GetMe)
			authRequired.PUT("/auth/settings", authHandler.UpdateSettings)
			authRequired.POST("/auth/settings/test-notify", authHandler.TestNotify)
			authRequired.POST("/notes", notesHandler.CreateNote)
			authRequired.GET("/notes", notesHandler.ListNotes)
			authRequired.GET("/notes/serendipity", notesHandler.GetSerendipity)
			authRequired.GET("/notes/:id", notesHandler.GetNote)
			authRequired.PUT("/notes/:id", notesHandler.UpdateNote)
			authRequired.DELETE("/notes/:id", notesHandler.DeleteNote)
			authRequired.POST("/notes/:id/reminders/:rem_id/complete", notesHandler.CompleteReminder)
			authRequired.POST("/notes/:id/reminders/:rem_id/cancel", notesHandler.CancelReminder)
			authRequired.POST("/notes/:id/reminders/:rem_id/reopen", notesHandler.ReopenReminder)
			authRequired.GET("/calendar/summary", calendarHandler.GetSummary)
			authRequired.GET("/calendar/heatmap", calendarHandler.GetHeatmap)
			authRequired.GET("/calendar/overview", calendarHandler.GetOverview)
			authRequired.GET("/calendar/analytics", calendarHandler.GetAnalytics)
			authRequired.GET("/calendar/events", calendarHandler.GetEvents)
			authRequired.GET("/stats/insights", calendarHandler.GetInsights)
			authRequired.GET("/tags", calendarHandler.GetTags)

			adminRequired := authRequired.Group("")
			adminRequired.Use(auth.AdminRequired())
			{
				adminRequired.GET("/prompts", promptsHandler.GetPrompts)
				adminRequired.POST("/system/rebuild-index", systemHandler.RebuildIndex)
				adminRequired.GET("/system/ai-config", systemHandler.GetAIConfig)
				adminRequired.PUT("/system/ai-config", systemHandler.UpdateAIConfig)
				adminRequired.POST("/system/ai-config/test", systemHandler.TestAIConfig)
				adminRequired.GET("/system/users", systemHandler.ListUsers)
				adminRequired.PUT("/system/users/quota", systemHandler.UpdateUserQuota)
			}
		}
	}

	cleanup := func() {
		indexMgr.Close()
		accountStore.Close()
		os.RemoveAll(tempDir)
	}

	return &testServerEnv{
		router:       r,
		cfg:          cfg,
		authHandler:  authHandler,
		accountStore: accountStore,
		mdStore:      mdStore,
		indexMgr:     indexMgr,
		cleanup:      cleanup,
	}
}

func setupTestServer(t *testing.T) (*gin.Engine, *config.Config, func()) {
	env := setupTestServerFull(t, nil, nil)
	return env.router, env.cfg, env.cleanup
}

func TestAPI_AuthAndNoteWorkflow(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 1. 注册普通用户 User A
	regBody, _ := json.Marshal(map[string]string{
		"email":    "userA@example.com",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("注册普通用户失败: %d %s", w.Code, w.Body.String())
	}

	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	tokenA := regResp.Token
	if tokenA == "" || regResp.IsAdmin {
		t.Fatalf("用户 A token 异常或被错误标记为管理员")
	}

	// 2. 普通用户访问管理员接口（提示词）应被 403 拒绝
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/prompts", nil)
	req.Header.Set("Authorization", "Bearer "+tokenA)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("非管理员应返回 403 Forbidden, 实际: %d", w.Code)
	}

	// 3. User A 创建一条笔记（随手记原稿落盘）
	noteBody, _ := json.Marshal(map[string]string{
		"raw_content": "今天参加了产品例会，明天下午两点需要输出评审意见",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(noteBody))
	req.Header.Set("Authorization", "Bearer "+tokenA)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("创建笔记应返回 202 Accepted, 实际: %d", w.Code)
	}

	var createResp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	noteID := createResp["id"]
	if noteID == "" {
		t.Fatalf("返回的 noteID 不能为空")
	}

	// 稍作等待以确保 goroutine 执行完毕
	time.Sleep(100 * time.Millisecond)

	// 4. User A 查询自己的笔记详情
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+noteID, nil)
	req.Header.Set("Authorization", "Bearer "+tokenA)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("获取笔记详情失败: %d", w.Code)
	}

	var noteObj storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &noteObj)
	if noteObj.RawContent != "今天参加了产品例会，明天下午两点需要输出评审意见" {
		t.Fatalf("原稿内容不匹配: %s", noteObj.RawContent)
	}

	// 5. 跨账号隔离验证：注册 User B，User B 尝试读取 User A 的笔记应得到 404
	regBBody, _ := json.Marshal(map[string]string{
		"email":    "userB@example.com",
		"password": "password456",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBBody))
	r.ServeHTTP(w, req)
	var regBResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regBResp)
	tokenB := regBResp.Token

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+noteID, nil)
	req.Header.Set("Authorization", "Bearer "+tokenB)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("跨用户读笔记应当隔离并返回 404 Not Found, 实际返回: %d", w.Code)
	}

	// 6. 管理员注册安全校验：无 key 注册管理员邮箱被 403 拒绝
	regAdminWithoutKey, _ := json.Marshal(map[string]string{
		"email":    "admin@test.local",
		"password": "adminpassword",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regAdminWithoutKey))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("无 Admin Key 注册管理员邮箱应被 403 拦截, 实际: %d", w.Code)
	}

	// 携带正确 Admin Key 注册管理员成功
	regAdminBody, _ := json.Marshal(map[string]string{
		"email":     "admin@test.local",
		"password":  "adminpassword",
		"admin_key": "test-admin-setup-key",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regAdminBody))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("注册管理员失败: %d %s", w.Code, w.Body.String())
	}
	var adminResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &adminResp)
	if !adminResp.IsAdmin {
		t.Fatalf("管理员邮箱应被识别为 is_admin=true")
	}

	// 管理员访问提示词配置应返回 200 OK
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/prompts", nil)
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("管理员访问提示词接口应返回 200, 实际: %d", w.Code)
	}
	fmt.Println("API 核心业务集成测试全项通过")
}

func TestAPI_PathTraversalDefense(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册用户
	regBody, _ := json.Marshal(map[string]string{
		"email":    "alice@test.local",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	// 恶意路径尝试穿越
	maliciousPaths := []string{
		"/api/v1/notes/..%2f..%2fbob%2fnotes%2fsecret",
		"/api/v1/notes/..%5c..%5cbob%5cnotes%5csecret",
		"/api/v1/notes/sub%2fnote",
		"/api/v1/notes/note;hack",
	}

	for _, malPath := range maliciousPaths {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodGet, malPath, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound && w.Code != http.StatusBadRequest {
			t.Errorf("恶意路径 %s 预期返回 404 或 400, 得到: %d", malPath, w.Code)
		}
	}
}

func TestAPI_FTSDoubleQuoteSearch(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册并登录
	regBody, _ := json.Marshal(map[string]string{
		"email":    "searcher@test.local",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	// 创建测试笔记
	noteBody, _ := json.Marshal(map[string]string{
		"raw_content": "今天配置了 Docker 容器的 \"port_mapping\" 参数",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(noteBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	time.Sleep(100 * time.Millisecond)

	// 带引号搜索测试 (不引起 SQLite FTS 语法错误 500)
	testKeywords := []string{
		`"port_mapping"`,
		`"`,
		`""`,
		`"""`,
		`Docker"`,
	}

	for _, kw := range testKeywords {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes?keyword="+kw, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("带引号关键词 %q 检索应返回 200, 实际返回 %d: %s", kw, w.Code, w.Body.String())
		}
	}
}

func TestAPI_PreserveWhitespaceInRawNote(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	regBody, _ := json.Marshal(map[string]string{
		"email":    "ws@test.local",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	rawWithExactSpaces := "  \n\tline 1\n\t  line 2  \n"
	noteBody, _ := json.Marshal(map[string]string{
		"raw_content": rawWithExactSpaces,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(noteBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("创建笔记失败: %d", w.Code)
	}

	var createResp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	noteID := createResp["id"]

	time.Sleep(100 * time.Millisecond)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+noteID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	var noteObj storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &noteObj)
	if noteObj.RawContent != rawWithExactSpaces {
		t.Fatalf("原稿空白字符被篡改: 期望 %q, 得到 %q", rawWithExactSpaces, noteObj.RawContent)
	}
}

func TestAPI_RebuildIndexEndpoint(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册普通用户与管理员
	regAdminBody, _ := json.Marshal(map[string]string{
		"email":     "admin@test.local",
		"password":  "adminpassword",
		"admin_key": "test-admin-setup-key",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regAdminBody))
	r.ServeHTTP(w, req)
	var adminResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &adminResp)

	// 管理员触发重建索引
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/system/rebuild-index", bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("管理员触发重建索引接口失败: %d %s", w.Code, w.Body.String())
	}
}

func TestAPI_ReminderCompleteAndCancel(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册用户
	regBody, _ := json.Marshal(map[string]string{
		"email":    "user_rem@example.com",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	// 创建笔记
	createBody, _ := json.Marshal(map[string]string{
		"raw_content": "明天下午开会讨论方案",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var createResp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	noteID := createResp["id"]

	// 等待并更新增加一条测试待办
	time.Sleep(50 * time.Millisecond)
	remID := "rem_test_1"
	reminders := []storage.Reminder{
		{
			ID:                 remID,
			Title:              "开会讨论方案",
			RemindAt:           "2026-11-08T15:00:00+08:00",
			Status:             "pending",
			NotificationStatus: "pending",
		},
	}
	updateBody, _ := json.Marshal(map[string]any{
		"reminders": reminders,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(updateBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("更新笔记提醒失败: %d %s", w.Code, w.Body.String())
	}

	// 1. 标记完成
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/notes/%s/reminders/%s/complete", noteID, remID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("标记提醒完成失败: %d %s", w.Code, w.Body.String())
	}

	// 2. 取消提醒
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/notes/%s/reminders/%s/cancel", noteID, remID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("取消提醒失败: %d %s", w.Code, w.Body.String())
	}
	var cancelResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &cancelResp)
	if cancelResp["updated_at"] == nil || cancelResp["updated_at"] == "" {
		t.Fatalf("取消待办响应缺少 updated_at: %s", w.Body.String())
	}
	latestUpdatedAt := cancelResp["updated_at"].(string)

	// 使用取消待办后取得的 latestUpdatedAt 进行正文编辑，验证不会产生 409 冲突 (R3-02)
	editBody, _ := json.Marshal(map[string]any{
		"polished_content": "更新后的正文",
		"updated_at":       latestUpdatedAt,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(editBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("使用同步后的版本保存编辑失败: %d %s", w.Code, w.Body.String())
	}

	// 检查最终状态
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+noteID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var noteObj storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &noteObj)
	if len(noteObj.Reminders) != 1 || noteObj.Reminders[0].Status != "cancelled" {
		t.Fatalf("期望提醒状态为 cancelled, 得到: %+v", noteObj.Reminders)
	}

	// 3. 将已取消的待办重置恢复为未完成 (Reopen)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/notes/%s/reminders/%s/reopen", noteID, remID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("恢复待办失败: %d %s", w.Code, w.Body.String())
	}
	var reopenResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &reopenResp)
	if reopenResp["updated_at"] == nil || reopenResp["updated_at"] == "" {
		t.Fatalf("恢复待办响应缺少 updated_at")
	}

	// 验证提醒状态恢复为 pending
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+noteID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &noteObj)
	if len(noteObj.Reminders) != 1 || noteObj.Reminders[0].Status != "pending" {
		t.Fatalf("期望提醒状态恢复为 pending, 得到: %+v", noteObj.Reminders)
	}

	// 4. 先标记完成，再重置恢复为未完成
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/notes/%s/reminders/%s/complete", noteID, remID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("标记完成失败: %d", w.Code)
	}

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/notes/%s/reminders/%s/reopen", noteID, remID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("将已完成待办重置为未完成失败: %d %s", w.Code, w.Body.String())
	}

	// 5. 取消/恢复不存在的提醒应返回 404
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/notes/%s/reminders/non_existent/cancel", noteID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("取消不存在的提醒期望 404, 得到 %d", w.Code)
	}
}

func TestAPI_AdminAIConfig(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册并登录管理员
	regAdmin, _ := json.Marshal(map[string]string{
		"email":     "admin@test.local",
		"password":  "adminpassword",
		"admin_key": "test-admin-setup-key",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regAdmin))
	r.ServeHTTP(w, req)
	var adminResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &adminResp)
	adminToken := adminResp.Token

	// 1. 获取 AI 配置
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/system/ai-config", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("获取 AI 配置失败: %d %s", w.Code, w.Body.String())
	}
	var getResp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &getResp)
	if getResp["mode"] != "mock" {
		t.Fatalf("期望默认 mode 为 mock, 得到 %v", getResp["mode"])
	}

	// 2. 测试配置接口（Mock 模式直接通过）
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/system/ai-config/test", bytes.NewReader([]byte(`{"mode":"mock"}`)))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("测试 Mock AI 连通性失败: %d %s", w.Code, w.Body.String())
	}

	// 3. 更新 AI 配置
	updateBody, _ := json.Marshal(map[string]interface{}{
		"mode":            "remote",
		"base_url":        "https://api.deepseek.com",
		"api_key":         "sk-dummy-test-key-for-unit-test-12345678",
		"model":           "deepseek-flash",
		"timeout_seconds": 60,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/system/ai-config", bytes.NewReader(updateBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("更新 AI 配置失败: %d %s", w.Code, w.Body.String())
	}
	var updateResp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &updateResp)
	if updateResp["mode"] != "remote" || updateResp["model"] != "deepseek-flash" {
		t.Fatalf("更新后数据不匹配: %+v", updateResp)
	}
	if updateResp["api_key_masked"] != "sk-dum...5678" {
		t.Fatalf("期望脱敏为 sk-dum...5678, 得到: %v", updateResp["api_key_masked"])
	}

	// 4. 普通用户访问应被 403 拦截
	regUser, _ := json.Marshal(map[string]string{
		"email":    "normal@test.local",
		"password": "normalpassword",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regUser))
	r.ServeHTTP(w, req)
	var userResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &userResp)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/system/ai-config", nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("普通用户应被 403 拦截, 实际得到: %d", w.Code)
	}
}

func TestAPI_MultiChannelSettingsAndTestNotify(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r, cfg := env.router, env.cfg

	// 注册用户
	regBody, _ := json.Marshal(map[string]string{"email": "notify_user@test.local", "password": "password123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	if regResp.NotifyChannel != "bark" || regResp.NotifyChannelMode != "inherit" || regResp.DefaultNotifyChannel != "bark" || regResp.Timezone != "Asia/Shanghai" || regResp.DailyAIQuota != 50 {
		t.Fatalf("注册默认扩展字段不匹配: %+v", regResp)
	}

	// 1. 校验非法参数与默认 SSRF 阻断（含 127.0.0.1 / 169.254.169.254 / 10.0.0.1 / [::1] / localhost / *.local / *.internal / 单标签）
	badCases := []map[string]string{
		{"timezone": "Invalid/Zone"},
		{"webhook_url": "ftp://bad.example/hook"},
		{"webhook_url": "http://:8080/hook"},
		{"webhook_url": "http://user:pass@example.com/hook"},
		{"webhook_url": "http://127.0.0.1:8080/hook"},
		{"webhook_url": "http://169.254.169.254/latest/meta-data/"},
		{"webhook_url": "http://10.0.0.1/hook"},
		{"webhook_url": "http://[::1]:8080/hook"},
		{"webhook_url": "http://localhost:8080/hook"},
		{"webhook_url": "http://bot.local/hook"},
		{"webhook_url": "http://metadata.google.internal/hook"},
		{"webhook_url": "http://redis/hook"},
		{"notify_channel": "sms"},
	}
	for _, bc := range badCases {
		body, _ := json.Marshal(bc)
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+regResp.Token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("非法配置或默认受限 SSRF 目标 %v 预期返回 400，实际: %d %s", bc, w.Code, w.Body.String())
		}
	}

	for _, ssrfURL := range []string{
		"http://127.0.0.1:8080/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/hook",
		"http://[::1]:8080/hook",
		"http://localhost:8080/hook",
	} {
		body, _ := json.Marshal(map[string]string{"notify_channel": "webhook", "webhook_url": ssrfURL})
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/settings/test-notify", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+regResp.Token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("test-notify 对未放行内网目标 %q 应返回 400，实际: %d %s", ssrfURL, w.Code, w.Body.String())
		}
	}

	// 2. 更新为 webhook 渠道与合法时区
	goodBody, _ := json.Marshal(map[string]string{
		"notify_channel": "webhook",
		"webhook_url":    "https://hooks.example.com/chronolog",
		"notify_email":   "alert@example.com",
		"timezone":       "Asia/Tokyo",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(goodBody))
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("更新通知设置失败: %d %s", w.Code, w.Body.String())
	}

	// 3. GET /auth/me 验证返回扩展字段
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /auth/me 失败: %d", w.Code)
	}
	var meResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &meResp)
	if meResp["notify_channel"] != "webhook" || meResp["notify_channel_mode"] != "custom" || meResp["webhook_url"] != "https://hooks.example.com/chronolog" || meResp["timezone"] != "Asia/Tokyo" {
		t.Fatalf("GET /auth/me 字段未持久化: %+v", meResp)
	}

	// 4. Mock 模式下调用 POST /auth/settings/test-notify
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/settings/test-notify", bytes.NewReader([]byte("{}")))
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("test-notify mock 模式失败: %d %s", w.Code, w.Body.String())
	}
	var testNotifyResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &testNotifyResp)
	if testNotifyResp["status"] != "ok" || testNotifyResp["mode"] != "mock" || testNotifyResp["channel"] != "webhook" {
		t.Fatalf("test-notify 返回格式不符: %+v", testNotifyResp)
	}

	// 5. Remote 模式下未配置 AllowedWebhookHosts 时应阻断本地 httptest，显式允许 127.0.0.1 并重建 dispatcher 后才可成功
	var hookCalled bool
	hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hookCalled = true
		w.WriteHeader(http.StatusOK)
	}))
	defer hookSrv.Close()

	cfg.Notifications.Mode = "remote"
	remoteBody, _ := json.Marshal(map[string]string{
		"notify_channel": "webhook",
		"webhook_url":    hookSrv.URL,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/settings/test-notify", bytes.NewReader(remoteBody))
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || hookCalled {
		t.Fatalf("未允许 127.0.0.1 时 remote test-notify 应返回 400 且不触发回调: code=%d hookCalled=%v body=%s", w.Code, hookCalled, w.Body.String())
	}

	cfg.Notifications.AllowedWebhookHosts = []string{"127.0.0.1"}
	env.authHandler.SetDispatcher(scheduler.NewDispatcherFromConfig(cfg))

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/settings/test-notify", bytes.NewReader(remoteBody))
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !hookCalled {
		t.Fatalf("允许 127.0.0.1 并重建 dispatcher 后 remote test-notify 失败: code=%d hookCalled=%v body=%s", w.Code, hookCalled, w.Body.String())
	}
}

func TestAPI_QuotaAndAccountManagement(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册管理员和普通用户
	regAdmin, _ := json.Marshal(map[string]string{
		"email":     "admin@test.local",
		"password":  "adminpass123",
		"admin_key": "test-admin-setup-key",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regAdmin))
	r.ServeHTTP(w, req)
	var adminResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &adminResp)

	regUser, _ := json.Marshal(map[string]string{
		"email":    "quota_user@test.local",
		"password": "userpass123",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regUser))
	r.ServeHTTP(w, req)
	var userResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &userResp)

	// 1. 普通用户访问 /system/users 应返回 403
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/system/users", nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("普通用户访问 /system/users 应被 403 拒绝，实际 %d", w.Code)
	}

	// 2. 管理员将普通用户配额设为 1 次/天
	quotaBody, _ := json.Marshal(map[string]any{
		"email":          "quota_user@test.local",
		"daily_ai_quota": 1,
		"is_disabled":    false,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/system/users/quota", bytes.NewReader(quotaBody))
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("更新配额失败: %d %s", w.Code, w.Body.String())
	}

	// 3. 创建第 1 条笔记：配额够用，AI 应成功
	note1Body, _ := json.Marshal(map[string]string{"raw_content": "第一条消耗配额的随手记"})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(note1Body))
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var c1 map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &c1)

	time.Sleep(100 * time.Millisecond)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+c1["id"], nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var got1 storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &got1)
	if got1.ProcessingStatus != "ready" {
		t.Fatalf("第 1 条笔记应处理完成 ready，实际 %s (%s)", got1.ProcessingStatus, got1.FailureReason)
	}

	// 4. 创建第 2 条笔记：配额超限，保留原稿并标记 failed
	note2Body, _ := json.Marshal(map[string]string{"raw_content": "第二条超限原稿务必安全保存"})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(note2Body))
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var c2 map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &c2)

	time.Sleep(100 * time.Millisecond)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+c2["id"], nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var got2 storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &got2)
	wantReason := "今日 AI 润色配额已用完，原稿已安全保存，可明日重试或直接手动编辑"
	if got2.ProcessingStatus != "failed" || got2.FailureReason != wantReason || got2.RawContent != "第二条超限原稿务必安全保存" {
		t.Fatalf("配额超限处理异常: status=%s reason=%q raw=%q", got2.ProcessingStatus, got2.FailureReason, got2.RawContent)
	}

	// 5. 管理员查询 /system/users 应看到 2 个账号及正确的 notes_count 与 ai_calls_today
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/system/users", nil)
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /system/users 失败: %d %s", w.Code, w.Body.String())
	}
	var usersResp struct {
		Users []SystemUserSummary `json:"users"`
		Total int                 `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &usersResp)
	if usersResp.Total != 2 {
		t.Fatalf("期望 2 个账号，得到 %d", usersResp.Total)
	}
	var foundQuotaUser *SystemUserSummary
	for i := range usersResp.Users {
		if usersResp.Users[i].Email == "quota_user@test.local" {
			foundQuotaUser = &usersResp.Users[i]
		}
	}
	if foundQuotaUser == nil || foundQuotaUser.NotesCount != 2 || foundQuotaUser.AICallsToday != 1 || foundQuotaUser.DailyAIQuota != 1 {
		t.Fatalf("用户配额列表汇总不符: %+v", foundQuotaUser)
	}

	// 5.1 设为 0（禁用自动 AI）与 -1（不限配额）语义校验
	zeroBody, _ := json.Marshal(map[string]any{"email": "quota_user@test.local", "daily_ai_quota": 0})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/system/users/quota", bytes.NewReader(zeroBody))
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("设置配额为 0 失败: %d", w.Code)
	}

	noteZeroBody, _ := json.Marshal(map[string]string{"raw_content": "配额设为0时保留原稿"})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(noteZeroBody))
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var cZero map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &cZero)
	time.Sleep(100 * time.Millisecond)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+cZero["id"], nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var gotZero storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &gotZero)
	if gotZero.ProcessingStatus != "failed" || gotZero.FailureReason != wantReason {
		t.Fatalf("配额为0时应保留原稿并标记 failed，实际 status=%s reason=%q", gotZero.ProcessingStatus, gotZero.FailureReason)
	}

	unlimBody, _ := json.Marshal(map[string]any{"email": "quota_user@test.local", "daily_ai_quota": -1})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/system/users/quota", bytes.NewReader(unlimBody))
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("设置配额为 -1 失败: %d", w.Code)
	}
	noteUnlimBody, _ := json.Marshal(map[string]string{"raw_content": "配额设为-1时放行AI"})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(noteUnlimBody))
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var cUnlim map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &cUnlim)
	time.Sleep(100 * time.Millisecond)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+cUnlim["id"], nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	var gotUnlim storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &gotUnlim)
	if gotUnlim.ProcessingStatus != "ready" {
		t.Fatalf("配额为-1时应成功处理 ready，实际 status=%s reason=%q", gotUnlim.ProcessingStatus, gotUnlim.FailureReason)
	}

	// 6. 管理员停用账号：Login 与 GetMe 应返回 403 ACCOUNT_DISABLED
	disableBody, _ := json.Marshal(map[string]any{
		"email":       "quota_user@test.local",
		"is_disabled": true,
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/system/users/quota", bytes.NewReader(disableBody))
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("停用账号失败: %d", w.Code)
	}

	loginBody, _ := json.Marshal(map[string]string{"email": "quota_user@test.local", "password": "userpass123"})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("停用账号登录应返回 403，实际 %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+userResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("停用账号访问 /auth/me 应返回 403，实际 %d %s", w.Code, w.Body.String())
	}
}

func TestAPI_TimeCapsuleMoodSerendipityHeatmapAndInsights(t *testing.T) {
	r, _, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册用户
	regBody, _ := json.Marshal(map[string]string{"email": "fun@test.local", "password": "password123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	// 空状态调用 serendipity，应返回 200 且 note 为 null（同时验证不与 /notes/:id 冲突）
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/serendipity", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("空状态 serendipity 应返回 200，实际 %d %s", w.Code, w.Body.String())
	}
	var emptySeren map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &emptySeren)
	if emptySeren["note"] != nil {
		t.Fatalf("无笔记时 serendipity note 应为 nil, 得到: %+v", emptySeren)
	}

	// 创建仅有一条未解锁的未来时光胶囊
	futureTime := time.Now().Add(48 * time.Hour).Format(time.RFC3339)
	lockedBody, _ := json.Marshal(map[string]string{
		"raw_content": "给未来的一封信",
		"unlock_at":   futureTime,
		"mood":        "hopeful",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(lockedBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("创建胶囊笔记失败: %d %s", w.Code, w.Body.String())
	}
	var lockedCreate map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &lockedCreate)
	lockedID := lockedCreate["id"]

	time.Sleep(100 * time.Millisecond)

	// 只有未解锁胶囊时，serendipity 应不返回它
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/serendipity", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &emptySeren)
	if emptySeren["note"] != nil {
		t.Fatalf("未解锁时光胶囊不应被 serendipity 抽中: %+v", emptySeren)
	}

	// 创建一条普通带情绪的笔记并更新标签与待办
	openBody, _ := json.Marshal(map[string]string{
		"raw_content": "今天阳光很好，完成了一个重要功能开发",
		"mood":        "sunny",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(openBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var openCreate map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &openCreate)
	openID := openCreate["id"]

	time.Sleep(100 * time.Millisecond)

	// 更新标签、mood 和待办
	updBody, _ := json.Marshal(map[string]any{
		"tags": []string{"工作/开发", "生活/感悟"},
		"mood": "joyful",
		"reminders": []storage.Reminder{
			{ID: "rem_1", Title: "提交代码", RemindAt: time.Now().Format(time.RFC3339), Status: "completed"},
		},
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+openID, bytes.NewReader(updBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("更新笔记失败: %d %s", w.Code, w.Body.String())
	}

	// 再次调用 serendipity，必定抽中已解锁的 openID
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/serendipity", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("serendipity 失败: %d", w.Code)
	}
	var serenResp struct {
		Note       *storage.Note `json:"note"`
		DaysAgo    int           `json:"days_ago"`
		PromptHint string        `json:"prompt_hint"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &serenResp)
	if serenResp.Note == nil || serenResp.Note.ID != openID || serenResp.PromptHint == "" {
		t.Fatalf("serendipity 预期抽中 %s, 得到: %+v", openID, serenResp)
	}

	// 按父标签 "工作" 查询，应匹配 "工作/开发"
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes?tag=工作", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var listResp struct {
		Items []*storage.Note `json:"items"`
		Total int             `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &listResp)
	if listResp.Total != 1 || listResp.Items[0].ID != openID || listResp.Items[0].Mood != "joyful" {
		t.Fatalf("层级标签查询结果异常: %+v", listResp)
	}

	// 热力图接口
	curYear := time.Now().Year()
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/calendar/heatmap?year=%d", curYear), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("heatmap 接口失败: %d %s", w.Code, w.Body.String())
	}
	var hm storage.HeatmapSummary
	_ = json.Unmarshal(w.Body.Bytes(), &hm)
	if hm.Year != curYear || hm.TotalNotes != 2 || hm.ActiveDays != 1 || hm.CurrentStreak < 1 {
		t.Fatalf("heatmap 聚合异常: %+v", hm)
	}

	// 全景洞察接口
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/stats/insights", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("insights 接口失败: %d %s", w.Code, w.Body.String())
	}
	var ins storage.InsightsSummary
	_ = json.Unmarshal(w.Body.Bytes(), &ins)
	if ins.TotalNotes != 2 || ins.TimeCapsuleTotal != 1 || ins.TimeCapsuleLocked != 1 || ins.RemindersTotal != 1 || ins.RemindersCompleted != 1 {
		t.Fatalf("insights 统计异常: %+v", ins)
	}
	if ins.MoodDistribution["hopeful"] != 1 || ins.MoodDistribution["joyful"] != 1 || len(ins.Badges) != 6 {
		t.Fatalf("insights 情绪/徽章异常: %+v", ins)
	}
	_ = lockedID
}

func TestAPI_CreateNoteClientRequestIDIdempotency(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r := env.router

	registerUser := func(email string) string {
		body, _ := json.Marshal(map[string]string{"email": email, "password": "password123"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("注册失败 %s: %d %s", email, w.Code, w.Body.String())
		}
		var resp AuthResponse
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return resp.Token
	}

	tokenA := registerUser("idem_a@test.local")
	tokenB := registerUser("idem_b@test.local")

	// 1. 非法 client_request_id 应返回 400
	for _, badReqID := range []string{"../escape", "bad id with space", "bad/slash", strings.Repeat("x", 129)} {
		body, _ := json.Marshal(map[string]string{"raw_content": "无效请求ID", "client_request_id": badReqID})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+tokenA)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("非法 client_request_id %q 应返回 400，实际 %d", badReqID, w.Code)
		}
	}

	// 2. 串行重复提交相同 client_request_id：首次 202，重复 200 且返回同一 id 与 deduplicated:true
	payload1, _ := json.Marshal(map[string]string{
		"raw_content":       "离线草稿幂等投递内容",
		"client_request_id": "draft_1732000000.uuid-1",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(payload1))
	req.Header.Set("Authorization", "Bearer "+tokenA)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("首次创建笔记应返回 202，实际 %d %s", w.Code, w.Body.String())
	}
	var firstResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &firstResp)
	firstID, _ := firstResp["id"].(string)
	if firstID == "" {
		t.Fatalf("首次创建缺少 note id: %+v", firstResp)
	}

	time.Sleep(80 * time.Millisecond)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(payload1))
	req.Header.Set("Authorization", "Bearer "+tokenA)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("重复提交相同 client_request_id 应返回 200，实际 %d %s", w.Code, w.Body.String())
	}
	var dupResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &dupResp)
	if dupResp["id"] != firstID || dupResp["deduplicated"] != true {
		t.Fatalf("幂等返回字段不符: %+v (want id=%s, deduplicated=true)", dupResp, firstID)
	}

	// 校验仅扣减一次 AI 配额且仅落盘一条笔记
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+tokenA)
	r.ServeHTTP(w, req)
	var meA map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &meA)
	if meA["ai_calls_today"] != float64(1) {
		t.Fatalf("幂等去重后不应重复触发 AI，期望 ai_calls_today=1，实际=%v", meA["ai_calls_today"])
	}

	// 3. 并发重复提交测试：同用户同时发起 5 个相同 client_request_id 请求，仅创建 1 条笔记
	const workers = 5
	concBody, _ := json.Marshal(map[string]string{
		"raw_content":       "并发幂等测试正文",
		"client_request_id": "draft_concurrent_999",
	})
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := make([]int, 0, workers)
	ids := make(map[string]bool)
	dedupCount := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			rq, _ := http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(concBody))
			rq.Header.Set("Authorization", "Bearer "+tokenA)
			r.ServeHTTP(rec, rq)

			var res map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &res)
			mu.Lock()
			codes = append(codes, rec.Code)
			if id, ok := res["id"].(string); ok && id != "" {
				ids[id] = true
			}
			if d, ok := res["deduplicated"].(bool); ok && d {
				dedupCount++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	time.Sleep(100 * time.Millisecond)

	if len(ids) != 1 || dedupCount != workers-1 {
		t.Fatalf("并发幂等异常: codes=%v ids=%v dedupCount=%d", codes, ids, dedupCount)
	}
	acceptedCount := 0
	for _, code := range codes {
		if code == http.StatusAccepted {
			acceptedCount++
		} else if code != http.StatusOK {
			t.Fatalf("并发响应包含非 200/202 状态码: %v", codes)
		}
	}
	if acceptedCount != 1 {
		t.Fatalf("并发创建应仅有 1 次返回 202，实际 %d (codes=%v)", acceptedCount, codes)
	}

	notesA, err := env.mdStore.ListAllNotes("idem_a@test.local")
	if err != nil || len(notesA) != 2 {
		t.Fatalf("User A 磁盘应仅有 2 条笔记，实际 %d (err=%v)", len(notesA), err)
	}

	// 4. 不同用户提交相同 client_request_id 互不影响，应各自创建笔记
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(concBody))
	req.Header.Set("Authorization", "Bearer "+tokenB)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("不同用户相同 client_request_id 应独立创建返回 202，实际 %d %s", w.Code, w.Body.String())
	}
	var respB map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &respB)
	idB, _ := respB["id"].(string)
	if idB == "" || ids[idB] {
		t.Fatalf("User B 笔记 ID 应独立生成且不同于 User A: idB=%s idsA=%v", idB, ids)
	}
	time.Sleep(80 * time.Millisecond)
}

func TestAPI_UpdateTimezoneRebuildsIndex(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r := env.router

	regBody, _ := json.Marshal(map[string]string{"email": "tz@test.local", "password": "password123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	// 写入跨 UTC 日界笔记：2026-11-19T18:30:00Z
	// Asia/Shanghai (+08): 2026-11-20 02:30 -> 2026-11-20
	// America/New_York (-05): 2026-11-19 13:30 -> 2026-11-19
	// 提醒时间：2026-11-20T20:00:00Z
	// Asia/Shanghai (+08): 2026-11-21 04:00 -> 2026-11-21
	// America/New_York (-05): 2026-11-20 15:00 -> 2026-11-20
	shLoc, _ := time.LoadLocation("Asia/Shanghai")
	crossNote := &storage.Note{
		NoteFrontMatter: storage.NoteFrontMatter{
			ID:               "20261119_183000_tz01",
			CreatedAt:        "2026-11-19T18:30:00Z",
			UpdatedAt:        "2026-11-19T18:30:00Z",
			Revision:         1,
			RawContent:       "跨日界时区测试笔记",
			ProcessingStatus: "ready",
			Tags:             []string{"时区测试"},
			Reminders: []storage.Reminder{{
				ID:                 "rem_tz_1",
				Title:              "跨日界提醒",
				RemindAt:           "2026-11-20T20:00:00Z",
				Status:             "pending",
				NotificationStatus: "pending",
			}},
		},
		PolishedContent: "跨日界测试正文",
	}
	if err := env.mdStore.WriteNoteAtomic("tz@test.local", crossNote); err != nil {
		t.Fatal(err)
	}
	idx, err := env.indexMgr.GetUserIndex("tz@test.local")
	if err != nil {
		t.Fatal(err)
	}
	if err := idx.IndexNote(crossNote, shLoc); err != nil {
		t.Fatal(err)
	}

	// 切换前在 Asia/Shanghai 下应在 2026-11-20 可查
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes?date=2026-11-20", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var beforeList struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &beforeList)
	if beforeList.Total != 1 {
		t.Fatalf("切换前 2026-11-20 应命中 1 条笔记，实际 %d", beforeList.Total)
	}

	// 修改个人时区为 America/New_York，触发同步重建索引
	updBody, _ := json.Marshal(map[string]string{"timezone": "America/New_York"})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(updBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("修改时区失败: %d %s", w.Code, w.Body.String())
	}

	// 1. /notes?date= 校验：笔记创建日在 2026-11-19，提醒日在 2026-11-20，旧提醒日 2026-11-21 不再命中
	for day, wantTotal := range map[string]int{"2026-11-19": 1, "2026-11-20": 1, "2026-11-21": 0} {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes?date="+day, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		var listRes struct {
			Total int `json:"total"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &listRes)
		if listRes.Total != wantTotal {
			t.Fatalf("切换时区后 /notes?date=%s 预期 total=%d，实际 %d", day, wantTotal, listRes.Total)
		}
	}

	// 2. /calendar/summary 校验：active_dates=["2026-11-19"]，reminder_dates=[{date:"2026-11-20"}]
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/calendar/summary?year=2026&month=11", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var sum storage.CalendarSummary
	_ = json.Unmarshal(w.Body.Bytes(), &sum)
	if len(sum.ActiveDates) != 1 || sum.ActiveDates[0] != "2026-11-19" {
		t.Fatalf("切换时区后 calendar/summary active_dates 应为 [2026-11-19]，得到: %+v", sum.ActiveDates)
	}
	if len(sum.ReminderDates) != 1 || sum.ReminderDates[0].Date != "2026-11-20" {
		t.Fatalf("切换时区后 calendar/summary reminder_dates 应为 [2026-11-20]，得到: %+v", sum.ReminderDates)
	}

	// 3. /calendar/heatmap 校验：2026-11-19 notes_count=1，2026-11-20 notes_count=0 且 reminders_count=1
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/calendar/heatmap?year=2026", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	var hm storage.HeatmapSummary
	_ = json.Unmarshal(w.Body.Bytes(), &hm)
	dayMap := make(map[string]storage.HeatmapDay)
	for _, d := range hm.Days {
		if d.NotesCount > 0 || d.RemindersCount > 0 {
			dayMap[d.Date] = d
		}
	}
	if dayMap["2026-11-19"].NotesCount != 1 || dayMap["2026-11-20"].NotesCount != 0 || dayMap["2026-11-20"].RemindersCount != 1 {
		t.Fatalf("切换时区后 heatmap 日期与 summary/notes 不一致: %+v", dayMap)
	}
}

func TestAPI_LegacyNotifyChannelInheritAndRevert(t *testing.T) {
	legacyPass := "password123"
	legacyHash, err := auth.HashPassword(legacyPass)
	if err != nil {
		t.Fatal(err)
	}

	env := setupTestServerFull(t, func(cfg *config.Config) {
		cfg.Notifications.Channel = "ntfy"
	}, func(tempDir string) {
		dbPath := filepath.Join(tempDir, "accounts.db")
		db, openErr := sql.Open("sqlite", dbPath)
		if openErr != nil {
			t.Fatal(openErr)
		}
		_, execErr := db.Exec(`
			CREATE TABLE users (
				email TEXT PRIMARY KEY COLLATE NOCASE,
				password_hash TEXT NOT NULL,
				ntfy_topic TEXT NOT NULL,
				created_at TEXT NOT NULL,
				updated_at TEXT NOT NULL
			);
			INSERT INTO users (email, password_hash, ntfy_topic, created_at, updated_at)
			VALUES ('legacy_api@test.local', ?, 'legacy_ntfy_topic', '2026-11-01T10:00:00Z', '2026-11-01T10:00:00Z');
		`, legacyHash)
		db.Close()
		if execErr != nil {
			t.Fatal(execErr)
		}
	})
	defer env.cleanup()
	r := env.router

	// 1. 旧用户登录应继承服务端全局 ntfy，且 mode="inherit"
	loginBody, _ := json.Marshal(map[string]string{"email": "legacy_api@test.local", "password": legacyPass})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("旧用户登录失败: %d %s", w.Code, w.Body.String())
	}
	var loginResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &loginResp)
	if loginResp.NotifyChannel != "ntfy" || loginResp.NotifyChannelMode != "inherit" || loginResp.DefaultNotifyChannel != "ntfy" {
		t.Fatalf("旧用户登录渠道继承语义异常: %+v", loginResp)
	}

	// 2. GET /auth/me 一致返回 inherit 语义
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)
	r.ServeHTTP(w, req)
	var meResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &meResp)
	if meResp["notify_channel"] != "ntfy" || meResp["notify_channel_mode"] != "inherit" || meResp["default_notify_channel"] != "ntfy" {
		t.Fatalf("GET /auth/me 渠道语义异常: %+v", meResp)
	}

	// 3. 管理员查看 /system/users 应看到该用户为 inherit + ntfy
	regAdmin, _ := json.Marshal(map[string]string{
		"email":     "admin@test.local",
		"password":  "adminpass123",
		"admin_key": "test-admin-setup-key",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regAdmin))
	r.ServeHTTP(w, req)
	var adminResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &adminResp)

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/system/users", nil)
	req.Header.Set("Authorization", "Bearer "+adminResp.Token)
	r.ServeHTTP(w, req)
	var usersResp struct {
		Users []SystemUserSummary `json:"users"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &usersResp)
	var foundLegacy *SystemUserSummary
	for i := range usersResp.Users {
		if usersResp.Users[i].Email == "legacy_api@test.local" {
			foundLegacy = &usersResp.Users[i]
		}
	}
	if foundLegacy == nil || foundLegacy.NotifyChannel != "ntfy" || foundLegacy.NotifyChannelMode != "inherit" || foundLegacy.DefaultNotifyChannel != "ntfy" {
		t.Fatalf("ListUsers 旧用户渠道语义异常: %+v", foundLegacy)
	}

	// 4. 显式选择自定义渠道 webhook -> mode 变为 custom
	customBody, _ := json.Marshal(map[string]string{
		"notify_channel": "webhook",
		"webhook_url":    "https://hooks.example.com/custom",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(customBody))
	req.Header.Set("Authorization", "Bearer "+loginResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("切换自定义渠道失败: %d %s", w.Code, w.Body.String())
	}
	var updCustom map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &updCustom)
	if updCustom["notify_channel"] != "webhook" || updCustom["notify_channel_mode"] != "custom" || updCustom["default_notify_channel"] != "ntfy" {
		t.Fatalf("切换自定义渠道响应不符: %+v", updCustom)
	}

	// 5. 传 "inherit" 与 "" 均可恢复继承服务端默认（数据库存回 ""）
	for _, resetVal := range []string{"inherit", ""} {
		if resetVal == "" {
			// 先切到 bark 再验证空串 "" 也能恢复 inherit
			barkBody, _ := json.Marshal(map[string]string{"notify_channel": "bark"})
			w = httptest.NewRecorder()
			req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(barkBody))
			req.Header.Set("Authorization", "Bearer "+loginResp.Token)
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("切回 bark 失败: %d", w.Code)
			}
		}

		resetBody, _ := json.Marshal(map[string]string{"notify_channel": resetVal})
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(resetBody))
		req.Header.Set("Authorization", "Bearer "+loginResp.Token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("恢复 inherit (%q) 失败: %d %s", resetVal, w.Code, w.Body.String())
		}
		var resetResp map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &resetResp)
		if resetResp["notify_channel"] != "ntfy" || resetResp["notify_channel_mode"] != "inherit" {
			t.Fatalf("恢复 inherit (%q) 响应不符: %+v", resetVal, resetResp)
		}
		dbUser, err := env.accountStore.GetUserByEmail("legacy_api@test.local")
		if err != nil || dbUser.NotifyChannel != "" {
			t.Fatalf("恢复 inherit (%q) 后数据库 notify_channel 应为 \"\"，实际 %q (err=%v)", resetVal, dbUser.NotifyChannel, err)
		}
	}
}

func TestAPI_ActiveAccountMiddlewareStates(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r := env.router

	// 1. 注册活跃账号并获取有效 JWT
	regBody, _ := json.Marshal(map[string]string{"email": "state_user@test.local", "password": "password123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)

	// 活跃账号放行 (200)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes", nil)
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("活跃账号应返回 200，实际 %d", w.Code)
	}

	// 2. 停用账号拦截 (403 ACCOUNT_DISABLED)
	if err := env.accountStore.UpdateUserQuotaAndStatus("state_user@test.local", 50, true); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes", nil)
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "ACCOUNT_DISABLED") {
		t.Fatalf("停用账号应返回 403 ACCOUNT_DISABLED，实际 %d %s", w.Code, w.Body.String())
	}

	// 3. 账号不存在/被删除场景：签发一个不存在用户的有效 JWT，应返回 401 USER_NOT_FOUND
	ghostToken, err := auth.GenerateToken("deleted_ghost@test.local", false, env.cfg.Auth.JWTSecret, 24)
	if err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes", nil)
	req.Header.Set("Authorization", "Bearer "+ghostToken)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "USER_NOT_FOUND") {
		t.Fatalf("不存在账号的合法 JWT 应返回 401 USER_NOT_FOUND，实际 %d %s", w.Code, w.Body.String())
	}

	// 4. 数据库故障场景：关闭账号库后查询报错，应返回 503 SERVICE_UNAVAILABLE
	_ = env.accountStore.Close()
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes", nil)
	req.Header.Set("Authorization", "Bearer "+regResp.Token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusServiceUnavailable || !strings.Contains(w.Body.String(), "SERVICE_UNAVAILABLE") {
		t.Fatalf("数据库故障时应返回 503 SERVICE_UNAVAILABLE，实际 %d %s", w.Code, w.Body.String())
	}
}

func TestAPI_UpdateNoteReminders(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r := env.router

	regBody, _ := json.Marshal(map[string]string{
		"email":    "rem_editor@test.local",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("注册失败: %d %s", w.Code, w.Body.String())
	}
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	createBody, _ := json.Marshal(map[string]string{
		"raw_content": "手账待办测试笔记",
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("创建笔记失败: %d %s", w.Code, w.Body.String())
	}
	var createResp map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &createResp)
	noteID := createResp["id"]

	// 等待异步 AI 初始化完成以免竞态影响 updated_at
	var initialNote storage.Note
	for i := 0; i < 20; i++ {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+noteID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		_ = json.Unmarshal(w.Body.Bytes(), &initialNote)
		if initialNote.ProcessingStatus != "processing" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 1. 手动新增提醒：空 ID 自动生成 + 空 Status 默认 pending + UTC 时间规范化为用户时区 RFC3339
	addBody, _ := json.Marshal(map[string]any{
		"updated_at": initialNote.UpdatedAt,
		"reminders": []map[string]any{
			{
				"title":     "  提交周报  ",
				"remind_at": "2026-12-01T01:30:00Z",
				"reason":    "  每周五例行  ",
			},
		},
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(addBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("手动创建提醒失败: %d %s", w.Code, w.Body.String())
	}
	var afterAdd storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &afterAdd)
	if len(afterAdd.Reminders) != 1 {
		t.Fatalf("期望 1 条提醒，实际 %d", len(afterAdd.Reminders))
	}
	rem := afterAdd.Reminders[0]
	if !strings.HasPrefix(rem.ID, "rem_") {
		t.Fatalf("期望自动生成 rem_ 前缀 ID，实际 %q", rem.ID)
	}
	if rem.Title != "提交周报" || rem.Reason != "每周五例行" {
		t.Fatalf("期望标题和备注已 trim，实际 title=%q reason=%q", rem.Title, rem.Reason)
	}
	if rem.RemindAt != "2026-12-01T09:30:00+08:00" {
		t.Fatalf("期望时间规范化为 Asia/Shanghai RFC3339，实际 %q", rem.RemindAt)
	}
	if rem.Status != "pending" || rem.NotificationStatus != "pending" || rem.NotificationRetries != 0 {
		t.Fatalf("新提醒状态初始化异常: %+v", rem)
	}

	// 2. 模拟该提醒已发送通知，随后仅修改标题（时间未变）应保留 NotificationStatus & NotificationRetries
	shLoc, _ := time.LoadLocation("Asia/Shanghai")
	mutatedNote, err := env.mdStore.MutateNoteAtomic("rem_editor@test.local", noteID, func(n *storage.Note) error {
		n.Reminders[0].NotificationStatus = "sent"
		n.Reminders[0].NotificationRetries = 2
		return nil
	}, shLoc)
	if err != nil {
		t.Fatal(err)
	}

	editTitleBody, _ := json.Marshal(map[string]any{
		"updated_at": mutatedNote.UpdatedAt,
		"reminders": []map[string]any{
			{
				"id":        rem.ID,
				"title":     "提交季度周报",
				"remind_at": "2026-12-01T09:30:00+08:00",
				"status":    "pending",
			},
		},
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(editTitleBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("修改提醒标题失败: %d %s", w.Code, w.Body.String())
	}
	var afterTitleEdit storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &afterTitleEdit)
	if afterTitleEdit.Reminders[0].Title != "提交季度周报" {
		t.Fatalf("标题未更新: %+v", afterTitleEdit.Reminders[0])
	}
	if afterTitleEdit.Reminders[0].NotificationStatus != "sent" || afterTitleEdit.Reminders[0].NotificationRetries != 2 {
		t.Fatalf("未改动提醒时间时应保留通知状态与重试次数，实际: %+v", afterTitleEdit.Reminders[0])
	}

	// 3. pending 状态下修改 remind_at，应重置 NotificationStatus="pending" 且 NotificationRetries=0
	editTimeBody, _ := json.Marshal(map[string]any{
		"updated_at": afterTitleEdit.UpdatedAt,
		"reminders": []map[string]any{
			{
				"id":        rem.ID,
				"title":     "提交季度周报",
				"remind_at": "2026-12-01T14:00",
				"status":    "pending",
			},
		},
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(editTimeBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("修改提醒时间失败: %d %s", w.Code, w.Body.String())
	}
	var afterTimeEdit storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &afterTimeEdit)
	if afterTimeEdit.Reminders[0].RemindAt != "2026-12-01T14:00:00+08:00" {
		t.Fatalf("弹性时间解析格式不符: %q", afterTimeEdit.Reminders[0].RemindAt)
	}
	if afterTimeEdit.Reminders[0].NotificationStatus != "pending" || afterTimeEdit.Reminders[0].NotificationRetries != 0 {
		t.Fatalf("修改 pending 提醒时间后应重置通知状态与重试次数，实际: %+v", afterTimeEdit.Reminders[0])
	}

	// 4. 非法参数校验：空标题、无效时间、未知状态、超过 20 条均返回 HTTP 400 INVALID_PARAMS
	invalidPayloads := []map[string]any{
		{
			"reminders": []map[string]any{
				{"title": "   ", "remind_at": "2026-12-01T10:00:00+08:00"},
			},
		},
		{
			"reminders": []map[string]any{
				{"title": "有效标题", "remind_at": "not-a-timestamp"},
			},
		},
		{
			"reminders": []map[string]any{
				{"title": "有效标题", "remind_at": ""},
			},
		},
		{
			"reminders": []map[string]any{
				{"title": "有效标题", "remind_at": "2026-12-01T10:00:00+08:00", "status": "unknown"},
			},
		},
	}
	for i, payload := range invalidPayloads {
		badBody, _ := json.Marshal(payload)
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(badBody))
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "INVALID_PARAMS") {
			t.Fatalf("非法用例 #%d 期望返回 400 INVALID_PARAMS，实际 %d %s", i, w.Code, w.Body.String())
		}
	}

	tooMany := make([]map[string]any, 21)
	for i := range tooMany {
		tooMany[i] = map[string]any{
			"title":     fmt.Sprintf("待办 %d", i+1),
			"remind_at": "2026-12-01T10:00:00+08:00",
		}
	}
	tooManyBody, _ := json.Marshal(map[string]any{"reminders": tooMany})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(tooManyBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "INVALID_PARAMS") {
		t.Fatalf("超过 20 条提醒应返回 400 INVALID_PARAMS，实际 %d %s", w.Code, w.Body.String())
	}

	// 5. 传入空数组 [] 删除全部提醒
	clearBody, _ := json.Marshal(map[string]any{
		"updated_at": afterTimeEdit.UpdatedAt,
		"reminders":  []any{},
	})
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+noteID, bytes.NewReader(clearBody))
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("清空提醒失败: %d %s", w.Code, w.Body.String())
	}
	var afterClear storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &afterClear)
	if len(afterClear.Reminders) != 0 {
		t.Fatalf("清空提醒后期望长度为 0，实际: %+v", afterClear.Reminders)
	}
}

func TestAPI_CalendarOverviewAndAnalytics(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r := env.router

	// 1. 未认证请求拦截
	for _, ep := range []string{"/api/v1/calendar/overview", "/api/v1/calendar/analytics"} {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, ep, nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("未认证访问 %s 期望 401，实际 %d", ep, w.Code)
		}
	}

	// 注册用户
	regBody, _ := json.Marshal(map[string]string{
		"email":    "cal_stats@test.local",
		"password": "password123",
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("注册用户失败: %d %s", w.Code, w.Body.String())
	}
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	token := regResp.Token

	// 2. 参数校验 400 INVALID_PARAMS
	invalidOverview := []string{
		"/api/v1/calendar/overview?recent_days=0",
		"/api/v1/calendar/overview?recent_days=31",
		"/api/v1/calendar/overview?recent_days=abc",
		"/api/v1/calendar/overview?recent_limit=0",
		"/api/v1/calendar/overview?recent_limit=21",
		"/api/v1/calendar/overview?upcoming_limit=0",
		"/api/v1/calendar/overview?upcoming_limit=51",
	}
	for _, ep := range invalidOverview {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodGet, ep, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "INVALID_PARAMS") {
			t.Fatalf("期望 %s 返回 400 INVALID_PARAMS，实际 %d %s", ep, w.Code, w.Body.String())
		}
	}

	invalidAnalytics := []string{
		"/api/v1/calendar/analytics?start_date=2026-13-01",
		"/api/v1/calendar/analytics?end_date=bad-date",
		"/api/v1/calendar/analytics?start_date=2026-2-5&end_date=2026-02-10",
		"/api/v1/calendar/analytics?start_date=2026-12-10&end_date=2026-12-01",
		"/api/v1/calendar/analytics?start_date=2025-01-01&end_date=2026-01-03",
	}
	for _, ep := range invalidAnalytics {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodGet, ep, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "INVALID_PARAMS") {
			t.Fatalf("期望 %s 返回 400 INVALID_PARAMS，实际 %d %s", ep, w.Code, w.Body.String())
		}
	}

	// 3. 空区间返回 peak_hour = -1 且默认跨度为 30 天
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/calendar/analytics", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("空库访问 analytics 失败: %d %s", w.Code, w.Body.String())
	}
	var emptyAnalytics storage.DateAnalyticsResult
	_ = json.Unmarshal(w.Body.Bytes(), &emptyAnalytics)
	if emptyAnalytics.SpanDays != 30 || len(emptyAnalytics.DailySeries) != 30 || emptyAnalytics.Summary.PeakHour != -1 {
		t.Fatalf("空库 analytics 默认返回异常: span=%d series=%d peak=%d", emptyAnalytics.SpanDays, len(emptyAnalytics.DailySeries), emptyAnalytics.Summary.PeakHour)
	}

	// 4. 写入真实索引数据（含已解锁普通笔记与未解锁时光胶囊），验证端到端 HTTP 响应与脱敏
	shLoc, _ := time.LoadLocation("Asia/Shanghai")
	now := time.Now().In(shLoc)
	todayStr := now.Format("2006-01-02")
	yesterdayStr := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.Add(24 * time.Hour)
	pastDue := now.Add(-2 * time.Hour)
	futureUnlock := now.Add(72 * time.Hour).Format(time.RFC3339)

	idx, err := env.indexMgr.GetUserIndex("cal_stats@test.local")
	if err != nil {
		t.Fatal(err)
	}
	n1 := &storage.Note{
		NoteFrontMatter: storage.NoteFrontMatter{
			ID:               "api_n1",
			CreatedAt:        now.Add(-1 * time.Hour).Format(time.RFC3339),
			UpdatedAt:        now.Add(-1 * time.Hour).Format(time.RFC3339),
			RawContent:       "公开笔记原稿",
			ProcessingStatus: "ready",
			Tags:             []string{"工作"},
			Mood:             "focus",
			Reminders: []storage.Reminder{
				{ID: "rem_due", Title: "已逾期任务", RemindAt: pastDue.Format(time.RFC3339), Status: "pending"},
				{ID: "rem_fut", Title: "明天任务", RemindAt: tomorrow.Format(time.RFC3339), Status: "pending"},
				{ID: "rem_done", Title: "已完成任务", RemindAt: now.Add(-30 * time.Minute).Format(time.RFC3339), Status: "completed"},
			},
		},
		PolishedContent: "公开笔记整理内容ABC",
	}
	nLocked := &storage.Note{
		NoteFrontMatter: storage.NoteFrontMatter{
			ID:               "api_n_locked",
			CreatedAt:        now.Add(-20 * time.Minute).Format(time.RFC3339),
			UpdatedAt:        now.Add(-20 * time.Minute).Format(time.RFC3339),
			RawContent:       "LOCKED_SECRET_RAW",
			ProcessingStatus: "ready",
			Tags:             []string{"LOCKED_SECRET_TAG"},
			Mood:             "LOCKED_SECRET_MOOD",
			UnlockAt:         futureUnlock,
			Reminders: []storage.Reminder{
				{ID: "rem_locked", Title: "LOCKED_SECRET_REM", RemindAt: tomorrow.Format(time.RFC3339), Status: "pending"},
			},
		},
		PolishedContent: "LOCKED_SECRET_POLISHED",
	}
	if err := idx.IndexNote(n1, shLoc); err != nil {
		t.Fatal(err)
	}
	if err := idx.IndexNote(nLocked, shLoc); err != nil {
		t.Fatal(err)
	}

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/calendar/overview?recent_days=7&recent_limit=5&upcoming_limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /calendar/overview 失败: %d %s", w.Code, w.Body.String())
	}
	ovBody := w.Body.String()
	for _, secret := range []string{"LOCKED_SECRET_RAW", "LOCKED_SECRET_POLISHED", "LOCKED_SECRET_TAG", "LOCKED_SECRET_MOOD", "LOCKED_SECRET_REM"} {
		if strings.Contains(ovBody, secret) {
			t.Fatalf("/calendar/overview 泄漏未解锁胶囊敏感字段 %q: %s", secret, ovBody)
		}
	}
	var ov storage.CalendarOverviewResult
	_ = json.Unmarshal(w.Body.Bytes(), &ov)
	if ov.Today != todayStr || ov.PastStats.NotesLast7d != 2 || ov.PastStats.CompletedTodosLast7d != 1 || ov.PendingTotal != 2 || ov.OverdueCount != 1 {
		t.Fatalf("/calendar/overview 统计结果异常: %+v", ov)
	}
	if len(ov.UpcomingReminders) != 2 || ov.UpcomingReminders[0].RemID != "rem_due" || !ov.UpcomingReminders[0].IsOverdue {
		t.Fatalf("/calendar/overview 待办排序或逾期标记异常: %+v", ov.UpcomingReminders)
	}

	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/calendar/analytics?start_date=%s&end_date=%s", yesterdayStr, todayStr), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /calendar/analytics 失败: %d %s", w.Code, w.Body.String())
	}
	anBody := w.Body.String()
	for _, secret := range []string{"LOCKED_SECRET_TAG", "LOCKED_SECRET_MOOD"} {
		if strings.Contains(anBody, secret) {
			t.Fatalf("/calendar/analytics 泄漏未解锁胶囊字段 %q: %s", secret, anBody)
		}
	}
	var an storage.DateAnalyticsResult
	_ = json.Unmarshal(w.Body.Bytes(), &an)
	if an.SpanDays != 2 || an.Summary.TotalNotes != 2 || an.Summary.CapsuleCount != 1 || an.Summary.TotalWords != 11 {
		t.Fatalf("/calendar/analytics 汇总异常: %+v", an.Summary)
	}
}

func TestCalendarEventsAndReminderTimeRangeAPI(t *testing.T) {
	env := setupTestServerFull(t, nil, nil)
	defer env.cleanup()
	r := env.router

	regBody := `{"email":"range_user@test.local","password":"Password123!"}`
	rw := httptest.NewRecorder()
	rReq, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(regBody))
	rReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rw, rReq)
	if rw.Code != http.StatusCreated && rw.Code != http.StatusOK {
		t.Fatalf("注册测试账号失败: %d %s", rw.Code, rw.Body.String())
	}
	var regResp AuthResponse
	_ = json.Unmarshal(rw.Body.Bytes(), &regResp)
	token := regResp.Token

	// 1. 创建带开始和结束时间的排期待办笔记（支持一次原子写入）
	createPayload := `{
		"raw_content": "完成季度架构评审准备并开展会议",
		"tags": ["工作/规划"],
		"reminders": [
			{
				"title": "季度架构评审会",
				"remind_at": "2026-12-10T14:00:00+08:00",
				"start_at": "2026-12-10T14:00:00+08:00",
				"end_at": "2026-12-10T16:30:00+08:00"
			},
			{
				"title": "跨天发布窗口",
				"start_at": "2026-12-11T09:00:00+08:00",
				"end_at": "2026-12-13T18:00:00+08:00"
			}
		]
	}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/notes", strings.NewReader(createPayload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("POST /notes 带排期待办失败: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	if created.ID == "" || created.Status != "ready" {
		t.Fatalf("带排期创建笔记应立即 ready: %+v", created)
	}

	// 2. 校验结束时间早于开始时间必须返回 400
	invalidRangePayload := `{
		"reminders": [
			{
				"title": "非法时间段",
				"start_at": "2026-12-10T16:00:00+08:00",
				"end_at": "2026-12-10T14:00:00+08:00"
			}
		]
	}`
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPut, "/api/v1/notes/"+created.ID, strings.NewReader(invalidRangePayload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("结束时间早于开始时间应返回 400，实际 %d %s", w.Code, w.Body.String())
	}

	// 3. 调用 GET /api/v1/calendar/events 验证返回区间事件
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/calendar/events?start_date=2026-12-10&end_date=2026-12-14", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /calendar/events 失败: %d %s", w.Code, w.Body.String())
	}
	var evts storage.CalendarEventsResult
	if err := json.Unmarshal(w.Body.Bytes(), &evts); err != nil {
		t.Fatalf("解析 events 失败: %v", err)
	}
	if len(evts.Todos) != 2 {
		t.Fatalf("预期返回 2 条待办事件，实际 %d: %+v", len(evts.Todos), evts.Todos)
	}
	if !evts.Todos[0].IsMultiDay || evts.Todos[0].StartDate != "2026-12-11" || evts.Todos[0].EndDate != "2026-12-13" {
		t.Fatalf("跨天事件结构异常: %+v", evts.Todos[0])
	}
	if evts.Todos[1].IsMultiDay || !evts.Todos[1].IsTimeRange || !strings.Contains(evts.Todos[1].EndAt, "16:30:00") {
		t.Fatalf("单日时段事件结构异常: %+v", evts.Todos[1])
	}

	// 4. 参数校验：跨度超过 93 天或倒序应返回 400
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/calendar/events?start_date=2026-01-01&end_date=2026-06-01", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("超跨度查询应返回 400，实际 %d", w.Code)
	}

	// 5. 仅附带 tags（无 reminders）创建笔记时，标签不应被静默丢弃且自动去重
	tagOnlyPayload := `{"raw_content":"仅带初始标签的随手记","tags":["#工作/复盘","工作/复盘","  个人  "]}`
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodPost, "/api/v1/notes", strings.NewReader(tagOnlyPayload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusAccepted {
		t.Fatalf("POST /notes 附带初始标签失败: %d %s", w.Code, w.Body.String())
	}
	var tagCreated struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &tagCreated)
	time.Sleep(150 * time.Millisecond)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest(http.MethodGet, "/api/v1/notes/"+tagCreated.ID, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET 附带标签笔记失败: %d", w.Code)
	}
	var fetchedTagNote storage.Note
	_ = json.Unmarshal(w.Body.Bytes(), &fetchedTagNote)
	if len(fetchedTagNote.Tags) != 2 || fetchedTagNote.Tags[0] != "工作/复盘" || fetchedTagNote.Tags[1] != "个人" {
		t.Fatalf("附带初始标签不应被丢弃或重复: %+v", fetchedTagNote.Tags)
	}
}
