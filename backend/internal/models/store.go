package models

// Store 门店信息（单店版默认仅一条记录）
type Store struct {
	BaseModel

	Name    string `gorm:"column:name;type:varchar(128);not null;default:''" json:"name"`
	Phone   string `gorm:"column:phone;type:varchar(32);not null;default:''" json:"phone"`
	Address string `gorm:"column:address;type:varchar(255);not null;default:''" json:"address"`

	// 营业时间：简单起见用字符串（例如：10:00-22:00）
	BusinessHours string `gorm:"column:business_hours;type:varchar(64);not null;default:''" json:"business_hours"`

	// 公告
	Notice string `gorm:"column:notice;type:varchar(500);not null;default:''" json:"notice"`

	// 可选：logo 图片
	LogoURL string `gorm:"column:logo_url;type:varchar(255);not null;default:''" json:"logo_url"`
}

func (Store) TableName() string { return "stores" }
