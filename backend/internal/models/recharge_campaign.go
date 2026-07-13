package models

import "time"

// RechargeCampaign 充值活动（阶梯赠送/会员日/限时）
// 说明：
// - 生效条件：is_active=1 且时间命中
// - tiers：按 pay_cents >= threshold 取最大命中赠送 gift_cents
type RechargeCampaign struct {
	BaseModel
	Name string `gorm:"column:name;type:varchar(64);not null" json:"name"`

	// 时间规则（可选）
	StartAt *time.Time `gorm:"column:start_at" json:"start_at"`
	EndAt   *time.Time `gorm:"column:end_at" json:"end_at"`
	// 周几（0=周日..6=周六），逗号分隔；空=不限
	WeekdaysCSV string `gorm:"column:weekdays_csv;type:varchar(32);not null;default:''" json:"weekdays_csv"`
	// 每月几号（1~31），0=不限（用于“会员日”）
	DayOfMonth int32 `gorm:"column:day_of_month;not null;default:0" json:"day_of_month"`

	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_recharge_campaigns_is_active" json:"is_active"`
	Note     string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (RechargeCampaign) TableName() string { return "recharge_campaigns" }

type RechargeCampaignTier struct {
	BaseModel
	CampaignID uint64 `gorm:"column:campaign_id;not null;index:idx_recharge_campaign_tiers_campaign_id" json:"campaign_id"`

	PayCentsThreshold int64 `gorm:"column:pay_cents_threshold;not null;default:0" json:"pay_cents_threshold"`
	GiftCents         int64 `gorm:"column:gift_cents;not null;default:0" json:"gift_cents"`
}

func (RechargeCampaignTier) TableName() string { return "recharge_campaign_tiers" }
