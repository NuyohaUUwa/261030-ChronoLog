package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/config"
	"chronolog/server/internal/llm"
	"chronolog/server/internal/storage"
)

const (
	reviewTemplateWeekly   = "weekly_report"
	reviewTemplateDaily    = "daily_summary"
	reviewTemplatePersonal = "personal_review"

	maxReviewDateSpanDays   = 366
	maxReviewTagRunes       = 80
	maxReviewCustomRunes    = 300
	maxReviewTitleRunes     = 160
	maxReviewContentRunes   = 100000
	maxReviewNotesQuery     = 150
	maxReviewPromptRunes    = 24000
	defaultReviewMaxTokens  = 2500
	defaultReviewTemp       = 0.4
	truncationNoticeReserve = 64
)

type ReviewsHandler struct {
	cfg          *config.Config
	reviewStore  *storage.ReviewStore
	indexMgr     *storage.IndexManager
	accountStore *storage.AccountStore
	llmClient    llm.Client
}

func NewReviewsHandler(
	cfg *config.Config,
	reviewStore *storage.ReviewStore,
	indexMgr *storage.IndexManager,
	accountStore *storage.AccountStore,
	llmClient llm.Client,
) *ReviewsHandler {
	return &ReviewsHandler{
		cfg:          cfg,
		reviewStore:  reviewStore,
		indexMgr:     indexMgr,
		accountStore: accountStore,
		llmClient:    llmClient,
	}
}

type GenerateReviewRequest struct {
	Template     string `json:"template"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	Tag          string `json:"tag"`
	CustomPrompt string `json:"custom_prompt"`
}

type UpdateReviewRequest struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

type RegenerateReviewRequest struct {
	Template     *string `json:"template"`
	CustomPrompt *string `json:"custom_prompt"`
}

func (h *ReviewsHandler) resolveUserLocation(email string) *time.Location {
	fallback := time.Local
	if h.cfg != nil && h.cfg.Location != nil {
		fallback = h.cfg.Location
	}
	if h.accountStore == nil {
		return fallback
	}
	return h.accountStore.LoadUserLocation(email, fallback)
}

func isValidReviewTemplate(tpl string) bool {
	switch tpl {
	case reviewTemplateWeekly, reviewTemplateDaily, reviewTemplatePersonal:
		return true
	default:
		return false
	}
}

func reviewTemplateLabel(tpl string) string {
	switch tpl {
	case reviewTemplateWeekly:
		return "工作周报"
	case reviewTemplateDaily:
		return "每日总结"
	case reviewTemplatePersonal:
		return "个人复盘"
	default:
		return "阶段复盘"
	}
}

func parseStrictDate(raw string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) != 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", trimmed)
	if err != nil || t.Format("2006-01-02") != trimmed {
		return time.Time{}, false
	}
	return t, true
}

func buildReviewTitle(template, startDate, endDate, tag string) string {
	label := reviewTemplateLabel(template)
	datePart := startDate
	if startDate != endDate {
		datePart = startDate + " ~ " + endDate
	}
	title := label + " · " + datePart
	if tag != "" {
		title += " · #" + tag
	}
	return title
}

func filterUnlockedNotes(notes []storage.Note, now time.Time, loc *time.Location) []storage.Note {
	usable := make([]storage.Note, 0, len(notes))
	for i := range notes {
		if storage.IsNoteUnlocked(&notes[i], now, loc) {
			usable = append(usable, notes[i])
		}
	}
	return usable
}

func collectTodoStats(notes []storage.Note, loc *time.Location) (completed []string, pending []string) {
	for _, n := range notes {
		for _, r := range n.Reminders {
			title := strings.TrimSpace(r.Title)
			if title == "" {
				continue
			}
			label := title
			if when := formatReviewReminderSpan(r, loc); when != "" {
				label = fmt.Sprintf("%s (%s)", title, when)
			}
			switch r.Status {
			case "completed":
				completed = append(completed, label)
			case "pending":
				pending = append(pending, label)
			}
		}
	}
	return completed, pending
}

func formatReviewTimestamp(raw string, loc *time.Location) string {
	t, ok := storage.ParseTimestampFlexible(raw, loc)
	if !ok {
		return strings.TrimSpace(raw)
	}
	if loc != nil {
		t = t.In(loc)
	}
	return t.Format("2006-01-02 15:04")
}

func formatReviewReminderSpan(r storage.Reminder, loc *time.Location) string {
	startT, endT, isRange, ok := storage.ResolveReminderSpan(r, loc)
	if !ok {
		return formatReviewTimestamp(r.RemindAt, loc)
	}
	if !isRange {
		return startT.Format("2006-01-02 15:04")
	}
	if startT.Format("2006-01-02") == endT.Format("2006-01-02") {
		return fmt.Sprintf("%s %s~%s", startT.Format("2006-01-02"), startT.Format("15:04"), endT.Format("15:04"))
	}
	return fmt.Sprintf("%s ~ %s", startT.Format("2006-01-02 15:04"), endT.Format("2006-01-02 15:04"))
}

func buildReviewSystemPrompt(template, customPrompt string) string {
	var base string
	switch template {
	case reviewTemplateWeekly:
		base = `你是一位兼具产品策略视野与高效交付力的个人复盘顾问。请基于用户提供的真实笔记与待办素材，输出一份高质量、可直接用于团队同步与自我校准的「工作周报」。
结构与质量要求：
1. 开篇用 ` + "`> 一句话周期定调`" + ` 点明本周最关键的推进或瓶颈。
2. 建议包含以下清晰章节：` + "`## 核心成果与交付`" + `、` + "`## 风险、卡点与根因`" + `、` + "`## 下一步行动清单`" + `。
3. 在 ` + "`## 下一步行动清单`" + ` 中，给出 3-5 条可直接落地的行动项，每条严格使用 Markdown 勾选列表格式 ` + "`- [ ] 动词开头的具体动作（明确交付物或截止节点）`" + `。
4. 严格忠于原始素材，绝不编造未出现的事实、数字或成果；去除空泛套话。
5. 直接输出干净的 Markdown 正文，不要在最外层包裹 ` + "```markdown" + ` 代码块。`
	case reviewTemplateDaily:
		base = `你是一位敏锐、克制的每日收口与效能教练。请基于用户当日的真实笔记与待办素材，整理出一份高密度的「每日总结」。
结构与质量要求：
1. 开篇用 ` + "`> 今日一句话定调`" + ` 概括今日核心进展与状态。
2. 建议包含：` + "`## 今日关键推进与收获`" + `、` + "`## 未竟事项与阻塞诊断`" + `、` + "`## 下一步行动清单`" + `（明确明日最重要的 2-4 件事）。
3. 在 ` + "`## 下一步行动清单`" + ` 中，严格使用 Markdown 任务项 ` + "`- [ ] 具体可执行的明日首要动作`" + `，便于一键转为次日待办。
4. 严格基于原始素材整理，不生搬硬套、不编造未发生的事项，语言自然利落。
5. 直接输出干净的 Markdown 正文，不要在最外层包裹 ` + "```markdown" + ` 代码块。`
	default:
		base = `你是一位顶级个人成长策划师与清醒真诚的思考伙伴。请基于用户在该阶段内的真实笔记、情绪与待办素材，生成一份能真正带来行为改变的「深度个人复盘」。
结构与质量要求：
1. 开篇用 ` + "`> 周期核心洞察`" + ` 点出本阶段最值得保留的杠杆或最需要打破的惯性。
2. 结合 KPT（Keep 保持 / Problem 卡点 / Try 尝试）思路组织章节：` + "`## 关键收获与高光（Keep）`" + `、` + "`## 反复出现的卡点与节奏观察（Problem）`" + `、` + "`## 下一步行动清单（Try）`" + `。
3. 在 ` + "`## 下一步行动清单（Try）`" + ` 中，提炼 3-5 条最小可执行实验（具体、可验证、避免空泛口号），严格使用 ` + "`- [ ] 动词开头的具体行动`" + ` 格式，便于直接转为追踪记事。
4. 严格依据真实素材提出有洞察力的观察，不说教、不空洞、不编造事实。
5. 直接输出干净的 Markdown 正文，不要在最外层包裹 ` + "```markdown" + ` 代码块。`
	}

	if trimmed := strings.TrimSpace(customPrompt); trimmed != "" {
		return base + "\n\n用户补充偏好（请在不违背原始事实的前提下优先满足）：\n" + trimmed
	}
	return base
}

func truncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-1]) + "…"
}

func buildReviewUserPrompt(
	template, startDate, endDate, tag, customPrompt string,
	notes []storage.Note,
	completedTodos, pendingTodos []string,
	loc *time.Location,
) string {
	var buf strings.Builder
	usedRunes := 0
	contentBudget := maxReviewPromptRunes - truncationNoticeReserve

	appendWithinBudget := func(s string) bool {
		rc := utf8.RuneCountInString(s)
		if usedRunes+rc > contentBudget {
			return false
		}
		buf.WriteString(s)
		usedRunes += rc
		return true
	}

	dateDisplay := startDate
	if startDate != endDate {
		dateDisplay = startDate + " ~ " + endDate
	}
	tagDisplay := "全部标签"
	if tag != "" {
		tagDisplay = tag
	}

	header := fmt.Sprintf(
		"复盘模板：%s (%s)\n时间范围：%s\n标签筛选：%s\n统计概览：共 %d 条笔记，已完成待办 %d 项，待处理待办 %d 项\n",
		reviewTemplateLabel(template), template,
		dateDisplay,
		tagDisplay,
		len(notes), len(completedTodos), len(pendingTodos),
	)
	if customPrompt != "" {
		header += "补充要求：" + customPrompt + "\n"
	}
	appendWithinBudget(header)

	if len(completedTodos) > 0 || len(pendingTodos) > 0 {
		appendWithinBudget("\n## 待办清单\n")
		for _, item := range completedTodos {
			if !appendWithinBudget("- [x] " + truncateRunes(item, 180) + "\n") {
				break
			}
		}
		for _, item := range pendingTodos {
			if !appendWithinBudget("- [ ] " + truncateRunes(item, 180) + "\n") {
				break
			}
		}
	}

	appendWithinBudget("\n## 笔记记录（按时间正序）\n")
	truncatedCount := 0
	for i, n := range notes {
		body := strings.TrimSpace(n.PolishedContent)
		if body == "" {
			body = strings.TrimSpace(n.RawContent)
		}
		if body == "" {
			continue
		}

		ts := formatReviewTimestamp(n.CreatedAt, loc)
		var entry strings.Builder
		entry.WriteString("\n### " + ts + "\n")
		if len(n.Tags) > 0 {
			formattedTags := make([]string, 0, len(n.Tags))
			for _, t := range n.Tags {
				if tt := strings.TrimSpace(t); tt != "" {
					formattedTags = append(formattedTags, "#"+tt)
				}
			}
			if len(formattedTags) > 0 {
				entry.WriteString("标签：" + strings.Join(formattedTags, " ") + "\n")
			}
		}
		if m := strings.TrimSpace(n.Mood); m != "" {
			entry.WriteString("情绪：" + m + "\n")
		}
		entry.WriteString(body + "\n")

		entryText := entry.String()
		if !appendWithinBudget(entryText) {
			remainingBudget := contentBudget - usedRunes
			if i == 0 && remainingBudget > 40 {
				buf.WriteString(truncateRunes(entryText, remainingBudget))
				usedRunes = contentBudget
				truncatedCount = len(notes) - 1
			} else {
				truncatedCount = len(notes) - i
			}
			break
		}
	}

	if truncatedCount > 0 {
		notice := fmt.Sprintf("\n\n（注：因素材较多，后续 %d 条笔记已按长度上限截断）", truncatedCount)
		buf.WriteString(truncateRunes(notice, maxReviewPromptRunes-usedRunes))
	}

	return strings.TrimSpace(buf.String())
}

func (h *ReviewsHandler) checkQuotaIfRemote(c *gin.Context, email string, now time.Time) bool {
	if h.accountStore == nil || h.cfg == nil || !strings.EqualFold(strings.TrimSpace(h.cfg.AI.Mode), "remote") {
		return true
	}
	todayStr := now.Format("2006-01-02")
	allowed, _, _, quotaErr := h.accountStore.CheckAndConsumeAIQuota(email, todayStr)
	if quotaErr != nil && !errors.Is(quotaErr, storage.ErrUserNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUOTA_ERROR", "message": "AI 配额校验失败，请稍后重试"}})
		return false
	}
	if quotaErr == nil && !allowed {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"code": "QUOTA_EXCEEDED", "message": "今日 AI 配额已用完，请明日再试"}})
		return false
	}
	return true
}

func (h *ReviewsHandler) generateMarkdownContent(
	c *gin.Context,
	template, startDate, endDate, tag, customPrompt string,
	usableNotes []storage.Note,
	completedTodos, pendingTodos []string,
	userLoc *time.Location,
) (string, bool) {
	systemPrompt := buildReviewSystemPrompt(template, customPrompt)
	userPrompt := buildReviewUserPrompt(template, startDate, endDate, tag, customPrompt, usableNotes, completedTodos, pendingTodos, userLoc)

	timeout := 60 * time.Second
	if h.cfg != nil && h.cfg.AI.TimeoutSeconds > 0 {
		timeout = time.Duration(h.cfg.AI.TimeoutSeconds) * time.Second
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()

	content, err := h.llmClient.GenerateMarkdown(ctx, systemPrompt, userPrompt, defaultReviewTemp, defaultReviewMaxTokens)
	if err != nil {
		log.Printf("[AI 复盘] 生成失败 template=%s notes=%d (内部错误已脱敏)", template, len(usableNotes))
		if errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "context deadline exceeded") {
			c.JSON(http.StatusGatewayTimeout, gin.H{"error": gin.H{"code": "AI_TIMEOUT", "message": "AI 生成复盘超时，请稍后重试"}})
			return "", false
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": gin.H{"code": "AI_GENERATE_FAILED", "message": "AI 生成复盘失败，请稍后重试"}})
		return "", false
	}
	return content, true
}

// GenerateReview 生成并保存一份 AI 复盘/周报
func (h *ReviewsHandler) GenerateReview(c *gin.Context) {
	email := c.GetString("user_email")

	var req GenerateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "请求参数格式错误"}})
		return
	}

	template := strings.TrimSpace(req.Template)
	if !isValidReviewTemplate(template) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "template 必须为 weekly_report、daily_summary 或 personal_review"}})
		return
	}

	startDate := strings.TrimSpace(req.StartDate)
	endDate := strings.TrimSpace(req.EndDate)
	startParsed, okStart := parseStrictDate(startDate)
	endParsed, okEnd := parseStrictDate(endDate)
	if !okStart || !okEnd {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "start_date 与 end_date 必须为合法的 YYYY-MM-DD 日期格式"}})
		return
	}
	if startParsed.After(endParsed) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "start_date 不能晚于 end_date"}})
		return
	}
	spanDays := int(endParsed.Sub(startParsed).Hours()/24) + 1
	if spanDays > maxReviewDateSpanDays {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "复盘时间跨度不能超过 366 天"}})
		return
	}

	tag := strings.TrimSpace(req.Tag)
	if utf8.RuneCountInString(tag) > maxReviewTagRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "tag 长度不能超过 80 个字符"}})
		return
	}

	customPrompt := strings.TrimSpace(req.CustomPrompt)
	if utf8.RuneCountInString(customPrompt) > maxReviewCustomRunes {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "custom_prompt 长度不能超过 300 个字符"}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)

	userIdx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": "获取用户笔记索引失败"}})
		return
	}

	notes, err := userIdx.QueryNotesByDateRange(startDate, endDate, tag, maxReviewNotesQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": "查询时间范围内笔记失败"}})
		return
	}

	// 严格过滤尚未解锁的时光胶囊，严禁将封存内容送入 AI 复盘
	usableNotes := filterUnlockedNotes(notes, now, userLoc)
	if len(usableNotes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "NO_NOTES_IN_RANGE", "message": "所选时间范围和标签下暂无可复盘的笔记"}})
		return
	}

	completedTodos, pendingTodos := collectTodoStats(usableNotes, userLoc)

	if !h.checkQuotaIfRemote(c, email, now) {
		return
	}

	content, ok := h.generateMarkdownContent(c, template, startDate, endDate, tag, customPrompt, usableNotes, completedTodos, pendingTodos, userLoc)
	if !ok {
		return
	}

	savedAt := time.Now().In(userLoc)
	timeStr := savedAt.Format(time.RFC3339Nano)
	review := &storage.Review{
		ReviewFrontMatter: storage.ReviewFrontMatter{
			ID:                 storage.GenerateReviewID(savedAt),
			Title:              buildReviewTitle(template, startDate, endDate, tag),
			Template:           template,
			StartDate:          startDate,
			EndDate:            endDate,
			Tag:                tag,
			CustomPrompt:       customPrompt,
			NoteCount:          len(usableNotes),
			TodoCompletedCount: len(completedTodos),
			TodoPendingCount:   len(pendingTodos),
			CreatedAt:          timeStr,
			UpdatedAt:          timeStr,
		},
		Content: content,
	}

	if err := h.reviewStore.SaveReview(email, review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "保存复盘记录失败"}})
		return
	}

	c.JSON(http.StatusOK, review)
}

// ListReviews 获取当前用户的复盘列表（按创建时间降序）
func (h *ReviewsHandler) ListReviews(c *gin.Context) {
	email := c.GetString("user_email")

	reviews, err := h.reviewStore.ListReviews(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "读取复盘列表失败"}})
		return
	}
	if reviews == nil {
		reviews = []*storage.Review{}
	}

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
		"total":   len(reviews),
	})
}

// GetReview 获取单条复盘详情
func (h *ReviewsHandler) GetReview(c *gin.Context) {
	email := c.GetString("user_email")
	reviewID := c.Param("id")

	if err := storage.ValidateReviewID(reviewID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
		return
	}

	review, err := h.reviewStore.GetReview(email, reviewID)
	if err != nil {
		if errors.Is(err, storage.ErrReviewNotFound) || errors.Is(err, storage.ErrInvalidReviewID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "读取复盘记录失败"}})
		return
	}

	c.JSON(http.StatusOK, review)
}

// UpdateReview 编辑复盘标题或正文内容
func (h *ReviewsHandler) UpdateReview(c *gin.Context) {
	email := c.GetString("user_email")
	reviewID := c.Param("id")

	if err := storage.ValidateReviewID(reviewID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
		return
	}

	var req UpdateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "请求参数格式错误"}})
		return
	}
	if req.Title == nil && req.Content == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "请提供要更新的标题或正文"}})
		return
	}

	var nextTitle *string
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > maxReviewTitleRunes {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "标题不能为空且长度不能超过 160 个字符"}})
			return
		}
		nextTitle = &trimmed
	}

	var nextContent *string
	if req.Content != nil {
		trimmed := strings.TrimSpace(*req.Content)
		if trimmed == "" || utf8.RuneCountInString(trimmed) > maxReviewContentRunes {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "复盘正文不能为空且长度不能超过 100000 个字符"}})
			return
		}
		nextContent = &trimmed
	}

	userLoc := h.resolveUserLocation(email)
	updated, err := h.reviewStore.MutateReviewAtomic(email, reviewID, func(r *storage.Review) error {
		if nextTitle != nil {
			r.Title = *nextTitle
		}
		if nextContent != nil {
			r.Content = *nextContent
		}
		r.UpdatedAt = time.Now().In(userLoc).Format(time.RFC3339Nano)
		return nil
	})
	if err != nil {
		if errors.Is(err, storage.ErrReviewNotFound) || errors.Is(err, storage.ErrInvalidReviewID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "更新复盘记录失败"}})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// DeleteReview 删除单条复盘记录
func (h *ReviewsHandler) DeleteReview(c *gin.Context) {
	email := c.GetString("user_email")
	reviewID := c.Param("id")

	if err := storage.ValidateReviewID(reviewID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
		return
	}

	if err := h.reviewStore.DeleteReview(email, reviewID); err != nil {
		if errors.Is(err, storage.ErrReviewNotFound) || errors.Is(err, storage.ErrInvalidReviewID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "删除复盘记录失败"}})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
		"id":     reviewID,
	})
}

// RegenerateReview 基于原时间范围与标签（可切换模板或补充要求）重新生成复盘内容并原地更新
func (h *ReviewsHandler) RegenerateReview(c *gin.Context) {
	email := c.GetString("user_email")
	reviewID := c.Param("id")

	if err := storage.ValidateReviewID(reviewID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
		return
	}

	existing, err := h.reviewStore.GetReview(email, reviewID)
	if err != nil {
		if errors.Is(err, storage.ErrReviewNotFound) || errors.Is(err, storage.ErrInvalidReviewID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "读取复盘记录失败"}})
		return
	}

	var req RegenerateReviewRequest
	if c.Request.Body != nil {
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "请求参数格式错误"}})
			return
		}
	}

	template := existing.Template
	if req.Template != nil {
		candidate := strings.TrimSpace(*req.Template)
		if candidate != "" {
			if !isValidReviewTemplate(candidate) {
				c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "template 必须为 weekly_report、daily_summary 或 personal_review"}})
				return
			}
			template = candidate
		}
	}
	if !isValidReviewTemplate(template) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "复盘模板无效"}})
		return
	}

	customPrompt := existing.CustomPrompt
	if req.CustomPrompt != nil {
		candidate := strings.TrimSpace(*req.CustomPrompt)
		if utf8.RuneCountInString(candidate) > maxReviewCustomRunes {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "custom_prompt 长度不能超过 300 个字符"}})
			return
		}
		customPrompt = candidate
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)

	userIdx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": "获取用户笔记索引失败"}})
		return
	}

	notes, err := userIdx.QueryNotesByDateRange(existing.StartDate, existing.EndDate, existing.Tag, maxReviewNotesQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": "查询时间范围内笔记失败"}})
		return
	}

	usableNotes := filterUnlockedNotes(notes, now, userLoc)
	if len(usableNotes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "NO_NOTES_IN_RANGE", "message": "所选时间范围和标签下暂无可复盘的笔记"}})
		return
	}

	completedTodos, pendingTodos := collectTodoStats(usableNotes, userLoc)

	if !h.checkQuotaIfRemote(c, email, now) {
		return
	}

	content, ok := h.generateMarkdownContent(c, template, existing.StartDate, existing.EndDate, existing.Tag, customPrompt, usableNotes, completedTodos, pendingTodos, userLoc)
	if !ok {
		return
	}

	templateChanged := template != existing.Template
	updated, err := h.reviewStore.MutateReviewAtomic(email, reviewID, func(r *storage.Review) error {
		if templateChanged {
			r.Title = buildReviewTitle(template, r.StartDate, r.EndDate, r.Tag)
		}
		r.Template = template
		r.CustomPrompt = customPrompt
		r.NoteCount = len(usableNotes)
		r.TodoCompletedCount = len(completedTodos)
		r.TodoPendingCount = len(pendingTodos)
		r.Content = content
		r.UpdatedAt = time.Now().In(userLoc).Format(time.RFC3339Nano)
		return nil
	})
	if err != nil {
		if errors.Is(err, storage.ErrReviewNotFound) || errors.Is(err, storage.ErrInvalidReviewID) {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "复盘记录不存在"}})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "STORAGE_ERROR", "message": "保存重新生成的复盘失败"}})
		return
	}

	c.JSON(http.StatusOK, updated)
}
