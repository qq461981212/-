package models

import "time"

// CouponType 卡券类型
type CouponType string

const (
	CouponTypeAmount   CouponType = "amount"   // 立减：amount_cents
	CouponTypeDiscount CouponType = "discount" // 折扣：discount_rate（0~1）
)

// CouponTemplate 卡券模板（门店配置）
//
// 说明：
// - 金额单位：分
// - discount_rate：0.9 表示 9 折
// - 适用范围（一期简化）：可选限定 service_item_id；为空表示全店项目可用
type CouponTemplate struct {
	BaseModel
	Name string `gorm:"column:name;type:varchar(64);not null" json:"name"`

	Type         CouponType `gorm:"column:type;type:varchar(32);not null;index:idx_coupon_templates_type" json:"type"`
	AmountCents  int64      `gorm:"column:amount_cents;not null;default:0" json:"amount_cents"`
	DiscountRate float64    `gorm:"column:discount_rate;not null;default:0" json:"discount_rate"`

	MinSpendCents int64 `gorm:"column:min_spend_cents;not null;default:0" json:"min_spend_cents"`

	// 适用范围（升级版）
	// - include_service_item_ids / exclude_service_item_ids：逗号分隔服务项目ID
	// - 兼容一期字段 service_item_id：若填写则视为 include 仅此一个
	ServiceItemID         *uint64 `gorm:"column:service_item_id;index:idx_coupon_templates_service_item_id" json:"service_item_id"`
	IncludeServiceItemIDs string  `gorm:"column:include_service_item_ids;type:varchar(255);not null;default:''" json:"include_service_item_ids"`
	ExcludeServiceItemIDs string  `gorm:"column:exclude_service_item_ids;type:varchar(255);not null;default:''" json:"exclude_service_item_ids"`

	// 叠加规则（是否允许与其他优惠同用）
	AllowStackManualDiscount bool `gorm:"column:allow_stack_manual_discount;not null;default:1" json:"allow_stack_manual_discount"`
	AllowStackPackage        bool `gorm:"column:allow_stack_package;not null;default:1" json:"allow_stack_package"`
	AllowStackPoints         bool `gorm:"column:allow_stack_points;not null;default:1" json:"allow_stack_points"`

	// 有效期天数（0 表示不限）
	ValidDays int32 `gorm:"column:valid_days;not null;default:0" json:"valid_days"`

	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_coupon_templates_is_active" json:"is_active"`
	Note     string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (CouponTemplate) TableName() string { return "coupon_templates" }

// CouponStatus 会员券状态
type CouponStatus string

const (
	CouponStatusUnused  CouponStatus = "unused"
	CouponStatusUsed    CouponStatus = "used"
	CouponStatusExpired CouponStatus = "expired"
	CouponStatusVoided  CouponStatus = "voided"
)

// MemberCoupon 会员已发放卡券
type MemberCoupon struct {
	BaseModel
	MemberID   uint64 `gorm:"column:member_id;not null;index:idx_member_coupons_member_id" json:"member_id"`
	TemplateID uint64 `gorm:"column:template_id;not null;index:idx_member_coupons_template_id" json:"template_id"`

	Code   string       `gorm:"column:code;type:varchar(32);not null;uniqueIndex:uk_member_coupons_code" json:"code"`
	Status CouponStatus `gorm:"column:status;type:varchar(32);not null;default:'unused';index:idx_member_coupons_status" json:"status"`

	IssuedAt  time.Time  `gorm:"column:issued_at;not null;index:idx_member_coupons_issued_at" json:"issued_at"`
	ExpiresAt *time.Time `gorm:"column:expires_at;index:idx_member_coupons_expires_at" json:"expires_at"`

	UsedAt         *time.Time `gorm:"column:used_at;index:idx_member_coupons_used_at" json:"used_at"`
	RelatedOrderID *uint64    `gorm:"column:related_order_id;index:idx_member_coupons_related_order_id" json:"related_order_id"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (MemberCoupon) TableName() string { return "member_coupons" }
