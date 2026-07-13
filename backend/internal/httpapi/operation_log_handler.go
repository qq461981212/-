package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// OperationLogHandler 操作日志查询
type OperationLogHandler struct {
	deps Dependencies
}

func NewOperationLogHandler(deps Dependencies) *OperationLogHandler {
	return &OperationLogHandler{deps: deps}
}

// List
// GET /api/v1/operation_logs?date=2026-04-20&keyword=/orders&page=1&page_size=50
func (h *OperationLogHandler) List(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	keyword := strings.TrimSpace(c.Query("keyword"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}

	q := h.deps.DB.Model(&models.OperationLog{})
	if dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("occurred_at >= ? AND occurred_at < ?", start, end)
		}
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("path LIKE ? OR request_body LIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var rows []models.OperationLog
	if err := q.Order("occurred_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	OK(c, gin.H{
		"list":      rows,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
