package httpapi

import (
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// CouponHandler 卡券（模板配置 + 发券/作废 + 查询）
type CouponHandler struct {
	deps Dependencies
}

func NewCouponHandler(deps Dependencies) *CouponHandler {
	return &CouponHandler{deps: deps}
}

// ===== 模板（门店配置） =====

// ListTemplates GET /api/v1/coupon_templates
func (h *CouponHandler) ListTemplates(c *gin.Context) {
	var rows []models.CouponTemplate
	if err := h.deps.DB.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type couponTemplateCreateReq struct {
	Name                     string            `json:"name"`
	Type                     models.CouponType `json:"type"` // amount/discount
	AmountCents              int64             `json:"amount_cents"`
	DiscountRate             float64           `json:"discount_rate"`
	MinSpendCents            int64             `json:"min_spend_cents"`
	ServiceItemID            *uint64           `json:"service_item_id"`
	IncludeServiceItemIDs    string            `json:"include_service_item_ids"`
	ExcludeServiceItemIDs    string            `json:"exclude_service_item_ids"`
	AllowStackManualDiscount *bool             `json:"allow_stack_manual_discount"`
	AllowStackPackage        *bool             `json:"allow_stack_package"`
	AllowStackPoints         *bool             `json:"allow_stack_points"`
	ValidDays                int32             `json:"valid_days"`
	IsActive                 *bool             `json:"is_active"`
	Note                     string            `json:"note"`
}

// CreateTemplate POST /api/v1/coupon_templates
func (h *CouponHandler) CreateTemplate(c *gin.Context) {
	var req couponTemplateCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	if req.Type != models.CouponTypeAmount && req.Type != models.CouponTypeDiscount {
		Fail(c, CodeBadRequest, "type 参数错误")
		return
	}
	if req.MinSpendCents < 0 {
		req.MinSpendCents = 0
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}

	row := models.CouponTemplate{
		Name:                     strings.TrimSpace(req.Name),
		Type:                     req.Type,
		AmountCents:              max64(0, req.AmountCents),
		DiscountRate:             req.DiscountRate,
		MinSpendCents:            req.MinSpendCents,
		ServiceItemID:            req.ServiceItemID,
		IncludeServiceItemIDs:    strings.TrimSpace(req.IncludeServiceItemIDs),
		ExcludeServiceItemIDs:    strings.TrimSpace(req.ExcludeServiceItemIDs),
		AllowStackManualDiscount: true,
		AllowStackPackage:        true,
		AllowStackPoints:         true,
		ValidDays:                max32(0, req.ValidDays),
		IsActive:                 active,
		Note:                     strings.TrimSpace(req.Note),
	}
	if req.AllowStackManualDiscount != nil {
		row.AllowStackManualDiscount = *req.AllowStackManualDiscount
	}
	if req.AllowStackPackage != nil {
		row.AllowStackPackage = *req.AllowStackPackage
	}
	if req.AllowStackPoints != nil {
		row.AllowStackPoints = *req.AllowStackPoints
	}

	// 简单校验：折扣券 discount_rate 应在 (0,1)
	if row.Type == models.CouponTypeDiscount {
		if row.DiscountRate <= 0 || row.DiscountRate >= 1 {
			Fail(c, CodeBadRequest, "discount_rate 应在 0~1 之间（例如 0.9 表示 9 折）")
			return
		}
		row.AmountCents = 0
	} else {
		if row.AmountCents <= 0 {
			Fail(c, CodeBadRequest, "amount_cents 必须大于 0")
			return
		}
		row.DiscountRate = 0
	}

	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

type couponTemplateUpdateReq struct {
	Name                     *string            `json:"name"`
	Type                     *models.CouponType `json:"type"`
	AmountCents              *int64             `json:"amount_cents"`
	DiscountRate             *float64           `json:"discount_rate"`
	MinSpendCents            *int64             `json:"min_spend_cents"`
	ServiceItemID            *uint64            `json:"service_item_id"`
	IncludeServiceItemIDs    *string            `json:"include_service_item_ids"`
	ExcludeServiceItemIDs    *string            `json:"exclude_service_item_ids"`
	AllowStackManualDiscount *bool              `json:"allow_stack_manual_discount"`
	AllowStackPackage        *bool              `json:"allow_stack_package"`
	AllowStackPoints         *bool              `json:"allow_stack_points"`
	ValidDays                *int32             `json:"valid_days"`
	IsActive                 *bool              `json:"is_active"`
	Note                     *string            `json:"note"`
}

// UpdateTemplate PUT /api/v1/coupon_templates/:id
func (h *CouponHandler) UpdateTemplate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req couponTemplateUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			Fail(c, CodeBadRequest, "名称不能为空")
			return
		}
		updates["name"] = name
	}
	if req.Type != nil {
		if *req.Type != models.CouponTypeAmount && *req.Type != models.CouponTypeDiscount {
			Fail(c, CodeBadRequest, "type 参数错误")
			return
		}
		updates["type"] = *req.Type
	}
	if req.AmountCents != nil {
		updates["amount_cents"] = max64(0, *req.AmountCents)
	}
	if req.DiscountRate != nil {
		updates["discount_rate"] = *req.DiscountRate
	}
	if req.MinSpendCents != nil {
		updates["min_spend_cents"] = max64(0, *req.MinSpendCents)
	}
	if req.ServiceItemID != nil {
		updates["service_item_id"] = req.ServiceItemID
	}
	if req.IncludeServiceItemIDs != nil {
		updates["include_service_item_ids"] = strings.TrimSpace(*req.IncludeServiceItemIDs)
	}
	if req.ExcludeServiceItemIDs != nil {
		updates["exclude_service_item_ids"] = strings.TrimSpace(*req.ExcludeServiceItemIDs)
	}
	if req.AllowStackManualDiscount != nil {
		updates["allow_stack_manual_discount"] = *req.AllowStackManualDiscount
	}
	if req.AllowStackPackage != nil {
		updates["allow_stack_package"] = *req.AllowStackPackage
	}
	if req.AllowStackPoints != nil {
		updates["allow_stack_points"] = *req.AllowStackPoints
	}
	if req.ValidDays != nil {
		updates["valid_days"] = max32(0, *req.ValidDays)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Note != nil {
		updates["note"] = strings.TrimSpace(*req.Note)
	}
	if len(updates) == 0 {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}
	if err := h.deps.DB.Model(&models.CouponTemplate{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"id": id})
}

// ===== 会员券 =====

// ListMemberCoupons GET /api/v1/members/:id/coupons
func (h *CouponHandler) ListMemberCoupons(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var rows []models.MemberCoupon
	if err := h.deps.DB.Where("member_id = ?", memberID).Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	// 附带模板信息
	tids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		tids = append(tids, r.TemplateID)
	}
	var temps []models.CouponTemplate
	if len(tids) > 0 {
		_ = h.deps.DB.Where("id IN ?", tids).Find(&temps).Error
	}
	tmap := map[uint64]models.CouponTemplate{}
	for _, t := range temps {
		tmap[t.ID] = t
	}
	OK(c, gin.H{"list": rows, "templates": tmap})
}

type issueCouponReq struct {
	TemplateID uint64 `json:"template_id"`
	// 可选：强制指定过期时间（RFC3339）；不传则按模板 valid_days 自动计算
	ExpiresAt string `json:"expires_at"`
	Note      string `json:"note"`
}

// IssueCoupon POST /api/v1/members/:id/coupons/issue
func (h *CouponHandler) IssueCoupon(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req issueCouponReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.TemplateID == 0 {
		Fail(c, CodeBadRequest, "template_id 不能为空")
		return
	}

	var tpl models.CouponTemplate
	if err := h.deps.DB.First(&tpl, req.TemplateID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "模板不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	if !tpl.IsActive {
		Fail(c, CodeBadRequest, "模板已停用")
		return
	}

	now := time.Now()
	var expiresAt *time.Time
	if strings.TrimSpace(req.ExpiresAt) != "" {
		t, err := time.Parse(time.RFC3339, req.ExpiresAt)
		if err != nil {
			Fail(c, CodeBadRequest, "expires_at 格式错误，应为 RFC3339")
			return
		}
		expiresAt = &t
	} else if tpl.ValidDays > 0 {
		t := now.Add(time.Duration(tpl.ValidDays) * 24 * time.Hour)
		expiresAt = &t
	}

	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "发放卡券"
	}

	code := generateCouponCode()
	row := models.MemberCoupon{
		MemberID:   memberID,
		TemplateID: tpl.ID,
		Code:       code,
		Status:     models.CouponStatusUnused,
		IssuedAt:   now,
		ExpiresAt:  expiresAt,
		Note:       note,
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "发券失败")
		return
	}
	OK(c, gin.H{"coupon": row, "template": tpl})
}

// VoidCoupon POST /api/v1/members/:id/coupons/:coupon_id/void
func (h *CouponHandler) VoidCoupon(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	couponID, err := strconv.ParseUint(c.Param("coupon_id"), 10, 64)
	if err != nil || couponID == 0 {
		Fail(c, CodeBadRequest, "coupon_id 参数错误")
		return
	}
	var row models.MemberCoupon
	if err := h.deps.DB.Where("id = ? AND member_id = ?", couponID, memberID).First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "卡券不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	if row.Status != models.CouponStatusUnused {
		Fail(c, CodeBadRequest, "仅未使用卡券可作废")
		return
	}
	if err := h.deps.DB.Model(&models.MemberCoupon{}).Where("id = ?", row.ID).
		Update("status", models.CouponStatusVoided).Error; err != nil {
		Fail(c, CodeInternal, "作废失败")
		return
	}
	OK(c, gin.H{"id": row.ID})
}

func generateCouponCode() string {
	// 简单：10 位数字 + 2 位字母（足够门店单店使用）；表上有 uniqueIndex 防重复
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	letters := "ABCDEFGHJKLMNPQRSTUVWXYZ"
	code := ""
	for i := 0; i < 10; i++ {
		code += strconv.Itoa(r.Intn(10))
	}
	code += string(letters[r.Intn(len(letters))])
	code += string(letters[r.Intn(len(letters))])
	return code
}

func max64(min int64, v int64) int64 {
	if v < min {
		return min
	}
	return v
}
