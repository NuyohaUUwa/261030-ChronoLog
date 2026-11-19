package api

import (
	"net/http"
	"strconv"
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
