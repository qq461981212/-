package httpapi

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// AuditHandler 审计日志查询
type AuditHandler struct {
	deps Dependencies
}

func NewAuditHandler(deps Dependencies) *AuditHandler { return &AuditHandler{deps: deps} }

// List 业务级审计日志
// GET /api/v1/audit/logs?action=refund&entity=order&date=2026-04-20
func (h *AuditHandler) List(c *gin.Context) {
	action := strings.TrimSpace(c.Query("action"))
	entity := strings.TrimSpace(c.Query("entity"))
	dateStr := strings.TrimSpace(c.Query("date"))

	q := h.deps.DB.Model(&models.AuditLog{})
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if entity != "" {
		q = q.Where("entity = ?", entity)
	}
	if dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("occurred_at >= ? AND occurred_at < ?", start, end)
		}
	}

	var rows []models.AuditLog
	if err := q.Order("id DESC").Limit(500).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}
