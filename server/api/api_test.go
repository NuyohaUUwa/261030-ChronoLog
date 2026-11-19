package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/auth"
	"chronolog/server/internal/config"
	"chronolog/server/internal/llm"
	"chronolog/server/internal/prompt"
	"chronolog/server/internal/scheduler"
	"chronolog/server/internal/storage"
)

func setupTestServer(t *testing.T) (*gin.Engine, *config.Config, func()) {
	gin.SetMode(gin.TestMode)
	tempDir, err := os.MkdirTemp("", "chronolog_api_test_*")
	if err != nil {
		t.Fatal(err)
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
	authHandler := NewAuthHandler(cfg, accountStore, dispatcher)
	notesHandler := NewNotesHandler(cfg, mdStore, indexMgr, accountStore, dynamicClient, promptMgr)
	calendarHandler := NewCalendarHandler(cfg, indexMgr, accountStore)
	promptsHandler := NewPromptsHandler(cfg, promptMgr, dynamicClient, indexMgr)
	systemHandler := NewSystemHandler(cfg, accountStore, mdStore, indexMgr, dynamicClient)

	r := gin.New()
	apiV1 := r.Group("/api/v1")
	{
		apiV1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		apiV1.POST("/auth/register", authHandler.Register)
		apiV1.POST("/auth/login", authHandler.Login)

		authRequired := apiV1.Group("")
		authRequired.Use(auth.AuthMiddleware(cfg.Auth.JWTSecret))
		authRequired.Use(auth.ActiveAccountMiddleware(func(email string) bool {
			u, err := accountStore.GetUserByEmail(email)
			return err == nil && u.IsDisabled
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

	return r, cfg, cleanup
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
	r, cfg, cleanup := setupTestServer(t)
	defer cleanup()

	// 注册用户
	regBody, _ := json.Marshal(map[string]string{"email": "notify_user@test.local", "password": "password123"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	r.ServeHTTP(w, req)
	var regResp AuthResponse
	_ = json.Unmarshal(w.Body.Bytes(), &regResp)
	if regResp.NotifyChannel != "bark" || regResp.Timezone != "Asia/Shanghai" || regResp.DailyAIQuota != 50 {
		t.Fatalf("注册默认扩展字段不匹配: %+v", regResp)
	}

	// 1. 校验非法参数（非法时区 / 非法 webhook_url / 空主机名 / 内嵌凭据 / 非法 channel）
	badCases := []map[string]string{
		{"timezone": "Invalid/Zone"},
		{"webhook_url": "ftp://bad.example/hook"},
		{"webhook_url": "http://:8080/hook"},
		{"webhook_url": "http://user:pass@example.com/hook"},
		{"notify_channel": "sms"},
	}
	for _, bc := range badCases {
		body, _ := json.Marshal(bc)
		w = httptest.NewRecorder()
		req, _ = http.NewRequest(http.MethodPut, "/api/v1/auth/settings", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+regResp.Token)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("非法配置 %v 预期返回 400，实际: %d %s", bc, w.Code, w.Body.String())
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
	if meResp["notify_channel"] != "webhook" || meResp["webhook_url"] != "https://hooks.example.com/chronolog" || meResp["timezone"] != "Asia/Tokyo" {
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

	// 5. Remote 模式下通过本地 httptest Webhook 实测一键推送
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
	if w.Code != http.StatusOK || !hookCalled {
		t.Fatalf("remote test-notify 失败: code=%d hookCalled=%v body=%s", w.Code, hookCalled, w.Body.String())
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
