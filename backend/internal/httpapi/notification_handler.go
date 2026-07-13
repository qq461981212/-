package httpapi

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

type NotificationHandler struct {
	deps Dependencies
}

func NewNotificationHandler(deps Dependencies) *NotificationHandler {
	return &NotificationHandler{deps: deps}
}

// ===== 通道管理 =====

func (h *NotificationHandler) ListChannels(c *gin.Context) {
	var rows []models.NotificationChannel
	_ = h.deps.DB.Order("is_active DESC, id DESC").Find(&rows).Error
	OK(c, gin.H{"list": rows})
}

type channelUpsertReq struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // webhook/sms_http
	EndpointURL string `json:"endpoint_url"`
	IsActive    *bool  `json:"is_active"`
	Note        string `json:"note"`
}

func (h *NotificationHandler) CreateChannel(c *gin.Context) {
	var req channelUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	typ := models.NotificationChannelType(strings.TrimSpace(req.Type))
	if typ != models.NotificationChannelTypeWebhook && typ != models.NotificationChannelTypeSMSHTTP {
		Fail(c, CodeBadRequest, "type 参数错误")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row := models.NotificationChannel{
		Name:        name,
		Type:        typ,
		EndpointURL: strings.TrimSpace(req.EndpointURL),
		IsActive:    active,
		Note:        strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	if !active {
		if err := h.deps.DB.Model(&models.NotificationChannel{}).Where("id = ?", row.ID).Update("is_active", false).Error; err != nil {
			Fail(c, CodeInternal, "创建失败")
			return
		}
		row.IsActive = false
	}
	OK(c, row)
}

func (h *NotificationHandler) UpdateChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req channelUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.Type) != "" {
		typ := models.NotificationChannelType(strings.TrimSpace(req.Type))
		if typ != models.NotificationChannelTypeWebhook && typ != models.NotificationChannelTypeSMSHTTP {
			Fail(c, CodeBadRequest, "type 参数错误")
			return
		}
		updates["type"] = typ
	}
	if req.EndpointURL != "" {
		updates["endpoint_url"] = strings.TrimSpace(req.EndpointURL)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	updates["note"] = strings.TrimSpace(req.Note)
	if err := h.deps.DB.Model(&models.NotificationChannel{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

func (h *NotificationHandler) DeleteChannel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	if err := h.deps.DB.Where("id = ?", id).Delete(&models.NotificationChannel{}).Error; err != nil {
		Fail(c, CodeInternal, "删除失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// ===== 发送/发件箱 =====

type sendReq struct {
	ChannelID uint64  `json:"channel_id"` // 0=自动选择首个启用通道
	Kind      string  `json:"kind"`       // birthday/dormant/expiring/...
	MemberID  *uint64 `json:"member_id"`
	Target    string  `json:"target"` // 手机号等
	Title     string  `json:"title"`
	Payload   any     `json:"payload"`
}

func (h *NotificationHandler) Send(c *gin.Context) {
	var req sendReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Kind) == "" {
		req.Kind = "custom"
	}

	// 选择通道
	var ch models.NotificationChannel
	var err error
	if req.ChannelID > 0 {
		if err = h.deps.DB.First(&ch, req.ChannelID).Error; err != nil {
			Fail(c, CodeBadRequest, "通道不存在")
			return
		}
		if !notificationChannelReady(ch) {
			Fail(c, CodeBadRequest, "通道未启用或 endpoint_url 为空")
			return
		}
	} else {
		if ch, err = firstReadyNotificationChannel(h.deps.DB); err != nil {
			Fail(c, CodeBadRequest, "没有可用通知通道")
			return
		}
	}

	b, _ := json.Marshal(req.Payload)
	out := models.NotificationOutbox{
		ChannelID:   ch.ID,
		Kind:        strings.TrimSpace(req.Kind),
		MemberID:    req.MemberID,
		Target:      strings.TrimSpace(req.Target),
		Title:       strings.TrimSpace(req.Title),
		PayloadJSON: string(b),
		Status:      models.NotificationStatusPending,
		LastError:   "",
		SentAt:      nil,
	}
	if err := h.deps.DB.Create(&out).Error; err != nil {
		Fail(c, CodeInternal, "写入失败")
		return
	}

	// 立即尝试发送（失败也保留 outbox）
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	payload := gin.H{
		"kind":      out.Kind,
		"member_id": out.MemberID,
		"target":    out.Target,
		"title":     out.Title,
		"payload":   req.Payload,
	}
	code, _, err := sendToChannel(ctx, ch, payload)
	if err != nil || code < 200 || code >= 300 {
		msg := ""
		if err != nil {
			msg = err.Error()
		} else {
			msg = "http status not ok"
		}
		_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
			"status":     models.NotificationStatusFailed,
			"last_error": msg,
		}).Error
		OK(c, gin.H{"ok": true, "outbox_id": out.ID, "status": "failed"})
		return
	}
	now := time.Now()
	_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
		"status":  models.NotificationStatusSent,
		"sent_at": &now,
	}).Error
	OK(c, gin.H{"ok": true, "outbox_id": out.ID, "status": "sent"})
}

func (h *NotificationHandler) ListOutbox(c *gin.Context) {
	var rows []models.NotificationOutbox
	q := h.deps.DB.Model(&models.NotificationOutbox{})
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		switch models.NotificationStatus(status) {
		case models.NotificationStatusPending, models.NotificationStatusSent, models.NotificationStatusFailed:
			q = q.Where("status = ?", status)
		default:
			Fail(c, CodeBadRequest, "status 参数错误")
			return
		}
	}
	if kind := strings.TrimSpace(c.Query("kind")); kind != "" {
		q = q.Where("kind = ?", kind)
	}
	if target := strings.TrimSpace(c.Query("target")); target != "" {
		q = q.Where("target LIKE ?", "%"+target+"%")
	}
	if channelIDRaw := strings.TrimSpace(c.Query("channel_id")); channelIDRaw != "" {
		channelID, err := strconv.ParseUint(channelIDRaw, 10, 64)
		if err != nil || channelID == 0 {
			Fail(c, CodeBadRequest, "channel_id 参数错误")
			return
		}
		q = q.Where("channel_id = ?", channelID)
	}
	_ = q.Order("id DESC").Limit(200).Find(&rows).Error
	OK(c, gin.H{"list": rows})
}

func (h *NotificationHandler) Retry(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var out models.NotificationOutbox
	if err := h.deps.DB.First(&out, id).Error; err != nil {
		Fail(c, CodeBadRequest, "记录不存在")
		return
	}
	var ch models.NotificationChannel
	if err := h.deps.DB.First(&ch, out.ChannelID).Error; err != nil {
		Fail(c, CodeBadRequest, "通道不存在")
		return
	}
	var payload any
	_ = json.Unmarshal([]byte(out.PayloadJSON), &payload)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	code, _, err := sendToChannel(ctx, ch, gin.H{"kind": out.Kind, "member_id": out.MemberID, "target": out.Target, "title": out.Title, "payload": payload})
	if err != nil || code < 200 || code >= 300 {
		msg := ""
		if err != nil {
			msg = err.Error()
		} else {
			msg = "http status not ok"
		}
		_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
			"status":     models.NotificationStatusFailed,
			"last_error": msg,
		}).Error
		OK(c, gin.H{"ok": true, "status": "failed"})
		return
	}
	now := time.Now()
	_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
		"status":     models.NotificationStatusSent,
		"sent_at":    &now,
		"last_error": "",
	}).Error
	OK(c, gin.H{"ok": true, "status": "sent"})
}
