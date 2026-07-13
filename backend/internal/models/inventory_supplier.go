package models

// InventorySupplier 供应商
type InventorySupplier struct {
	BaseModel

	Name    string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Contact string `gorm:"column:contact;type:varchar(64);not null;default:''" json:"contact"`
	Phone   string `gorm:"column:phone;type:varchar(32);not null;default:'';index:idx_inventory_suppliers_phone" json:"phone"`
	Address string `gorm:"column:address;type:varchar(255);not null;default:''" json:"address"`
	Note    string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`

	IsActive bool `gorm:"column:is_active;not null;default:1;index:idx_inventory_suppliers_is_active" json:"is_active"`
}

func (InventorySupplier) TableName() string { return "inventory_suppliers" }
