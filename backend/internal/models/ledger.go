package models

import "time"

// LedgerType 台账类型
type LedgerType string

const (
	LedgerTypeIncome  LedgerType = "income"  // 收入
	LedgerTypeExpense LedgerType = "expense" // 支出
)

// LedgerCategory 台账分类（收入/支出都可配置分类）
type LedgerCategory struct {
	BaseModel
	Type     LedgerType `gorm:"column:type;type:varchar(16);not null;index:idx_ledger_categories_type" json:"type"`
	Name     string     `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Sort     int32      `gorm:"column:sort;not null;default:0;index:idx_ledger_categories_sort" json:"sort"`
	IsActive bool       `gorm:"column:is_active;not null;default:1;index:idx_ledger_categories_is_active" json:"is_active"`
}

func (LedgerCategory) TableName() string { return "ledger_categories" }

// LedgerEntry 台账流水（金额单位：分）
//
// 说明：
// - 可用于记录“收入台账/支出台账”
// - 订单收入建议通过 related_order_id 关联，避免重复统计；也支持手工录入
type LedgerEntry struct {
	BaseModel

	Type       LedgerType `gorm:"column:type;type:varchar(16);not null;index:idx_ledger_entries_type" json:"type"`
	CategoryID uint64     `gorm:"column:category_id;not null;index:idx_ledger_entries_category_id" json:"category_id"`

	AmountCents int64 `gorm:"column:amount_cents;not null;default:0" json:"amount_cents"`

	// 收入端可复用支付方式（线下）
	PaymentMethod PaymentMethod `gorm:"column:payment_method;type:varchar(32);not null;default:'cash';index:idx_ledger_entries_payment_method" json:"payment_method"`

	// 可选：关联订单（收入）
	RelatedOrderID *uint64 `gorm:"column:related_order_id;index:idx_ledger_entries_related_order_id" json:"related_order_id"`

	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_ledger_entries_occurred_at" json:"occurred_at"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (LedgerEntry) TableName() string { return "ledger_entries" }
