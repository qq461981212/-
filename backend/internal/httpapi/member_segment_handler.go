package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// MemberSegmentHandler 会员分组（保存筛选）
type MemberSegmentHandler struct {
	deps Dependencies
}

func NewMemberSegmentHandler(deps Dependencies) *MemberSegmentHandler {
	return &MemberSegmentHandler{deps: deps}
}

func (h *MemberSegmentHandler) List(c *gin.Context) {
	var rows []models.MemberSegment
	if err := h.deps.DB.Order("is_active DESC, id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type segmentUpsertReq struct {
	Name          string `json:"name"`
	Keyword       string `json:"keyword"`
	TagsCSV       string `json:"tags_csv"`
	DormantDays   int32  `json:"dormant_days"`
	MinServiceCnt int64  `json:"min_service_count"`
	MaxServiceCnt int64  `json:"max_service_count"`
	MinSpendCents int64  `json:"min_spend_cents"`
	MaxSpendCents int64  `json:"max_spend_cents"`
	IsActive      *bool  `json:"is_active"`
}

func (h *MemberSegmentHandler) Create(c *gin.Context) {
	var req segmentUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row := models.MemberSegment{
		Name:          name,
		Keyword:       strings.TrimSpace(req.Keyword),
		TagsCSV:       strings.TrimSpace(req.TagsCSV),
		DormantDays:   max32(0, req.DormantDays),
		MinServiceCnt: max64(0, req.MinServiceCnt),
		MaxServiceCnt: max64(0, req.MaxServiceCnt),
		MinSpendCents: max64(0, req.MinSpendCents),
		MaxSpendCents: max64(0, req.MaxSpendCents),
		IsActive:      active,
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

func (h *MemberSegmentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req segmentUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if strings.TrimSpace(req.Name) != "" {
		updates["name"] = strings.TrimSpace(req.Name)
	}
	updates["keyword"] = strings.TrimSpace(req.Keyword)
	updates["tags_csv"] = strings.TrimSpace(req.TagsCSV)
	updates["dormant_days"] = max32(0, req.DormantDays)
	updates["min_service_count"] = max64(0, req.MinServiceCnt)
	updates["max_service_count"] = max64(0, req.MaxServiceCnt)
	updates["min_spend_cents"] = max64(0, req.MinSpendCents)
	updates["max_spend_cents"] = max64(0, req.MaxSpendCents)
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := h.deps.DB.Model(&models.MemberSegment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

func (h *MemberSegmentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	if err := h.deps.DB.Where("id = ?", id).Delete(&models.MemberSegment{}).Error; err != nil {
		Fail(c, CodeInternal, "删除失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
