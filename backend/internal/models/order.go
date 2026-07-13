package models

import "time"

// OrderStatus 订单状态
// - paid: 已支付（线下记账也视作支付完成）
// - pending: 挂单（未收款）
// - cancelled: 已取消
// - refunded: 已退款（后续实现）
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusRefunded  OrderStatus = "refunded"
)

// PaymentMethod 支付方式（线下记账）
type PaymentMethod string

const (
	PaymentMethodCash    PaymentMethod = "cash"
	PaymentMethodWeChat  PaymentMethod = "wechat"
	PaymentMethodAlipay  PaymentMethod = "alipay"
	PaymentMethodBank    PaymentMethod = "bank"
	PaymentMethodBalance PaymentMethod = "balance" // 余额/储值支付
	PaymentMethodOther   PaymentMethod = "other"
	PaymentMethodMixed   PaymentMethod = "mixed" // 组合支付（详见 order_payments）
)

// Order 收银订单
//
// 金额字段统一使用“分”，避免浮点误差：
// - total_cents：原价合计
// - discount_cents：优惠合计（先预留，后续接会员折扣/券/手动改价）
// - pay_cents：实付金额（默认 = total_cents - discount_cents）
type Order struct {
	BaseModel

	// 小票号（打印用）：按“日期+订单ID”生成，例如 20260423-000123
	ReceiptNo string `gorm:"column:receipt_no;type:varchar(32);not null;default:'';index:idx_orders_receipt_no" json:"receipt_no"`

	// 单技师整单：主技师（用于提成/报表口径）
	TechnicianID uint64 `gorm:"column:technician_id;not null;default:0;index:idx_orders_technician_id" json:"technician_id"`

	// 会员/散客：member_id 可为空（散客）；散客信息存 guest_name/guest_phone
	MemberID   *uint64 `gorm:"column:member_id;index:idx_orders_member_id" json:"member_id"`
	GuestName  string  `gorm:"column:guest_name;type:varchar(64);not null;default:''" json:"guest_name"`
	GuestPhone string  `gorm:"column:guest_phone;type:varchar(32);not null;default:'';index:idx_orders_guest_phone" json:"guest_phone"`

	// 订单来源（后续可扩展：pos/appointment/miniapp 等）
	Source string `gorm:"column:source;type:varchar(32);not null;default:'pos';index:idx_orders_source" json:"source"`

	// 可选关联预约（实现“预约-到店-开单”闭环）
	AppointmentID *uint64 `gorm:"column:appointment_id;index:idx_orders_appointment_id" json:"appointment_id"`

	// 可选关联款式（用于开单参考/统计热门款式）
	StyleID *uint64 `gorm:"column:style_id;index:idx_orders_style_id" json:"style_id"`

	Status        OrderStatus   `gorm:"column:status;type:varchar(32);not null;default:'paid';index:idx_orders_status" json:"status"`
	PaymentMethod PaymentMethod `gorm:"column:payment_method;type:varchar(32);not null;default:'cash';index:idx_orders_payment_method" json:"payment_method"`
	PaidAt        *time.Time    `gorm:"column:paid_at;index:idx_orders_paid_at" json:"paid_at"`

	// 取消/退款信息（用于“挂单撤单/退款”）
	CancelledAt *time.Time `gorm:"column:cancelled_at" json:"cancelled_at"`
	CancelNote  string     `gorm:"column:cancel_note;type:varchar(255);not null;default:''" json:"cancel_note"`

	RefundedAt       *time.Time `gorm:"column:refunded_at" json:"refunded_at"`
	RefundCents      int64      `gorm:"column:refund_cents;not null;default:0" json:"refund_cents"`
	RefundFeeCents   int64      `gorm:"column:refund_fee_cents;not null;default:0" json:"refund_fee_cents"`
	RefundNote       string     `gorm:"column:refund_note;type:varchar(255);not null;default:''" json:"refund_note"`
	RefundMethod     string     `gorm:"column:refund_method;type:varchar(32);not null;default:''" json:"refund_method"`
	RefundOccurredAt *time.Time `gorm:"column:refund_occurred_at" json:"refund_occurred_at"`

	TotalCents    int64 `gorm:"column:total_cents;not null;default:0" json:"total_cents"`
	DiscountCents int64 `gorm:"column:discount_cents;not null;default:0" json:"discount_cents"`
	// 抹零（分）：pay_before_round - pay_after_round（>=0 表示减少）
	RoundingCents int64 `gorm:"column:rounding_cents;not null;default:0" json:"rounding_cents"`
	PayCents      int64 `gorm:"column:pay_cents;not null;default:0" json:"pay_cents"`

	// 卡券/次卡套餐抵扣（一期简化：每单最多使用 1 张券、1 个套餐）
	CouponID            *uint64 `gorm:"column:coupon_id;index:idx_orders_coupon_id" json:"coupon_id"`
	CouponDiscountCents int64   `gorm:"column:coupon_discount_cents;not null;default:0" json:"coupon_discount_cents"`

	MemberPackageID      *uint64 `gorm:"column:member_package_id;index:idx_orders_member_package_id" json:"member_package_id"`
	PackageDiscountCents int64   `gorm:"column:package_discount_cents;not null;default:0" json:"package_discount_cents"`
	PackageConsumeTimes  int32   `gorm:"column:package_consume_times;not null;default:0" json:"package_consume_times"`
	PackageServiceItemID *uint64 `gorm:"column:package_service_item_id" json:"package_service_item_id"`

	PointsUsed          int64 `gorm:"column:points_used;not null;default:0" json:"points_used"`
	PointsDiscountCents int64 `gorm:"column:points_discount_cents;not null;default:0" json:"points_discount_cents"`

	// 订单提成合计（分）：按“实付金额 + 手工费”规则计算
	CommissionCents int64 `gorm:"column:commission_cents;not null;default:0" json:"commission_cents"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (Order) TableName() string { return "orders" }

// OrderItem 订单明细
type OrderItem struct {
	BaseModel

	OrderID uint64 `gorm:"column:order_id;not null;index:idx_order_items_order_id" json:"order_id"`

	// 服务项目
	ServiceItemID uint64 `gorm:"column:service_item_id;not null;index:idx_order_items_service_item_id" json:"service_item_id"`

	// 服务技师（用于后续提成/分佣）
	TechnicianID uint64 `gorm:"column:technician_id;not null;default:0;index:idx_order_items_technician_id" json:"technician_id"`

	Quantity int32 `gorm:"column:quantity;not null;default:1" json:"quantity"`

	// 单价与小计（分）
	UnitPriceCents int64 `gorm:"column:unit_price_cents;not null;default:0" json:"unit_price_cents"`
	SubtotalCents  int64 `gorm:"column:subtotal_cents;not null;default:0" json:"subtotal_cents"`

	// 将订单实付金额按比例分摊到明细（分），用于“按实付金额”提成口径
	AllocatedPayCents int64 `gorm:"column:allocated_pay_cents;not null;default:0" json:"allocated_pay_cents"`

	// 明细手工费（分）：= 服务项手工费 * quantity
	ManualFeeCents int64 `gorm:"column:manual_fee_cents;not null;default:0" json:"manual_fee_cents"`

	// 明细提成（分）：= round(allocated_pay_cents * rate) + manual_fee_cents
	CommissionCents int64 `gorm:"column:commission_cents;not null;default:0" json:"commission_cents"`
}

func (OrderItem) TableName() string { return "order_items" }
