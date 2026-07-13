package models

import "time"

type PurchaseOrderStatus string

const (
	PurchaseOrderStatusDraft     PurchaseOrderStatus = "draft"
	PurchaseOrderStatusReceived  PurchaseOrderStatus = "received"
	PurchaseOrderStatusCancelled PurchaseOrderStatus = "cancelled"
)

// PurchaseOrder 采购单（入库单据化）
type PurchaseOrder struct {
	BaseModel

	SupplierID *uint64 `gorm:"column:supplier_id;index:idx_purchase_orders_supplier_id" json:"supplier_id"`

	Status PurchaseOrderStatus `gorm:"column:status;type:varchar(16);not null;default:'draft';index:idx_purchase_orders_status" json:"status"`

	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_purchase_orders_occurred_at" json:"occurred_at"`

	TotalCostCents int64 `gorm:"column:total_cost_cents;not null;default:0" json:"total_cost_cents"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (PurchaseOrder) TableName() string { return "purchase_orders" }
