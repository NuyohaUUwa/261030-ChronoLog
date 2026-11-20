package api

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/auth"
	"chronolog/server/internal/config"
	"chronolog/server/internal/scheduler"
	"chronolog/server/internal/storage"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type AuthHandler struct {
	cfg          *config.Config
	accountStore *storage.AccountStore
	dispatcher   *scheduler.Dispatcher
	dispatcherMu sync.RWMutex
	mdStore      *storage.MarkdownStore
	indexMgr     *storage.IndexManager
}

func NewAuthHandler(
	cfg *config.Config,
	accountStore *storage.AccountStore,
	dispatcher *scheduler.Dispatcher,
	mdStore *storage.MarkdownStore,
	indexMgr *storage.IndexManager,
) *AuthHandler {
	return &AuthHandler{
		cfg:          cfg,
		accountStore: accountStore,
		dispatcher:   dispatcher,
		mdStore:      mdStore,
		indexMgr:     indexMgr,
	}
}

// SetDispatcher 替换或注入通知分发器（便于配置热更新与测试注入）
func (h *AuthHandler) SetDispatcher(d *scheduler.Dispatcher) {
	h.dispatcherMu.Lock()
	defer h.dispatcherMu.Unlock()
	h.dispatcher = d
}

func (h *AuthHandler) getDispatcher() *scheduler.Dispatcher {
	h.dispatcherMu.RLock()
	defer h.dispatcherMu.RUnlock()
	return h.dispatcher
}

type AuthRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	AdminKey string `json:"admin_key,omitempty"`
}

type AuthResponse struct {
	Token                string `json:"token"`
	Email                string `json:"email"`
	IsAdmin              bool   `json:"is_admin"`
	NtfyTopic            string `json:"ntfy_topic"`
	NotifyChannel        string `json:"notify_channel"`
	NotifyChannelMode    string `json:"notify_channel_mode"`
	DefaultNotifyChannel string `json:"default_notify_channel"`
	WebhookURL           string `json:"webhook_url"`
	NotifyEmail          string `json:"notify_email"`
	Timezone             string `json:"timezone"`
	DailyAIQuota         int    `json:"daily_ai_quota"`
	AICallsToday         int    `json:"ai_calls_today"`
	AIMode               string `json:"ai_mode,omitempty"`
	NotificationsMode    string `json:"notifications_mode,omitempty"`
}

func resolveNotifyChannelDisplay(cfg *config.Config, userChannel string) (effective, mode, defaultCh string) {
	if cfg != nil {
		defaultCh = strings.ToLower(strings.TrimSpace(cfg.Notifications.Channel))
	}
	if defaultCh == "" {
		defaultCh = storage.DefaultNotifyChannel
	}
	custom := strings.ToLower(strings.TrimSpace(userChannel))
	if custom != "" {
		return custom, "custom", defaultCh
	}
	return defaultCh, "inherit", defaultCh
}

func generateRandomTopic() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("topic_%s", hex.EncodeToString(b))
}

func (h *AuthHandler) userTodayCalls(user *storage.User) int {
	loc := h.cfg.Location
	if loc == nil {
		loc = time.Local
	}
	if user != nil && strings.TrimSpace(user.Timezone) != "" {
		if userLoc, err := time.LoadLocation(user.Timezone); err == nil {
			loc = userLoc
		}
	}
	return storage.EffectiveAICallsToday(user, time.Now().In(loc).Format("2006-01-02"))
}

func (h *AuthHandler) buildAuthResponse(token string, user *storage.User, isAdmin bool) AuthResponse {
	effectiveCh, chMode, defaultCh := resolveNotifyChannelDisplay(h.cfg, user.NotifyChannel)
	return AuthResponse{
		Token:                token,
		Email:                user.Email,
		IsAdmin:              isAdmin,
		NtfyTopic:            user.NtfyTopic,
		NotifyChannel:        effectiveCh,
		NotifyChannelMode:    chMode,
		DefaultNotifyChannel: defaultCh,
		WebhookURL:           user.WebhookURL,
		NotifyEmail:          user.NotifyEmail,
		Timezone:             user.Timezone,
		DailyAIQuota:         user.DailyAIQuota,
		AICallsToday:         h.userTodayCalls(user),
		AIMode:               h.cfg.AI.Mode,
		NotificationsMode:    h.cfg.Notifications.Mode,
	}
}

// Register 处理用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "邮箱与密码不能为空"}})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !emailRegex.MatchString(email) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_EMAIL", "message": "邮箱格式不正确"}})
		return
	}

	// 针对管理员候选邮箱增加初始化密钥校验，防止公开注册抢注管理员
	isAdminCandidate := h.cfg.IsAdmin(email)
	if isAdminCandidate {
		expectedKey := strings.TrimSpace(h.cfg.Auth.AdminSetupKey)
		if expectedKey == "" || subtle.ConstantTimeCompare([]byte(strings.TrimSpace(req.AdminKey)), []byte(expectedKey)) != 1 {
			c.JSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "ADMIN_KEY_REQUIRED",
					"message": "该邮箱属于系统管理员名单，注册时必须提供有效的管理员初始化密钥",
				},
			})
			return
		}
	}

	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "WEAK_PASSWORD", "message": "密码长度不能少于 6 位"}})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "密码加密失败"}})
		return
	}

	topic := generateRandomTopic()
	user, err := h.accountStore.CreateUser(email, hash, topic)
	if err != nil {
		if err == storage.ErrUserExists {
			c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": "USER_EXISTS", "message": "该邮箱已注册，请直接登录"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "创建用户失败: " + err.Error()}})
		return
	}

	isAdmin := h.cfg.IsAdmin(user.Email)
	token, err := auth.GenerateToken(user.Email, isAdmin, h.cfg.Auth.JWTSecret, h.cfg.Auth.TokenExpiryHours)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "签发 Token 失败"}})
		return
	}

	c.JSON(http.StatusOK, h.buildAuthResponse(token, user, isAdmin))
}

// Login 处理用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "邮箱与密码不能为空"}})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := h.accountStore.GetUserByEmail(email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "INVALID_CREDENTIALS", "message": "账号或密码错误"}})
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "INVALID_CREDENTIALS", "message": "账号或密码错误"}})
		return
	}

	if user.IsDisabled {
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "ACCOUNT_DISABLED", "message": "该账号已被管理员停用"}})
		return
	}

	isAdmin := h.cfg.IsAdmin(user.Email)
	token, err := auth.GenerateToken(user.Email, isAdmin, h.cfg.Auth.JWTSecret, h.cfg.Auth.TokenExpiryHours)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "签发 Token 失败"}})
		return
	}

	c.JSON(http.StatusOK, h.buildAuthResponse(token, user, isAdmin))
}

// GetMe 获取当前登录用户信息
func (h *AuthHandler) GetMe(c *gin.Context) {
	email := c.GetString("user_email")
	user, err := h.accountStore.GetUserByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "USER_NOT_FOUND", "message": "用户不存在"}})
		return
	}
	if user.IsDisabled {
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "ACCOUNT_DISABLED", "message": "该账号已被管理员停用"}})
		return
	}

	isAdmin := h.cfg.IsAdmin(user.Email)
	effectiveCh, chMode, defaultCh := resolveNotifyChannelDisplay(h.cfg, user.NotifyChannel)
	c.JSON(http.StatusOK, gin.H{
		"email":                  user.Email,
		"is_admin":               isAdmin,
		"ntfy_topic":             user.NtfyTopic,
		"notify_channel":         effectiveCh,
		"notify_channel_mode":    chMode,
		"default_notify_channel": defaultCh,
		"webhook_url":            user.WebhookURL,
		"notify_email":           user.NotifyEmail,
		"timezone":               user.Timezone,
		"daily_ai_quota":         user.DailyAIQuota,
		"ai_calls_today":         h.userTodayCalls(user),
		"created_at":             user.CreatedAt,
		"ai_mode":                h.cfg.AI.Mode,
		"notifications_mode":     h.cfg.Notifications.Mode,
	})
}

func isValidNotifyChannel(ch string) bool {
	return ch == "bark" || ch == "ntfy" || ch == "webhook" || ch == "email"
}

// UpdateSettings 更新用户通知渠道、Webhook、通知邮箱与个人时区设置
func (h *AuthHandler) UpdateSettings(c *gin.Context) {
	email := c.GetString("user_email")
	existing, err := h.accountStore.GetUserByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "USER_NOT_FOUND", "message": "用户不存在"}})
		return
	}
	if existing.IsDisabled {
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "ACCOUNT_DISABLED", "message": "该账号已被管理员停用"}})
		return
	}

	var req struct {
		NtfyTopic     *string `json:"ntfy_topic"`
		NotifyChannel *string `json:"notify_channel"`
		WebhookURL    *string `json:"webhook_url"`
		NotifyEmail   *string `json:"notify_email"`
		Timezone      *string `json:"timezone"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "参数错误"}})
		return
	}

	channel := existing.NotifyChannel
	if req.NotifyChannel != nil {
		rawCh := strings.ToLower(strings.TrimSpace(*req.NotifyChannel))
		if rawCh == "" || rawCh == "inherit" {
			channel = ""
		} else if isValidNotifyChannel(rawCh) {
			channel = rawCh
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "notify_channel 必须为 bark、ntfy、webhook、email 或 inherit"}})
			return
		}
	}

	effectiveCh, chMode, defaultCh := resolveNotifyChannelDisplay(h.cfg, channel)

	topic := existing.NtfyTopic
	if req.NtfyTopic != nil {
		topic = strings.TrimSpace(*req.NtfyTopic)
		if topic == "" && (effectiveCh == "bark" || effectiveCh == "ntfy") {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "ntfy_topic 不能为空"}})
			return
		}
	}

	webhookURL := existing.WebhookURL
	if req.WebhookURL != nil {
		webhookURL = strings.TrimSpace(*req.WebhookURL)
		if webhookURL != "" {
			if err := scheduler.IsWebhookTargetAllowed(webhookURL, h.cfg.Notifications.AllowedWebhookHosts); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
				return
			}
		}
	}

	notifyEmail := existing.NotifyEmail
	if req.NotifyEmail != nil {
		notifyEmail = strings.TrimSpace(*req.NotifyEmail)
		if notifyEmail != "" && !emailRegex.MatchString(strings.ToLower(notifyEmail)) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "notify_email 格式不正确"}})
			return
		}
	}

	timezone := existing.Timezone
	var newLoc *time.Location
	if req.Timezone != nil {
		timezone = strings.TrimSpace(*req.Timezone)
		if timezone == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "timezone 不能为空"}})
			return
		}
		loadedLoc, locErr := time.LoadLocation(timezone)
		if locErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "无效的时区标识"}})
			return
		}
		newLoc = loadedLoc
	}

	if err := h.accountStore.UpdateUserSettings(email, topic, channel, webhookURL, notifyEmail, timezone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "更新配置失败"}})
		return
	}

	// 用户个人时区发生变化时同步刷新索引，确保按日检索与日历/热力图一致
	if timezone != existing.Timezone && h.mdStore != nil && h.indexMgr != nil {
		if newLoc == nil {
			newLoc, _ = time.LoadLocation(timezone)
		}
		if newLoc != nil {
			notes, listErr := h.mdStore.ListAllNotes(email)
			if listErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "读取用户笔记刷新索引失败"}})
				return
			}
			idx, idxErr := h.indexMgr.GetUserIndex(email)
			if idxErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "获取用户索引失败"}})
				return
			}
			if rebuildErr := idx.RebuildIndex(notes, newLoc); rebuildErr != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "SERVER_ERROR", "message": "按新时区重建索引失败"}})
				return
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":                "更新成功",
		"ntfy_topic":             topic,
		"notify_channel":         effectiveCh,
		"notify_channel_mode":    chMode,
		"default_notify_channel": defaultCh,
		"webhook_url":            webhookURL,
		"notify_email":           notifyEmail,
		"timezone":               timezone,
	})
}

// TestNotify 向当前用户所选渠道发送一键测试推送
func (h *AuthHandler) TestNotify(c *gin.Context) {
	email := c.GetString("user_email")
	user, err := h.accountStore.GetUserByEmail(email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "USER_NOT_FOUND", "message": "用户不存在"}})
		return
	}
	if user.IsDisabled {
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "ACCOUNT_DISABLED", "message": "该账号已被管理员停用"}})
		return
	}

	var req struct {
		NotifyChannel string `json:"notify_channel"`
		NtfyTopic     string `json:"ntfy_topic"`
		WebhookURL    string `json:"webhook_url"`
		NotifyEmail   string `json:"notify_email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "请求参数格式错误"}})
		return
	}

	// 允许请求体临时覆写未保存参数用于预览测试，否则使用数据库已保存设置
	testUser := *user
	if ch := strings.ToLower(strings.TrimSpace(req.NotifyChannel)); ch != "" {
		if ch == "inherit" {
			testUser.NotifyChannel = ""
		} else if !isValidNotifyChannel(ch) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "notify_channel 必须为 bark、ntfy、webhook、email 或 inherit"}})
			return
		} else {
			testUser.NotifyChannel = ch
		}
	}
	if t := strings.TrimSpace(req.NtfyTopic); t != "" {
		testUser.NtfyTopic = t
	}
	if w := strings.TrimSpace(req.WebhookURL); w != "" {
		if err := scheduler.IsWebhookTargetAllowed(w, h.cfg.Notifications.AllowedWebhookHosts); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
			return
		}
		testUser.WebhookURL = w
	}
	if ne := strings.TrimSpace(req.NotifyEmail); ne != "" {
		testUser.NotifyEmail = ne
	}

	channel, target := scheduler.ResolveUserChannelAndTarget(&testUser, h.cfg.Notifications.Channel)
	if channel == "webhook" && target != "" {
		if err := scheduler.IsWebhookTargetAllowed(target, h.cfg.Notifications.AllowedWebhookHosts); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
			return
		}
	}
	mode := strings.ToLower(strings.TrimSpace(h.cfg.Notifications.Mode))
	if mode == "" {
		mode = "mock"
	}

	baseURL := strings.TrimSuffix(h.cfg.Notifications.AppBaseURL, "/")
	if baseURL == "" {
		baseURL = "https://chronolog.uufang.space"
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	if mode == "mock" {
		mockSender := &scheduler.MockSender{}
		if err := mockSender.Send(ctx, target, "ChronoLog 测试通知", "这是一条来自 ChronoLog 的测试推送消息。", baseURL); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "NOTIFY_ERROR", "message": err.Error()}})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"mode":    "mock",
			"channel": channel,
			"message": "测试通知发送成功 (Mock 模式)",
		})
		return
	}

	dispatcher := h.getDispatcher()
	if dispatcher == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "NOTIFY_ERROR", "message": "通知分发器未初始化"}})
		return
	}

	if err := dispatcher.SendDirect(ctx, channel, target, "ChronoLog 测试通知", "这是一条来自 ChronoLog 的测试推送消息。", baseURL); err != nil {
		msg := err.Error()
		status := http.StatusBadGateway
		if errors.Is(err, scheduler.ErrWebhookTargetBlocked) || strings.Contains(msg, "不能为空") || strings.Contains(msg, "合法") || strings.Contains(msg, "不支持") || strings.Contains(msg, "允许") {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": gin.H{"code": "NOTIFY_FAILED", "message": msg}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"mode":    "remote",
		"channel": channel,
		"message": "测试通知发送成功",
	})
}
