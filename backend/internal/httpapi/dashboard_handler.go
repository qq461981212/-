package httpapi

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// DashboardHandler 经营看板（基础指标）
type DashboardHandler struct {
	deps Dependencies
}

func NewDashboardHandler(deps Dependencies) *DashboardHandler {
	return &DashboardHandler{deps: deps}
}

// KPIs 经营关键口径（按日期范围）
// GET /api/v1/dashboard/kpis?start=2026-04-01&end=2026-04-30
func (h *DashboardHandler) KPIs(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		// 默认近7天（含今天）
		now := time.Now()
		endStr = now.Format("2006-01-02")
		startStr = now.AddDate(0, 0, -6).Format("2006-01-02")
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	end := endDay.Add(24 * time.Hour)
	if end.Before(start) {
		Fail(c, CodeBadRequest, "end 不能早于 start")
		return
	}

	// 订单汇总
	var ordersIncome int64
	var ordersCount int64
	_ = h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
		Select("COALESCE(SUM(pay_cents),0)").Scan(&ordersIncome).Error
	_ = h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
		Count(&ordersCount).Error

	var serviceIncome int64
	var serviceRecordsCount int64
	var avgServiceDuration float64
	_ = h.deps.DB.Model(&models.ServiceRecord{}).
		Where("finished_at >= ? AND finished_at < ?", start, end).
		Select("COALESCE(SUM(actual_pay_cents),0)").Scan(&serviceIncome).Error
	_ = h.deps.DB.Model(&models.ServiceRecord{}).
		Where("finished_at >= ? AND finished_at < ?", start, end).
		Count(&serviceRecordsCount).Error
	_ = h.deps.DB.Model(&models.ServiceRecord{}).
		Where("finished_at >= ? AND finished_at < ? AND duration_minutes > 0", start, end).
		Select("COALESCE(AVG(duration_minutes),0)").Scan(&avgServiceDuration).Error

	newCustomers, returningCustomers, totalCustomers := h.customerRepeatByConsumption(start, end)
	repeatRate := float64(0)
	if totalCustomers > 0 {
		repeatRate = float64(returningCustomers) / float64(totalCustomers)
	}

	// 客流口径：paid 订单数 + 到店预约数（arrived/in_service/completed）
	var apptArrived int64
	_ = h.deps.DB.Model(&models.Appointment{}).
		Where("start_at >= ? AND start_at < ? AND status IN ?",
			start, end, []models.AppointmentStatus{models.AppointmentStatusArrived, models.AppointmentStatusInService, models.AppointmentStatusCompleted}).
		Count(&apptArrived).Error

	OK(c, gin.H{
		"start":                      startStr,
		"end":                        endStr,
		"orders_income_cents":        ordersIncome,
		"orders_count":               ordersCount,
		"service_income_cents":       serviceIncome,
		"service_records_count":      serviceRecordsCount,
		"avg_service_duration_mins":  avgServiceDuration,
		"new_customers":              newCustomers,
		"returning_customers":        returningCustomers,
		"customers_total":            totalCustomers,
		"repeat_rate":                repeatRate,
		"appointments_arrived_count": apptArrived,
	})
}

type customerConsumptionEvent struct {
	MemberID   uint64
	OccurredAt time.Time
}

func (h *DashboardHandler) customerRepeatByConsumption(start time.Time, end time.Time) (int64, int64, int64) {
	events := make([]customerConsumptionEvent, 0)

	var orderEvents []customerConsumptionEvent
	_ = h.deps.DB.Table("orders").
		Select("member_id AS member_id, paid_at AS occurred_at").
		Where("status = ? AND member_id IS NOT NULL AND member_id > 0 AND paid_at IS NOT NULL", models.OrderStatusPaid).
		Find(&orderEvents).Error
	events = append(events, orderEvents...)

	var serviceEvents []customerConsumptionEvent
	_ = h.deps.DB.Table("service_records").
		Select("member_id AS member_id, finished_at AS occurred_at").
		Where("member_id IS NOT NULL AND member_id > 0 AND finished_at IS NOT NULL").
		Find(&serviceEvents).Error
	events = append(events, serviceEvents...)

	firstAt := map[uint64]time.Time{}
	inRange := map[uint64]bool{}
	for _, event := range events {
		if event.MemberID == 0 || event.OccurredAt.IsZero() {
			continue
		}
		if current, ok := firstAt[event.MemberID]; !ok || event.OccurredAt.Before(current) {
			firstAt[event.MemberID] = event.OccurredAt
		}
		if !event.OccurredAt.Before(start) && event.OccurredAt.Before(end) {
			inRange[event.MemberID] = true
		}
	}

	newCustomers := int64(0)
	returningCustomers := int64(0)
	for memberID := range inRange {
		first := firstAt[memberID]
		if !first.Before(start) && first.Before(end) {
			newCustomers++
		} else if first.Before(start) {
			returningCustomers++
		}
	}
	return newCustomers, returningCustomers, int64(len(inRange))
}

// Overview 经营概览
// GET /api/v1/dashboard/overview?date=2026-04-20
func (h *DashboardHandler) Overview(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	// 订单（实收/数量）
	var ordersIncome int64
	var ordersCount int64
	_ = h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, dayStart, dayEnd).
		Select("COALESCE(SUM(pay_cents),0)").Scan(&ordersIncome).Error
	_ = h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, dayStart, dayEnd).
		Count(&ordersCount).Error

	var pendingCount int64
	_ = h.deps.DB.Model(&models.Order{}).Where("status = ?", models.OrderStatusPending).Count(&pendingCount).Error

	// 今日新增会员
	var newMembers int64
	_ = h.deps.DB.Model(&models.Member{}).
		Where("created_at >= ? AND created_at < ?", dayStart, dayEnd).Count(&newMembers).Error

	var appointmentsCount int64
	_ = h.deps.DB.Model(&models.Appointment{}).
		Where("start_at >= ? AND start_at < ?", dayStart, dayEnd).Count(&appointmentsCount).Error
	var pendingAppointments int64
	var confirmedAppointments int64
	var completedAppointments int64
	_ = h.deps.DB.Model(&models.Appointment{}).
		Where("start_at >= ? AND start_at < ? AND status = ?", dayStart, dayEnd, models.AppointmentStatusPending).
		Count(&pendingAppointments).Error
	_ = h.deps.DB.Model(&models.Appointment{}).
		Where("start_at >= ? AND start_at < ? AND status IN ?", dayStart, dayEnd, []models.AppointmentStatus{models.AppointmentStatusConfirmed, models.AppointmentStatusBooked}).
		Count(&confirmedAppointments).Error
	_ = h.deps.DB.Model(&models.Appointment{}).
		Where("start_at >= ? AND start_at < ? AND status = ?", dayStart, dayEnd, models.AppointmentStatusCompleted).
		Count(&completedAppointments).Error

	var serviceIncome int64
	var serviceRecordsCount int64
	var avgServiceDuration float64
	_ = h.deps.DB.Model(&models.ServiceRecord{}).
		Where("finished_at >= ? AND finished_at < ?", dayStart, dayEnd).
		Select("COALESCE(SUM(actual_pay_cents),0)").Scan(&serviceIncome).Error
	_ = h.deps.DB.Model(&models.ServiceRecord{}).
		Where("finished_at >= ? AND finished_at < ?", dayStart, dayEnd).
		Count(&serviceRecordsCount).Error
	_ = h.deps.DB.Model(&models.ServiceRecord{}).
		Where("finished_at >= ? AND finished_at < ? AND duration_minutes > 0", dayStart, dayEnd).
		Select("COALESCE(AVG(duration_minutes),0)").Scan(&avgServiceDuration).Error

	completedServices := serviceRecordsCount
	if completedServices == 0 {
		completedServices = completedAppointments
	}

	// 现金口径（订单现金 + 台账现金）
	var cashOrdersIncome int64
	_ = h.deps.DB.Table("order_payments op").
		Select("COALESCE(SUM(op.amount_cents),0)").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ? AND op.method = ?",
			models.OrderStatusPaid, dayStart, dayEnd, models.PaymentMethodCash).
		Scan(&cashOrdersIncome).Error

	var cashLedgerIncome int64
	var cashLedgerExpense int64
	_ = h.deps.DB.Model(&models.LedgerEntry{}).
		Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
			models.LedgerTypeIncome, models.PaymentMethodCash, dayStart, dayEnd).
		Select("COALESCE(SUM(amount_cents),0)").Scan(&cashLedgerIncome).Error
	_ = h.deps.DB.Model(&models.LedgerEntry{}).
		Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
			models.LedgerTypeExpense, models.PaymentMethodCash, dayStart, dayEnd).
		Select("COALESCE(SUM(amount_cents),0)").Scan(&cashLedgerExpense).Error

	// 今日退款（按 refunded_at）
	var refundCents int64
	var refundCount int64
	_ = h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND refunded_at >= ? AND refunded_at < ?", models.OrderStatusRefunded, dayStart, dayEnd).
		Select("COALESCE(SUM(refund_cents),0)").Scan(&refundCents).Error
	_ = h.deps.DB.Model(&models.Order{}).
		Where("status = ? AND refunded_at >= ? AND refunded_at < ?", models.OrderStatusRefunded, dayStart, dayEnd).
		Count(&refundCount).Error

	dormantDays := int32(30)
	var careCfg models.CareConfig
	if err := h.deps.DB.First(&careCfg).Error; err == nil && careCfg.IsActive && careCfg.DormantDays > 0 {
		dormantDays = careCfg.DormantDays
	}
	var dormantCustomers int64
	dormantThreshold := time.Now().AddDate(0, 0, -int(dormantDays))
	_ = h.deps.DB.Model(&models.Member{}).
		Where("is_active = 1 AND COALESCE(last_visit_at, created_at) <= ?", dormantThreshold).
		Count(&dormantCustomers).Error

	OK(c, gin.H{
		"date": dayStart.Format("2006-01-02"),
		"range": gin.H{
			"start": dayStart.Format(time.RFC3339),
			"end":   dayEnd.Format(time.RFC3339),
		},
		"orders_income_cents":          ordersIncome,
		"orders_count":                 ordersCount,
		"service_income_cents":         serviceIncome,
		"service_records_count":        serviceRecordsCount,
		"completed_services_count":     completedServices,
		"avg_service_duration_mins":    avgServiceDuration,
		"appointments_count":           appointmentsCount,
		"appointments_pending_count":   pendingAppointments,
		"appointments_confirmed_count": confirmedAppointments,
		"appointments_completed_count": completedAppointments,
		"pending_orders_count":         pendingCount,
		"new_members_count":            newMembers,
		"dormant_customers_count":      dormantCustomers,
		"dormant_days":                 dormantDays,
		"cash_orders_income_cents":     cashOrdersIncome,
		"cash_ledger_income_cents":     cashLedgerIncome,
		"cash_ledger_expense_cents":    cashLedgerExpense,
		"refund_cents":                 refundCents,
		"refund_count":                 refundCount,
	})
}
