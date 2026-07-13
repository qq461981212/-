package models

import "time"

// PackageProduct 次卡/套餐/疗程商品（门店配置）
//
// 说明：
// - 金额单位：分
// - 最简一期：仅支持“按次数扣减”的次卡/套餐；后续可扩展到“按金额抵扣/按项目抵扣/组合包”
type PackageProduct struct {
	BaseModel
	Name string `gorm:"column:name;type:varchar(64);not null" json:"name"`

	// 可选：限定适用的服务项目（为空表示全店通用）
	ServiceItemID *uint64 `gorm:"column:service_item_id;index:idx_package_products_service_item_id" json:"service_item_id"`

	TotalTimes int32 `gorm:"column:total_times;not null;default:0" json:"total_times"`

	// 售价（分）
	PriceCents int64 `gorm:"column:price_cents;not null;default:0" json:"price_cents"`

	// 赠送次数（可选）
	GiftTimes int32 `gorm:"column:gift_times;not null;default:0" json:"gift_times"`

	// 有效期天数（0 表示不限）
	ValidDays int32 `gorm:"column:valid_days;not null;default:0" json:"valid_days"`

	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_package_products_is_active" json:"is_active"`
	Note     string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (PackageProduct) TableName() string { return "package_products" }

// MemberPackage 会员已购次卡/套餐
type MemberPackage struct {
	BaseModel
	MemberID  uint64 `gorm:"column:member_id;not null;index:idx_member_packages_member_id" json:"member_id"`
	ProductID uint64 `gorm:"column:product_id;not null;index:idx_member_packages_product_id" json:"product_id"`

	TotalTimes     int32 `gorm:"column:total_times;not null;default:0" json:"total_times"`
	RemainingTimes int32 `gorm:"column:remaining_times;not null;default:0" json:"remaining_times"`

	BoughtAt  time.Time  `gorm:"column:bought_at;not null;index:idx_member_packages_bought_at" json:"bought_at"`
	ExpiresAt *time.Time `gorm:"column:expires_at;index:idx_member_packages_expires_at" json:"expires_at"`

	Status string `gorm:"column:status;type:varchar(32);not null;default:'active';index:idx_member_packages_status" json:"status"`
	Note   string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (MemberPackage) TableName() string { return "member_packages" }

// PackageConsumeRecord 次卡/套餐消耗记录（按次数）
type PackageConsumeRecord struct {
	BaseModel
	MemberID        uint64  `gorm:"column:member_id;not null;index:idx_package_consume_member_id" json:"member_id"`
	MemberPackageID uint64  `gorm:"column:member_package_id;not null;index:idx_package_consume_package_id" json:"member_package_id"`
	RelatedOrderID  *uint64 `gorm:"column:related_order_id;index:idx_package_consume_related_order_id" json:"related_order_id"`

	ConsumeTimes   int32     `gorm:"column:consume_times;not null;default:0" json:"consume_times"`
	RemainingAfter int32     `gorm:"column:remaining_after;not null;default:0" json:"remaining_after"`
	OccurredAt     time.Time `gorm:"column:occurred_at;not null;index:idx_package_consume_occurred_at" json:"occurred_at"`
	Note           string    `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (PackageConsumeRecord) TableName() string { return "package_consume_records" }

// PackageOrder 套餐/次卡购买单（线下记账）
type PackageOrder struct {
	BaseModel
	MemberID  uint64 `gorm:"column:member_id;not null;index:idx_package_orders_member_id" json:"member_id"`
	ProductID uint64 `gorm:"column:product_id;not null;index:idx_package_orders_product_id" json:"product_id"`

	// 经手员工（用于绩效/提成口径）
	TechnicianID uint64 `gorm:"column:technician_id;not null;default:0;index:idx_package_orders_technician_id" json:"technician_id"`

	PayCents int64 `gorm:"column:pay_cents;not null;default:0" json:"pay_cents"`

	CommissionCents int64 `gorm:"column:commission_cents;not null;default:0" json:"commission_cents"`

	PaymentMethod PaymentMethod `gorm:"column:payment_method;type:varchar(32);not null;default:'cash'" json:"payment_method"`
	Status        string        `gorm:"column:status;type:varchar(32);not null;default:'paid';index:idx_package_orders_status" json:"status"`
	PaidAt        *time.Time    `gorm:"column:paid_at;index:idx_package_orders_paid_at" json:"paid_at"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (PackageOrder) TableName() string { return "package_orders" }
