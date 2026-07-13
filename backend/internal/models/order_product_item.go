package models

// OrderProductItem 订单商品明细（用于“商品售卖”与库存联动）
type OrderProductItem struct {
	BaseModel

	OrderID uint64 `gorm:"column:order_id;not null;index:idx_order_product_items_order_id" json:"order_id"`

	InventoryItemID uint64 `gorm:"column:inventory_item_id;not null;index:idx_order_product_items_inventory_item_id" json:"inventory_item_id"`

	// 售卖员工（默认=订单主技师）
	TechnicianID uint64 `gorm:"column:technician_id;not null;default:0;index:idx_order_product_items_technician_id" json:"technician_id"`

	Quantity int64 `gorm:"column:quantity;not null;default:1" json:"quantity"`

	UnitPriceCents int64 `gorm:"column:unit_price_cents;not null;default:0" json:"unit_price_cents"`
	SubtotalCents  int64 `gorm:"column:subtotal_cents;not null;default:0" json:"subtotal_cents"`

	AllocatedPayCents int64 `gorm:"column:allocated_pay_cents;not null;default:0" json:"allocated_pay_cents"`
	CommissionCents   int64 `gorm:"column:commission_cents;not null;default:0" json:"commission_cents"`
}

func (OrderProductItem) TableName() string { return "order_product_items" }
