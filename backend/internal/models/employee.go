package models

import "time"

// Employee 员工档案（统一建模：可关联登录账号 User 与业务技师 Technician）
type Employee struct {
	BaseModel

	Name     string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Phone    string `gorm:"column:phone;type:varchar(32);not null;default:'';index:idx_employees_phone" json:"phone"`
	Position string `gorm:"column:position;type:varchar(64);not null;default:''" json:"position"` // 岗位/职位

	JoinedAt *time.Time `gorm:"column:joined_at" json:"joined_at"`

	UserID       *uint64 `gorm:"column:user_id;index:idx_employees_user_id" json:"user_id"`
	TechnicianID *uint64 `gorm:"column:technician_id;index:idx_employees_technician_id" json:"technician_id"`

	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_employees_is_active" json:"is_active"`
	Note     string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (Employee) TableName() string { return "employees" }
