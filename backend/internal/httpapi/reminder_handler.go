package httpapi

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// ReminderHandler 会员关怀/到期提醒（支持通知通道：Webhook/SMS网关）
type ReminderHandler struct {
	deps Dependencies
}

func NewReminderHandler(deps Dependencies) *ReminderHandler {
	return &ReminderHandler{deps: deps}
}

// List
// GET /api/v1/reminders?date=2026-04-22&days=7
func (h *ReminderHandler) List(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	days := int64(7)
	if strings.TrimSpace(c.Query("days")) != "" {
		if v, err := parseInt64(c.Query("days")); err == nil && v > 0 && v <= 60 {
			days = v
		}
	}
	base := time.Now()
	if dateStr != "" {
		if t, err := time.Parse("2006-01-02", dateStr); err == nil {
			base = t
		}
	}
	end := base.Add(time.Duration(days) * 24 * time.Hour)

	// 生日提醒：拉全量生日（量通常不大），在 Go 中按“月日”判断未来 N 天
	var members []models.Member
	_ = h.deps.DB.Where("birthday IS NOT NULL AND is_active = 1").Find(&members).Error

	birthdays := make([]gin.H, 0)
	for _, m := range members {
		if m.Birthday == nil {
			continue
		}
		// 仅比较月日：找出 base~end 中是否出现该月日（跨年也支持）
		for i := int64(0); i <= days; i++ {
			d := base.Add(time.Duration(i) * 24 * time.Hour)
			if d.Month() == m.Birthday.Month() && d.Day() == m.Birthday.Day() {
				birthdays = append(birthdays, gin.H{
					"member_id":         m.ID,
					"name":              m.Name,
					"phone":             m.Phone,
					"date":              d.Format("2006-01-02"),
					"preferences":       m.Preferences,
					"contraindications": m.Contraindications,
					"service_count":     m.ServiceCount,
					"total_spend_cents": m.TotalSpendCents,
				})
				break
			}
		}
	}

	// 套餐到期提醒
	var pkgs []models.MemberPackage
	_ = h.deps.DB.
		Where("status = 'active' AND expires_at IS NOT NULL AND expires_at >= ? AND expires_at < ?", base, end).
		Order("expires_at ASC").
		Limit(200).
		Find(&pkgs).Error
	packagesExpiring := make([]gin.H, 0, len(pkgs))
	for _, p := range pkgs {
		packagesExpiring = append(packagesExpiring, h.packageReminderRow(p))
	}

	// 卡券到期提醒（未使用）
	var cps []models.MemberCoupon
	_ = h.deps.DB.
		Where("status = ? AND expires_at IS NOT NULL AND expires_at >= ? AND expires_at < ?", models.CouponStatusUnused, base, end).
		Order("expires_at ASC").
		Limit(200).
		Find(&cps).Error
	couponsExpiring := make([]gin.H, 0, len(cps))
	for _, cp := range cps {
		couponsExpiring = append(couponsExpiring, h.couponReminderRow(cp))
	}

	// 久未到店（默认 30 天，可配置）
	dormantDays := int32(30)
	var cfg models.CareConfig
	if err := h.deps.DB.First(&cfg).Error; err == nil && cfg.IsActive && cfg.DormantDays > 0 {
		dormantDays = cfg.DormantDays
	}
	now := time.Now()
	threshold := now.AddDate(0, 0, -int(dormantDays))

	var allMembers []models.Member
	_ = h.deps.DB.Select("id, name, phone, created_at, last_visit_at, service_count, total_spend_cents, preferences, contraindications").Where("is_active = 1").Find(&allMembers).Error
	dormants := make([]gin.H, 0)
	for _, m := range allMembers {
		lastAt := m.CreatedAt
		if m.LastVisitAt != nil {
			lastAt = *m.LastVisitAt
		}
		if lastAt.After(threshold) {
			continue
		}
		daysSince := int64(now.Sub(lastAt).Hours() / 24)
		dormants = append(dormants, gin.H{
			"member_id":         m.ID,
			"name":              m.Name,
			"phone":             m.Phone,
			"last_at":           lastAt,
			"days":              daysSince,
			"preferences":       m.Preferences,
			"contraindications": m.Contraindications,
			"service_count":     m.ServiceCount,
			"total_spend_cents": m.TotalSpendCents,
		})
	}

	OK(c, gin.H{
		"range":             gin.H{"start": base.Format("2006-01-02"), "end": end.Format("2006-01-02"), "days": days},
		"birthdays":         birthdays,
		"packages_expiring": packagesExpiring,
		"coupons_expiring":  couponsExpiring,
		"dormant_days":      dormantDays,
		"dormant":           dormants,
	})
}

func (h *ReminderHandler) packageReminderRow(pkg models.MemberPackage) gin.H {
	row := gin.H{
		"id":              pkg.ID,
		"member_id":       pkg.MemberID,
		"product_id":      pkg.ProductID,
		"remaining_times": pkg.RemainingTimes,
		"total_times":     pkg.TotalTimes,
		"expires_at":      pkg.ExpiresAt,
		"status":          pkg.Status,
		"note":            pkg.Note,
	}
	var member models.Member
	if err := h.deps.DB.First(&member, pkg.MemberID).Error; err == nil {
		row["name"] = member.Name
		row["phone"] = member.Phone
		row["preferences"] = member.Preferences
		row["contraindications"] = member.Contraindications
		row["service_count"] = member.ServiceCount
		row["total_spend_cents"] = member.TotalSpendCents
	}
	var product models.PackageProduct
	if err := h.deps.DB.First(&product, pkg.ProductID).Error; err == nil {
		row["product_name"] = product.Name
	}
	return row
}

func (h *ReminderHandler) couponReminderRow(coupon models.MemberCoupon) gin.H {
	row := gin.H{
		"id":          coupon.ID,
		"member_id":   coupon.MemberID,
		"template_id": coupon.TemplateID,
		"code":        coupon.Code,
		"status":      coupon.Status,
		"issued_at":   coupon.IssuedAt,
		"expires_at":  coupon.ExpiresAt,
		"note":        coupon.Note,
	}
	var member models.Member
	if err := h.deps.DB.First(&member, coupon.MemberID).Error; err == nil {
		row["name"] = member.Name
		row["phone"] = member.Phone
		row["preferences"] = member.Preferences
		row["contraindications"] = member.Contraindications
		row["service_count"] = member.ServiceCount
		row["total_spend_cents"] = member.TotalSpendCents
	}
	var tmpl models.CouponTemplate
	if err := h.deps.DB.First(&tmpl, coupon.TemplateID).Error; err == nil {
		row["template_name"] = tmpl.Name
		row["coupon_type"] = tmpl.Type
		row["amount_cents"] = tmpl.AmountCents
		row["discount_rate"] = tmpl.DiscountRate
		row["min_spend_cents"] = tmpl.MinSpendCents
	}
	return row
}

func parseInt64(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
