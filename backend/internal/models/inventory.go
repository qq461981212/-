package models

import "time"

// InventoryItemType 物品类型
type InventoryItemType string

const (
	InventoryItemTypeProduct  InventoryItemType = "product"  // 商品（可售卖）
	InventoryItemTypeMaterial InventoryItemType = "material" // 耗材（服务消耗）
)

// InventoryItem 库存物品（商品/耗材）
//
// 说明：
// - stock_qty 用整数表示数量，单位由 unit 字段描述（如：瓶/支/盒/ml 等）
// - 金额统一用“分”
type InventoryItem struct {
	BaseModel

	Type InventoryItemType `gorm:"column:type;type:varchar(16);not null;index:idx_inventory_items_type" json:"type"`

	Name     string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Category string `gorm:"column:category;type:varchar(64);not null;default:'';index:idx_inventory_items_category" json:"category"`
	Unit     string `gorm:"column:unit;type:varchar(16);not null;default:'件'" json:"unit"`

	Barcode string `gorm:"column:barcode;type:varchar(64);not null;default:'';index:idx_inventory_items_barcode" json:"barcode"`

	CostCents      int64 `gorm:"column:cost_cents;not null;default:0" json:"cost_cents"`
	SalePriceCents int64 `gorm:"column:sale_price_cents;not null;default:0" json:"sale_price_cents"`

	StockQty     int64 `gorm:"column:stock_qty;not null;default:0" json:"stock_qty"`
	WarnStockQty int64 `gorm:"column:warn_stock_qty;not null;default:0" json:"warn_stock_qty"`
	IsActive     bool  `gorm:"column:is_active;not null;default:1;index:idx_inventory_items_is_active" json:"is_active"`
}

func (InventoryItem) TableName() string { return "inventory_items" }

// InventoryMovementType 出入库类型
type InventoryMovementType string

const (
	InventoryMovementTypeIn     InventoryMovementType = "in"     // 入库
	InventoryMovementTypeOut    InventoryMovementType = "out"    // 出库/领用
	InventoryMovementTypeAdjust InventoryMovementType = "adjust" // 盘点调整
)

// InventoryMovementReason 出入库原因
type InventoryMovementReason string

const (
	InventoryMovementReasonPurchase   InventoryMovementReason = "purchase"    // 采购入库
	InventoryMovementReasonSale       InventoryMovementReason = "sale"        // 售卖出库（后续接订单商品）
	InventoryMovementReasonSaleRefund InventoryMovementReason = "sale_refund" // 售卖退款返还
	InventoryMovementReasonConsume    InventoryMovementReason = "consume"     // 服务耗材领用
	InventoryMovementReasonAdjust     InventoryMovementReason = "adjust"      // 盘点调整
)

// InventoryMovement 库存流水（单条记录一个物品的变动）
type InventoryMovement struct {
	BaseModel

	ItemID uint64 `gorm:"column:item_id;not null;index:idx_inventory_movements_item_id" json:"item_id"`

	Type   InventoryMovementType   `gorm:"column:type;type:varchar(16);not null;index:idx_inventory_movements_type" json:"type"`
	Reason InventoryMovementReason `gorm:"column:reason;type:varchar(32);not null;index:idx_inventory_movements_reason" json:"reason"`

	// qty_delta：入库为正，出库为负；adjust 也可正可负
	QtyDelta int64 `gorm:"column:qty_delta;not null;default:0" json:"qty_delta"`

	// 变动发生时的库存（便于审计）
	BeforeQty int64 `gorm:"column:before_qty;not null;default:0" json:"before_qty"`
	AfterQty  int64 `gorm:"column:after_qty;not null;default:0" json:"after_qty"`

	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_inventory_movements_occurred_at" json:"occurred_at"`

	// 可选关联
	RelatedOrderID    *uint64 `gorm:"column:related_order_id;index:idx_inventory_movements_related_order_id" json:"related_order_id"`
	RelatedPurchaseID *uint64 `gorm:"column:related_purchase_id;index:idx_inventory_movements_related_purchase_id" json:"related_purchase_id"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (InventoryMovement) TableName() string { return "inventory_movements" }

// ServiceItemMaterial 服务项目耗材配置（用于开单后自动扣减耗材）
type ServiceItemMaterial struct {
	BaseModel

	ServiceItemID   uint64 `gorm:"column:service_item_id;not null;index:idx_service_item_materials_service_item_id" json:"service_item_id"`
	InventoryItemID uint64 `gorm:"column:inventory_item_id;not null;index:idx_service_item_materials_inventory_item_id" json:"inventory_item_id"`
	Qty             int64  `gorm:"column:qty;not null;default:1" json:"qty"`
}

func (ServiceItemMaterial) TableName() string { return "service_item_materials" }
