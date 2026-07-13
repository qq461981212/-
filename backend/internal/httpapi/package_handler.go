package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vip-system/internal/models"
)

// PackageHandler 次卡/套餐（商品配置 + 会员购买 + 消耗）
type PackageHandler struct {
	deps Dependencies
}

func NewPackageHandler(deps Dependencies) *PackageHandler {
	return &PackageHandler{deps: deps}
}

// ===== 商品（门店配置） =====

// ListProducts GET /api/v1/package_products
func (h *PackageHandler) ListProducts(c *gin.Context) {
	var rows []models.PackageProduct
	if err := h.deps.DB.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type packageProductCreateReq struct {
	Name          string  `json:"name"`
	ServiceItemID *uint64 `json:"service_item_id"`
	TotalTimes    int32   `json:"total_times"`
	PriceCents    int64   `json:"price_cents"`
	GiftTimes     int32   `json:"gift_times"`
	ValidDays     int32   `json:"valid_days"`
	IsActive      *bool   `json:"is_active"`
	Note          string  `json:"note"`
}

// CreateProduct POST /api/v1/package_products
func (h *PackageHandler) CreateProduct(c *gin.Context) {
	var req packageProductCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	if req.TotalTimes <= 0 {
		Fail(c, CodeBadRequest, "次数必须大于 0")
		return
	}
	if req.PriceCents < 0 {
		req.PriceCents = 0
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	row := models.PackageProduct{
		Name:          strings.TrimSpace(req.Name),
		ServiceItemID: req.ServiceItemID,
		TotalTimes:    req.TotalTimes,
		PriceCents:    req.PriceCents,
		GiftTimes:     max32(0, req.GiftTimes),
		ValidDays:     max32(0, req.ValidDays),
		IsActive:      active,
		Note:          strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

type packageProductUpdateReq struct {
	Name          *string `json:"name"`
	ServiceItemID *uint64 `json:"service_item_id"`
	TotalTimes    *int32  `json:"total_times"`
	PriceCents    *int64  `json:"price_cents"`
	GiftTimes     *int32  `json:"gift_times"`
	ValidDays     *int32  `json:"valid_days"`
	IsActive      *bool   `json:"is_active"`
	Note          *string `json:"note"`
}

// UpdateProduct PUT /api/v1/package_products/:id
func (h *PackageHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req packageProductUpdateReq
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
	if req.ServiceItemID != nil {
		updates["service_item_id"] = req.ServiceItemID
	}
	if req.TotalTimes != nil {
		if *req.TotalTimes <= 0 {
			Fail(c, CodeBadRequest, "次数必须大于 0")
			return
		}
		updates["total_times"] = *req.TotalTimes
	}
	if req.PriceCents != nil {
		if *req.PriceCents < 0 {
			updates["price_cents"] = 0
		} else {
			updates["price_cents"] = *req.PriceCents
		}
	}
	if req.GiftTimes != nil {
		updates["gift_times"] = max32(0, *req.GiftTimes)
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
	if err := h.deps.DB.Model(&models.PackageProduct{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"id": id})
}

// ===== 会员购买/消耗 =====

// ListMemberPackages GET /api/v1/members/:id/packages
func (h *PackageHandler) ListMemberPackages(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var rows []models.MemberPackage
	if err := h.deps.DB.Where("member_id = ?", memberID).Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	// 附带商品信息
	productIDs := make([]uint64, 0, len(rows))
	for _, r := range rows {
		productIDs = append(productIDs, r.ProductID)
	}
	var products []models.PackageProduct
	if len(productIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", productIDs).Find(&products).Error
	}
	pmap := map[uint64]models.PackageProduct{}
	for _, p := range products {
		pmap[p.ID] = p
	}
	OK(c, gin.H{"list": rows, "products": pmap})
}

type buyPackageReq struct {
	ProductID     uint64               `json:"product_id"`
	PayCents      *int64               `json:"pay_cents"`     // 可选：手工改价/活动价，不传则取商品 price_cents
	TechnicianID  uint64               `json:"technician_id"` // 经手员工（可选）
	PaymentMethod models.PaymentMethod `json:"payment_method"`
	Note          string               `json:"note"`
}

// BuyPackage POST /api/v1/members/:id/package_orders
func (h *PackageHandler) BuyPackage(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req buyPackageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.ProductID == 0 {
		Fail(c, CodeBadRequest, "product_id 不能为空")
		return
	}

	// 读取商品
	var prod models.PackageProduct
	if err := h.deps.DB.First(&prod, req.ProductID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "商品不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	if !prod.IsActive {
		Fail(c, CodeBadRequest, "商品已停用")
		return
	}
	if prod.TotalTimes <= 0 {
		Fail(c, CodeBadRequest, "商品次数配置错误")
		return
	}

	payMethod := req.PaymentMethod
	if payMethod == "" {
		payMethod = models.PaymentMethodCash
	}
	if payMethod == models.PaymentMethodBalance {
		Fail(c, CodeBadRequest, "购买次卡/套餐暂不支持余额支付")
		return
	}

	pay := prod.PriceCents
	if req.PayCents != nil {
		pay = *req.PayCents
	}
	if pay < 0 {
		pay = 0
	}

	// 提成（按实收）
	rules, _ := GetRulesConfig(h.deps.DB)
	rate := rules.PackageSaleCommissionRate
	if rate < 0 {
		rate = 0
	}
	if rate > 1 {
		rate = 1
	}
	commission := int64(float64(pay)*rate + 0.5)

	now := time.Now()
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "购买次卡/套餐"
	}

	totalTimes := prod.TotalTimes + prod.GiftTimes
	if totalTimes <= 0 {
		totalTimes = prod.TotalTimes
	}

	var expiresAt *time.Time
	if prod.ValidDays > 0 {
		t := now.Add(time.Duration(prod.ValidDays) * 24 * time.Hour)
		expiresAt = &t
	}

	var order models.PackageOrder
	var mp models.MemberPackage

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		order = models.PackageOrder{
			MemberID:        memberID,
			ProductID:       prod.ID,
			TechnicianID:    req.TechnicianID,
			PayCents:        pay,
			CommissionCents: commission,
			PaymentMethod:   payMethod,
			Status:          "paid",
			PaidAt:          &now,
			Note:            note,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		mp = models.MemberPackage{
			MemberID:       memberID,
			ProductID:      prod.ID,
			TotalTimes:     totalTimes,
			RemainingTimes: totalTimes,
			BoughtAt:       now,
			ExpiresAt:      expiresAt,
			Status:         "active",
			Note:           note,
		}
		if err := tx.Create(&mp).Error; err != nil {
			return err
		}

		// 台账收入：分类使用“次卡/套餐收入”，金额按实收（pay）
		catID, err := ensurePackageLedgerCategory(tx)
		if err != nil {
			return err
		}
		le := models.LedgerEntry{
			Type:          models.LedgerTypeIncome,
			CategoryID:    catID,
			AmountCents:   pay,
			PaymentMethod: payMethod,
			OccurredAt:    now,
			Note:          "次卡/套餐收入（线下收款）",
		}
		return tx.Create(&le).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "购买失败")
		return
	}

	OK(c, gin.H{"order": order, "member_package": mp, "product": prod})
}

type consumePackageReq struct {
	ConsumeTimes   int32   `json:"consume_times"`
	RelatedOrderID *uint64 `json:"related_order_id"`
	Note           string  `json:"note"`
}

// ConsumePackage POST /api/v1/members/:id/packages/:package_id/consume
func (h *PackageHandler) ConsumePackage(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	pkgID, err := strconv.ParseUint(c.Param("package_id"), 10, 64)
	if err != nil || pkgID == 0 {
		Fail(c, CodeBadRequest, "package_id 参数错误")
		return
	}
	var req consumePackageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.ConsumeTimes <= 0 {
		Fail(c, CodeBadRequest, "consume_times 必须大于 0")
		return
	}

	now := time.Now()
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "次卡/套餐消耗"
	}

	var after int32
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var mp models.MemberPackage
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND member_id = ?", pkgID, memberID).First(&mp).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return &apiError{msg: "次卡/套餐不存在"}
			}
			return err
		}
		if mp.Status != "active" {
			return &apiError{msg: "次卡/套餐不可用"}
		}
		if mp.ExpiresAt != nil && mp.ExpiresAt.Before(now) {
			_ = tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).Update("status", "expired").Error
			return &apiError{msg: "次卡/套餐已过期"}
		}
		if mp.RemainingTimes < req.ConsumeTimes {
			return &apiError{msg: "剩余次数不足"}
		}
		after = mp.RemainingTimes - req.ConsumeTimes
		status := "active"
		if after == 0 {
			status = "usedup"
		}
		if err := tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).
			Updates(map[string]any{"remaining_times": after, "status": status}).Error; err != nil {
			return err
		}
		rec := models.PackageConsumeRecord{
			MemberID:        memberID,
			MemberPackageID: mp.ID,
			RelatedOrderID:  req.RelatedOrderID,
			ConsumeTimes:    req.ConsumeTimes,
			RemainingAfter:  after,
			OccurredAt:      now,
			Note:            note,
		}
		return tx.Create(&rec).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "消耗失败")
		return
	}
	OK(c, gin.H{"member_id": memberID, "member_package_id": pkgID, "remaining_times": after})
}

func ensurePackageLedgerCategory(tx *gorm.DB) (uint64, error) {
	var cat models.LedgerCategory
	err := tx.Where("type = ? AND name = ?", models.LedgerTypeIncome, "次卡/套餐收入").First(&cat).Error
	if err == nil {
		return cat.ID, nil
	}
	if err != gorm.ErrRecordNotFound {
		return 0, err
	}
	cat = models.LedgerCategory{
		Type:     models.LedgerTypeIncome,
		Name:     "次卡/套餐收入",
		Sort:     80,
		IsActive: true,
	}
	if err := tx.Create(&cat).Error; err != nil {
		return 0, err
	}
	return cat.ID, nil
}

func max32(min int32, v int32) int32 {
	if v < min {
		return min
	}
	return v
}
