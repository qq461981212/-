package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// AnalyticsHandler 经营分析/结构分析
type AnalyticsHandler struct {
	deps Dependencies
}

func NewAnalyticsHandler(deps Dependencies) *AnalyticsHandler {
	return &AnalyticsHandler{deps: deps}
}

// PaymentShare 支付方式占比（按日）
// GET /api/v1/analytics/payment_share?date=2026-04-20
func (h *AnalyticsHandler) PaymentShare(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}
	type row struct {
		Method string
		Cents  int64
	}
	var rows []row
	if err := h.deps.DB.Table("order_payments op").
		Select("op.method AS method, COALESCE(SUM(op.amount_cents),0) AS cents").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, dayStart, dayEnd).
		Group("op.method").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	total := int64(0)
	for _, r := range rows {
		total += r.Cents
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		ratio := float64(0)
		if total > 0 {
			ratio = float64(r.Cents) / float64(total)
		}
		out = append(out, gin.H{"method": r.Method, "amount_cents": r.Cents, "ratio": ratio})
	}
	OK(c, gin.H{"date": dayStart.Format("2006-01-02"), "total_cents": total, "list": out})
}

// TopServices 项目排行（按日期范围，口径=allocated_pay_cents）
// GET /api/v1/analytics/top_services?start=2026-04-01&end=2026-04-30&limit=20
func (h *AnalyticsHandler) TopServices(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		Fail(c, CodeBadRequest, "start/end 不能为空（YYYY-MM-DD）")
		return
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 格式错误")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 格式错误")
		return
	}
	end := endDay.Add(24 * time.Hour)
	limit := 20
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		if n, _ := strconv.Atoi(v); n > 0 && n <= 200 {
			limit = n
		}
	}

	type row struct {
		ServiceItemID uint64
		Qty           int64
		PayCents      int64
		AvgDuration   float64
	}
	var rows []row
	source := "orders"
	var serviceRecordsCount int64
	_ = h.deps.DB.Model(&models.ServiceRecord{}).Where("finished_at >= ? AND finished_at < ?", start, end).Count(&serviceRecordsCount).Error
	if serviceRecordsCount > 0 {
		source = "service_records"
		if err := h.deps.DB.Table("service_record_items sri").
			Select("sri.service_item_id AS service_item_id, COALESCE(SUM(sri.quantity),0) AS qty, COALESCE(SUM(sri.pay_cents),0) AS pay_cents, COALESCE(AVG(sr.duration_minutes),0) AS avg_duration").
			Joins("JOIN service_records sr ON sr.id = sri.service_record_id").
			Where("sr.finished_at >= ? AND sr.finished_at < ?", start, end).
			Group("sri.service_item_id").
			Order("qty DESC, pay_cents DESC").
			Limit(limit).
			Find(&rows).Error; err != nil {
			Fail(c, CodeInternal, "查询失败")
			return
		}
	} else {
		if err := h.deps.DB.Table("order_items oi").
			Select("oi.service_item_id AS service_item_id, COALESCE(SUM(oi.quantity),0) AS qty, COALESCE(SUM(oi.allocated_pay_cents),0) AS pay_cents, 0 AS avg_duration").
			Joins("JOIN orders o ON o.id = oi.order_id").
			Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
			Group("oi.service_item_id").
			Order("pay_cents DESC").
			Limit(limit).
			Find(&rows).Error; err != nil {
			Fail(c, CodeInternal, "查询失败")
			return
		}
	}

	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ServiceItemID)
	}
	var svcs []models.ServiceItem
	if len(ids) > 0 {
		_ = h.deps.DB.Where("id IN ?", ids).Find(&svcs).Error
	}
	smap := map[uint64]models.ServiceItem{}
	for _, s := range svcs {
		smap[s.ID] = s
	}

	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"service_item_id": r.ServiceItemID,
			"service_name":    smap[r.ServiceItemID].Name,
			"qty":             r.Qty,
			"pay_cents":       r.PayCents,
			"avg_duration":    r.AvgDuration,
		})
	}
	OK(c, gin.H{"start": startStr, "end": endStr, "source": source, "list": out})
}

// TopTechnicians 技师排行（按日期范围）
// GET /api/v1/analytics/top_technicians?start=2026-04-01&end=2026-04-30&limit=20
func (h *AnalyticsHandler) TopTechnicians(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		Fail(c, CodeBadRequest, "start/end 不能为空（YYYY-MM-DD）")
		return
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 格式错误")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 格式错误")
		return
	}
	end := endDay.Add(24 * time.Hour)
	limit := 20
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		if n, _ := strconv.Atoi(v); n > 0 && n <= 200 {
			limit = n
		}
	}
	type row struct {
		TechnicianID uint64
		OrderCount   int64
		PayCents     int64
		AvgDuration  float64
	}
	var rows []row
	source := "orders"
	var serviceRecordsCount int64
	_ = h.deps.DB.Model(&models.ServiceRecord{}).Where("finished_at >= ? AND finished_at < ?", start, end).Count(&serviceRecordsCount).Error
	if serviceRecordsCount > 0 {
		source = "service_records"
		if err := h.deps.DB.Model(&models.ServiceRecord{}).
			Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(actual_pay_cents),0) AS pay_cents, COALESCE(AVG(duration_minutes),0) AS avg_duration").
			Where("finished_at >= ? AND finished_at < ?", start, end).
			Group("technician_id").Order("order_count DESC, pay_cents DESC").Limit(limit).Find(&rows).Error; err != nil {
			Fail(c, CodeInternal, "查询失败")
			return
		}
	} else {
		if err := h.deps.DB.Model(&models.Order{}).
			Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(pay_cents),0) AS pay_cents, 0 AS avg_duration").
			Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
			Group("technician_id").Order("pay_cents DESC").Limit(limit).Find(&rows).Error; err != nil {
			Fail(c, CodeInternal, "查询失败")
			return
		}
	}
	tids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		tids = append(tids, r.TechnicianID)
	}
	var techs []models.Technician
	if len(tids) > 0 {
		_ = h.deps.DB.Where("id IN ?", tids).Find(&techs).Error
	}
	tmap := map[uint64]models.Technician{}
	for _, t := range techs {
		tmap[t.ID] = t
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"technician_id":   r.TechnicianID,
			"technician_name": tmap[r.TechnicianID].Name,
			"order_count":     r.OrderCount,
			"service_count":   r.OrderCount,
			"pay_cents":       r.PayCents,
			"avg_duration":    r.AvgDuration,
		})
	}
	OK(c, gin.H{"start": startStr, "end": endStr, "source": source, "list": out})
}

// HourlyFlow 时段客流（按日，按小时统计订单数/实收）
// GET /api/v1/analytics/hourly_flow?date=2026-04-20
func (h *AnalyticsHandler) HourlyFlow(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}
	var orders []models.Order
	if err := h.deps.DB.Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, dayStart, dayEnd).
		Select("id, paid_at, pay_cents").
		Limit(10000).
		Find(&orders).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	type cell struct {
		Hour       int   `json:"hour"`
		OrderCount int64 `json:"order_count"`
		PayCents   int64 `json:"pay_cents"`
	}
	buckets := make([]cell, 24)
	for i := 0; i < 24; i++ {
		buckets[i] = cell{Hour: i}
	}
	for _, o := range orders {
		if o.PaidAt == nil {
			continue
		}
		hh := o.PaidAt.In(time.Local).Hour()
		if hh >= 0 && hh <= 23 {
			buckets[hh].OrderCount++
			buckets[hh].PayCents += o.PayCents
		}
	}
	OK(c, gin.H{"date": dayStart.Format("2006-01-02"), "list": buckets})
}

// MemberAnalysis 会员分析（按日期范围）
// GET /api/v1/analytics/member_analysis?start=2026-04-01&end=2026-04-30
func (h *AnalyticsHandler) MemberAnalysis(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		Fail(c, CodeBadRequest, "start/end 不能为空（YYYY-MM-DD）")
		return
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 格式错误")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 格式错误")
		return
	}
	end := endDay.Add(24 * time.Hour)

	// 新增会员
	var newMembers int64
	_ = h.deps.DB.Model(&models.Member{}).Where("created_at >= ? AND created_at < ?", start, end).Count(&newMembers).Error

	// 有消费的会员数（paid 订单）
	type mRow struct {
		MemberID uint64
		Cnt      int64
		PayCents int64
	}
	var rows []mRow
	_ = h.deps.DB.Model(&models.Order{}).
		Select("member_id AS member_id, COUNT(*) AS cnt, COALESCE(SUM(pay_cents),0) AS pay_cents").
		Where("status = ? AND member_id IS NOT NULL AND member_id > 0 AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
		Group("member_id").
		Find(&rows).Error
	activeMembers := int64(len(rows))
	repeatMembers := int64(0)
	totalPay := int64(0)
	totalOrders := int64(0)
	for _, r := range rows {
		if r.Cnt >= 2 {
			repeatMembers++
		}
		totalPay += r.PayCents
		totalOrders += r.Cnt
	}
	avgOrder := int64(0)
	if totalOrders > 0 {
		avgOrder = totalPay / totalOrders
	}
	repeatRate := float64(0)
	if activeMembers > 0 {
		repeatRate = float64(repeatMembers) / float64(activeMembers)
	}
	OK(c, gin.H{
		"start":                startStr,
		"end":                  endStr,
		"new_members_count":    newMembers,
		"active_members_count": activeMembers,
		"repeat_members_count": repeatMembers,
		"repeat_rate":          repeatRate,
		"orders_count":         totalOrders,
		"orders_pay_cents":     totalPay,
		"avg_order_cents":      avgOrder,
	})
}
