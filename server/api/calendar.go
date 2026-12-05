package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"chronolog/server/internal/config"
	"chronolog/server/internal/storage"
)

type CalendarHandler struct {
	cfg          *config.Config
	indexMgr     *storage.IndexManager
	accountStore *storage.AccountStore
}

func NewCalendarHandler(cfg *config.Config, indexMgr *storage.IndexManager, accountStore *storage.AccountStore) *CalendarHandler {
	return &CalendarHandler{
		cfg:          cfg,
		indexMgr:     indexMgr,
		accountStore: accountStore,
	}
}

func (h *CalendarHandler) resolveUserLocation(email string) *time.Location {
	fallback := h.cfg.Location
	if fallback == nil {
		fallback = time.Local
	}
	if h.accountStore == nil {
		return fallback
	}
	return h.accountStore.LoadUserLocation(email, fallback)
}

// GetSummary 获取双模日历月度摘要（历史活跃打卡日与未来提醒日）
func (h *CalendarHandler) GetSummary(c *gin.Context) {
	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)
	year, _ := strconv.Atoi(c.DefaultQuery("year", strconv.Itoa(now.Year())))
	month, _ := strconv.Atoi(c.DefaultQuery("month", strconv.Itoa(int(now.Month()))))

	if month < 1 || month > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "月份必须在 1-12 之间"}})
		return
	}

	summary, err := idx.GetCalendarSummary(year, month, userLoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// GetHeatmap 获取指定年份的每日记事与待办热力图统计
func (h *CalendarHandler) GetHeatmap(c *gin.Context) {
	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)
	yearStr := c.DefaultQuery("year", strconv.Itoa(now.Year()))
	year, err := strconv.Atoi(yearStr)
	if err != nil || year < 1970 || year > 2100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "year 必须为 1970-2100 之间的年份"}})
		return
	}

	heatmap, err := idx.GetHeatmap(year, userLoc, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, heatmap)
}

// GetInsights 获取当前用户的全景记事统计洞察与成就徽章
func (h *CalendarHandler) GetInsights(c *gin.Context) {
	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	insights, err := idx.GetInsights(userLoc, time.Now().In(userLoc))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, insights)
}

// GetTags 获取当前用户的所有常用标签库及引用频次
func (h *CalendarHandler) GetTags(c *gin.Context) {
	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	tags, err := idx.GetUserTags()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tags": tags})
}

func parseBoundedIntQuery(c *gin.Context, key string, defaultVal, minVal, maxVal int) (int, bool) {
	raw, exists := c.GetQuery(key)
	if !exists {
		return defaultVal, true
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return defaultVal, true
	}
	val, err := strconv.Atoi(trimmed)
	if err != nil || val < minVal || val > maxVal {
		return 0, false
	}
	return val, true
}

// GetOverview 获取首页所需的过去已记录概览与未来待办清单
func (h *CalendarHandler) GetOverview(c *gin.Context) {
	recentDays, ok := parseBoundedIntQuery(c, "recent_days", 7, 1, 30)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "recent_days 必须为 1-30 之间的整数"}})
		return
	}
	recentLimit, ok := parseBoundedIntQuery(c, "recent_limit", 8, 1, 20)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "recent_limit 必须为 1-20 之间的整数"}})
		return
	}
	upcomingLimit, ok := parseBoundedIntQuery(c, "upcoming_limit", 20, 1, 50)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "upcoming_limit 必须为 1-50 之间的整数"}})
		return
	}

	email := c.GetString("user_email")
	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)
	overview, err := idx.GetCalendarOverview(recentDays, recentLimit, upcomingLimit, now, userLoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, overview)
}

// GetAnalytics 获取指定日期区间内的按日期多维统计分析
func (h *CalendarHandler) GetAnalytics(c *gin.Context) {
	email := c.GetString("user_email")
	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)
	todayUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	endDateStr := strings.TrimSpace(c.Query("end_date"))
	var endUTC time.Time
	if endDateStr == "" {
		endUTC = todayUTC
		endDateStr = endUTC.Format("2006-01-02")
	} else {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil || parsed.Format("2006-01-02") != endDateStr {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "end_date 格式必须为 YYYY-MM-DD"}})
			return
		}
		endUTC = parsed
	}

	startDateStr := strings.TrimSpace(c.Query("start_date"))
	var startUTC time.Time
	if startDateStr == "" {
		startUTC = endUTC.AddDate(0, 0, -29)
		startDateStr = startUTC.Format("2006-01-02")
	} else {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil || parsed.Format("2006-01-02") != startDateStr {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "start_date 格式必须为 YYYY-MM-DD"}})
			return
		}
		startUTC = parsed
	}

	if startUTC.After(endUTC) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "start_date 不能晚于 end_date"}})
		return
	}
	spanDays := int(endUTC.Sub(startUTC).Hours()/24) + 1
	if spanDays > 366 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "日期区间跨度不能超过 366 天"}})
		return
	}

	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	analytics, err := idx.GetDateAnalytics(startDateStr, endDateStr, now, userLoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, analytics)
}

// GetEvents 获取大日历区间内的全部记事与跨天/时间段待办事件
func (h *CalendarHandler) GetEvents(c *gin.Context) {
	email := c.GetString("user_email")
	userLoc := h.resolveUserLocation(email)
	now := time.Now().In(userLoc)

	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, -1)

	startDateStr := strings.TrimSpace(c.Query("start_date"))
	var startUTC time.Time
	if startDateStr == "" {
		startUTC = monthStart
		startDateStr = startUTC.Format("2006-01-02")
	} else {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil || parsed.Format("2006-01-02") != startDateStr {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "start_date 格式必须为 YYYY-MM-DD"}})
			return
		}
		startUTC = parsed
	}

	endDateStr := strings.TrimSpace(c.Query("end_date"))
	var endUTC time.Time
	if endDateStr == "" {
		endUTC = monthEnd
		endDateStr = endUTC.Format("2006-01-02")
	} else {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil || parsed.Format("2006-01-02") != endDateStr {
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "end_date 格式必须为 YYYY-MM-DD"}})
			return
		}
		endUTC = parsed
	}

	if startUTC.After(endUTC) {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "start_date 不能晚于 end_date"}})
		return
	}
	spanDays := int(endUTC.Sub(startUTC).Hours()/24) + 1
	if spanDays > 93 {
		c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": "INVALID_PARAMS", "message": "日历事件查询跨度不能超过 93 天"}})
		return
	}

	idx, err := h.indexMgr.GetUserIndex(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INDEX_ERROR", "message": err.Error()}})
		return
	}

	events, err := idx.GetCalendarEvents(startDateStr, endDateStr, now, userLoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "QUERY_ERROR", "message": err.Error()}})
		return
	}

	c.JSON(http.StatusOK, events)
}
