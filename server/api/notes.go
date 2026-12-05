package api

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/config"
	"chronolog/server/internal/llm"
	"chronolog/server/internal/prompt"
	"chronolog/server/internal/storage"
)

var clientRequestIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]+$`)

type NotesHandler struct {
	cfg          *config.Config
	mdStore      *storage.MarkdownStore
	indexMgr     *storage.IndexManager
	accountStore *storage.AccountStore
	llmClient    llm.Client
	promptMgr    *prompt.PromptManager
	createLocks  sync.Map // normalized email -> *sync.Mutex
}

func (h *NotesHandler) getCreateLock(email string) *sync.Mutex {
	key := strings.ToLower(strings.TrimSpace(email))
	val, _ := h.createLocks.LoadOrStore(key, &sync.Mutex{})
	return val.(*sync.Mutex)
}

func NewNotesHandler(
	cfg *config.Config,
	mdStore *storage.MarkdownStore,
	indexMgr *storage.IndexManager,
	accountStore *storage.AccountStore,
	llmClient llm.Client,
	promptMgr *prompt.PromptManager,
) *NotesHandler {
	return &NotesHandler{
		cfg:          cfg,
		mdStore:      mdStore,
		indexMgr:     indexMgr,
		accountStore: accountStore,
		llmClient:    llmClient,
		promptMgr:    promptMgr,
	}
}

type CreateNoteRequest struct {
	RawContent      string             `json:"raw_content" binding:"required"`
	UnlockAt        string             `json:"unlock_at,omitempty"`
	Mood            string             `json:"mood,omitempty"`
	ClientRequestID string             `json:"client_request_id,omitempty"`
	Tags            []string           `json:"tags,omitempty"`
	Reminders       []storage.Reminder `json:"reminders,omitempty"`
}

type UpdateNoteRequest struct {
	PolishedContent *string             `json:"polished_content"`
	Tags            *[]string           `json:"tags"`
	Reminders       *[]storage.Reminder `json:"reminders"`
	UnlockAt        *string             `json:"unlock_at"`
	Mood            *string             `json:"mood"`
	UpdatedAt       string              `json:"updated_at"` // 修订版本校验
}

func (h *NotesHandler) resolveUserLocation(email string) *time.Location {
	fallback := h.cfg.Location
	if fallback == nil {
		fallback = time.Local
	}
	if h.accountStore == nil {
		return fallback
	}
	return h.accountStore.LoadUserLocation(email, fallback)
}

func normalizeUnlockAt(raw string, loc *time.Location) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if _, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return trimmed, nil
	}
	if parsed, ok := storage.ParseTimestampFlexible(trimmed, loc); ok {
		return parsed.In(loc).Format(time.RFC3339), nil
	}
	return "", errors.New("unlock_at 时间格式无效，请使用 RFC3339 或 YYYY-MM-DD 格式")
}

type validationError struct {
	message string
}

func (e validationError) Error() string {
	return e.message
}

const (
	maxRemindersPerNote = 20
	maxTagsPerNote      = 32
	maxTagRunes         = 80
)

func normalizeNoteTags(rawTags []string) ([]string, error) {
	if len(rawTags) == 0 {
		return []string{}, nil
	}
	seen := make(map[string]struct{}, len(rawTags))
	out := make([]string, 0, len(rawTags))
	for _, raw := range rawTags {
		cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "#"))
		if cleaned == "" {
			continue
		}
		if utf8.RuneCountInString(cleaned) > maxTagRunes {
			return nil, validationError{message: fmt.Sprintf("单个标签长度不能超过 %d 个字符", maxTagRunes)}
		}
		if _, dup := seen[cleaned]; dup {
			continue
		}
		seen[cleaned] = struct{}{}
		out = append(out, cleaned)
		if len(out) > maxTagsPerNote {
			return nil, validationError{message: fmt.Sprintf("单条笔记最多支持 %d 个标签", maxTagsPerNote)}
		}
	}
	return out, nil
}

func normalizeReminderTimestamp(raw string, loc *time.Location) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", validationError{message: "提醒时间不能为空"}
	}
	if loc == nil {
		loc = time.Local
	}
	if parsed, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return parsed.In(loc).Format(time.RFC3339), nil
	}
	if parsed, ok := storage.ParseTimestampFlexible(trimmed, loc); ok {
		return parsed.In(loc).Format(time.RFC3339), nil
	}
	return "", validationError{message: "提醒时间格式无效，请使用 RFC3339 或 YYYY-MM-DDTHH:mm 格式"}
}

func isValidNotificationStatus(status string) bool {
	return status == "pending" || status == "sent" || status == "failed"
}

func normalizeUpdateReminders(reminders []storage.Reminder, existing []storage.Reminder, loc *time.Location) ([]storage.Reminder, error) {
	if len(reminders) > maxRemindersPerNote {
		return nil, validationError{message: fmt.Sprintf("单条笔记最多支持 %d 条提醒待办", maxRemindersPerNote)}
	}
	if loc == nil {
		loc = time.Local
	}

	existingByID := make(map[string]storage.Reminder, len(existing))
	for _, ex := range existing {
		if id := strings.TrimSpace(ex.ID); id != "" {
			existingByID[id] = ex
		}
	}

	normalized := make([]storage.Reminder, 0, len(reminders))
	seenIDs := make(map[string]struct{}, len(reminders))

	for _, r := range reminders {
		title := strings.TrimSpace(r.Title)
		if title == "" {
			return nil, validationError{message: "提醒标题不能为空"}
		}
		if utf8.RuneCountInString(title) > 120 {
			return nil, validationError{message: "提醒标题长度不能超过 120 个字符"}
		}

		startAt := ""
		if strings.TrimSpace(r.StartAt) != "" {
			parsedStart, err := normalizeReminderTimestamp(r.StartAt, loc)
			if err != nil {
				return nil, validationError{message: "开始时间格式无效，请使用 RFC3339 或 YYYY-MM-DDTHH:mm 格式"}
			}
			startAt = parsedStart
		}

		remindAtRaw := strings.TrimSpace(r.RemindAt)
		if remindAtRaw == "" && startAt != "" {
			remindAtRaw = startAt
		}
		remindAt, err := normalizeReminderTimestamp(remindAtRaw, loc)
		if err != nil {
			return nil, err
		}

		endAt := ""
		if strings.TrimSpace(r.EndAt) != "" {
			parsedEnd, err := normalizeReminderTimestamp(r.EndAt, loc)
			if err != nil {
				return nil, validationError{message: "结束时间格式无效，请使用 RFC3339 或 YYYY-MM-DDTHH:mm 格式"}
			}
			if startAt == "" {
				startAt = remindAt
			}
			st, errStart := time.Parse(time.RFC3339, startAt)
			et, errEnd := time.Parse(time.RFC3339, parsedEnd)
			if errStart != nil || errEnd != nil {
				return nil, validationError{message: "起止时间格式无效"}
			}
			if et.Before(st) {
				return nil, validationError{message: "结束时间不能早于开始时间"}
			}
			if et.After(st) {
				endAt = parsedEnd
			}
		}

		status := strings.ToLower(strings.TrimSpace(r.Status))
		if status == "" {
			status = "pending"
		}
		switch status {
		case "pending", "completed", "cancelled":
		default:
			return nil, validationError{message: fmt.Sprintf("不支持的待办状态: %s", r.Status)}
		}

		reason := strings.TrimSpace(r.Reason)
		if utf8.RuneCountInString(reason) > 200 {
			return nil, validationError{message: "提醒备注长度不能超过 200 个字符"}
		}

		id := strings.TrimSpace(r.ID)
		isNew := false
		var matched storage.Reminder
		if id == "" {
			id = storage.GenerateReminderID()
			isNew = true
		} else {
			if _, dup := seenIDs[id]; dup {
				return nil, validationError{message: fmt.Sprintf("提醒 ID 重复: %s", id)}
			}
			ex, ok := existingByID[id]
			if !ok {
				isNew = true
			} else {
				matched = ex
			}
		}
		seenIDs[id] = struct{}{}

		var notifStatus string
		var notifRetries int

		if isNew {
			notifStatus = "pending"
			notifRetries = 0
		} else {
			exRemindAt := strings.TrimSpace(matched.RemindAt)
			if normExTime, err := normalizeReminderTimestamp(exRemindAt, loc); err == nil {
				exRemindAt = normExTime
			}
			remindAtUnchanged := exRemindAt == remindAt

			if !remindAtUnchanged && status == "pending" {
				notifStatus = "pending"
				notifRetries = 0
			} else {
				notifStatus = strings.TrimSpace(matched.NotificationStatus)
				notifRetries = matched.NotificationRetries
				if !isValidNotificationStatus(notifStatus) {
					notifStatus = "pending"
					notifRetries = 0
				}
			}
		}

		normalized = append(normalized, storage.Reminder{
			ID:                  id,
			Title:               title,
			RemindAt:            remindAt,
			StartAt:             startAt,
			EndAt:               endAt,
			Status:              status,
			NotificationStatus:  notifStatus,
			NotificationRetries: notifRetries,
			Reason:              reason,
		})
	}

	return normalized, nil
}

func normalizeMood(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > 64 {
		return "", errors.New("mood 长度不能超过 64 个字符")
	}
	return trimmed, nil
}

// CreateNote 创建随手记（毫秒级落盘原稿，保持原汁原味首尾空白不被丢弃）
func (h *NotesHandler) CreateNote(c *gin.Context) {
	email := c.GetString("user_email")
	var req CreateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "随笔原稿不能为空"}})
		return
	}

	// 仅使用 TrimSpace 判断是否全为空白，保存时严格保留用户输入的原始字符串（包含首尾空格与换行）
	if strings.TrimSpace(req.RawContent) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "随笔原稿不能为空"}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	unlockAt, err := normalizeUnlockAt(req.UnlockAt, userLoc)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
		return
	}
	mood, err := normalizeMood(req.Mood)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
		return
	}

	clientReqID := req.ClientRequestID
	if clientReqID != "" {
		if len(clientReqID) > 128 || !clientRequestIDRegex.MatchString(clientReqID) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "client_request_id 格式不合法"}})
			return
		}
	}

	// 按用户邮箱加锁保护“查重 -> 落盘 -> 建索引”原子段，确保跨账号互不阻塞
	mu := h.getCreateLock(email)
	mu.Lock()
	locked := true
	defer func() {
		if locked {
			mu.Unlock()
		}
	}()

	idx, idxErr := h.indexMgr.GetUserIndex(email)
	if clientReqID != "" && idxErr == nil {
		existing, findErr := idx.FindNoteByClientRequestID(clientReqID)
		if findErr == nil && existing != nil {
			locked = false
			mu.Unlock()
			c.JSON(http.StatusOK, gin.H{
				"id":           existing.ID,
				"status":       existing.ProcessingStatus,
				"deduplicated": true,
			})
			return
		}
		if findErr != nil && !errors.Is(findErr, storage.ErrNoteNotFound) {
			locked = false
			mu.Unlock()
			c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": "检索幂等记录失败"}})
			return
		}
	}

	initialTags, tagErr := normalizeNoteTags(req.Tags)
	if tagErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": tagErr.Error()}})
		return
	}

	var initialReminders []storage.Reminder
	if len(req.Reminders) > 0 {
		var remErr error
		initialReminders, remErr = normalizeUpdateReminders(req.Reminders, nil, userLoc)
		if remErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": remErr.Error()}})
			return
		}
	}

	// 1. 毫秒级保存权威原稿至 Markdown 文件（若附带排期提醒则直接写入 ready 状态，防止异步 AI 覆写排期）
	var note *storage.Note
	if len(initialReminders) > 0 {
		note, err = h.mdStore.SaveNoteInitial(email, req.RawContent, unlockAt, mood, clientReqID, initialTags, initialReminders, userLoc)
	} else {
		note, err = h.mdStore.SaveNoteRawWithTags(email, req.RawContent, unlockAt, mood, clientReqID, initialTags, userLoc)
	}
	if err != nil {
		locked = false
		mu.Unlock()
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "保存笔记原稿失败: " + err.Error()}})
		return
	}

	// 2. 同步写入 SQLite 检索元数据，确保创建后立即被查询到与幂等查重可见
	if idxErr == nil {
		if indexErr := idx.IndexNote(note, userLoc); indexErr != nil {
			log.Printf("[索引警告] 初始创建笔记索引写入失败: %v", indexErr)
		}
	}

	locked = false
	mu.Unlock()

	// 3. 异步启动 AI 处理流水线（仅非用户排期创建时运行）
	if len(initialReminders) == 0 {
		go h.ProcessNoteAsync(email, note.ID, note.CurrentTaskID)
	}

	// 4. 返回 HTTP 202 Accepted
	c.JSON(http.StatusAccepted, gin.H{
		"id":     note.ID,
		"status": note.ProcessingStatus,
	})
}

// ProcessNoteAsync 执行异步 AI 润色与结构化抽取流水线（防并发覆盖与旧任务竞态）
func (h *NotesHandler) ProcessNoteAsync(email, noteID, taskID string) {
	note, err := h.mdStore.ReadNote(email, noteID)
	if err != nil {
		log.Printf("[AI 流水线] 读取笔记失败 %s: %v", noteID, err)
		return
	}

	if taskID != "" && note.CurrentTaskID != "" && note.CurrentTaskID != taskID {
		log.Printf("[AI 流水线] 任务 %s 已被新任务替代，放弃处理", taskID)
		return
	}

	userLoc := h.resolveUserLocation(email)
	if h.accountStore != nil {
		todayStr := time.Now().In(userLoc).Format("2006-01-02")
		allowed, _, _, quotaErr := h.accountStore.CheckAndConsumeAIQuota(email, todayStr)
		if quotaErr != nil && !errors.Is(quotaErr, storage.ErrUserNotFound) {
			log.Printf("[AI 流水线] 配额校验失败 %s: %v", noteID, quotaErr)
			h.markNoteFailed(email, noteID, taskID, "AI 配额校验失败，原稿已安全保存，请稍后重试")
			return
		}
		if quotaErr == nil && !allowed {
			h.markNoteFailed(email, noteID, taskID, "今日 AI 润色配额已用完，原稿已安全保存，可明日重试或直接手动编辑")
			return
		}
	}

	initialRevision := note.Revision

	// 提取用户现有常用标签以作为上下文 Few-Shot 参考
	var userTagNames []string
	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		tags, _ := idx.GetUserTags()
		for _, t := range tags {
			userTagNames = append(userTagNames, t.Tag)
		}
	}

	// 锚定基准时间戳（使用笔记创建时的精准时间戳，防止相对时间漂移）
	refTime, err := time.Parse(time.RFC3339, note.CreatedAt)
	if err != nil {
		refTime = time.Now().In(userLoc)
	} else {
		refTime = refTime.In(userLoc)
	}

	payload, err := h.promptMgr.BuildPayload(note.RawContent, refTime, userTagNames)
	if err != nil {
		log.Printf("[AI 流水线] 渲染提示词失败 %s: %v", noteID, err)
		h.markNoteFailed(email, noteID, taskID, "渲染提示词失败")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(h.cfg.AI.TimeoutSeconds)*time.Second)
	defer cancel()

	result, err := h.llmClient.ProcessNote(ctx, payload)
	if err != nil {
		log.Printf("[AI 流水线] 大模型调用失败 %s (内部错误已脱敏)", noteID)
		safeReason := "大模型服务处理失败，请稍后重试"
		if strings.Contains(err.Error(), "context deadline exceeded") {
			safeReason = "大模型调用超时，请稍后重试"
		} else if strings.Contains(err.Error(), "合法 JSON") || strings.Contains(err.Error(), "响应缺少") || strings.Contains(err.Error(), "空响应") {
			safeReason = "大模型响应格式解析异常，请稍后重试"
		}
		h.markNoteFailed(email, noteID, taskID, safeReason)
		return
	}

	// 使用独占锁 MutateNoteAtomic 进行原子写回，核对任务与版本防并发覆盖
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(currentNote *storage.Note) error {
		// 校验任务 ID：若已被用户发起的重试等新任务替代，直接放弃写回
		if taskID != "" && currentNote.CurrentTaskID != taskID {
			return errors.New("任务已被新任务替代")
		}

		currentNote.ProcessingStatus = "ready"
		currentNote.FailureReason = ""

		// 如果用户在处理期间从未手动编辑（未修改正文、未调整/清空标签与待办）
		if !currentNote.UserEdited && currentNote.Revision == initialRevision {
			currentNote.PolishedContent = result.PolishedContent
			if len(currentNote.Tags) > 0 {
				combined := make([]string, 0, len(currentNote.Tags)+len(result.Tags))
				combined = append(combined, currentNote.Tags...)
				combined = append(combined, result.Tags...)
				if mergedTags, mergeErr := normalizeNoteTags(combined); mergeErr == nil {
					currentNote.Tags = mergedTags
				}
			} else {
				currentNote.Tags = result.Tags
			}
			currentNote.Reminders = result.Reminders
		}
		return nil
	}, userLoc)

	if err != nil {
		log.Printf("[AI 流水线] 原子写入笔记跳过/失败 %s: %v", noteID, err)
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.IndexNote(updatedNote, userLoc)
	}
}

func (h *NotesHandler) markNoteFailed(email, noteID, taskID, reason string) {
	userLoc := h.resolveUserLocation(email)
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(currentNote *storage.Note) error {
		if taskID != "" && currentNote.CurrentTaskID != taskID {
			return errors.New("任务已被新任务替代")
		}
		currentNote.ProcessingStatus = "failed"
		currentNote.FailureReason = reason
		return nil
	}, userLoc)

	if err == nil {
		if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
			_ = idx.IndexNote(updatedNote, userLoc)
		}
	}
}

// ListNotes 多维查询笔记列表（支持日期、标签、全文检索）
func (h *NotesHandler) ListNotes(c *gin.Context) {
	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	filter := storage.NoteFilter{
		Date:    c.Query("date"),
		Tag:     c.Query("tag"),
		Keyword: c.Query("keyword"),
		Page:    page,
		Limit:   limit,
	}

	notes, total, err := idx.QueryNotes(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": notes,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetNote 获取单条笔记详情（严格校验 ID 隔离防目录穿越）
func (h *NotesHandler) GetNote(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	note, err := h.mdStore.ReadNote(email, noteID)
	if err != nil {
		if errors.Is(err, storage.ErrNoteNotFound) || errors.Is(err, storage.ErrInvalidNoteID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, note)
}

// UpdateNote 更新笔记内容或标签（原子锁中进行版本冲突校验）
func (h *NotesHandler) UpdateNote(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	var req UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "参数错误"}})
		return
	}

	var nextUnlockAt *string
	if req.UnlockAt != nil {
		normalized, err := normalizeUnlockAt(*req.UnlockAt, h.resolveUserLocation(email))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
			return
		}
		nextUnlockAt = &normalized
	}
	var nextMood *string
	if req.Mood != nil {
		normalized, err := normalizeMood(*req.Mood)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": err.Error()}})
			return
		}
		nextMood = &normalized
	}

	userLoc := h.resolveUserLocation(email)
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(note *storage.Note) error {
		// 版本冲突检查（在同个互斥锁保护下执行）
		if req.UpdatedAt != "" && note.UpdatedAt != req.UpdatedAt {
			return storage.ErrRevisionConflict
		}

		var normalizedReminders []storage.Reminder
		if req.Reminders != nil {
			var err error
			normalizedReminders, err = normalizeUpdateReminders(*req.Reminders, note.Reminders, userLoc)
			if err != nil {
				return err
			}
		}

		note.UserEdited = true
		if req.PolishedContent != nil {
			note.PolishedContent = *req.PolishedContent
		}
		if req.Tags != nil {
			note.Tags = *req.Tags
		}
		if req.Reminders != nil {
			note.Reminders = normalizedReminders
		}
		if nextUnlockAt != nil {
			note.UnlockAt = *nextUnlockAt
		}
		if nextMood != nil {
			note.Mood = *nextMood
		}
		return nil
	}, userLoc)

	if err != nil {
		var vErr validationError
		if errors.As(err, &vErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": vErr.Error()}})
			return
		}
		if errors.Is(err, storage.ErrRevisionConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": "REVISION_CONFLICT", "message": "笔记已被修改，请刷新后重试"}})
			return
		}
		if errors.Is(err, storage.ErrNoteNotFound) || errors.Is(err, storage.ErrInvalidNoteID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": err.Error()}})
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.IndexNote(updatedNote, userLoc)
	}

	c.JSON(http.StatusOK, updatedNote)
}

// DeleteNote 删除笔记
func (h *NotesHandler) DeleteNote(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	if err := h.mdStore.DeleteNote(email, noteID); err != nil {
		if errors.Is(err, storage.ErrNoteNotFound) || errors.Is(err, storage.ErrInvalidNoteID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": err.Error()}})
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.DeleteNoteIndex(noteID)
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功", "id": noteID})
}

// RetryNoteAI 重试失败的 AI 润色
func (h *NotesHandler) RetryNoteAI(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	newTaskID := storage.GenerateTaskID()
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(note *storage.Note) error {
		if note.ProcessingStatus == "processing" {
			return errors.New("任务已在处理中")
		}
		note.ProcessingStatus = "processing"
		note.FailureReason = ""
		note.CurrentTaskID = newTaskID
		return nil
	}, userLoc)

	if err != nil {
		if err.Error() == "任务已在处理中" {
			c.JSON(http.StatusConflict, gin.H{"error": gin.H{"code": "TASK_RUNNING", "message": "该笔记已在处理中，请稍候"}})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.IndexNote(updatedNote, userLoc)
	}

	go h.ProcessNoteAsync(email, noteID, newTaskID)

	c.JSON(http.StatusAccepted, gin.H{
		"id":     noteID,
		"status": "processing",
	})
}

// CompleteReminder 标记单条待办已完成
func (h *NotesHandler) CompleteReminder(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")
	remID := c.Param("rem_id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	var updatedReminders []storage.Reminder
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(note *storage.Note) error {
		found := false
		for i := range note.Reminders {
			if note.Reminders[i].ID == remID {
				note.Reminders[i].Status = "completed"
				found = true
				break
			}
		}
		if !found {
			return errors.New("REMINDER_NOT_FOUND")
		}
		updatedReminders = note.Reminders
		note.UserEdited = true
		return nil
	}, userLoc)

	if err != nil {
		if err.Error() == "REMINDER_NOT_FOUND" {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "REMINDER_NOT_FOUND", "message": "待办提醒项不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": err.Error()}})
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.IndexNote(updatedNote, userLoc)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "待办已标记完成",
		"note_id":    noteID,
		"rem_id":     remID,
		"updated_at": updatedNote.UpdatedAt,
		"reminders":  updatedReminders,
	})
}

// CancelReminder 取消单条待办提醒
func (h *NotesHandler) CancelReminder(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")
	remID := c.Param("rem_id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	var updatedReminders []storage.Reminder
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(note *storage.Note) error {
		found := false
		for i := range note.Reminders {
			if note.Reminders[i].ID == remID {
				note.Reminders[i].Status = "cancelled"
				found = true
				break
			}
		}
		if !found {
			return errors.New("REMINDER_NOT_FOUND")
		}
		updatedReminders = note.Reminders
		note.UserEdited = true
		return nil
	}, userLoc)

	if err != nil {
		if err.Error() == "REMINDER_NOT_FOUND" {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "REMINDER_NOT_FOUND", "message": "待办提醒项不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": err.Error()}})
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.IndexNote(updatedNote, userLoc)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "待办已取消",
		"note_id":    noteID,
		"rem_id":     remID,
		"updated_at": updatedNote.UpdatedAt,
		"reminders":  updatedReminders,
	})
}

// ReopenReminder 将已完成或已取消的待办提醒重置为未完成 (pending)
func (h *NotesHandler) ReopenReminder(c *gin.Context) {
	email := c.GetString("user_email")
	noteID := c.Param("id")
	remID := c.Param("rem_id")

	if err := storage.ValidateNoteID(noteID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "笔记不存在"}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)
	var updatedReminders []storage.Reminder
	updatedNote, err := h.mdStore.MutateNoteAtomic(email, noteID, func(note *storage.Note) error {
		found := false
		for i := range note.Reminders {
			if note.Reminders[i].ID == remID {
				note.Reminders[i].Status = "pending"
				// 判断提醒时间：未来时间恢复通知，已过期则静默不重推防骚扰
				if parsedTime, err := time.Parse(time.RFC3339, note.Reminders[i].RemindAt); err == nil {
					if parsedTime.After(now) {
						note.Reminders[i].NotificationStatus = "pending"
						note.Reminders[i].NotificationRetries = 0
					}
				}
				found = true
				break
			}
		}
		if !found {
			return errors.New("REMINDER_NOT_FOUND")
		}
		updatedReminders = note.Reminders
		note.UserEdited = true
		return nil
	}, userLoc)

	if err != nil {
		if err.Error() == "REMINDER_NOT_FOUND" {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "REMINDER_NOT_FOUND", "message": "待办提醒项不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": err.Error()}})
		return
	}

	if idx, err := h.indexMgr.GetUserIndex(email); err == nil {
		_ = idx.IndexNote(updatedNote, userLoc)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "待办已重置为未完成",
		"note_id":    noteID,
		"rem_id":     remID,
		"updated_at": updatedNote.UpdatedAt,
		"reminders":  updatedReminders,
	})
}

// GetSerendipity 随机抽取一条当前用户已解锁的历史笔记并附带回顾引导语
func (h *NotesHandler) GetSerendipity(c *gin.Context) {
	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	allNotes, err := idx.ListAllMetaNotes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)

	unlocked := make([]*storage.Note, 0, len(allNotes))
	for _, n := range allNotes {
		if storage.IsNoteUnlocked(n, now, userLoc) {
			unlocked = append(unlocked, n)
		}
	}

	if len(unlocked) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"note":        nil,
			"days_ago":    0,
			"prompt_hint": "",
		})
		return
	}

	pickedIdx := 0
	if len(unlocked) > 1 {
		if nRand, randErr := rand.Int(rand.Reader, big.NewInt(int64(len(unlocked)))); randErr == nil {
			pickedIdx = int(nRand.Int64())
		}
	}
	chosen := unlocked[pickedIdx]

	daysAgo := 0
	if createdAt, err := time.Parse(time.RFC3339, chosen.CreatedAt); err == nil {
		cLoc := createdAt.In(userLoc)
		nowDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		createdDay := time.Date(cLoc.Year(), cLoc.Month(), cLoc.Day(), 0, 0, 0, 0, time.UTC)
		diff := int(nowDay.Sub(createdDay).Hours() / 24)
		if diff > 0 {
			daysAgo = diff
		}
	}

	hint := buildSerendipityHint(chosen, daysAgo)
	c.JSON(http.StatusOK, gin.H{
		"note":        chosen,
		"days_ago":    daysAgo,
		"prompt_hint": hint,
	})
}

func buildSerendipityHint(note *storage.Note, daysAgo int) string {
	if note != nil && strings.TrimSpace(note.UnlockAt) != "" {
		return fmt.Sprintf("这是一枚已开启的时光胶囊，封存于 %d 天前，看看当时的自己留下了什么", daysAgo)
	}
	switch {
	case daysAgo == 0:
		return "今天刚刚记下的灵感，趁热打铁再回味一下？"
	case daysAgo == 1:
		return "昨天留下的思考片段，今天看有新的进展吗？"
	case daysAgo < 7:
		return fmt.Sprintf("%d 天前的随手记，还记得当时的心境吗？", daysAgo)
	case daysAgo < 30:
		return fmt.Sprintf("%d 天前的记忆回响，那件事现在推进得怎么样了？", daysAgo)
	default:
		return fmt.Sprintf("穿越 %d 天的旧日来信，重温那天的记录吧", daysAgo)
	}
}
