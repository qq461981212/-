package models

import "time"

// OrderPayment 订单支付明细（组合支付）
type OrderPayment struct {
	BaseModel

	OrderID uint64 `gorm:"column:order_id;not null;index:idx_order_payments_order_id" json:"order_id"`

	Method      PaymentMethod `gorm:"column:method;type:varchar(32);not null;index:idx_order_payments_method" json:"method"`
	AmountCents int64         `gorm:"column:amount_cents;not null;default:0" json:"amount_cents"`

	Note       string    `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_order_payments_occurred_at" json:"occurred_at"`
}

func (OrderPayment) TableName() string { return "order_payments" }
