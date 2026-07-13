package models

import "time"

// Stocktake 盘点单（多物品一单）
type Stocktake struct {
	BaseModel
	OccurredAt time.Time  `gorm:"column:occurred_at;not null;index:idx_stocktakes_occurred_at" json:"occurred_at"`
	Status     string     `gorm:"column:status;type:varchar(32);not null;default:'draft';index:idx_stocktakes_status" json:"status"` // draft/applied
	AppliedAt  *time.Time `gorm:"column:applied_at" json:"applied_at"`
	Note       string     `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (Stocktake) TableName() string { return "stocktakes" }

// StocktakeItem 盘点明细
type StocktakeItem struct {
	BaseModel
	StocktakeID uint64 `gorm:"column:stocktake_id;not null;index:idx_stocktake_items_stocktake_id" json:"stocktake_id"`
	ItemID      uint64 `gorm:"column:item_id;not null;index:idx_stocktake_items_item_id" json:"item_id"`

	SystemQty  int64 `gorm:"column:system_qty;not null;default:0" json:"system_qty"`
	CountedQty int64 `gorm:"column:counted_qty;not null;default:0" json:"counted_qty"`
	DiffQty    int64 `gorm:"column:diff_qty;not null;default:0" json:"diff_qty"`

	Reason string `gorm:"column:reason;type:varchar(64);not null;default:''" json:"reason"` // shortage/overage/damage/expire/other
}

func (StocktakeItem) TableName() string { return "stocktake_items" }
