package models

import "time"

// OrderRefund 订单退款明细（用于“原路退/手续费分摊”记录）
type OrderRefund struct {
	BaseModel

	OrderID uint64 `gorm:"column:order_id;not null;index:idx_order_refunds_order_id" json:"order_id"`

	Method PaymentMethod `gorm:"column:method;type:varchar(32);not null;index:idx_order_refunds_method" json:"method"`

	// RefundCents 实退金额（分）
	RefundCents int64 `gorm:"column:refund_cents;not null;default:0" json:"refund_cents"`
	// FeeCents 手续费（分，分摊到该渠道）
	FeeCents int64 `gorm:"column:fee_cents;not null;default:0" json:"fee_cents"`

	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_order_refunds_occurred_at" json:"occurred_at"`
	Note       string    `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (OrderRefund) TableName() string { return "order_refunds" }
