package httpapi

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

const (
	AlarmTypeWalletLow = "wallet_low"
	AlarmTypeServer    = "server_exception"
	AlarmTypeStockLow  = "stock_low"

	walletLowThresholdCents = int64(5000)
	serverAlarmLookback     = 24 * time.Hour
)

type AlarmHandler struct {
	deps Dependencies
}

func NewAlarmHandler(deps Dependencies) *AlarmHandler {
	return &AlarmHandler{deps: deps}
}

// List 返回当前登录人可见的实时报警。
func (h *AlarmHandler) List(c *gin.Context) {
	claims := currentClaims(c)
	roleCode := claimString(claims, "role_code")
	userID := claimUint64(claims, "uid")
	if roleCode == "" {
		Fail(c, CodeForbidden, "无权限")
		return
	}

	var alarms []gin.H
	switch roleCode {
	case "owner":
		alarms = append(alarms, h.stockLowAlarms()...)
		alarms = append(alarms, h.serverExceptionAlarms()...)
	case "manager":
		alarms = append(alarms, h.walletLowAlarms(0, "")...)
		alarms = append(alarms, h.stockLowAlarms()...)
	case "technician":
		techID := h.technicianIDForUser(userID)
		if techID == 0 {
			OK(c, gin.H{"list": []gin.H{}, "summary": summarizeAlarms(nil), "thresholds": alarmThresholds()})
			return
		}
		alarms = append(alarms, h.walletLowAlarms(techID, "")...)
	default:
		Fail(c, CodeForbidden, "无权限")
		return
	}

	sortAlarms(alarms)
	OK(c, gin.H{
		"list":       alarms,
		"summary":    summarizeAlarms(alarms),
		"thresholds": alarmThresholds(),
	})
}

// PublicList 返回顾客端本人可见的储值预警。
func (h *AlarmHandler) PublicList(c *gin.Context) {
	phone := normalizePhone(c.Query("phone"))
	if phone == "" {
		Fail(c, CodeBadRequest, "phone 不能为空")
		return
	}
	if !requirePublicPhoneToken(c, h.deps.JWTSecret, phone) {
		return
	}
	alarms := h.walletLowAlarms(0, phone)
	sortAlarms(alarms)
	OK(c, gin.H{
		"list":       alarms,
		"summary":    summarizeAlarms(alarms),
		"thresholds": alarmThresholds(),
	})
}

type walletAlarmRow struct {
	MemberID     uint64
	MemberName   string
	Phone        string
	BalanceCents int64
	GiftCents    int64
	UpdatedAt    time.Time
	LastSeenAt   *time.Time
}

func (h *AlarmHandler) walletLowAlarms(technicianID uint64, phone string) []gin.H {
	q := h.deps.DB.Table("member_wallets AS w").
		Select(`m.id AS member_id, m.name AS member_name, m.phone AS phone, w.balance_cents AS balance_cents, w.gift_cents AS gift_cents, w.updated_at AS updated_at`).
		Joins("JOIN members AS m ON m.id = w.member_id").
		Where("m.is_active = 1 AND (w.balance_cents + w.gift_cents) <= ?", walletLowThresholdCents)

	if phone != "" {
		q = q.Where("m.phone = ?", phone)
	}
	if technicianID > 0 {
		q = q.Where(`(EXISTS (
			SELECT 1 FROM orders o
			WHERE o.member_id = m.id AND o.technician_id = ?
		) OR EXISTS (
			SELECT 1 FROM order_items oi
			JOIN orders oo ON oo.id = oi.order_id
			WHERE oo.member_id = m.id AND oi.technician_id = ?
		) OR EXISTS (
			SELECT 1 FROM appointments a
			WHERE a.member_id = m.id AND a.technician_id = ?
		) OR EXISTS (
			SELECT 1 FROM recharge_orders ro
			WHERE ro.member_id = m.id AND ro.technician_id = ?
		))`, technicianID, technicianID, technicianID, technicianID)
	}

	var rows []walletAlarmRow
	if err := q.Order("(w.balance_cents + w.gift_cents) ASC, m.id ASC").Limit(200).Scan(&rows).Error; err != nil {
		return nil
	}

	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		total := r.BalanceCents + r.GiftCents
		lastSeen := h.lastMemberTouchAt(r.MemberID)
		occurredAt := r.UpdatedAt
		if lastSeen != nil && lastSeen.After(occurredAt) {
			occurredAt = *lastSeen
		}
		out = append(out, gin.H{
			"id":              fmt.Sprintf("%s:%d", AlarmTypeWalletLow, r.MemberID),
			"type":            AlarmTypeWalletLow,
			"level":           walletAlarmLevel(total),
			"title":           "用户储值预警",
			"message":         fmt.Sprintf("%s 储值余额低于 %.2f 元", displayName(r.MemberName, r.Phone), float64(walletLowThresholdCents)/100),
			"entity_id":       r.MemberID,
			"entity_name":     displayName(r.MemberName, r.Phone),
			"member_id":       r.MemberID,
			"member_name":     r.MemberName,
			"phone":           r.Phone,
			"balance_cents":   r.BalanceCents,
			"gift_cents":      r.GiftCents,
			"total_cents":     total,
			"threshold_cents": walletLowThresholdCents,
			"occurred_at":     occurredAt,
			"source":          "member_wallets",
		})
	}
	return out
}

func (h *AlarmHandler) lastMemberTouchAt(memberID uint64) *time.Time {
	var last *time.Time
	apply := func(t *time.Time) {
		if t == nil || t.IsZero() {
			return
		}
		if last == nil || t.After(*last) {
			cp := *t
			last = &cp
		}
	}

	var orderAt time.Time
	if err := h.deps.DB.Model(&models.Order{}).
		Where("member_id = ?", memberID).
		Select("COALESCE(MAX(paid_at), MAX(updated_at))").
		Scan(&orderAt).Error; err == nil {
		apply(&orderAt)
	}
	var apptAt time.Time
	if err := h.deps.DB.Model(&models.Appointment{}).
		Where("member_id = ?", memberID).
		Select("MAX(start_at)").
		Scan(&apptAt).Error; err == nil {
		apply(&apptAt)
	}
	var rechargeAt time.Time
	if err := h.deps.DB.Model(&models.RechargeOrder{}).
		Where("member_id = ?", memberID).
		Select("COALESCE(MAX(paid_at), MAX(updated_at))").
		Scan(&rechargeAt).Error; err == nil {
		apply(&rechargeAt)
	}
	return last
}

func (h *AlarmHandler) stockLowAlarms() []gin.H {
	var rows []models.InventoryItem
	if err := h.deps.DB.
		Where("is_active = 1 AND warn_stock_qty > 0 AND stock_qty <= warn_stock_qty").
		Order("(stock_qty * 1.0 / warn_stock_qty) ASC, id ASC").
		Limit(200).
		Find(&rows).Error; err != nil {
		return nil
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id":             fmt.Sprintf("%s:%d", AlarmTypeStockLow, r.ID),
			"type":           AlarmTypeStockLow,
			"level":          stockAlarmLevel(r.StockQty, r.WarnStockQty),
			"title":          "库存不足报警",
			"message":        fmt.Sprintf("%s 当前库存 %d%s，低于预警线 %d%s", r.Name, r.StockQty, r.Unit, r.WarnStockQty, r.Unit),
			"entity_id":      r.ID,
			"entity_name":    r.Name,
			"item_id":        r.ID,
			"item_name":      r.Name,
			"category":       r.Category,
			"unit":           r.Unit,
			"stock_qty":      r.StockQty,
			"warn_stock_qty": r.WarnStockQty,
			"occurred_at":    r.UpdatedAt,
			"source":         "inventory_items",
		})
	}
	return out
}

func (h *AlarmHandler) serverExceptionAlarms() []gin.H {
	since := time.Now().Add(-serverAlarmLookback)
	var rows []models.OperationLog
	err := h.deps.DB.
		Where("status_code >= ? AND occurred_at >= ?", 500, since).
		Order("occurred_at DESC").
		Limit(20).
		Find(&rows).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil
	}
	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		out = append(out, gin.H{
			"id":          fmt.Sprintf("%s:%d", AlarmTypeServer, r.ID),
			"type":        AlarmTypeServer,
			"level":       "critical",
			"title":       "服务器异常报警",
			"message":     fmt.Sprintf("%s %s 返回 %d", r.Method, r.Path, r.StatusCode),
			"entity_id":   r.ID,
			"entity_name": r.Path,
			"method":      r.Method,
			"path":        r.Path,
			"status_code": r.StatusCode,
			"request_id":  "",
			"occurred_at": r.OccurredAt,
			"source":      "operation_logs",
		})
	}
	return out
}

func (h *AlarmHandler) technicianIDForUser(userID uint64) uint64 {
	if userID == 0 {
		return 0
	}
	var emp models.Employee
	if err := h.deps.DB.Where("user_id = ? AND is_active = 1", userID).Order("id DESC").First(&emp).Error; err != nil {
		return 0
	}
	if emp.TechnicianID == nil {
		return 0
	}
	return *emp.TechnicianID
}

func currentClaims(c *gin.Context) jwt.MapClaims {
	claimsAny, ok := c.Get("claims")
	if !ok {
		return jwt.MapClaims{}
	}
	claims, ok := claimsAny.(jwt.MapClaims)
	if !ok {
		return jwt.MapClaims{}
	}
	return claims
}

func claimString(claims jwt.MapClaims, key string) string {
	v, _ := claims[key].(string)
	return strings.TrimSpace(v)
}

func claimUint64(claims jwt.MapClaims, key string) uint64 {
	switch v := claims[key].(type) {
	case float64:
		if v > 0 {
			return uint64(v)
		}
	case int:
		if v > 0 {
			return uint64(v)
		}
	case uint64:
		return v
	case string:
		n, _ := strconv.ParseUint(v, 10, 64)
		return n
	}
	return 0
}

func displayName(name, phone string) string {
	name = strings.TrimSpace(name)
	if name != "" {
		return name
	}
	phone = strings.TrimSpace(phone)
	if phone != "" {
		return phone
	}
	return "会员"
}

func walletAlarmLevel(total int64) string {
	if total <= 0 {
		return "critical"
	}
	if total <= walletLowThresholdCents/2 {
		return "high"
	}
	return "medium"
}

func stockAlarmLevel(stock, warn int64) string {
	if stock <= 0 {
		return "critical"
	}
	if warn > 0 && stock*2 <= warn {
		return "high"
	}
	return "medium"
}

func alarmThresholds() gin.H {
	return gin.H{
		"wallet_low_cents":            walletLowThresholdCents,
		"server_exception_lookback_h": int(serverAlarmLookback.Hours()),
	}
}

func summarizeAlarms(rows []gin.H) gin.H {
	byType := map[string]int{
		AlarmTypeWalletLow: 0,
		AlarmTypeStockLow:  0,
		AlarmTypeServer:    0,
	}
	byLevel := map[string]int{
		"critical": 0,
		"high":     0,
		"medium":   0,
	}
	for _, r := range rows {
		if typ, ok := r["type"].(string); ok {
			byType[typ]++
		}
		if level, ok := r["level"].(string); ok {
			byLevel[level]++
		}
	}
	return gin.H{
		"total":    len(rows),
		"by_type":  byType,
		"by_level": byLevel,
	}
}

func sortAlarms(rows []gin.H) {
	levelRank := map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3}
	sort.SliceStable(rows, func(i, j int) bool {
		li, _ := rows[i]["level"].(string)
		lj, _ := rows[j]["level"].(string)
		if levelRank[li] != levelRank[lj] {
			return levelRank[li] < levelRank[lj]
		}
		ti, _ := rows[i]["occurred_at"].(time.Time)
		tj, _ := rows[j]["occurred_at"].(time.Time)
		return ti.After(tj)
	})
}
