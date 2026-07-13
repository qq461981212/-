package models

// Technician 技师（独立于登录 User，后续可关联 user_id）
type Technician struct {
	BaseModel
	Name      string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Phone     string `gorm:"column:phone;type:varchar(32);not null;default:'';index:idx_technicians_phone" json:"phone"`
	AvatarURL string `gorm:"column:avatar_url;type:varchar(255);not null;default:''" json:"avatar_url"`
	Skills    string `gorm:"column:skills;type:varchar(255);not null;default:''" json:"skills"` // 标签字符串，后续可拆表
	IsActive  bool   `gorm:"column:is_active;not null;default:1;index:idx_technicians_is_active" json:"is_active"`
}

func (Technician) TableName() string { return "technicians" }
