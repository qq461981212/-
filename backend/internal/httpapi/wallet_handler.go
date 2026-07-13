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

// WalletHandler 储值/余额体系（充值、余额查询、流水）
//
// 说明：
// - 一期不接线上支付，这里所有充值都按“线下已收款记账”
// - 金额单位：分（cents）
type WalletHandler struct {
	deps Dependencies
}

func NewWalletHandler(deps Dependencies) *WalletHandler {
	return &WalletHandler{deps: deps}
}

// GetWallet 获取会员储值账户
// GET /api/v1/members/:id/wallet
func (h *WalletHandler) GetWallet(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	// 会员必须存在
	var m models.Member
	if err := h.deps.DB.First(&m, memberID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "会员不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var w models.MemberWallet
	if err := h.deps.DB.Where("member_id = ?", memberID).First(&w).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			OK(c, models.MemberWallet{MemberID: memberID, BalanceCents: 0, GiftCents: 0})
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, w)
}

// ListWalletTransactions 余额变动明细
// GET /api/v1/members/:id/wallet_transactions?page=1&page_size=50
func (h *WalletHandler) ListWalletTransactions(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}

	q := h.deps.DB.Model(&models.WalletTransaction{}).Where("member_id = ?", memberID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	var rows []models.WalletTransaction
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

type rechargeReq struct {
	PayCents      int64                `json:"pay_cents"`     // 实收金额（分）
	GiftCents     int64                `json:"gift_cents"`    // 赠送金额（分）
	TechnicianID  uint64               `json:"technician_id"` // 经手员工（可选）
	PaymentMethod models.PaymentMethod `json:"payment_method"`
	Note          string               `json:"note"`
}

// ListRechargeOrders 充值单列表
// GET /api/v1/members/:id/recharge_orders?page=1&page_size=50
func (h *WalletHandler) ListRechargeOrders(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}

	q := h.deps.DB.Model(&models.RechargeOrder{}).Where("member_id = ?", memberID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	var rows []models.RechargeOrder
	if err := q.Order("paid_at DESC, id DESC").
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

// CreateRecharge 线下充值（记账 + 入余额）
// POST /api/v1/members/:id/recharge_orders
func (h *WalletHandler) CreateRecharge(c *gin.Context) {
	memberID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || memberID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var req rechargeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.PayCents <= 0 {
		Fail(c, CodeBadRequest, "充值金额必须大于 0")
		return
	}
	if req.GiftCents < 0 {
		req.GiftCents = 0
	}
	// 提成（按实收，不含赠送）
	rules, _ := GetRulesConfig(h.deps.DB)
	rechargeRate := rules.RechargeCommissionRate
	if rechargeRate < 0 {
		rechargeRate = 0
	}
	if rechargeRate > 1 {
		rechargeRate = 1
	}
	commission := int64(float64(req.PayCents)*rechargeRate + 0.5)

	// 若未手填赠送，则按当前活动自动计算（充值阶梯/会员日/限时活动）
	campaignID := (*uint64)(nil)
	campaignName := ""
	if req.GiftCents == 0 {
		gift, cid, cname := calcRechargeGift(h.deps.DB, time.Now(), req.PayCents)
		if gift > 0 {
			req.GiftCents = gift
			campaignID = cid
			campaignName = cname
		}
	}

	payMethod := req.PaymentMethod
	if payMethod == "" {
		payMethod = models.PaymentMethodCash
	}
	// 充值本身不能用余额支付
	if payMethod == models.PaymentMethodBalance {
		Fail(c, CodeBadRequest, "充值支付方式不支持余额")
		return
	}

	// 会员必须存在
	var m models.Member
	if err := h.deps.DB.First(&m, memberID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "会员不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	now := time.Now()
	note := strings.TrimSpace(req.Note)
	if note == "" {
		note = "会员充值"
	}

	var created models.RechargeOrder
	var walletAfter models.MemberWallet

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		created = models.RechargeOrder{
			MemberID:        memberID,
			TechnicianID:    req.TechnicianID,
			PayCents:        req.PayCents,
			GiftCents:       req.GiftCents,
			CampaignID:      campaignID,
			CampaignName:    campaignName,
			CommissionCents: commission,
			PaymentMethod:   payMethod,
			Status:          "paid",
			PaidAt:          &now,
			Note:            note,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}

		// 行锁 + upsert
		var w models.MemberWallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("member_id = ?", memberID).First(&w).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				w = models.MemberWallet{MemberID: memberID, BalanceCents: 0, GiftCents: 0}
				if err := tx.Create(&w).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		w.BalanceCents += req.PayCents
		w.GiftCents += req.GiftCents
		if err := tx.Model(&models.MemberWallet{}).Where("id = ?", w.ID).
			Updates(map[string]any{"balance_cents": w.BalanceCents, "gift_cents": w.GiftCents}).Error; err != nil {
			return err
		}
		walletAfter = w

		// 余额流水（delta = pay + gift）
		delta := req.PayCents + req.GiftCents
		wt := models.WalletTransaction{
			MemberID:          memberID,
			Type:              models.WalletTxnTypeRecharge,
			DeltaCents:        delta,
			BalanceAfterCents: w.BalanceCents,
			GiftAfterCents:    w.GiftCents,
			Note:              note,
			OccurredAt:        now,
		}
		if err := tx.Create(&wt).Error; err != nil {
			return err
		}

		// 台账收入：只记录“实收金额”（gift 不算现金收入）
		catID, err := ensureRechargeLedgerCategory(tx)
		if err != nil {
			return err
		}
		le := models.LedgerEntry{
			Type:          models.LedgerTypeIncome,
			CategoryID:    catID,
			AmountCents:   req.PayCents,
			PaymentMethod: payMethod,
			OccurredAt:    now,
			Note:          "会员充值（线下收款）",
		}
		return tx.Create(&le).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "充值失败")
		return
	}

	OK(c, gin.H{
		"recharge_order": created,
		"wallet":         walletAfter,
	})
}

// ensureRechargeLedgerCategory 确保存在“充值收入”台账分类，返回 category_id
func ensureRechargeLedgerCategory(tx *gorm.DB) (uint64, error) {
	var cat models.LedgerCategory
	err := tx.Where("type = ? AND name = ?", models.LedgerTypeIncome, "充值收入").First(&cat).Error
	if err == nil {
		return cat.ID, nil
	}
	if err != gorm.ErrRecordNotFound {
		return 0, err
	}
	cat = models.LedgerCategory{
		Type:     models.LedgerTypeIncome,
		Name:     "充值收入",
		Sort:     90,
		IsActive: true,
	}
	if err := tx.Create(&cat).Error; err != nil {
		return 0, err
	}
	return cat.ID, nil
}
