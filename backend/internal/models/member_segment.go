package models

// MemberSegment 会员分组（保存筛选条件）
// 用于运营圈选：按关键字/标签组合快速筛选并复用
type MemberSegment struct {
	BaseModel

	Name    string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Keyword string `gorm:"column:keyword;type:varchar(128);not null;default:''" json:"keyword"`
	TagsCSV string `gorm:"column:tags_csv;type:varchar(255);not null;default:''" json:"tags_csv"` // 逗号分隔标签名（任一命中）

	DormantDays   int32 `gorm:"column:dormant_days;not null;default:0" json:"dormant_days"`
	MinServiceCnt int64 `gorm:"column:min_service_count;not null;default:0" json:"min_service_count"`
	MaxServiceCnt int64 `gorm:"column:max_service_count;not null;default:0" json:"max_service_count"`
	MinSpendCents int64 `gorm:"column:min_spend_cents;not null;default:0" json:"min_spend_cents"`
	MaxSpendCents int64 `gorm:"column:max_spend_cents;not null;default:0" json:"max_spend_cents"`

	IsActive bool `gorm:"column:is_active;not null;default:1;index:idx_member_segments_is_active" json:"is_active"`
}

func (MemberSegment) TableName() string { return "member_segments" }
