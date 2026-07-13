package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// ServiceHandler 服务项目（分类 + 项目）
type ServiceHandler struct {
	deps Dependencies
}

func NewServiceHandler(deps Dependencies) *ServiceHandler {
	return &ServiceHandler{deps: deps}
}

// ---------- 分类 ----------

type serviceCategoryCreateReq struct {
	Name string `json:"name"`
	Sort int32  `json:"sort"`
}

type serviceCategoryUpdateReq struct {
	Name     *string `json:"name"`
	Sort     *int32  `json:"sort"`
	IsActive *bool   `json:"is_active"`
}

func (h *ServiceHandler) ListCategories(c *gin.Context) {
	var rows []models.ServiceCategory
	if err := h.deps.DB.Order("sort DESC, id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

func (h *ServiceHandler) CreateCategory(c *gin.Context) {
	var req serviceCategoryCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "分类名称不能为空")
		return
	}
	m := models.ServiceCategory{
		Name:     strings.TrimSpace(req.Name),
		Sort:     req.Sort,
		IsActive: true,
	}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeBadRequest, "创建失败")
		return
	}
	OK(c, m)
}

func (h *ServiceHandler) UpdateCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req serviceCategoryUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}
	if err := h.deps.DB.Model(&models.ServiceCategory{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	var m models.ServiceCategory
	_ = h.deps.DB.First(&m, id).Error
	OK(c, m)
}

// ---------- 项目 ----------

type serviceItemCreateReq struct {
	CategoryID       uint64 `json:"category_id"`
	Name             string `json:"name"`
	DurationMinutes  int32  `json:"duration_minutes"`
	PriceCents       int64  `json:"price_cents"`
	MemberPriceCents int64  `json:"member_price_cents"`
	CostCents        int64  `json:"cost_cents"`
	ManualFeeCents   int64  `json:"manual_fee_cents"`
	Description      string `json:"description"`
}

type serviceItemUpdateReq struct {
	CategoryID       *uint64 `json:"category_id"`
	Name             *string `json:"name"`
	DurationMinutes  *int32  `json:"duration_minutes"`
	PriceCents       *int64  `json:"price_cents"`
	MemberPriceCents *int64  `json:"member_price_cents"`
	CostCents        *int64  `json:"cost_cents"`
	ManualFeeCents   *int64  `json:"manual_fee_cents"`
	Description      *string `json:"description"`
	IsActive         *bool   `json:"is_active"`
}

func (h *ServiceHandler) ListItems(c *gin.Context) {
	categoryIDStr := strings.TrimSpace(c.Query("category_id"))
	q := h.deps.DB.Model(&models.ServiceItem{})
	if categoryIDStr != "" {
		cid, _ := strconv.ParseUint(categoryIDStr, 10, 64)
		if cid > 0 {
			q = q.Where("category_id = ?", cid)
		}
	}

	var rows []models.ServiceItem
	if err := q.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

func (h *ServiceHandler) CreateItem(c *gin.Context) {
	var req serviceItemCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.CategoryID == 0 {
		Fail(c, CodeBadRequest, "分类不能为空")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "项目名称不能为空")
		return
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 60
	}
	m := models.ServiceItem{
		CategoryID:       req.CategoryID,
		Name:             strings.TrimSpace(req.Name),
		DurationMinutes:  req.DurationMinutes,
		PriceCents:       req.PriceCents,
		MemberPriceCents: req.MemberPriceCents,
		CostCents:        req.CostCents,
		ManualFeeCents:   req.ManualFeeCents,
		Description:      strings.TrimSpace(req.Description),
		IsActive:         true,
	}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeBadRequest, "创建失败")
		return
	}
	OK(c, m)
}

func (h *ServiceHandler) GetItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var m models.ServiceItem
	if err := h.deps.DB.First(&m, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "项目不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, m)
}

func (h *ServiceHandler) UpdateItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	// 业务级审计：更新前快照
	var before models.ServiceItem
	_ = h.deps.DB.First(&before, id).Error
	var req serviceItemUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.CategoryID != nil && *req.CategoryID > 0 {
		updates["category_id"] = *req.CategoryID
	}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.DurationMinutes != nil && *req.DurationMinutes > 0 {
		updates["duration_minutes"] = *req.DurationMinutes
	}
	if req.PriceCents != nil {
		updates["price_cents"] = *req.PriceCents
	}
	if req.MemberPriceCents != nil {
		updates["member_price_cents"] = *req.MemberPriceCents
	}
	if req.CostCents != nil {
		updates["cost_cents"] = *req.CostCents
	}
	if req.ManualFeeCents != nil {
		updates["manual_fee_cents"] = *req.ManualFeeCents
	}
	if req.Description != nil {
		updates["description"] = strings.TrimSpace(*req.Description)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}
	if err := h.deps.DB.Model(&models.ServiceItem{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	var m models.ServiceItem
	_ = h.deps.DB.First(&m, id).Error
	WriteAuditLog(h.deps.DB, h.deps.Logger, c, "service_item_update", "service_item", id, before, m, "更新服务项目")
	OK(c, m)
}
