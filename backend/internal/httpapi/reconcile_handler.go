package httpapi

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// ReconcileHandler 对账中心（按日/按支付方式汇总）
type ReconcileHandler struct {
	deps Dependencies
}

func NewReconcileHandler(deps Dependencies) *ReconcileHandler {
	return &ReconcileHandler{deps: deps}
}

// Day 对账（日）
// GET /api/v1/reconcile/day?date=2026-04-20
func (h *ReconcileHandler) Day(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	// 订单收入：按支付明细聚合（仅 paid）
	type pRow struct {
		Method      string
		AmountCents int64
	}
	ordersByMethod := map[string]int64{}
	var payRows []pRow
	_ = h.deps.DB.Table("order_payments op").
		Select("op.method AS method, COALESCE(SUM(op.amount_cents),0) AS amount_cents").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, dayStart, dayEnd).
		Group("op.method").
		Find(&payRows).Error
	for _, r := range payRows {
		ordersByMethod[r.Method] = r.AmountCents
	}

	// 退款：按退款明细聚合（按退款发生时间 occurred_at）
	refundsByMethod := map[string]int64{}
	feesByMethod := map[string]int64{}
	type rRow struct {
		Method      string
		RefundCents int64
		FeeCents    int64
	}
	var refundRows []rRow
	_ = h.deps.DB.Table("order_refunds").
		Select("method, COALESCE(SUM(refund_cents),0) AS refund_cents, COALESCE(SUM(fee_cents),0) AS fee_cents").
		Where("occurred_at >= ? AND occurred_at < ?", dayStart, dayEnd).
		Group("method").
		Find(&refundRows).Error
	for _, r := range refundRows {
		refundsByMethod[r.Method] = r.RefundCents
		feesByMethod[r.Method] = r.FeeCents
	}

	// 台账：按支付方式聚合（发生时间 occurred_at）
	ledgerIncomeByMethod := map[string]int64{}
	ledgerExpenseByMethod := map[string]int64{}
	type lRow struct {
		Method      string
		AmountCents int64
	}
	var lin []lRow
	_ = h.deps.DB.Model(&models.LedgerEntry{}).
		Select("payment_method AS method, COALESCE(SUM(amount_cents),0) AS amount_cents").
		Where("type = ? AND occurred_at >= ? AND occurred_at < ?", models.LedgerTypeIncome, dayStart, dayEnd).
		Group("payment_method").
		Find(&lin).Error
	for _, r := range lin {
		ledgerIncomeByMethod[r.Method] = r.AmountCents
	}
	var lex []lRow
	_ = h.deps.DB.Model(&models.LedgerEntry{}).
		Select("payment_method AS method, COALESCE(SUM(amount_cents),0) AS amount_cents").
		Where("type = ? AND occurred_at >= ? AND occurred_at < ?", models.LedgerTypeExpense, dayStart, dayEnd).
		Group("payment_method").
		Find(&lex).Error
	for _, r := range lex {
		ledgerExpenseByMethod[r.Method] = r.AmountCents
	}

	// 采购入库成本：按采购单 occurred_at 聚合（received）
	var purchaseCost int64
	_ = h.deps.DB.Model(&models.PurchaseOrder{}).
		Where("status = ? AND occurred_at >= ? AND occurred_at < ?", models.PurchaseOrderStatusReceived, dayStart, dayEnd).
		Select("COALESCE(SUM(total_cost_cents),0)").Scan(&purchaseCost).Error

	// 汇总：按支付方式计算净额（订单 - 退款 + 台账收入 - 台账支出）
	methods := []string{string(models.PaymentMethodCash), string(models.PaymentMethodWeChat), string(models.PaymentMethodAlipay), string(models.PaymentMethodBank), string(models.PaymentMethodBalance), string(models.PaymentMethodOther)}
	netByMethod := map[string]int64{}
	for _, m := range methods {
		netByMethod[m] = ordersByMethod[m] - refundsByMethod[m] + ledgerIncomeByMethod[m] - ledgerExpenseByMethod[m]
	}

	OK(c, gin.H{
		"date": dayStart.Format("2006-01-02"),
		"range": gin.H{
			"start": dayStart.Format(time.RFC3339),
			"end":   dayEnd.Format(time.RFC3339),
		},
		"orders_by_method":         ordersByMethod,
		"refunds_by_method":        refundsByMethod,
		"refund_fees_by_method":    feesByMethod,
		"ledger_income_by_method":  ledgerIncomeByMethod,
		"ledger_expense_by_method": ledgerExpenseByMethod,
		"net_by_method":            netByMethod,
		"purchase_cost_cents":      purchaseCost,
	})
}
