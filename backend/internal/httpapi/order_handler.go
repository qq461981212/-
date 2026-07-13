package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vip-system/internal/models"
)

// OrderHandler 收银订单（线下记账）
type OrderHandler struct {
	deps Dependencies
}

func NewOrderHandler(deps Dependencies) *OrderHandler {
	return &OrderHandler{deps: deps}
}

type orderItemReq struct {
	ServiceItemID uint64 `json:"service_item_id"`
	TechnicianID  uint64 `json:"technician_id"`
	Quantity      int32  `json:"quantity"`

	// 可选：手动指定单价（用于特殊改价场景）；不传则按会员/非会员价自动取值
	UnitPriceCents *int64 `json:"unit_price_cents"`
}

type orderCreateReq struct {
	// 单技师整单：主技师（用于提成与报表口径）
	TechnicianID uint64 `json:"technician_id"`

	MemberID      *uint64 `json:"member_id"`
	GuestName     string  `json:"guest_name"`
	GuestPhone    string  `json:"guest_phone"`
	AppointmentID *uint64 `json:"appointment_id"`
	StyleID       *uint64 `json:"style_id"`

	PaymentMethod models.PaymentMethod `json:"payment_method"` // cash/wechat/alipay/bank/other
	Payments      []orderPaymentReq    `json:"payments"`       // 可选：组合支付，amount_cents 总和需等于应收
	Note          string               `json:"note"`
	// 挂单：不收款，仅保存订单与明细，后续可在“挂单列表”里继续收款
	Hold bool `json:"hold"`
	// 补单：指定 paid_at（RFC3339），用于补录历史订单；挂单时忽略
	PaidAt string `json:"paid_at"`

	Items []orderItemReq `json:"items"`
	// 商品售卖（可选）：库存商品行
	Products []orderProductReq `json:"products"`

	// 优惠（先预留，默认 0）
	DiscountCents int64 `json:"discount_cents"`

	// 卡券/次卡套餐抵扣（一期简化：每单最多使用 1 张券、1 个套餐）
	CouponID *uint64 `json:"coupon_id"`

	MemberPackageID      *uint64 `json:"member_package_id"`
	PackageConsumeTimes  int32   `json:"package_consume_times"`
	PackageServiceItemID *uint64 `json:"package_service_item_id"` // 可选：指定抵扣的服务项目

	// 积分抵现：要使用的积分数量（整数）
	PointsToUse int64 `json:"points_to_use"`
}

type orderPaymentReq struct {
	Method      models.PaymentMethod `json:"method"`
	AmountCents int64                `json:"amount_cents"`
}

type orderProductReq struct {
	InventoryItemID uint64 `json:"inventory_item_id"`
	Quantity        int64  `json:"quantity"`
	UnitPriceCents  *int64 `json:"unit_price_cents"` // 可选，默认取库存商品 sale_price_cents
}

// Create 开单（生成已支付订单）
func (h *OrderHandler) Create(c *gin.Context) {
	var req orderCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.TechnicianID == 0 {
		Fail(c, CodeBadRequest, "请选择技师")
		return
	}
	if len(req.Items) == 0 {
		Fail(c, CodeBadRequest, "请选择至少一个项目")
		return
	}

	// 会员/散客校验
	if req.MemberID == nil || *req.MemberID == 0 {
		if strings.TrimSpace(req.GuestPhone) == "" {
			Fail(c, CodeBadRequest, "散客开单请填写手机号")
			return
		}
	}

	payMethod := req.PaymentMethod
	if payMethod == "" {
		payMethod = models.PaymentMethodCash
	}
	hold := req.Hold

	// 拉取服务项信息并计算金额
	serviceIDs := make([]uint64, 0, len(req.Items))
	for _, it := range req.Items {
		if it.ServiceItemID > 0 {
			serviceIDs = append(serviceIDs, it.ServiceItemID)
		}
	}
	if len(serviceIDs) == 0 {
		Fail(c, CodeBadRequest, "项目不能为空")
		return
	}
	var services []models.ServiceItem
	if err := h.deps.DB.Where("id IN ?", serviceIDs).Find(&services).Error; err != nil {
		Fail(c, CodeInternal, "读取项目失败")
		return
	}
	serviceMap := map[uint64]models.ServiceItem{}
	for _, s := range services {
		serviceMap[s.ID] = s
	}

	isMember := req.MemberID != nil && *req.MemberID > 0
	memberDiscountRate := float64(1.0)
	memberPointsRate := float64(0.0)
	if isMember {
		// 读取会员等级折扣（若失败则按 1.0）
		var mem models.Member
		if err := h.deps.DB.First(&mem, *req.MemberID).Error; err == nil {
			var level models.MemberLevel
			if err := h.deps.DB.First(&level, mem.MemberLevelID).Error; err == nil {
				if level.DiscountRate > 0 && level.DiscountRate <= 1 {
					memberDiscountRate = level.DiscountRate
				}
				if level.PointsRate > 0 {
					memberPointsRate = level.PointsRate
				}
			}
		}
	}

	var total int64 = 0
	itemsToCreate := make([]models.OrderItem, 0, len(req.Items))
	// 用于卡券/套餐按项目计算适用金额
	serviceSubtotalMap := map[uint64]int64{}
	serviceUnitMap := map[uint64]int64{}
	for _, it := range req.Items {
		s, ok := serviceMap[it.ServiceItemID]
		if !ok {
			Fail(c, CodeBadRequest, "存在无效的项目")
			return
		}
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}

		// 单价：优先用手动指定；否则会员价/原价
		unit := int64(0)
		if it.UnitPriceCents != nil {
			unit = *it.UnitPriceCents
		} else {
			if isMember && s.MemberPriceCents > 0 {
				unit = s.MemberPriceCents
			} else {
				unit = s.PriceCents
				// 会员等级折扣：当没有独立会员价时，按折扣率计算
				if isMember && memberDiscountRate > 0 && memberDiscountRate < 1 {
					unit = int64(float64(unit)*memberDiscountRate + 0.5)
				}
			}
		}

		subtotal := unit * int64(qty)
		total += subtotal
		serviceSubtotalMap[it.ServiceItemID] += subtotal
		// 记录一个 unit（用于估算套餐抵扣的单次金额；若同项目多条，取最后一次也无妨）
		serviceUnitMap[it.ServiceItemID] = unit

		// 手工费：按“每个项目固定手工费”配置
		manualFee := s.ManualFeeCents * int64(qty)

		itemsToCreate = append(itemsToCreate, models.OrderItem{
			ServiceItemID:  it.ServiceItemID,
			TechnicianID:   req.TechnicianID, // 单技师整单
			Quantity:       qty,
			UnitPriceCents: unit,
			SubtotalCents:  subtotal,
			ManualFeeCents: manualFee,
		})
	}

	// 商品售卖：拉取库存商品信息并计算金额
	productItemsToCreate := make([]models.OrderProductItem, 0)
	productSubtotal := int64(0)
	if len(req.Products) > 0 {
		itemIDs := make([]uint64, 0, len(req.Products))
		for _, p := range req.Products {
			if p.InventoryItemID > 0 {
				itemIDs = append(itemIDs, p.InventoryItemID)
			}
		}
		if len(itemIDs) > 0 {
			var invItems []models.InventoryItem
			if err := h.deps.DB.Where("id IN ?", itemIDs).Find(&invItems).Error; err != nil {
				Fail(c, CodeInternal, "读取商品失败")
				return
			}
			invMap := map[uint64]models.InventoryItem{}
			for _, it := range invItems {
				invMap[it.ID] = it
			}
			for _, p := range req.Products {
				if p.InventoryItemID == 0 {
					continue
				}
				it, ok := invMap[p.InventoryItemID]
				if !ok {
					Fail(c, CodeBadRequest, "存在无效的商品")
					return
				}
				if it.Type != models.InventoryItemTypeProduct {
					Fail(c, CodeBadRequest, "仅支持售卖“商品”类型库存")
					return
				}
				if !it.IsActive {
					Fail(c, CodeBadRequest, "存在已停用的商品")
					return
				}
				qty := p.Quantity
				if qty <= 0 {
					qty = 1
				}
				unit := it.SalePriceCents
				if p.UnitPriceCents != nil {
					unit = *p.UnitPriceCents
				}
				if unit < 0 {
					unit = 0
				}
				sub := unit * qty
				productSubtotal += sub
				total += sub
				productItemsToCreate = append(productItemsToCreate, models.OrderProductItem{
					InventoryItemID: p.InventoryItemID,
					TechnicianID:    req.TechnicianID,
					Quantity:        qty,
					UnitPriceCents:  unit,
					SubtotalCents:   sub,
				})
			}
		}
	}

	// 规则配置：是否允许手工优惠
	rules, _ := GetRulesConfig(h.deps.DB)

	discount := req.DiscountCents
	if discount < 0 {
		discount = 0
	}
	if !rules.AllowManualDiscount {
		discount = 0
	}
	if discount > total {
		discount = total
	}

	// 卡券/套餐抵扣金额（在抹零前计算）
	couponDiscount := int64(0)
	var couponRow *models.MemberCoupon
	var couponTpl *models.CouponTemplate
	if req.CouponID != nil && *req.CouponID > 0 {
		if !isMember || req.MemberID == nil || *req.MemberID == 0 {
			Fail(c, CodeBadRequest, "使用卡券仅支持会员")
			return
		}
		var mc models.MemberCoupon
		if err := h.deps.DB.First(&mc, *req.CouponID).Error; err != nil {
			Fail(c, CodeBadRequest, "卡券不存在")
			return
		}
		if mc.MemberID != *req.MemberID {
			Fail(c, CodeBadRequest, "卡券不属于该会员")
			return
		}
		if mc.Status != models.CouponStatusUnused {
			Fail(c, CodeBadRequest, "卡券不可用")
			return
		}
		if mc.ExpiresAt != nil && mc.ExpiresAt.Before(time.Now()) {
			Fail(c, CodeBadRequest, "卡券已过期")
			return
		}
		var tpl models.CouponTemplate
		if err := h.deps.DB.First(&tpl, mc.TemplateID).Error; err != nil {
			Fail(c, CodeBadRequest, "卡券模板不存在")
			return
		}
		if !tpl.IsActive {
			Fail(c, CodeBadRequest, "卡券模板已停用")
			return
		}
		couponRow = &mc
		couponTpl = &tpl
		// 叠加规则校验
		if discount > 0 && !tpl.AllowStackManualDiscount {
			Fail(c, CodeBadRequest, "该卡券不允许与手工优惠叠加")
			return
		}
		if req.MemberPackageID != nil && *req.MemberPackageID > 0 && !tpl.AllowStackPackage {
			Fail(c, CodeBadRequest, "该卡券不允许与套餐抵扣叠加")
			return
		}
		if req.PointsToUse > 0 && !tpl.AllowStackPoints {
			Fail(c, CodeBadRequest, "该卡券不允许与积分抵现叠加")
			return
		}

		// 计算优惠金额
		// 手工优惠先减掉（discount），再判断满减门槛
		payBeforeCoupon := total - discount
		if tpl.MinSpendCents > 0 && payBeforeCoupon < tpl.MinSpendCents {
			Fail(c, CodeBadRequest, "未满足卡券最低消费门槛")
			return
		}
		// 可用金额：按“可用项目范围”汇总（默认=全部服务项目小计，不含商品）
		applicable := int64(0)
		allowSet := map[uint64]bool{}
		denySet := map[uint64]bool{}
		if tpl.ServiceItemID != nil && *tpl.ServiceItemID > 0 {
			allowSet[*tpl.ServiceItemID] = true
		}
		for _, s := range strings.Split(strings.TrimSpace(tpl.IncludeServiceItemIDs), ",") {
			if s == "" {
				continue
			}
			if sid, _ := strconv.ParseUint(strings.TrimSpace(s), 10, 64); sid > 0 {
				allowSet[sid] = true
			}
		}
		for _, s := range strings.Split(strings.TrimSpace(tpl.ExcludeServiceItemIDs), ",") {
			if s == "" {
				continue
			}
			if sid, _ := strconv.ParseUint(strings.TrimSpace(s), 10, 64); sid > 0 {
				denySet[sid] = true
			}
		}
		for sid, sub := range serviceSubtotalMap {
			if len(allowSet) > 0 {
				if !allowSet[sid] {
					continue
				}
			} else {
				if denySet[sid] {
					continue
				}
			}
			applicable += sub
		}
		// 若未配置任何服务项目（例如订单只有商品），则回退为 payBeforeCoupon
		if applicable <= 0 {
			applicable = payBeforeCoupon
		}
		if applicable < 0 {
			applicable = 0
		}
		if tpl.Type == models.CouponTypeAmount {
			couponDiscount = min64(tpl.AmountCents, applicable)
		} else if tpl.Type == models.CouponTypeDiscount {
			if tpl.DiscountRate <= 0 || tpl.DiscountRate >= 1 {
				Fail(c, CodeBadRequest, "卡券折扣配置错误")
				return
			}
			// 折扣券：优惠 = applicable * (1 - rate)
			couponDiscount = int64(float64(applicable)*(1.0-tpl.DiscountRate) + 0.5)
			couponDiscount = min64(couponDiscount, applicable)
		}
	}

	packageDiscount := int64(0)
	var memberPkg *models.MemberPackage
	var pkgProd *models.PackageProduct
	packageConsumeTimes := req.PackageConsumeTimes
	if req.MemberPackageID != nil && *req.MemberPackageID > 0 {
		if !isMember || req.MemberID == nil || *req.MemberID == 0 {
			Fail(c, CodeBadRequest, "使用次卡/套餐仅支持会员")
			return
		}
		if packageConsumeTimes <= 0 {
			packageConsumeTimes = 1
		}
		var mp models.MemberPackage
		if err := h.deps.DB.First(&mp, *req.MemberPackageID).Error; err != nil {
			Fail(c, CodeBadRequest, "次卡/套餐不存在")
			return
		}
		if mp.MemberID != *req.MemberID {
			Fail(c, CodeBadRequest, "次卡/套餐不属于该会员")
			return
		}
		if mp.Status != "active" {
			Fail(c, CodeBadRequest, "次卡/套餐不可用")
			return
		}
		if mp.ExpiresAt != nil && mp.ExpiresAt.Before(time.Now()) {
			Fail(c, CodeBadRequest, "次卡/套餐已过期")
			return
		}
		if mp.RemainingTimes < packageConsumeTimes {
			Fail(c, CodeBadRequest, "次卡/套餐剩余次数不足")
			return
		}
		var prod models.PackageProduct
		if err := h.deps.DB.First(&prod, mp.ProductID).Error; err != nil {
			Fail(c, CodeBadRequest, "次卡/套餐商品不存在")
			return
		}
		memberPkg = &mp
		pkgProd = &prod

		// 计算套餐抵扣金额：按指定服务项目的单次价格 * consume_times
		targetServiceID := uint64(0)
		if prod.ServiceItemID != nil {
			targetServiceID = *prod.ServiceItemID
		} else if req.PackageServiceItemID != nil && *req.PackageServiceItemID > 0 {
			targetServiceID = *req.PackageServiceItemID
		} else if len(req.Items) > 0 {
			targetServiceID = req.Items[0].ServiceItemID
		}
		unit := serviceUnitMap[targetServiceID]
		if unit > 0 {
			packageDiscount = unit * int64(packageConsumeTimes)
		}
		// 抵扣不能超过该项目的小计（避免“抵扣了不存在的项目金额”）
		if targetServiceID > 0 {
			packageDiscount = min64(packageDiscount, serviceSubtotalMap[targetServiceID])
		}
	}

	// 合并抵扣，防止超出总价
	pointsUsed := int64(0)
	pointsDiscount := int64(0)

	// 积分抵现：在抹零前抵扣（仅会员 & 开启规则）
	if isMember && req.PointsToUse > 0 {
		if rules.PointsRedeemEnabled && rules.PointsPerYuan > 0 {
			pointsUsed = req.PointsToUse
			if pointsUsed < 0 {
				pointsUsed = 0
			}
			// pointsDiscount = floor(pointsUsed / pointsPerYuan) * 1元
			pointsDiscount = (pointsUsed / rules.PointsPerYuan) * 100
		}
	}

	totalDiscount := discount + couponDiscount + packageDiscount + pointsDiscount
	if totalDiscount > total {
		totalDiscount = total
	}
	payBeforeRound := total - totalDiscount

	// 单笔积分抵扣比例上限
	if pointsDiscount > 0 && rules.PointsRedeemEnabled && rules.PointsPerYuan > 0 {
		maxPercent := int64(rules.PointsMaxPercent)
		if maxPercent < 0 {
			maxPercent = 0
		}
		if maxPercent > 100 {
			maxPercent = 100
		}
		maxDiscount := (total - discount - couponDiscount - packageDiscount) * maxPercent / 100
		if maxDiscount < 0 {
			maxDiscount = 0
		}
		if pointsDiscount > maxDiscount {
			pointsDiscount = maxDiscount
			pointsUsed = (pointsDiscount / 100) * rules.PointsPerYuan
			totalDiscount = discount + couponDiscount + packageDiscount + pointsDiscount
			if totalDiscount > total {
				totalDiscount = total
			}
			payBeforeRound = total - totalDiscount
		}
	}

	// 抹零规则
	roundedPay := applyRounding(payBeforeRound, rules.RoundingRule)
	roundingCents := payBeforeRound - roundedPay
	if roundingCents < 0 {
		roundingCents = 0
	}
	pay := roundedPay

	// 组合支付：若是已收款订单，payments 总和需等于 pay
	paymentsToCreate := make([]models.OrderPayment, 0)
	balancePayCents := int64(0)
	paymentMethodForOrder := payMethod
	if !hold {
		if len(req.Payments) > 0 {
			sum := int64(0)
			for _, p := range req.Payments {
				if p.AmountCents <= 0 {
					continue
				}
				if p.Method == "" {
					Fail(c, CodeBadRequest, "payments.method 不能为空")
					return
				}
				sum += p.AmountCents
				if p.Method == models.PaymentMethodBalance {
					balancePayCents += p.AmountCents
				}
				paymentsToCreate = append(paymentsToCreate, models.OrderPayment{
					Method:      p.Method,
					AmountCents: p.AmountCents,
					Note:        "订单支付明细",
				})
			}
			if sum != pay {
				Fail(c, CodeBadRequest, "组合支付金额之和必须等于应收金额")
				return
			}
			if len(paymentsToCreate) >= 2 {
				paymentMethodForOrder = models.PaymentMethodMixed
			} else if len(paymentsToCreate) == 1 {
				paymentMethodForOrder = paymentsToCreate[0].Method
			}
		} else {
			// 单一支付
			paymentsToCreate = append(paymentsToCreate, models.OrderPayment{
				Method:      payMethod,
				AmountCents: pay,
				Note:        "订单支付明细",
			})
			if payMethod == models.PaymentMethodBalance {
				balancePayCents = pay
			}
			paymentMethodForOrder = payMethod
		}
	} else {
		// 挂单：可选保存“预期支付明细”，不做校验/扣款
		for _, p := range req.Payments {
			if p.AmountCents <= 0 || p.Method == "" {
				continue
			}
			paymentsToCreate = append(paymentsToCreate, models.OrderPayment{
				Method:      p.Method,
				AmountCents: p.AmountCents,
				Note:        "挂单预期支付",
			})
		}
	}

	// paidAt：挂单则为空；补单可传入 paid_at（RFC3339）
	var paidAt time.Time
	var paidAtPtr *time.Time
	if !hold {
		if strings.TrimSpace(req.PaidAt) != "" {
			if t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.PaidAt)); err == nil {
				paidAt = t
			} else {
				Fail(c, CodeBadRequest, "paid_at 格式错误，应为 RFC3339")
				return
			}
		} else {
			paidAt = time.Now()
		}
		paidAtPtr = &paidAt
	}

	var created models.Order
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		commissionTotal := int64(0)
		if !hold {
			// 计算提成：按“实付金额口径”+ 手工费
			// - 若开启协作分佣：按明细技师分别计算阶梯提成比例（口径=该技师分摊到的实付）
			// - 商品售卖提成：按商品实付金额 * 商品提成比例（默认 5%）
			rules, _ := GetRulesConfig(tx)
			enableCollab := rules.EnableCollaboration
			productRate := rules.ProductCommissionRate
			if productRate < 0 {
				productRate = 0
			}
			if productRate > 1 {
				productRate = 1
			}
			pkgConsumeRate := rules.PackageConsumeCommissionRate
			if pkgConsumeRate < 0 {
				pkgConsumeRate = 0
			}
			if pkgConsumeRate > 1 {
				pkgConsumeRate = 1
			}

			// 若含“商品售卖”，提成仅按服务部分计算：先将实付按（服务小计/总小计）折算为服务实付
			payForServices := pay
			if productSubtotal > 0 && total > 0 && total > productSubtotal {
				serviceSubtotal := total - productSubtotal
				payForServices = int64(float64(pay) * (float64(serviceSubtotal) / float64(total)))
			}
			// 服务明细：先分摊实付
			allocatePayOnly(itemsToCreate, payForServices, total-productSubtotal)
			// 套餐抵扣金额分摊（用于“套餐消耗提成”口径）
			pkgValues := allocatePackageValue(itemsToCreate, packageDiscount, total-productSubtotal)
			if enableCollab {
				byTech := map[uint64]int64{}
				for _, it := range itemsToCreate {
					byTech[it.TechnicianID] += it.AllocatedPayCents
				}
				rateMap := map[uint64]float64{}
				for tid, payPart := range byTech {
					r, err := h.getTechnicianMonthlyRateDB(tx, tid, paidAt, payPart)
					if err != nil {
						return err
					}
					rateMap[tid] = r
				}
				for i := range itemsToCreate {
					r := rateMap[itemsToCreate[i].TechnicianID]
					itemsToCreate[i].CommissionCents = int64(float64(itemsToCreate[i].AllocatedPayCents)*r+0.5) + itemsToCreate[i].ManualFeeCents + int64(float64(pkgValues[i])*pkgConsumeRate+0.5)
					commissionTotal += itemsToCreate[i].CommissionCents
				}
			} else {
				// 兼容旧行为：按主技师阶梯比例
				rate, err := h.getTechnicianMonthlyRateDB(tx, req.TechnicianID, paidAt, payForServices)
				if err != nil {
					return err
				}
				for i := range itemsToCreate {
					itemsToCreate[i].CommissionCents = int64(float64(itemsToCreate[i].AllocatedPayCents)*rate+0.5) + itemsToCreate[i].ManualFeeCents + int64(float64(pkgValues[i])*pkgConsumeRate+0.5)
					commissionTotal += itemsToCreate[i].CommissionCents
				}
			}

			// 商品售卖：按商品实付 * 商品提成比例（默认 5%），归入订单提成并写入商品行
			if productSubtotal > 0 && total > 0 && pay > 0 && len(productItemsToCreate) > 0 {
				payForProducts := pay - payForServices
				if payForProducts < 0 {
					payForProducts = 0
				}
				for i := range productItemsToCreate {
					if productItemsToCreate[i].TechnicianID == 0 {
						productItemsToCreate[i].TechnicianID = req.TechnicianID
					}
				}
				allocateProductPayAndCommission(productItemsToCreate, payForProducts, productSubtotal, productRate)
				for _, it := range productItemsToCreate {
					commissionTotal += it.CommissionCents
				}
			}
		} else {
			// 挂单：不计算提成、不分摊
			for i := range itemsToCreate {
				itemsToCreate[i].AllocatedPayCents = 0
				itemsToCreate[i].CommissionCents = 0
			}
			for i := range productItemsToCreate {
				if productItemsToCreate[i].TechnicianID == 0 {
					productItemsToCreate[i].TechnicianID = req.TechnicianID
				}
				productItemsToCreate[i].AllocatedPayCents = 0
				productItemsToCreate[i].CommissionCents = 0
			}
		}

		created = models.Order{
			TechnicianID:  req.TechnicianID,
			MemberID:      req.MemberID,
			GuestName:     strings.TrimSpace(req.GuestName),
			GuestPhone:    strings.TrimSpace(req.GuestPhone),
			Source:        "pos",
			AppointmentID: req.AppointmentID,
			StyleID:       req.StyleID,
			Status: func() models.OrderStatus {
				if hold {
					return models.OrderStatusPending
				}
				return models.OrderStatusPaid
			}(),
			PaymentMethod:        paymentMethodForOrder,
			PaidAt:               paidAtPtr,
			TotalCents:           total,
			DiscountCents:        discount, // 手工优惠（预留）
			RoundingCents:        roundingCents,
			PayCents:             pay,
			CouponID:             req.CouponID,
			CouponDiscountCents:  couponDiscount,
			MemberPackageID:      req.MemberPackageID,
			PackageDiscountCents: packageDiscount,
			PackageConsumeTimes:  packageConsumeTimes,
			PackageServiceItemID: req.PackageServiceItemID,
			PointsUsed:           pointsUsed,
			PointsDiscountCents:  pointsDiscount,
			CommissionCents:      commissionTotal,
			Note:                 strings.TrimSpace(req.Note),
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}

		for i := range itemsToCreate {
			itemsToCreate[i].OrderID = created.ID
			if err := tx.Create(&itemsToCreate[i]).Error; err != nil {
				return err
			}
		}

		for i := range productItemsToCreate {
			productItemsToCreate[i].OrderID = created.ID
			if err := tx.Create(&productItemsToCreate[i]).Error; err != nil {
				return err
			}
		}

		// 写入支付明细（挂单也可记录；收款时会覆盖）
		for i := range paymentsToCreate {
			paymentsToCreate[i].OrderID = created.ID
			if paymentsToCreate[i].OccurredAt.IsZero() {
				if paidAtPtr != nil {
					paymentsToCreate[i].OccurredAt = *paidAtPtr
				} else {
					paymentsToCreate[i].OccurredAt = time.Now()
				}
			}
			if err := tx.Create(&paymentsToCreate[i]).Error; err != nil {
				return err
			}
		}

		// 小票号：仅在“已收款订单”生成（挂单不生成）
		if !hold && paidAtPtr != nil {
			receiptNo := fmt.Sprintf("%s-%06d", paidAt.Format("20060102"), created.ID)
			if err := tx.Model(&models.Order{}).Where("id = ?", created.ID).Update("receipt_no", receiptNo).Error; err != nil {
				return err
			}
			created.ReceiptNo = receiptNo
		}

		// 挂单不做任何“消耗/扣减/核销”
		if hold {
			return nil
		}

		// 使用卡券：标记已使用
		if couponRow != nil && couponTpl != nil && req.CouponID != nil && *req.CouponID > 0 {
			var row models.MemberCoupon
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", *req.CouponID).First(&row).Error; err != nil {
				return err
			}
			if row.MemberID != *req.MemberID {
				return &apiError{msg: "卡券不属于该会员"}
			}
			if row.Status != models.CouponStatusUnused {
				return &apiError{msg: "卡券已被使用/作废"}
			}
			if row.ExpiresAt != nil && row.ExpiresAt.Before(paidAt) {
				// 过期则直接拒绝
				return &apiError{msg: "卡券已过期"}
			}
			if err := tx.Model(&models.MemberCoupon{}).Where("id = ?", row.ID).Updates(map[string]any{
				"status":           models.CouponStatusUsed,
				"used_at":          &paidAt,
				"related_order_id": created.ID,
			}).Error; err != nil {
				return err
			}
		}

		// 使用次卡/套餐：扣减次数并写消耗记录
		if memberPkg != nil && pkgProd != nil && req.MemberPackageID != nil && *req.MemberPackageID > 0 {
			// 行锁读取会员套餐
			var mp models.MemberPackage
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND member_id = ?", *req.MemberPackageID, *req.MemberID).
				First(&mp).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return &apiError{msg: "次卡/套餐不存在"}
				}
				return err
			}
			if mp.Status != "active" {
				return &apiError{msg: "次卡/套餐不可用"}
			}
			if mp.ExpiresAt != nil && mp.ExpiresAt.Before(paidAt) {
				_ = tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).Update("status", "expired").Error
				return &apiError{msg: "次卡/套餐已过期"}
			}
			if mp.RemainingTimes < packageConsumeTimes {
				return &apiError{msg: "次卡/套餐剩余次数不足"}
			}
			after := mp.RemainingTimes - packageConsumeTimes
			status := "active"
			if after == 0 {
				status = "usedup"
			}
			if err := tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).
				Updates(map[string]any{"remaining_times": after, "status": status}).Error; err != nil {
				return err
			}
			rec := models.PackageConsumeRecord{
				MemberID:        mp.MemberID,
				MemberPackageID: mp.ID,
				RelatedOrderID:  &created.ID,
				ConsumeTimes:    packageConsumeTimes,
				RemainingAfter:  after,
				OccurredAt:      paidAt,
				Note:            "开单抵扣消耗",
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}

		// 若存在余额支付：扣减会员储值（gift 先抵扣，再扣余额）
		if balancePayCents > 0 {
			if !isMember || req.MemberID == nil || *req.MemberID == 0 {
				return &apiError{msg: "余额支付仅支持会员"}
			}
			if err := h.consumeWallet(tx, *req.MemberID, created.ID, balancePayCents, paidAt); err != nil {
				return err
			}
		}

		// 积分：按实付金额计算（points_rate）
		if isMember && req.MemberID != nil && *req.MemberID > 0 && memberPointsRate > 0 {
			pointsEarn := int64(float64(pay)/100.0*memberPointsRate + 0.000001)
			if pointsEarn > 0 {
				if err := h.addPoints(tx, *req.MemberID, created.ID, pointsEarn, paidAt); err != nil {
					return err
				}
			}
		}

		// 积分抵现：扣减积分（挂单已提前 return）
		if isMember && req.MemberID != nil && *req.MemberID > 0 && created.PointsUsed > 0 {
			// 再次校验规则是否开启
			rules, _ := GetRulesConfig(tx)
			if rules.PointsRedeemEnabled && rules.PointsPerYuan > 0 {
				if err := h.spendPoints(tx, *req.MemberID, created.ID, created.PointsUsed, "订单积分抵现", paidAt); err != nil {
					return err
				}
			}
		}

		// 按耗材配置自动扣减库存（可开关）
		if h.deps.InventoryAutoDeduct {
			if err := h.deductMaterialsForOrder(tx, created.ID, itemsToCreate, paidAt); err != nil {
				return err
			}
		}
		// 商品售卖：自动出库（reason=sale）
		if err := h.deductProductsForOrder(tx, created.ID, productItemsToCreate, paidAt); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		// 业务错误（如余额不足、参数错误等）
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		// 库存不足等业务错误
		if strings.Contains(err.Error(), "库存不足") {
			Fail(c, CodeBadRequest, err.Error())
			return
		}
		Fail(c, CodeInternal, "开单失败")
		return
	}

	OK(c, created)
}

func (h *OrderHandler) spendPoints(tx *gorm.DB, memberID uint64, orderID uint64, points int64, note string, occurredAt time.Time) error {
	if points <= 0 {
		return nil
	}
	var p models.MemberPoints
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("member_id = ?", memberID).First(&p).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return &apiError{msg: "会员积分账户不存在"}
		}
		return err
	}
	if p.Points < points {
		return &apiError{msg: "积分不足"}
	}
	after := p.Points - points
	if err := tx.Model(&models.MemberPoints{}).Where("id = ?", p.ID).Update("points", after).Error; err != nil {
		return err
	}
	txn := models.PointsTransaction{
		MemberID:       memberID,
		Type:           models.PointsTxnTypeSpend,
		Delta:          -points,
		After:          after,
		RelatedOrderID: &orderID,
		Note:           strings.TrimSpace(note),
		OccurredAt:     occurredAt,
	}
	return tx.Create(&txn).Error
}

type orderPayReq struct {
	PaymentMethod models.PaymentMethod `json:"payment_method"` // cash/wechat/alipay/bank/other/balance
	Payments      []orderPaymentReq    `json:"payments"`       // 可选：组合支付
	Note          string               `json:"note"`
	PaidAt        string               `json:"paid_at"` // RFC3339（可选，用于补单式“收款”）
}

// Pay 挂单收款：将 pending 订单变为 paid，并执行卡券核销/套餐消耗/余额扣减/积分/库存/提成等副作用
// POST /api/v1/orders/:id/pay
func (h *OrderHandler) Pay(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req orderPayReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	payMethod := req.PaymentMethod
	if payMethod == "" {
		payMethod = models.PaymentMethodCash
	}
	paidAt := time.Now()
	if strings.TrimSpace(req.PaidAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.PaidAt))
		if err != nil {
			Fail(c, CodeBadRequest, "paid_at 格式错误，应为 RFC3339")
			return
		}
		paidAt = t
	}

	var updated models.Order
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var o models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, id).Error; err != nil {
			return err
		}
		if o.Status != models.OrderStatusPending {
			return &apiError{msg: "仅支持对挂单进行收款"}
		}

		// 明细
		var items []models.OrderItem
		if err := tx.Where("order_id = ?", o.ID).Order("id ASC").Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return &apiError{msg: "订单明细为空"}
		}

		var productItems []models.OrderProductItem
		_ = tx.Where("order_id = ?", o.ID).Order("id ASC").Find(&productItems).Error

		// 组合支付：验证金额之和==应收，并写入 order_payments（覆盖旧数据）
		paymentMethodForOrder := payMethod
		balancePayCents := int64(0)
		payments := make([]models.OrderPayment, 0)
		if len(req.Payments) > 0 {
			sum := int64(0)
			for _, p := range req.Payments {
				if p.AmountCents <= 0 {
					continue
				}
				if p.Method == "" {
					return &apiError{msg: "payments.method 不能为空"}
				}
				sum += p.AmountCents
				if p.Method == models.PaymentMethodBalance {
					balancePayCents += p.AmountCents
				}
				payments = append(payments, models.OrderPayment{
					OrderID:     o.ID,
					Method:      p.Method,
					AmountCents: p.AmountCents,
					Note:        "挂单收款支付明细",
					OccurredAt:  paidAt,
				})
			}
			if sum != o.PayCents {
				return &apiError{msg: "组合支付金额之和必须等于应收金额"}
			}
			if len(payments) >= 2 {
				paymentMethodForOrder = models.PaymentMethodMixed
			} else if len(payments) == 1 {
				paymentMethodForOrder = payments[0].Method
			}
		} else {
			// 单一支付
			payments = append(payments, models.OrderPayment{
				OrderID:     o.ID,
				Method:      payMethod,
				AmountCents: o.PayCents,
				Note:        "挂单收款支付明细",
				OccurredAt:  paidAt,
			})
			if payMethod == models.PaymentMethodBalance {
				balancePayCents = o.PayCents
			}
		}

		// 覆盖写入支付明细
		if err := tx.Where("order_id = ?", o.ID).Delete(&models.OrderPayment{}).Error; err != nil {
			return err
		}
		for i := range payments {
			if err := tx.Create(&payments[i]).Error; err != nil {
				return err
			}
		}

		// 会员等级积分倍率（收款时再计算积分）
		memberPointsRate := float64(0.0)
		if o.MemberID != nil && *o.MemberID > 0 {
			var mem models.Member
			if err := tx.First(&mem, *o.MemberID).Error; err == nil {
				var level models.MemberLevel
				if err := tx.First(&level, mem.MemberLevelID).Error; err == nil {
					if level.PointsRate > 0 {
						memberPointsRate = level.PointsRate
					}
				}
			}
		}

		// 积分抵现：挂单收款时扣积分（若该挂单在开单时填写了 points_used）
		if o.MemberID != nil && *o.MemberID > 0 && o.PointsUsed > 0 {
			rules, _ := GetRulesConfig(tx)
			if rules.PointsRedeemEnabled && rules.PointsPerYuan > 0 {
				if err := h.spendPoints(tx, *o.MemberID, o.ID, o.PointsUsed, "挂单收款积分抵现", paidAt); err != nil {
					return err
				}
			}
		}

		// 提成（含协作分佣 + 商品提成）
		serviceSubtotal := int64(0)
		for _, it := range items {
			serviceSubtotal += it.SubtotalCents
		}
		productSubtotal := int64(0)
		for _, p := range productItems {
			productSubtotal += p.SubtotalCents
		}
		rules, _ := GetRulesConfig(tx)
		enableCollab := rules.EnableCollaboration
		productRate := rules.ProductCommissionRate
		if productRate < 0 {
			productRate = 0
		}
		if productRate > 1 {
			productRate = 1
		}
		pkgConsumeRate := rules.PackageConsumeCommissionRate
		if pkgConsumeRate < 0 {
			pkgConsumeRate = 0
		}
		if pkgConsumeRate > 1 {
			pkgConsumeRate = 1
		}
		payForServices := o.PayCents
		totalAll := serviceSubtotal + productSubtotal
		if productSubtotal > 0 && totalAll > 0 && totalAll > productSubtotal {
			payForServices = int64(float64(o.PayCents) * (float64(serviceSubtotal) / float64(totalAll)))
		}
		commissionTotal := int64(0)

		allocatePayOnly(items, payForServices, serviceSubtotal)
		pkgValues := allocatePackageValue(items, o.PackageDiscountCents, serviceSubtotal)
		if enableCollab {
			byTech := map[uint64]int64{}
			for _, it := range items {
				byTech[it.TechnicianID] += it.AllocatedPayCents
			}
			rateMap := map[uint64]float64{}
			for tid, payPart := range byTech {
				r, err := h.getTechnicianMonthlyRateDB(tx, tid, paidAt, payPart)
				if err != nil {
					return err
				}
				rateMap[tid] = r
			}
			for i := range items {
				r := rateMap[items[i].TechnicianID]
				items[i].CommissionCents = int64(float64(items[i].AllocatedPayCents)*r+0.5) + items[i].ManualFeeCents + int64(float64(pkgValues[i])*pkgConsumeRate+0.5)
				commissionTotal += items[i].CommissionCents
			}
		} else {
			rate, err := h.getTechnicianMonthlyRateDB(tx, o.TechnicianID, paidAt, payForServices)
			if err != nil {
				return err
			}
			for i := range items {
				items[i].CommissionCents = int64(float64(items[i].AllocatedPayCents)*rate+0.5) + items[i].ManualFeeCents + int64(float64(pkgValues[i])*pkgConsumeRate+0.5)
				commissionTotal += items[i].CommissionCents
			}
		}

		for _, it := range items {
			// 更新明细分摊/提成
			if err := tx.Model(&models.OrderItem{}).Where("id = ?", it.ID).
				Updates(map[string]any{"allocated_pay_cents": it.AllocatedPayCents, "commission_cents": it.CommissionCents}).Error; err != nil {
				return err
			}
		}

		// 商品售卖提成：按商品实付 * 商品提成比例
		if productSubtotal > 0 && totalAll > 0 && len(productItems) > 0 {
			payForProducts := o.PayCents - payForServices
			if payForProducts < 0 {
				payForProducts = 0
			}
			for i := range productItems {
				if productItems[i].TechnicianID == 0 {
					productItems[i].TechnicianID = o.TechnicianID
				}
			}
			allocateProductPayAndCommission(productItems, payForProducts, productSubtotal, productRate)
			for _, it := range productItems {
				commissionTotal += it.CommissionCents
				if err := tx.Model(&models.OrderProductItem{}).Where("id = ?", it.ID).
					Updates(map[string]any{"technician_id": it.TechnicianID, "allocated_pay_cents": it.AllocatedPayCents, "commission_cents": it.CommissionCents}).Error; err != nil {
					return err
				}
			}
		}

		// 卡券核销
		if o.CouponID != nil && o.MemberID != nil && *o.CouponID > 0 {
			var row models.MemberCoupon
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", *o.CouponID).First(&row).Error; err != nil {
				return err
			}
			if row.MemberID != *o.MemberID {
				return &apiError{msg: "卡券不属于该会员"}
			}
			if row.Status != models.CouponStatusUnused {
				return &apiError{msg: "卡券已被使用/作废"}
			}
			if row.ExpiresAt != nil && row.ExpiresAt.Before(paidAt) {
				return &apiError{msg: "卡券已过期"}
			}
			if err := tx.Model(&models.MemberCoupon{}).Where("id = ?", row.ID).Updates(map[string]any{
				"status":           models.CouponStatusUsed,
				"used_at":          &paidAt,
				"related_order_id": o.ID,
			}).Error; err != nil {
				return err
			}
		}

		// 套餐消耗
		if o.MemberPackageID != nil && o.MemberID != nil && *o.MemberPackageID > 0 {
			consumeTimes := o.PackageConsumeTimes
			if consumeTimes <= 0 {
				consumeTimes = 1
			}
			var mp models.MemberPackage
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ? AND member_id = ?", *o.MemberPackageID, *o.MemberID).First(&mp).Error; err != nil {
				return err
			}
			if mp.Status != "active" {
				return &apiError{msg: "次卡/套餐不可用"}
			}
			if mp.ExpiresAt != nil && mp.ExpiresAt.Before(paidAt) {
				_ = tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).Update("status", "expired").Error
				return &apiError{msg: "次卡/套餐已过期"}
			}
			if mp.RemainingTimes < consumeTimes {
				return &apiError{msg: "次卡/套餐剩余次数不足"}
			}
			after := mp.RemainingTimes - consumeTimes
			status := "active"
			if after == 0 {
				status = "usedup"
			}
			if err := tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).
				Updates(map[string]any{"remaining_times": after, "status": status}).Error; err != nil {
				return err
			}
			rec := models.PackageConsumeRecord{
				MemberID:        mp.MemberID,
				MemberPackageID: mp.ID,
				RelatedOrderID:  &o.ID,
				ConsumeTimes:    consumeTimes,
				RemainingAfter:  after,
				OccurredAt:      paidAt,
				Note:            "挂单收款抵扣消耗",
			}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}

		// 余额支付
		if balancePayCents > 0 {
			if o.MemberID == nil || *o.MemberID == 0 {
				return &apiError{msg: "余额支付仅支持会员"}
			}
			if err := h.consumeWallet(tx, *o.MemberID, o.ID, balancePayCents, paidAt); err != nil {
				return err
			}
		}

		// 积分
		if o.MemberID != nil && *o.MemberID > 0 && memberPointsRate > 0 {
			pointsEarn := int64(float64(o.PayCents)/100.0*memberPointsRate + 0.000001)
			if pointsEarn > 0 {
				if err := h.adjustPoints(tx, *o.MemberID, o.ID, pointsEarn, "订单赠送积分", paidAt); err != nil {
					return err
				}
			}
		}

		// 自动扣耗材
		if h.deps.InventoryAutoDeduct {
			if err := h.deductMaterialsForOrder(tx, o.ID, items, paidAt); err != nil {
				return err
			}
		}

		// 商品售卖出库
		if err := h.deductProductsForOrder(tx, o.ID, productItems, paidAt); err != nil {
			return err
		}

		if err := tx.Model(&models.Order{}).Where("id = ?", o.ID).Updates(map[string]any{
			"status":           models.OrderStatusPaid,
			"payment_method":   paymentMethodForOrder,
			"paid_at":          &paidAt,
			"commission_cents": commissionTotal,
			"note":             strings.TrimSpace(req.Note),
		}).Error; err != nil {
			return err
		}

		// 小票号：若为空则生成
		if strings.TrimSpace(o.ReceiptNo) == "" {
			receiptNo := fmt.Sprintf("%s-%06d", paidAt.Format("20060102"), o.ID)
			_ = tx.Model(&models.Order{}).Where("id = ?", o.ID).Update("receipt_no", receiptNo).Error
		}
		_ = tx.First(&updated, o.ID).Error
		return nil
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "收款失败")
		return
	}
	OK(c, updated)
}

type orderCancelReq struct {
	Note string `json:"note"`
}

// Cancel 取消挂单（撤单）
// PUT /api/v1/orders/:id/cancel
func (h *OrderHandler) Cancel(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req orderCancelReq
	_ = c.ShouldBindJSON(&req)
	now := time.Now()
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var o models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, id).Error; err != nil {
			return err
		}
		if o.Status != models.OrderStatusPending {
			return &apiError{msg: "仅支持取消挂单"}
		}
		return tx.Model(&models.Order{}).Where("id = ?", o.ID).Updates(map[string]any{
			"status":       models.OrderStatusCancelled,
			"cancelled_at": &now,
			"cancel_note":  strings.TrimSpace(req.Note),
		}).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "撤单失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

type orderRefundReq struct {
	RefundMethod string `json:"refund_method"` // cash/wechat/alipay/bank/other/balance
	Note         string `json:"note"`
	OccurredAt   string `json:"occurred_at"` // RFC3339（可选）
}

type orderItemRepriceReq struct {
	UnitPriceCents int64  `json:"unit_price_cents"`
	Reason         string `json:"reason"` // 必填：改价原因
}

// RepriceItem 改价（仅挂单/未支付允许）
// PUT /api/v1/orders/:id/items/:item_id/reprice
func (h *OrderHandler) RepriceItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	itemID, err := strconv.ParseUint(c.Param("item_id"), 10, 64)
	if err != nil || itemID == 0 {
		Fail(c, CodeBadRequest, "item_id 参数错误")
		return
	}
	var req orderItemRepriceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.UnitPriceCents < 0 {
		req.UnitPriceCents = 0
	}
	if strings.TrimSpace(req.Reason) == "" {
		Fail(c, CodeBadRequest, "请填写改价原因")
		return
	}

	var beforeOrder models.Order
	var beforeItem models.OrderItem
	var afterOrder models.Order
	var afterItem models.OrderItem

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var o models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, id).Error; err != nil {
			return err
		}
		beforeOrder = o
		if o.Status != models.OrderStatusPending {
			return &apiError{msg: "仅支持对挂单进行改价"}
		}

		var it models.OrderItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND order_id = ?", itemID, o.ID).
			First(&it).Error; err != nil {
			return err
		}
		beforeItem = it

		it.UnitPriceCents = req.UnitPriceCents
		it.SubtotalCents = req.UnitPriceCents * int64(it.Quantity)
		if err := tx.Model(&models.OrderItem{}).Where("id = ?", it.ID).
			Updates(map[string]any{"unit_price_cents": it.UnitPriceCents, "subtotal_cents": it.SubtotalCents}).Error; err != nil {
			return err
		}

		// 重新计算订单 total/pay（不触碰卡券/套餐/积分/抹零字段，仅重算 total/pay）
		var sumService int64
		var its []models.OrderItem
		if err := tx.Where("order_id = ?", o.ID).Find(&its).Error; err != nil {
			return err
		}
		for _, x := range its {
			sumService += x.SubtotalCents
		}
		var sumProducts int64
		_ = tx.Table("order_product_items").
			Where("order_id = ?", o.ID).
			Select("COALESCE(SUM(subtotal_cents),0)").Scan(&sumProducts).Error

		total := sumService + sumProducts
		pay := total - o.DiscountCents - o.CouponDiscountCents - o.PackageDiscountCents - o.PointsDiscountCents - o.RoundingCents
		if pay < 0 {
			pay = 0
		}
		if err := tx.Model(&models.Order{}).Where("id = ?", o.ID).
			Updates(map[string]any{"total_cents": total, "pay_cents": pay}).Error; err != nil {
			return err
		}
		_ = tx.First(&afterOrder, o.ID).Error
		_ = tx.First(&afterItem, it.ID).Error
		return nil
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "改价失败")
		return
	}

	WriteAuditLog(h.deps.DB, h.deps.Logger, c,
		"order_item_reprice",
		"order",
		id,
		gin.H{"order": beforeOrder, "item": beforeItem},
		gin.H{"order": afterOrder, "item": afterItem},
		strings.TrimSpace(req.Reason),
	)
	OK(c, gin.H{"ok": true})
}

// Refund 订单退款：将 paid 订单变为 refunded，并尽可能回滚余额/积分/券/套餐/耗材
// POST /api/v1/orders/:id/refund
func (h *OrderHandler) Refund(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req orderRefundReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	rules, _ := GetRulesConfig(h.deps.DB)
	if !rules.RefundEnabled {
		Fail(c, CodeBadRequest, "当前未开启退款功能")
		return
	}
	occurredAt := time.Now()
	if strings.TrimSpace(req.OccurredAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.OccurredAt))
		if err != nil {
			Fail(c, CodeBadRequest, "occurred_at 格式错误，应为 RFC3339")
			return
		}
		occurredAt = t
	}
	refundMethod := strings.TrimSpace(req.RefundMethod)
	if refundMethod == "" {
		refundMethod = string(models.PaymentMethodCash)
	}

	var before models.Order
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var o models.Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, id).Error; err != nil {
			return err
		}
		before = o
		if o.Status != models.OrderStatusPaid {
			return &apiError{msg: "仅支持对已支付订单退款"}
		}
		// 退款时间限制（若配置）
		if rules.RefundMaxDays > 0 && o.PaidAt != nil {
			deadline := o.PaidAt.Add(time.Duration(rules.RefundMaxDays) * 24 * time.Hour)
			if occurredAt.After(deadline) {
				return &apiError{msg: "已超过可退款时间范围"}
			}
		}

		fee := int64(float64(o.PayCents)*rules.RefundFeeRate + 0.5)
		if fee < 0 {
			fee = 0
		}
		if fee > o.PayCents {
			fee = o.PayCents
		}
		refund := o.PayCents - fee

		// 原路退：按 order_payments 分摊退款与手续费
		var payDetails []models.OrderPayment
		_ = tx.Where("order_id = ?", o.ID).Order("id ASC").Find(&payDetails).Error
		// 清理旧退款明细（理论上不应存在）
		_ = tx.Where("order_id = ?", o.ID).Delete(&models.OrderRefund{}).Error
		refundDetails := make([]models.OrderRefund, 0)

		totalPaid := int64(0)
		for _, p := range payDetails {
			if p.AmountCents > 0 {
				totalPaid += p.AmountCents
			}
		}
		if totalPaid <= 0 {
			totalPaid = o.PayCents
		}

		balanceRefundCents := int64(0)
		if len(payDetails) > 0 {
			feeAllocated := int64(0)
			for i, p := range payDetails {
				if p.AmountCents <= 0 {
					continue
				}
				partFee := int64(0)
				if i == len(payDetails)-1 {
					partFee = fee - feeAllocated
				} else {
					partFee = (fee * p.AmountCents) / totalPaid
					feeAllocated += partFee
				}
				if partFee < 0 {
					partFee = 0
				}
				if partFee > p.AmountCents {
					partFee = p.AmountCents
				}
				partRefund := p.AmountCents - partFee
				if partRefund < 0 {
					partRefund = 0
				}

				if p.Method == models.PaymentMethodBalance {
					balanceRefundCents += partRefund
				}
				refundDetails = append(refundDetails, models.OrderRefund{
					OrderID:     o.ID,
					Method:      p.Method,
					RefundCents: partRefund,
					FeeCents:    partFee,
					OccurredAt:  occurredAt,
					Note:        "订单退款原路退",
				})
			}

			// 兜底：确保金额一致（极端情况下因 payments 行包含 0 金额/或总和不等）
			sumRefund := int64(0)
			sumFee := int64(0)
			for _, r := range refundDetails {
				sumRefund += r.RefundCents
				sumFee += r.FeeCents
			}
			// 若不一致，则按订单口径修正最后一条
			if len(refundDetails) > 0 {
				last := &refundDetails[len(refundDetails)-1]
				if sumFee != fee {
					last.FeeCents += (fee - sumFee)
					if last.FeeCents < 0 {
						last.FeeCents = 0
					}
				}
				sumRefund = 0
				for _, r := range refundDetails {
					sumRefund += r.RefundCents
				}
				if sumRefund != refund {
					last.RefundCents += (refund - sumRefund)
					if last.RefundCents < 0 {
						last.RefundCents = 0
					}
				}
			}
		} else {
			// 兼容：历史单无支付明细时，按传入 refund_method 记录
			refundDetails = append(refundDetails, models.OrderRefund{
				OrderID:     o.ID,
				Method:      models.PaymentMethod(refundMethod),
				RefundCents: refund,
				FeeCents:    fee,
				OccurredAt:  occurredAt,
				Note:        "订单退款（无支付明细）",
			})
			if models.PaymentMethod(refundMethod) == models.PaymentMethodBalance {
				balanceRefundCents = refund
			}
		}
		for i := range refundDetails {
			if err := tx.Create(&refundDetails[i]).Error; err != nil {
				return err
			}
		}

		// 返还耗材：按 related_order_id 的 consume 流水反向入库
		var mvs []models.InventoryMovement
		_ = tx.Where("related_order_id = ? AND reason = ?", o.ID, models.InventoryMovementReasonConsume).Find(&mvs).Error
		for _, mv := range mvs {
			need := -mv.QtyDelta
			if need <= 0 {
				continue
			}
			var item models.InventoryItem
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, mv.ItemID).Error; err != nil {
				return err
			}
			before := item.StockQty
			after := before + need
			if err := tx.Model(&models.InventoryItem{}).Where("id = ?", item.ID).Update("stock_qty", after).Error; err != nil {
				return err
			}
			row := models.InventoryMovement{
				ItemID:         item.ID,
				Type:           models.InventoryMovementTypeIn,
				Reason:         models.InventoryMovementReasonAdjust,
				QtyDelta:       need,
				BeforeQty:      before,
				AfterQty:       after,
				OccurredAt:     occurredAt,
				RelatedOrderID: &o.ID,
				Note:           "订单退款返还耗材",
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}

		// 返还“商品售卖”：按 related_order_id 的 sale 流水反向入库
		var saleMvs []models.InventoryMovement
		_ = tx.Where("related_order_id = ? AND reason = ?", o.ID, models.InventoryMovementReasonSale).Find(&saleMvs).Error
		for _, mv := range saleMvs {
			need := -mv.QtyDelta
			if need <= 0 {
				continue
			}
			var item models.InventoryItem
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, mv.ItemID).Error; err != nil {
				return err
			}
			before := item.StockQty
			after := before + need
			if err := tx.Model(&models.InventoryItem{}).Where("id = ?", item.ID).Update("stock_qty", after).Error; err != nil {
				return err
			}
			row := models.InventoryMovement{
				ItemID:         item.ID,
				Type:           models.InventoryMovementTypeIn,
				Reason:         models.InventoryMovementReasonSaleRefund,
				QtyDelta:       need,
				BeforeQty:      before,
				AfterQty:       after,
				OccurredAt:     occurredAt,
				RelatedOrderID: &o.ID,
				Note:           "订单退款返还售卖商品",
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}

		// 返还卡券：若本单核销
		if o.CouponID != nil && o.MemberID != nil && *o.CouponID > 0 {
			var cp models.MemberCoupon
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&cp, *o.CouponID).Error; err == nil {
				if cp.MemberID == *o.MemberID && cp.RelatedOrderID != nil && *cp.RelatedOrderID == o.ID && cp.Status == models.CouponStatusUsed {
					_ = tx.Model(&models.MemberCoupon{}).Where("id = ?", cp.ID).Updates(map[string]any{
						"status":           models.CouponStatusUnused,
						"used_at":          nil,
						"related_order_id": nil,
					}).Error
				}
			}
		}

		// 返还套餐次数：回滚本单消耗记录
		if o.MemberPackageID != nil && o.MemberID != nil && *o.MemberPackageID > 0 {
			var recs []models.PackageConsumeRecord
			_ = tx.Where("related_order_id = ? AND member_package_id = ?", o.ID, *o.MemberPackageID).Find(&recs).Error
			if len(recs) > 0 {
				var mp models.MemberPackage
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", *o.MemberPackageID).First(&mp).Error; err == nil {
					addBack := int32(0)
					for _, r := range recs {
						addBack += r.ConsumeTimes
					}
					after := mp.RemainingTimes + addBack
					if err := tx.Model(&models.MemberPackage{}).Where("id = ?", mp.ID).
						Updates(map[string]any{"remaining_times": after, "status": "active"}).Error; err != nil {
						return err
					}
					_ = tx.Where("related_order_id = ? AND member_package_id = ?", o.ID, mp.ID).Delete(&models.PackageConsumeRecord{}).Error
				}
			}
		}

		// 返还余额：严格原路退，仅对 balance 渠道退款部分退回到余额
		if o.MemberID != nil && *o.MemberID > 0 && balanceRefundCents > 0 {
			if err := h.refundWallet(tx, *o.MemberID, o.ID, balanceRefundCents, occurredAt); err != nil {
				return err
			}
		}

		// 回滚积分：找出本单积分赠送记录并扣回
		if o.MemberID != nil && *o.MemberID > 0 {
			var txns []models.PointsTransaction
			_ = tx.Where("related_order_id = ? AND type = ?", o.ID, models.PointsTxnTypeEarn).Find(&txns).Error
			sum := int64(0)
			for _, t := range txns {
				if t.Delta > 0 {
					sum += t.Delta
				}
			}
			if sum > 0 {
				if err := h.adjustPoints(tx, *o.MemberID, o.ID, -sum, "订单退款扣回积分", occurredAt); err != nil {
					return err
				}
			}

			// 回滚“积分抵现”支出：找出本单 spend 记录并返还
			var spends []models.PointsTransaction
			_ = tx.Where("related_order_id = ? AND type = ?", o.ID, models.PointsTxnTypeSpend).Find(&spends).Error
			spent := int64(0)
			for _, t := range spends {
				if t.Delta < 0 {
					spent += -t.Delta
				}
			}
			if spent > 0 {
				if err := h.adjustPoints(tx, *o.MemberID, o.ID, spent, "订单退款返还积分抵现", occurredAt); err != nil {
					return err
				}
			}
		}

		updates := map[string]any{
			"status":           models.OrderStatusRefunded,
			"refunded_at":      &occurredAt,
			"refund_cents":     refund,
			"refund_fee_cents": fee,
			"refund_note":      strings.TrimSpace(req.Note),
			// payment 明细>=2 则记 mixed，否则记唯一渠道
			"refund_method": func() string {
				if len(refundDetails) >= 2 {
					return string(models.PaymentMethodMixed)
				}
				if len(refundDetails) == 1 {
					return string(refundDetails[0].Method)
				}
				return refundMethod
			}(),
			"refund_occurred_at": &occurredAt,
		}
		return tx.Model(&models.Order{}).Where("id = ?", o.ID).Updates(updates).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "退款失败")
		return
	}
	// 业务级审计：退款（结构化记录前后订单快照）
	var after models.Order
	_ = h.deps.DB.First(&after, id).Error
	WriteAuditLog(h.deps.DB, h.deps.Logger, c,
		"refund",
		"order",
		id,
		before,
		after,
		strings.TrimSpace(req.Note),
	)
	OK(c, gin.H{"ok": true})
}

func (h *OrderHandler) refundWallet(tx *gorm.DB, memberID uint64, orderID uint64, amountCents int64, occurredAt time.Time) error {
	// 行锁
	var w models.MemberWallet
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("member_id = ?", memberID).First(&w).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			w = models.MemberWallet{MemberID: memberID, BalanceCents: 0, GiftCents: 0}
			if err := tx.Create(&w).Error; err != nil {
				return err
			}
		} else {
			return err
		}
	}
	w.BalanceCents += amountCents
	if err := tx.Model(&models.MemberWallet{}).Where("id = ?", w.ID).
		Update("balance_cents", w.BalanceCents).Error; err != nil {
		return err
	}
	txn := models.WalletTransaction{
		MemberID:          memberID,
		Type:              models.WalletTxnTypeRefund,
		DeltaCents:        amountCents,
		BalanceAfterCents: w.BalanceCents,
		GiftAfterCents:    w.GiftCents,
		RelatedOrderID:    &orderID,
		Note:              "订单退款返还余额",
		OccurredAt:        occurredAt,
	}
	return tx.Create(&txn).Error
}

func (h *OrderHandler) adjustPoints(tx *gorm.DB, memberID uint64, orderID uint64, delta int64, note string, occurredAt time.Time) error {
	var p models.MemberPoints
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("member_id = ?", memberID).First(&p).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			p = models.MemberPoints{MemberID: memberID, Points: 0}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		} else {
			return err
		}
	}
	after := p.Points + delta
	if after < 0 {
		after = 0
	}
	if err := tx.Model(&models.MemberPoints{}).Where("id = ?", p.ID).Update("points", after).Error; err != nil {
		return err
	}
	txn := models.PointsTransaction{
		MemberID:       memberID,
		Type:           models.PointsTxnTypeAdjust,
		Delta:          delta,
		After:          after,
		RelatedOrderID: &orderID,
		Note:           note,
		OccurredAt:     occurredAt,
	}
	return tx.Create(&txn).Error
}

// getTechnicianMonthlyRateDB 获取技师月业绩阶梯提成比例（使用指定 DB 连接，便于在事务内调用）
func (h *OrderHandler) getTechnicianMonthlyRateDB(db *gorm.DB, technicianID uint64, paidAt time.Time, currentPay int64) (float64, error) {
	// 找到启用的提成规则（当前先支持一套全局规则）
	var rule models.CommissionRule
	if err := db.Where("is_active = 1 AND type = ?", models.CommissionRuleTypeTechnicianMonthly).
		Order("id DESC").First(&rule).Error; err != nil {
		// 未配置规则：默认 0
		return 0, nil
	}

	monthStart := time.Date(paidAt.Year(), paidAt.Month(), 1, 0, 0, 0, 0, paidAt.Location())
	monthEnd := monthStart.AddDate(0, 1, 0)

	var sum int64
	if err := db.Model(&models.Order{}).
		Where("technician_id = ? AND status = ? AND paid_at >= ? AND paid_at < ?",
			technicianID, models.OrderStatusPaid, monthStart, monthEnd).
		Select("COALESCE(SUM(pay_cents), 0)").Scan(&sum).Error; err != nil {
		return 0, err
	}
	monthlyTotal := sum + currentPay

	// 取满足 monthly_total >= min 的最大档位
	var tier models.CommissionRuleTier
	if err := db.Where("rule_id = ? AND min_amount_cents <= ?", rule.ID, monthlyTotal).
		Order("min_amount_cents DESC").First(&tier).Error; err != nil {
		return 0, nil
	}
	return tier.Rate, nil
}

func (h *OrderHandler) consumeWallet(tx *gorm.DB, memberID uint64, orderID uint64, payCents int64, occurredAt time.Time) error {
	// 行锁
	var w models.MemberWallet
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("member_id = ?", memberID).First(&w).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return &apiError{msg: "会员余额不足"}
		}
		return err
	}
	if w.BalanceCents+w.GiftCents < payCents {
		return &apiError{msg: "会员余额不足"}
	}

	need := payCents
	useGift := int64(0)
	if w.GiftCents > 0 {
		useGift = min64(w.GiftCents, need)
		w.GiftCents -= useGift
		need -= useGift
	}
	if need > 0 {
		w.BalanceCents -= need
	}

	if err := tx.Model(&models.MemberWallet{}).Where("id = ?", w.ID).
		Updates(map[string]any{"balance_cents": w.BalanceCents, "gift_cents": w.GiftCents}).Error; err != nil {
		return err
	}

	delta := -payCents
	txn := models.WalletTransaction{
		MemberID:          memberID,
		Type:              models.WalletTxnTypeConsume,
		DeltaCents:        delta,
		BalanceAfterCents: w.BalanceCents,
		GiftAfterCents:    w.GiftCents,
		RelatedOrderID:    &orderID,
		Note:              "订单余额支付",
		OccurredAt:        occurredAt,
	}
	return tx.Create(&txn).Error
}

func (h *OrderHandler) addPoints(tx *gorm.DB, memberID uint64, orderID uint64, delta int64, occurredAt time.Time) error {
	var p models.MemberPoints
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("member_id = ?", memberID).First(&p).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			p = models.MemberPoints{MemberID: memberID, Points: 0}
			if err := tx.Create(&p).Error; err != nil {
				return err
			}
		} else {
			return err
		}
	}
	after := p.Points + delta
	if after < 0 {
		after = 0
	}
	if err := tx.Model(&models.MemberPoints{}).Where("id = ?", p.ID).Update("points", after).Error; err != nil {
		return err
	}
	txn := models.PointsTransaction{
		MemberID:       memberID,
		Type:           models.PointsTxnTypeEarn,
		Delta:          delta,
		After:          after,
		RelatedOrderID: &orderID,
		Note:           "订单赠送积分",
		OccurredAt:     occurredAt,
	}
	return tx.Create(&txn).Error
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// deductMaterialsForOrder 根据服务项目耗材配置自动扣减库存
func (h *OrderHandler) deductMaterialsForOrder(tx *gorm.DB, orderID uint64, items []models.OrderItem, occurredAt time.Time) error {
	// 1) 聚合：service_item_id -> order quantity
	serviceQty := map[uint64]int64{}
	for _, it := range items {
		if it.ServiceItemID == 0 {
			continue
		}
		qty := int64(it.Quantity)
		if qty <= 0 {
			qty = 1
		}
		serviceQty[it.ServiceItemID] += qty
	}
	if len(serviceQty) == 0 {
		return nil
	}

	serviceIDs := make([]uint64, 0, len(serviceQty))
	for sid := range serviceQty {
		serviceIDs = append(serviceIDs, sid)
	}

	// 2) 查耗材配置
	var mats []models.ServiceItemMaterial
	if err := tx.Where("service_item_id IN ?", serviceIDs).Find(&mats).Error; err != nil {
		return err
	}
	if len(mats) == 0 {
		return nil
	}

	// 3) 聚合：inventory_item_id -> required qty
	required := map[uint64]int64{}
	for _, m := range mats {
		sq := serviceQty[m.ServiceItemID]
		q := m.Qty
		if q <= 0 {
			q = 1
		}
		required[m.InventoryItemID] += q * sq
	}

	// 4) 逐个扣减（加行锁防并发超扣）
	for invID, need := range required {
		if need <= 0 {
			continue
		}
		var item models.InventoryItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, invID).Error; err != nil {
			return err
		}
		before := item.StockQty
		after := before - need
		if after < 0 {
			return &apiError{msg: "库存不足（自动扣减耗材失败）"}
		}
		if err := tx.Model(&models.InventoryItem{}).Where("id = ?", item.ID).Update("stock_qty", after).Error; err != nil {
			return err
		}
		mv := models.InventoryMovement{
			ItemID:         item.ID,
			Type:           models.InventoryMovementTypeOut,
			Reason:         models.InventoryMovementReasonConsume,
			QtyDelta:       -need,
			BeforeQty:      before,
			AfterQty:       after,
			OccurredAt:     occurredAt,
			RelatedOrderID: &orderID,
			Note:           "开单自动扣减耗材",
		}
		if err := tx.Create(&mv).Error; err != nil {
			return err
		}
	}

	return nil
}

// deductProductsForOrder 商品售卖出库（库存商品行）
func (h *OrderHandler) deductProductsForOrder(tx *gorm.DB, orderID uint64, items []models.OrderProductItem, occurredAt time.Time) error {
	if len(items) == 0 {
		return nil
	}
	for _, it := range items {
		if it.InventoryItemID == 0 || it.Quantity <= 0 {
			continue
		}
		var inv models.InventoryItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inv, it.InventoryItemID).Error; err != nil {
			return err
		}
		if inv.Type != models.InventoryItemTypeProduct {
			continue
		}
		if inv.StockQty < it.Quantity {
			return &apiError{msg: "库存不足"}
		}
		before := inv.StockQty
		after := before - it.Quantity
		if err := tx.Model(&models.InventoryItem{}).Where("id = ?", inv.ID).Update("stock_qty", after).Error; err != nil {
			return err
		}
		mv := models.InventoryMovement{
			ItemID:         inv.ID,
			Type:           models.InventoryMovementTypeOut,
			Reason:         models.InventoryMovementReasonSale,
			QtyDelta:       -it.Quantity,
			BeforeQty:      before,
			AfterQty:       after,
			OccurredAt:     occurredAt,
			RelatedOrderID: &orderID,
			Note:           "订单商品售卖出库",
		}
		if err := tx.Create(&mv).Error; err != nil {
			return err
		}
	}
	return nil
}

// getTechnicianMonthlyRate 获取技师月业绩阶梯提成比例
//
// 说明：
// - 月业绩统计口径：订单 pay_cents（实付）
// - 计算当前订单时，会把本单 pay_cents 计入月业绩（sum + currentPay）
func (h *OrderHandler) getTechnicianMonthlyRate(technicianID uint64, paidAt time.Time, currentPay int64) (float64, error) {
	// 兼容旧调用：直接用默认 DB
	return h.getTechnicianMonthlyRateDB(h.deps.DB, technicianID, paidAt, currentPay)
}

// allocatePayAndCommission 按比例分摊实付金额，并计算明细提成
//
// rate：提成比例（例如 0.3000）
func allocatePayAndCommission(items []models.OrderItem, payCents, totalSubtotal int64, rate float64) {
	if len(items) == 0 {
		return
	}
	if totalSubtotal <= 0 {
		for i := range items {
			items[i].AllocatedPayCents = 0
			items[i].CommissionCents = int64(float64(items[i].AllocatedPayCents)*rate+0.5) + items[i].ManualFeeCents
		}
		return
	}

	allocatedSum := int64(0)
	for i := range items {
		if i == len(items)-1 {
			items[i].AllocatedPayCents = payCents - allocatedSum
		} else {
			alloc := int64(float64(payCents) * (float64(items[i].SubtotalCents) / float64(totalSubtotal)))
			items[i].AllocatedPayCents = alloc
			allocatedSum += alloc
		}
		items[i].CommissionCents = int64(float64(items[i].AllocatedPayCents)*rate+0.5) + items[i].ManualFeeCents
	}
}

// allocatePayOnly 按小计比例分摊实付金额（不计算提成）
func allocatePayOnly(items []models.OrderItem, payCents, totalSubtotal int64) {
	if len(items) == 0 {
		return
	}
	if totalSubtotal <= 0 {
		for i := range items {
			items[i].AllocatedPayCents = 0
		}
		return
	}
	allocatedSum := int64(0)
	for i := range items {
		if i == len(items)-1 {
			items[i].AllocatedPayCents = payCents - allocatedSum
		} else {
			alloc := int64(float64(payCents) * (float64(items[i].SubtotalCents) / float64(totalSubtotal)))
			items[i].AllocatedPayCents = alloc
			allocatedSum += alloc
		}
	}
}

func allocateProductPayAndCommission(items []models.OrderProductItem, payCents, totalSubtotal int64, rate float64) {
	if len(items) == 0 {
		return
	}
	if totalSubtotal <= 0 {
		for i := range items {
			items[i].AllocatedPayCents = 0
			items[i].CommissionCents = int64(float64(items[i].AllocatedPayCents)*rate + 0.5)
		}
		return
	}
	allocatedSum := int64(0)
	for i := range items {
		if i == len(items)-1 {
			items[i].AllocatedPayCents = payCents - allocatedSum
		} else {
			alloc := int64(float64(payCents) * (float64(items[i].SubtotalCents) / float64(totalSubtotal)))
			items[i].AllocatedPayCents = alloc
			allocatedSum += alloc
		}
		items[i].CommissionCents = int64(float64(items[i].AllocatedPayCents)*rate + 0.5)
	}
}

func allocatePackageValue(items []models.OrderItem, packageDiscountCents, totalSubtotal int64) []int64 {
	out := make([]int64, len(items))
	if len(items) == 0 || packageDiscountCents <= 0 || totalSubtotal <= 0 {
		return out
	}
	sum := int64(0)
	for i := range items {
		if i == len(items)-1 {
			out[i] = packageDiscountCents - sum
		} else {
			v := int64(float64(packageDiscountCents) * (float64(items[i].SubtotalCents) / float64(totalSubtotal)))
			out[i] = v
			sum += v
		}
	}
	return out
}

// applyRounding 根据抹零规则处理金额（单位：分）
func applyRounding(payCents int64, rule RoundingRule) int64 {
	if payCents <= 0 {
		return 0
	}
	switch rule {
	case RoundingRuleFloorYuan:
		return (payCents / 100) * 100
	case RoundingRuleFloorJiao:
		return (payCents / 10) * 10
	case RoundingRuleRoundYuan:
		// 四舍五入到元：+50 分后再截断
		return ((payCents + 50) / 100) * 100
	case RoundingRuleNone:
		fallthrough
	default:
		return payCents
	}
}

// List 订单列表（分页/筛选）
func (h *OrderHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	status := strings.TrimSpace(c.Query("status"))
	keyword := strings.TrimSpace(c.Query("keyword"))
	dateStr := strings.TrimSpace(c.Query("date")) // YYYY-MM-DD

	q := h.deps.DB.Model(&models.Order{})
	if status != "" {
		q = q.Where("orders.status = ?", status)
	}
	if dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("COALESCE(orders.paid_at, orders.created_at) >= ? AND COALESCE(orders.paid_at, orders.created_at) < ?", start, end)
		}
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Joins("LEFT JOIN members m ON m.id = orders.member_id")
		cond := "(orders.guest_phone LIKE ? OR orders.guest_name LIKE ? OR m.phone LIKE ? OR m.name LIKE ?)"
		args := []any{like, like, like, like}
		// 纯数字时：支持订单号精确匹配（并入同一个 WHERE，避免 OR 破坏其他过滤条件）
		if id, err := strconv.ParseUint(keyword, 10, 64); err == nil && id > 0 {
			cond = "( " + cond + " OR orders.id = ? )"
			args = append(args, id)
		}
		q = q.Where(cond, args...)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	var rows []models.Order
	if err := q.Order("orders.id DESC").
		Limit(pageSize).Offset((page - 1) * pageSize).
		Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows, "page": page, "page_size": pageSize, "total": total})
}

// ExportCSV 导出订单 CSV（用于对账）
// GET /api/v1/orders/export.csv?date=2026-04-20&status=paid&keyword=xxx
func (h *OrderHandler) ExportCSV(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	keyword := strings.TrimSpace(c.Query("keyword"))
	dateStr := strings.TrimSpace(c.Query("date")) // YYYY-MM-DD（与列表一致）

	q := h.deps.DB.Model(&models.Order{}).Select("orders.*")
	if status != "" {
		q = q.Where("orders.status = ?", status)
	}
	if dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("COALESCE(orders.paid_at, orders.created_at) >= ? AND COALESCE(orders.paid_at, orders.created_at) < ?", start, end)
		}
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Joins("LEFT JOIN members m ON m.id = orders.member_id")
		cond := "(orders.guest_phone LIKE ? OR orders.guest_name LIKE ? OR m.phone LIKE ? OR m.name LIKE ?)"
		args := []any{like, like, like, like}
		if id, err := strconv.ParseUint(keyword, 10, 64); err == nil && id > 0 {
			cond = "( " + cond + " OR orders.id = ? )"
			args = append(args, id)
		}
		q = q.Where(cond, args...)
	}

	// 限制导出条数，避免一次性过大
	var rows []models.Order
	if err := q.Order("orders.id DESC").Limit(5000).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "导出失败")
		return
	}

	ids := make([]uint64, 0, len(rows))
	for _, o := range rows {
		ids = append(ids, o.ID)
	}

	// 支付明细按渠道汇总
	type pRow struct {
		OrderID     uint64
		Method      string
		AmountCents int64
	}
	pmap := map[uint64]map[string]int64{}
	if len(ids) > 0 {
		var ps []pRow
		_ = h.deps.DB.Table("order_payments").
			Select("order_id, method, COALESCE(SUM(amount_cents),0) AS amount_cents").
			Where("order_id IN ?", ids).
			Group("order_id, method").
			Find(&ps).Error
		for _, r := range ps {
			if _, ok := pmap[r.OrderID]; !ok {
				pmap[r.OrderID] = map[string]int64{}
			}
			pmap[r.OrderID][r.Method] = r.AmountCents
		}
	}

	// CSV
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{
		"订单ID", "小票号", "状态", "时间", "客户", "应收(元)", "支付方式",
		"现金(元)", "微信(元)", "支付宝(元)", "银行卡(元)", "余额(元)", "其他(元)",
		"手工优惠(元)", "卡券优惠(元)", "套餐抵扣(元)", "积分抵现(元)", "抹零(元)",
		"备注",
	})
	for _, o := range rows {
		t := o.CreatedAt
		if o.PaidAt != nil {
			t = *o.PaidAt
		}
		customer := "-"
		if o.MemberID != nil && *o.MemberID > 0 {
			customer = fmt.Sprintf("会员#%d", *o.MemberID)
		} else if strings.TrimSpace(o.GuestName) != "" {
			customer = o.GuestName
		} else if strings.TrimSpace(o.GuestPhone) != "" {
			customer = o.GuestPhone
		}
		pm := pmap[o.ID]
		cash := pm["cash"]
		wechat := pm["wechat"]
		alipay := pm["alipay"]
		bank := pm["bank"]
		balance := pm["balance"]
		other := pm["other"]

		_ = w.Write([]string{
			fmt.Sprintf("%d", o.ID),
			o.ReceiptNo,
			string(o.Status),
			t.Format("2006-01-02 15:04:05"),
			customer,
			fmt.Sprintf("%.2f", float64(o.PayCents)/100.0),
			string(o.PaymentMethod),
			fmt.Sprintf("%.2f", float64(cash)/100.0),
			fmt.Sprintf("%.2f", float64(wechat)/100.0),
			fmt.Sprintf("%.2f", float64(alipay)/100.0),
			fmt.Sprintf("%.2f", float64(bank)/100.0),
			fmt.Sprintf("%.2f", float64(balance)/100.0),
			fmt.Sprintf("%.2f", float64(other)/100.0),
			fmt.Sprintf("%.2f", float64(o.DiscountCents)/100.0),
			fmt.Sprintf("%.2f", float64(o.CouponDiscountCents)/100.0),
			fmt.Sprintf("%.2f", float64(o.PackageDiscountCents)/100.0),
			fmt.Sprintf("%.2f", float64(o.PointsDiscountCents)/100.0),
			fmt.Sprintf("%.2f", float64(o.RoundingCents)/100.0),
			o.Note,
		})
	}
	w.Flush()

	filename := "orders.csv"
	if dateStr != "" {
		filename = fmt.Sprintf("订单_%s.csv", dateStr)
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(200, "text/csv; charset=utf-8", buf.Bytes())
}

// Get 订单详情（含明细与服务项信息）
func (h *OrderHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var order models.Order
	if err := h.deps.DB.First(&order, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "订单不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var items []models.OrderItem
	_ = h.deps.DB.Where("order_id = ?", order.ID).Find(&items).Error

	var productItems []models.OrderProductItem
	_ = h.deps.DB.Where("order_id = ?", order.ID).Find(&productItems).Error

	var pays []models.OrderPayment
	_ = h.deps.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&pays).Error

	var refunds []models.OrderRefund
	_ = h.deps.DB.Where("order_id = ?", order.ID).Order("id ASC").Find(&refunds).Error

	serviceIDs := make([]uint64, 0, len(items))
	for _, it := range items {
		serviceIDs = append(serviceIDs, it.ServiceItemID)
	}
	var services []models.ServiceItem
	if len(serviceIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", serviceIDs).Find(&services).Error
	}

	invIDs := make([]uint64, 0, len(productItems))
	for _, it := range productItems {
		invIDs = append(invIDs, it.InventoryItemID)
	}
	var invs []models.InventoryItem
	if len(invIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", invIDs).Find(&invs).Error
	}

	OK(c, gin.H{
		"order":           order,
		"items":           items,
		"product_items":   productItems,
		"payments":        pays,
		"refunds":         refunds,
		"service_items":   services,
		"inventory_items": invs,
	})
}
