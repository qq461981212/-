package models

import "time"

type MarketingCampaignStatus string

const (
	MarketingCampaignStatusDraft    MarketingCampaignStatus = "draft"
	MarketingCampaignStatusActive   MarketingCampaignStatus = "active"
	MarketingCampaignStatusArchived MarketingCampaignStatus = "archived"
)

// MarketingCampaign 活动运营基础版：先解决“给谁推什么活动”。
type MarketingCampaign struct {
	BaseModel

	Name      string                  `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Goal      string                  `gorm:"column:goal;type:varchar(64);not null;default:'';index:idx_marketing_campaigns_goal" json:"goal"`
	OfferText string                  `gorm:"column:offer_text;type:varchar(500);not null;default:''" json:"offer_text"`
	Status    MarketingCampaignStatus `gorm:"column:status;type:varchar(32);not null;default:'draft';index:idx_marketing_campaigns_status" json:"status"`
	StartAt   *time.Time              `gorm:"column:start_at;index:idx_marketing_campaigns_start_at" json:"start_at"`
	EndAt     *time.Time              `gorm:"column:end_at;index:idx_marketing_campaigns_end_at" json:"end_at"`

	Keyword       string  `gorm:"column:keyword;type:varchar(128);not null;default:''" json:"keyword"`
	TagsCSV       string  `gorm:"column:tags_csv;type:varchar(255);not null;default:''" json:"tags_csv"`
	DormantDays   int32   `gorm:"column:dormant_days;not null;default:0" json:"dormant_days"`
	MinServiceCnt int64   `gorm:"column:min_service_count;not null;default:0" json:"min_service_count"`
	MaxServiceCnt int64   `gorm:"column:max_service_count;not null;default:0" json:"max_service_count"`
	MinSpendCents int64   `gorm:"column:min_spend_cents;not null;default:0" json:"min_spend_cents"`
	MaxSpendCents int64   `gorm:"column:max_spend_cents;not null;default:0" json:"max_spend_cents"`
	ServiceItemID *uint64 `gorm:"column:service_item_id;index:idx_marketing_campaigns_service_item_id" json:"service_item_id"`
	BirthdayMonth bool    `gorm:"column:birthday_month;not null;default:0" json:"birthday_month"`

	Note string `gorm:"column:note;type:varchar(500);not null;default:''" json:"note"`
}

func (MarketingCampaign) TableName() string { return "marketing_campaigns" }

type CampaignCustomerStatus string

const (
	CampaignCustomerStatusTargeted  CampaignCustomerStatus = "targeted"
	CampaignCustomerStatusContacted CampaignCustomerStatus = "contacted"
	CampaignCustomerStatusConverted CampaignCustomerStatus = "converted"
	CampaignCustomerStatusExcluded  CampaignCustomerStatus = "excluded"
)

type CampaignCustomer struct {
	BaseModel

	CampaignID uint64 `gorm:"column:campaign_id;not null;index:idx_campaign_customers_campaign_id;uniqueIndex:uk_campaign_member" json:"campaign_id"`
	MemberID   uint64 `gorm:"column:member_id;not null;index:idx_campaign_customers_member_id;uniqueIndex:uk_campaign_member" json:"member_id"`
	Name       string `gorm:"column:name;type:varchar(64);not null;default:''" json:"name"`
	Phone      string `gorm:"column:phone;type:varchar(32);not null;default:'';index:idx_campaign_customers_phone" json:"phone"`

	Birthday        *time.Time `gorm:"column:birthday" json:"birthday"`
	ServiceCount    int64      `gorm:"column:service_count;not null;default:0" json:"service_count"`
	TotalSpendCents int64      `gorm:"column:total_spend_cents;not null;default:0" json:"total_spend_cents"`
	LastVisitAt     *time.Time `gorm:"column:last_visit_at;index:idx_campaign_customers_last_visit_at" json:"last_visit_at"`

	Preferences       string `gorm:"column:preferences;type:varchar(255);not null;default:''" json:"preferences"`
	Contraindications string `gorm:"column:contraindications;type:varchar(255);not null;default:''" json:"contraindications"`

	LastServiceAt              *time.Time `gorm:"column:last_service_at;index:idx_campaign_customers_last_service_at" json:"last_service_at"`
	LastServiceSummary         string     `gorm:"column:last_service_summary;type:varchar(255);not null;default:''" json:"last_service_summary"`
	LastServiceDurationMinutes int32      `gorm:"column:last_service_duration_minutes;not null;default:0" json:"last_service_duration_minutes"`
	LastServicePayCents        int64      `gorm:"column:last_service_pay_cents;not null;default:0" json:"last_service_pay_cents"`

	Reason string                 `gorm:"column:reason;type:varchar(500);not null;default:''" json:"reason"`
	Status CampaignCustomerStatus `gorm:"column:status;type:varchar(32);not null;default:'targeted';index:idx_campaign_customers_status" json:"status"`
	Note   string                 `gorm:"column:note;type:varchar(500);not null;default:''" json:"note"`
}

func (CampaignCustomer) TableName() string { return "campaign_customers" }
