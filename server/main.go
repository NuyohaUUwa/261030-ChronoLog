package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"chronolog/server/api"
	"chronolog/server/assets"
	"chronolog/server/internal/auth"
	"chronolog/server/internal/config"
	"chronolog/server/internal/llm"
	"chronolog/server/internal/prompt"
	"chronolog/server/internal/scheduler"
	"chronolog/server/internal/storage"
	"chronolog/server/internal/version"
)

func main() {
	// 1. 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	log.Printf("==================================================")
	log.Printf("  ChronoLog 服务端启动中 (v%s)", version.Version)
	log.Printf("  监听地址: %s", cfg.Server.Address)
	log.Printf("  数据目录: %s", cfg.Storage.DataDir)
	log.Printf("  系统时区: %s", cfg.App.Timezone)
	log.Printf("  AI 模式:  %s", cfg.AI.Mode)
	log.Printf("  通知模式: %s", cfg.Notifications.Mode)
	log.Printf("==================================================")

	// 2. 初始化持久存储与目录
	if err := os.MkdirAll(cfg.Storage.DataDir, 0755); err != nil {
		log.Fatalf("初始化数据根目录失败: %v", err)
	}

	accountsDBPath := filepath.Join(cfg.Storage.DataDir, "accounts.db")
	accountStore, err := storage.NewAccountStore(accountsDBPath)
	if err != nil {
		log.Fatalf("初始化账号库失败: %v", err)
	}
	defer accountStore.Close()

	mdStore := storage.NewMarkdownStore(cfg.Storage.DataDir)
	reviewStore := storage.NewReviewStore(cfg.Storage.DataDir)
	indexMgr := storage.NewIndexManager(cfg.Storage.DataDir)

	// 3. 初始化提示词引擎
	promptMgr, err := prompt.NewPromptManager(cfg.Prompts.File)
	if err != nil {
		log.Fatalf("初始化提示词引擎失败: %v", err)
	}

	// 4. 初始化 AI 客户端（支持动态热切换）
	var baseLLMClient llm.Client
	if cfg.AI.Mode == "remote" {
		baseLLMClient = llm.NewRemoteClient(cfg.AI.BaseURL, cfg.AI.APIKey, cfg.AI.Model, time.Duration(cfg.AI.TimeoutSeconds)*time.Second)
	} else {
		baseLLMClient = llm.NewMockClient()
	}
	dynamicLLMClient := llm.NewDynamicClient(baseLLMClient)

	// 5. 初始化多渠道通知分发器与定时轮询调度器
	dispatcher := scheduler.NewDispatcherFromConfig(cfg)
	var notificationSender scheduler.NotificationSender
	if cfg.Notifications.Mode == "remote" {
		if cfg.Notifications.Channel == "ntfy" {
			notificationSender = scheduler.NewNtfySender(cfg.Notifications.NtfyServer)
		} else {
			notificationSender = scheduler.NewBarkSender(cfg.Notifications.BarkServer)
		}
	} else {
		notificationSender = &scheduler.MockSender{}
	}

	cronScheduler := scheduler.NewScheduler(
		cfg.Storage.DataDir,
		cfg.Notifications.AppBaseURL,
		mdStore,
		indexMgr,
		accountStore,
		notificationSender,
		cfg.Location,
		time.Duration(cfg.Notifications.CheckIntervalSeconds)*time.Second,
	)
	cronScheduler.SetDispatcher(dispatcher)
	cronScheduler.Start()
	defer cronScheduler.Stop()

	// 6. 构造 Gin 路由引擎
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(func(c *gin.Context) { c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20); c.Next() })

	// CORS 中间件（受控白名单，杜绝任意 Origin 无条件回显）
	r.Use(newCORSMiddleware(cfg.Server.AllowedOrigins))

	// 初始化 API 处理器
	authHandler := api.NewAuthHandler(cfg, accountStore, dispatcher, mdStore, indexMgr)
	notesHandler := api.NewNotesHandler(cfg, mdStore, indexMgr, accountStore, dynamicLLMClient, promptMgr)
	reviewsHandler := api.NewReviewsHandler(cfg, reviewStore, indexMgr, accountStore, dynamicLLMClient)
	calendarHandler := api.NewCalendarHandler(cfg, indexMgr, accountStore)
	promptsHandler := api.NewPromptsHandler(cfg, promptMgr, dynamicLLMClient, indexMgr)
	systemHandler := api.NewSystemHandler(cfg, accountStore, mdStore, indexMgr, dynamicLLMClient)

	// 启动后台自愈检查（索引完整性校验与未决 AI 任务重试）
	runStartupRecovery(cfg, accountStore, mdStore, indexMgr, notesHandler)

	// 启动实时文件系统监听同步（外部增删改 .md 文件自动更新索引）
	fileWatcher := storage.NewFileWatcher(cfg.Storage.DataDir, mdStore, indexMgr, accountStore, cfg.Location, 2*time.Second)
	fileWatcher.Start()
	defer fileWatcher.Stop()

	// API 路由组
	apiV1 := r.Group("/api/v1")
	{
		// 健康检查
		apiV1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":             "ok",
				"version":            version.Version,
				"time":               time.Now().In(cfg.Location).Format(time.RFC3339),
				"ai_mode":            cfg.AI.Mode,
				"notifications_mode": cfg.Notifications.Mode,
			})
		})

		// 认证接口
		apiV1.POST("/auth/register", authHandler.Register)
		apiV1.POST("/auth/login", authHandler.Login)

		// 业务接口（需 JWT 认证且账号处于活跃状态）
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
			// 用户信息与设置
			authRequired.GET("/auth/me", authHandler.GetMe)
			authRequired.PUT("/auth/settings", authHandler.UpdateSettings)
			authRequired.POST("/auth/settings/test-notify", authHandler.TestNotify)

			// 随手记与回顾
			authRequired.POST("/notes", notesHandler.CreateNote)
			authRequired.GET("/notes", notesHandler.ListNotes)
			authRequired.GET("/notes/serendipity", notesHandler.GetSerendipity)
			authRequired.GET("/notes/:id", notesHandler.GetNote)
			authRequired.PUT("/notes/:id", notesHandler.UpdateNote)
			authRequired.DELETE("/notes/:id", notesHandler.DeleteNote)
			authRequired.POST("/notes/:id/retry", notesHandler.RetryNoteAI)
			authRequired.POST("/notes/:id/reminders/:rem_id/complete", notesHandler.CompleteReminder)
			authRequired.POST("/notes/:id/reminders/:rem_id/cancel", notesHandler.CancelReminder)
			authRequired.POST("/notes/:id/reminders/:rem_id/reopen", notesHandler.ReopenReminder)

			// AI 复盘与周报
			authRequired.POST("/reviews/generate", reviewsHandler.GenerateReview)
			authRequired.GET("/reviews", reviewsHandler.ListReviews)
			authRequired.GET("/reviews/:id", reviewsHandler.GetReview)
			authRequired.PUT("/reviews/:id", reviewsHandler.UpdateReview)
			authRequired.DELETE("/reviews/:id", reviewsHandler.DeleteReview)
			authRequired.POST("/reviews/:id/regenerate", reviewsHandler.RegenerateReview)

			// 双模日历、热力图、统计洞察与标签
			authRequired.GET("/calendar/summary", calendarHandler.GetSummary)
			authRequired.GET("/calendar/heatmap", calendarHandler.GetHeatmap)
			authRequired.GET("/calendar/overview", calendarHandler.GetOverview)
			authRequired.GET("/calendar/analytics", calendarHandler.GetAnalytics)
			authRequired.GET("/calendar/events", calendarHandler.GetEvents)
			authRequired.GET("/stats/insights", calendarHandler.GetInsights)
			authRequired.GET("/tags", calendarHandler.GetTags)

			// 提示词管理与调优（需管理员权限）
			adminRequired := authRequired.Group("")
			adminRequired.Use(auth.AdminRequired())
			{
				adminRequired.GET("/prompts", promptsHandler.GetPrompts)
				adminRequired.PUT("/prompts", promptsHandler.UpdatePrompts)
				adminRequired.POST("/prompts/test", promptsHandler.TestPrompt)
				adminRequired.POST("/system/rebuild-index", systemHandler.RebuildIndex)
				adminRequired.GET("/system/ai-config", systemHandler.GetAIConfig)
				adminRequired.PUT("/system/ai-config", systemHandler.UpdateAIConfig)
				adminRequired.POST("/system/ai-config/test", systemHandler.TestAIConfig)
				adminRequired.GET("/system/users", systemHandler.ListUsers)
				adminRequired.PUT("/system/users/quota", systemHandler.UpdateUserQuota)
			}
		}
	}

	// 挂载静态资源（区分生产 embed 与开发模式）
	fsys, isEmbedded := assets.GetFileSystem()
	if isEmbedded && fsys != nil {
		fileServer := http.FileServer(fsys)
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, "/api") {
				c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "API 接口不存在"}})
				return
			}

			// 检查内嵌资源中是否存在此文件，若不存在则 fallback 到 index.html (SPA 支持)
			f, err := fsys.Open(strings.TrimPrefix(path, "/"))
			if err == nil {
				_ = f.Close()
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}

			// SPA fallback: 读取并返回 index.html
			c.Request.URL.Path = "/"
			fileServer.ServeHTTP(c.Writer, c.Request)
		})
	} else {
		// 开发模式（Vite 独立运行）
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api") {
				c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "API 接口不存在"}})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"message": "ChronoLog 后端正在以 dev 模式运行，前端页面请访问 Vite 服务: http://127.0.0.1:5173",
			})
		})
	}

	srv := &http.Server{
		Addr:    cfg.Server.Address,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务启动失败: %v", err)
		}
	}()

	fmt.Printf("\n🚀 ChronoLog 服务成功运行于: http://%s\n\n", cfg.Server.Address)

	// 优雅关机监听
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在优雅关闭 ChronoLog 服务...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("强制关闭服务失败: %v", err)
	}

	log.Println("ChronoLog 服务已安全退出")
}

// newCORSMiddleware 构造受控白名单 CORS 中间件，杜绝任意 Origin 无条件回显
func newCORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	allowedOriginMap := make(map[string]bool)
	allowAll := false
	for _, o := range allowedOrigins {
		o = strings.TrimSpace(o)
		if o == "*" {
			allowAll = true
		} else if o != "" {
			allowedOriginMap[strings.ToLower(o)] = true
		}
	}

	return func(c *gin.Context) {
		origin := strings.TrimSpace(c.Request.Header.Get("Origin"))
		if origin != "" {
			isAllowed := allowAll || allowedOriginMap[strings.ToLower(origin)]
			if isAllowed {
				c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
				c.Writer.Header().Add("Vary", "Origin")
				c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
				c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
				c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
			} else if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// runStartupRecovery 启动时检查各用户索引完整性并恢复中断的 AI 任务
func runStartupRecovery(cfg *config.Config, accountStore *storage.AccountStore, mdStore *storage.MarkdownStore, indexMgr *storage.IndexManager, notesHandler *api.NotesHandler) {
	log.Println("[启动自愈] 正在检查各用户索引与中断任务...")
	users, err := accountStore.ListUsers()
	if err != nil {
		log.Printf("[启动自愈] 读取用户列表失败: %v", err)
		return
	}

	rebuiltUsers := 0
	recoveredTasks := 0

	for _, u := range users {
		notes, err := mdStore.ListAllNotes(u.Email)
		if err != nil {
			log.Printf("[启动自愈] 用户 %s 读取笔记失败: %v", u.Email, err)
			continue
		}

		idx, err := indexMgr.GetUserIndex(u.Email)
		if err != nil {
			log.Printf("[启动自愈] 初始化用户 %s 索引失败: %v", u.Email, err)
			continue
		}

		userLoc := accountStore.LoadUserLocation(u.Email, cfg.Location)

		// 个人规模：启动前按权威文件重建，包括非空索引的外部修改／删除。
		{
			if err := idx.RebuildIndex(notes, userLoc); err != nil {
				log.Printf("[启动自愈] 用户 %s 索引重建失败: %v", u.Email, err)
			} else {
				rebuiltUsers++
			}
		}

		// 检查中断的任务 (processing_status == "processing")
		for _, note := range notes {
			if note.ProcessingStatus == "processing" {
				log.Printf("[启动自愈] 发现用户 %s 的未完成任务 %s，重新发起异步处理...", u.Email, note.ID)
				recoveredTasks++
				newTaskID := storage.GenerateTaskID()
				_, recoveryErr := mdStore.MutateNoteAtomic(u.Email, note.ID, func(n *storage.Note) error {
					n.CurrentTaskID = newTaskID
					return nil
				}, userLoc)
				if recoveryErr != nil {
					log.Printf("[启动自愈] 任务恢复失败 %s", note.ID)
					continue
				}
				go notesHandler.ProcessNoteAsync(u.Email, note.ID, newTaskID)
			}
		}
	}

	log.Printf("[启动自愈] 检查完成: 重建了 %d 个用户索引，恢复了 %d 个中断的 AI 处理任务", rebuiltUsers, recoveredTasks)
}
