package httpapi

import (
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

func weekdayAllowed(csv string, t time.Time) bool {
	csv = strings.TrimSpace(csv)
	if csv == "" {
		return true
	}
	w := int(t.Weekday()) // 0..6
	for _, p := range strings.Split(csv, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.Atoi(p); err == nil && v == w {
			return true
		}
	}
	return false
}

func calcRechargeGift(db *gorm.DB, now time.Time, payCents int64) (giftCents int64, campaignID *uint64, campaignName string) {
	if db == nil || payCents <= 0 {
		return 0, nil, ""
	}
	var camps []models.RechargeCampaign
	_ = db.Where("is_active = 1").Order("id DESC").Find(&camps).Error

	for _, c := range camps {
		if c.StartAt != nil && now.Before(*c.StartAt) {
			continue
		}
		if c.EndAt != nil && now.After(*c.EndAt) {
			continue
		}
		if c.DayOfMonth > 0 && int32(now.Day()) != c.DayOfMonth {
			continue
		}
		if !weekdayAllowed(c.WeekdaysCSV, now) {
			continue
		}
		// 命中活动：取阶梯最大命中
		var tiers []models.RechargeCampaignTier
		_ = db.Where("campaign_id = ?", c.ID).Order("pay_cents_threshold DESC").Find(&tiers).Error
		for _, t := range tiers {
			if payCents >= t.PayCentsThreshold {
				id := c.ID
				return t.GiftCents, &id, c.Name
			}
		}
		// 命中活动但没配置阶梯：赠送 0
		id := c.ID
		return 0, &id, c.Name
	}
	return 0, nil, ""
}
