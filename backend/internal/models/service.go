package models

// ServiceCategory 服务分类（如：美甲/美睫/护理）
type ServiceCategory struct {
	BaseModel
	Name     string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Sort     int32  `gorm:"column:sort;not null;default:0;index:idx_service_categories_sort" json:"sort"`
	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_service_categories_is_active" json:"is_active"`
}

func (ServiceCategory) TableName() string { return "service_categories" }

// ServiceItem 服务项目（可预约/可开单）
type ServiceItem struct {
	BaseModel
	CategoryID uint64 `gorm:"column:category_id;not null;index:idx_service_items_category_id" json:"category_id"`
	Name       string `gorm:"column:name;type:varchar(128);not null" json:"name"`

	// 时长（分钟）
	DurationMinutes int32 `gorm:"column:duration_minutes;not null;default:60" json:"duration_minutes"`

	// 价格（单位：分），避免浮点误差；前端展示自行除以 100
	PriceCents       int64 `gorm:"column:price_cents;not null;default:0" json:"price_cents"`
	MemberPriceCents int64 `gorm:"column:member_price_cents;not null;default:0" json:"member_price_cents"`
	// 成本（单位：分），用于毛利分析/库存成本核算（可选）
	CostCents int64 `gorm:"column:cost_cents;not null;default:0" json:"cost_cents"`

	// 手工费（单位：分），按“每个项目固定手工费”配置
	ManualFeeCents int64 `gorm:"column:manual_fee_cents;not null;default:0" json:"manual_fee_cents"`

	// 备注/说明
	Description string `gorm:"column:description;type:varchar(255);not null;default:''" json:"description"`

	IsActive bool `gorm:"column:is_active;not null;default:1;index:idx_service_items_is_active" json:"is_active"`
}

func (ServiceItem) TableName() string { return "service_items" }
