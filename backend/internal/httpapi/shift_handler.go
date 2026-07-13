package httpapi

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// ShiftHandler 日结/交班
type ShiftHandler struct {
	deps Dependencies
}

func NewShiftHandler(deps Dependencies) *ShiftHandler {
	return &ShiftHandler{deps: deps}
}

type shiftOpenReq struct {
	Date             string `json:"date"` // YYYY-MM-DD
	OpeningCashCents int64  `json:"opening_cash_cents"`
	Note             string `json:"note"`
}

type shiftCloseReq struct {
	Date             string `json:"date"` // YYYY-MM-DD
	ClosingCashCents int64  `json:"closing_cash_cents"`
	Note             string `json:"note"`
}

// GetCurrent 查询当天交班（不存在则返回 null），并返回当天汇总
// GET /api/v1/shifts/current?date=2026-04-20
func (h *ShiftHandler) GetCurrent(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	var shift models.CashShift
	var shiftPtr *models.CashShift = nil
	if err := h.deps.DB.Where("shift_date = ?", dayStart).First(&shift).Error; err == nil {
		shiftPtr = &shift
	}

	summary, err := h.calcDaySummary(dayStart, dayEnd)
	if err != nil {
		Fail(c, CodeInternal, "汇总计算失败")
		return
	}

	OK(c, gin.H{
		"shift":   shiftPtr,
		"summary": summary,
	})
}

// Open 开班（一天一条）
func (h *ShiftHandler) Open(c *gin.Context) {
	var req shiftOpenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	dayStart, _, err := parseDayRange(req.Date)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	shift := models.CashShift{
		ShiftDate:         dayStart,
		Status:            models.CashShiftStatusOpen,
		OpenedAt:          time.Now(),
		OpeningCashCents:  req.OpeningCashCents,
		ClosingCashCents:  0,
		ExpectedCashCents: 0,
		CashDiffCents:     0,
		Note:              strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Create(&shift).Error; err != nil {
		Fail(c, CodeBadRequest, "开班失败（可能已存在当日交班记录）")
		return
	}
	OK(c, shift)
}

// Close 交班（计算 expected_cash / diff）
func (h *ShiftHandler) Close(c *gin.Context) {
	var req shiftCloseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	dayStart, dayEnd, err := parseDayRange(req.Date)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	var shift models.CashShift
	if err := h.deps.DB.Where("shift_date = ?", dayStart).First(&shift).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "请先开班")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	if shift.Status == models.CashShiftStatusClosed {
		Fail(c, CodeBadRequest, "已交班，无需重复操作")
		return
	}

	summary, err := h.calcDaySummary(dayStart, dayEnd)
	if err != nil {
		Fail(c, CodeInternal, "汇总计算失败")
		return
	}

	// 现金口径 expected：
	// opening_cash + 当天现金订单收入 + 当天现金台账收入 - 当天现金台账支出
	expectedCash := shift.OpeningCashCents + summary.CashOrdersIncomeCents + summary.CashLedgerIncomeCents - summary.CashLedgerExpenseCents
	diff := req.ClosingCashCents - expectedCash
	now := time.Now()

	updates := map[string]any{
		"status":              models.CashShiftStatusClosed,
		"closed_at":           &now,
		"closing_cash_cents":  req.ClosingCashCents,
		"expected_cash_cents": expectedCash,
		"cash_diff_cents":     diff,
		"note":                strings.TrimSpace(req.Note),
	}
	if err := h.deps.DB.Model(&models.CashShift{}).Where("id = ?", shift.ID).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "交班失败")
		return
	}

	_ = h.deps.DB.First(&shift, shift.ID).Error
	OK(c, gin.H{"shift": shift, "summary": summary})
}

// Detail 差异定位明细（现金口径）
// GET /api/v1/shifts/detail?date=2026-04-20
func (h *ShiftHandler) Detail(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	// 现金订单收入：订单 + 金额
	type cashOrder struct {
		OrderID     uint64    `json:"order_id"`
		OccurredAt  time.Time `json:"occurred_at"`
		AmountCents int64     `json:"amount_cents"`
	}
	var cashOrders []cashOrder
	_ = h.deps.DB.Table("order_payments op").
		Select("op.order_id AS order_id, op.occurred_at AS occurred_at, op.amount_cents AS amount_cents").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ? AND op.method = ?",
			models.OrderStatusPaid, dayStart, dayEnd, models.PaymentMethodCash).
		Order("op.occurred_at ASC").Find(&cashOrders).Error

	// 现金退款：按退款发生时间
	type cashRefund struct {
		OrderID     uint64    `json:"order_id"`
		OccurredAt  time.Time `json:"occurred_at"`
		RefundCents int64     `json:"refund_cents"`
		FeeCents    int64     `json:"fee_cents"`
	}
	var cashRefunds []cashRefund
	_ = h.deps.DB.Table("order_refunds").
		Select("order_id, occurred_at, refund_cents, fee_cents").
		Where("occurred_at >= ? AND occurred_at < ? AND method = ?", dayStart, dayEnd, models.PaymentMethodCash).
		Order("occurred_at ASC").Find(&cashRefunds).Error

	// 现金台账：收入/支出
	var cashLedgerIn []models.LedgerEntry
	_ = h.deps.DB.Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
		models.LedgerTypeIncome, models.PaymentMethodCash, dayStart, dayEnd).Order("occurred_at ASC").Find(&cashLedgerIn).Error
	var cashLedgerOut []models.LedgerEntry
	_ = h.deps.DB.Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
		models.LedgerTypeExpense, models.PaymentMethodCash, dayStart, dayEnd).Order("occurred_at ASC").Find(&cashLedgerOut).Error

	OK(c, gin.H{
		"date":            dayStart.Format("2006-01-02"),
		"cash_orders":     cashOrders,
		"cash_refunds":    cashRefunds,
		"cash_ledger_in":  cashLedgerIn,
		"cash_ledger_out": cashLedgerOut,
	})
}

type shiftConfirmReq struct {
	Date string `json:"date"`
	Note string `json:"note"`
}

// Confirm 确认交班（用于差异确认流）
func (h *ShiftHandler) Confirm(c *gin.Context) {
	var req shiftConfirmReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	dayStart, _, err := parseDayRange(req.Date)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}
	var shift models.CashShift
	if err := h.deps.DB.Where("shift_date = ?", dayStart).First(&shift).Error; err != nil {
		Fail(c, CodeBadRequest, "交班记录不存在")
		return
	}
	if shift.Status != models.CashShiftStatusClosed {
		Fail(c, CodeBadRequest, "仅支持对已交班记录确认")
		return
	}
	now := time.Now()
	if err := h.deps.DB.Model(&models.CashShift{}).Where("id = ?", shift.ID).Updates(map[string]any{
		"status":       models.CashShiftStatusConfirmed,
		"confirmed_at": &now,
		"confirm_note": strings.TrimSpace(req.Note),
	}).Error; err != nil {
		Fail(c, CodeInternal, "确认失败")
		return
	}
	_ = h.deps.DB.First(&shift, shift.ID).Error
	OK(c, shift)
}

// ---- helpers ----

type daySummary struct {
	// 订单（全支付方式）
	OrdersIncomeCents int64 `json:"orders_income_cents"`
	// 台账（手工录入）
	LedgerIncomeCents  int64 `json:"ledger_income_cents"`
	LedgerExpenseCents int64 `json:"ledger_expense_cents"`

	// 现金口径
	CashOrdersIncomeCents  int64 `json:"cash_orders_income_cents"`
	CashLedgerIncomeCents  int64 `json:"cash_ledger_income_cents"`
	CashLedgerExpenseCents int64 `json:"cash_ledger_expense_cents"`
}

func parseDayRange(dateStr string) (time.Time, time.Time, error) {
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}
	d, err := time.ParseInLocation("2006-01-02", dateStr, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errInvalidDate()
	}
	start := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
	end := start.Add(24 * time.Hour)
	return start, end, nil
}

func errInvalidDate() error {
	return &apiError{msg: "date 参数格式错误，应为 YYYY-MM-DD"}
}

type apiError struct{ msg string }

func (e *apiError) Error() string { return e.msg }

func (h *ShiftHandler) calcDaySummary(dayStart, dayEnd time.Time) (daySummary, error) {
	out := daySummary{}

	// 订单收入（实付）
	if err := h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, dayStart, dayEnd).
		Select("COALESCE(SUM(pay_cents), 0)").Scan(&out.OrdersIncomeCents).Error; err != nil {
		return out, err
	}
	// 现金订单收入
	if err := h.deps.DB.Table("order_payments op").
		Select("COALESCE(SUM(op.amount_cents),0)").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ? AND op.method = ?",
			models.OrderStatusPaid, dayStart, dayEnd, models.PaymentMethodCash).
		Scan(&out.CashOrdersIncomeCents).Error; err != nil {
		return out, err
	}

	// 台账收入/支出（全部）
	if err := h.deps.DB.Model(&models.LedgerEntry{}).
		Where("type = ? AND occurred_at >= ? AND occurred_at < ?", models.LedgerTypeIncome, dayStart, dayEnd).
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&out.LedgerIncomeCents).Error; err != nil {
		return out, err
	}
	if err := h.deps.DB.Model(&models.LedgerEntry{}).
		Where("type = ? AND occurred_at >= ? AND occurred_at < ?", models.LedgerTypeExpense, dayStart, dayEnd).
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&out.LedgerExpenseCents).Error; err != nil {
		return out, err
	}

	// 台账现金收入/支出
	if err := h.deps.DB.Model(&models.LedgerEntry{}).
		Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
			models.LedgerTypeIncome, models.PaymentMethodCash, dayStart, dayEnd).
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&out.CashLedgerIncomeCents).Error; err != nil {
		return out, err
	}
	if err := h.deps.DB.Model(&models.LedgerEntry{}).
		Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
			models.LedgerTypeExpense, models.PaymentMethodCash, dayStart, dayEnd).
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&out.CashLedgerExpenseCents).Error; err != nil {
		return out, err
	}

	return out, nil
}
