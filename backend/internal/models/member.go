package models

import "time"

// MemberLevel 会员等级
type MemberLevel struct {
	BaseModel
	Name         string  `gorm:"column:name;type:varchar(64);not null" json:"name"`
	DiscountRate float64 `gorm:"column:discount_rate;type:decimal(6,4);not null;default:1.0000" json:"discount_rate"`
	PointsRate   float64 `gorm:"column:points_rate;type:decimal(8,4);not null;default:0.0000" json:"points_rate"`
	IsDefault    bool    `gorm:"column:is_default;not null;default:0;index:idx_member_levels_is_default" json:"is_default"`
	IsActive     bool    `gorm:"column:is_active;not null;default:1;index:idx_member_levels_is_active" json:"is_active"`
}

func (MemberLevel) TableName() string { return "member_levels" }

// Member 会员/顾客
type Member struct {
	BaseModel
	Name              string     `gorm:"column:name;type:varchar(64);not null;default:''" json:"name"`
	Phone             string     `gorm:"column:phone;type:varchar(32);not null;uniqueIndex:uk_members_phone" json:"phone"`
	AvatarURL         string     `gorm:"column:avatar_url;type:varchar(255);not null;default:''" json:"avatar_url"`
	Gender            string     `gorm:"column:gender;type:varchar(16);not null;default:'';index:idx_members_gender" json:"gender"` // female/male/unknown
	Birthday          *time.Time `gorm:"column:birthday" json:"birthday"`
	MemberLevelID     uint64     `gorm:"column:member_level_id;not null;index:idx_members_member_level_id" json:"member_level_id"`
	Source            string     `gorm:"column:source;type:varchar(64);not null;default:'';index:idx_members_source" json:"source"`
	Note              string     `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
	Preferences       string     `gorm:"column:preferences;type:varchar(255);not null;default:''" json:"preferences"`             // 偏好
	Contraindications string     `gorm:"column:contraindications;type:varchar(255);not null;default:''" json:"contraindications"` // 禁忌/敏感提醒
	IsActive          bool       `gorm:"column:is_active;not null;default:1;index:idx_members_is_active" json:"is_active"`

	// 由服务记录自动沉淀，用于 CRM 筛选与客户列表快速判断。
	ServiceCount    int64      `gorm:"column:service_count;not null;default:0;index:idx_members_service_count" json:"service_count"`
	TotalSpendCents int64      `gorm:"column:total_spend_cents;not null;default:0;index:idx_members_total_spend_cents" json:"total_spend_cents"`
	LastVisitAt     *time.Time `gorm:"column:last_visit_at;index:idx_members_last_visit_at" json:"last_visit_at"`
}

func (Member) TableName() string { return "members" }
