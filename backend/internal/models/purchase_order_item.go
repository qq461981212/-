package models

// PurchaseOrderItem 采购单明细
type PurchaseOrderItem struct {
	BaseModel

	PurchaseOrderID uint64 `gorm:"column:purchase_order_id;not null;index:idx_purchase_order_items_po_id" json:"purchase_order_id"`
	InventoryItemID uint64 `gorm:"column:inventory_item_id;not null;index:idx_purchase_order_items_item_id" json:"inventory_item_id"`

	Quantity int64 `gorm:"column:quantity;not null;default:1" json:"quantity"`

	UnitCostCents int64 `gorm:"column:unit_cost_cents;not null;default:0" json:"unit_cost_cents"`
	SubtotalCents int64 `gorm:"column:subtotal_cents;not null;default:0" json:"subtotal_cents"`
}

func (PurchaseOrderItem) TableName() string { return "purchase_order_items" }
