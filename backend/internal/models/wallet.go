package models

import "time"

// MemberWallet 储值账户（余额，单位：分）
type MemberWallet struct {
	BaseModel
	MemberID     uint64 `gorm:"column:member_id;not null;uniqueIndex:uk_member_wallets_member_id" json:"member_id"`
	BalanceCents int64  `gorm:"column:balance_cents;not null;default:0" json:"balance_cents"`
	GiftCents    int64  `gorm:"column:gift_cents;not null;default:0" json:"gift_cents"`
}

func (MemberWallet) TableName() string { return "member_wallets" }

// WalletTxnType 余额流水类型
type WalletTxnType string

const (
	WalletTxnTypeRecharge WalletTxnType = "recharge"
	WalletTxnTypeConsume  WalletTxnType = "consume"
	WalletTxnTypeRefund   WalletTxnType = "refund"
	WalletTxnTypeAdjust   WalletTxnType = "adjust"
)

// WalletTransaction 余额变动明细
type WalletTransaction struct {
	BaseModel
	MemberID uint64        `gorm:"column:member_id;not null;index:idx_wallet_transactions_member_id" json:"member_id"`
	Type     WalletTxnType `gorm:"column:type;type:varchar(32);not null;index:idx_wallet_transactions_type" json:"type"`

	// 本次变动（分）：充值为正，消费为负
	DeltaCents int64 `gorm:"column:delta_cents;not null;default:0" json:"delta_cents"`

	BalanceAfterCents int64 `gorm:"column:balance_after_cents;not null;default:0" json:"balance_after_cents"`
	GiftAfterCents    int64 `gorm:"column:gift_after_cents;not null;default:0" json:"gift_after_cents"`

	RelatedOrderID *uint64 `gorm:"column:related_order_id;index:idx_wallet_transactions_related_order_id" json:"related_order_id"`

	Note       string    `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_wallet_transactions_occurred_at" json:"occurred_at"`
}

func (WalletTransaction) TableName() string { return "wallet_transactions" }

// RechargeOrder 充值单（线下记账）
type RechargeOrder struct {
	BaseModel
	MemberID uint64 `gorm:"column:member_id;not null;index:idx_recharge_orders_member_id" json:"member_id"`

	// 经手员工（用于绩效/提成口径）
	TechnicianID uint64 `gorm:"column:technician_id;not null;default:0;index:idx_recharge_orders_technician_id" json:"technician_id"`

	PayCents  int64 `gorm:"column:pay_cents;not null;default:0" json:"pay_cents"`
	GiftCents int64 `gorm:"column:gift_cents;not null;default:0" json:"gift_cents"`

	// 关联充值活动（可选）
	CampaignID   *uint64 `gorm:"column:campaign_id;index:idx_recharge_orders_campaign_id" json:"campaign_id"`
	CampaignName string  `gorm:"column:campaign_name;type:varchar(64);not null;default:''" json:"campaign_name"`

	CommissionCents int64 `gorm:"column:commission_cents;not null;default:0" json:"commission_cents"`

	PaymentMethod PaymentMethod `gorm:"column:payment_method;type:varchar(32);not null;default:'cash'" json:"payment_method"`
	Status        string        `gorm:"column:status;type:varchar(32);not null;default:'paid';index:idx_recharge_orders_status" json:"status"`
	PaidAt        *time.Time    `gorm:"column:paid_at;index:idx_recharge_orders_paid_at" json:"paid_at"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (RechargeOrder) TableName() string { return "recharge_orders" }
