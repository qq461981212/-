package models

// Role 角色（如：老板/店长/前台/技师）
type Role struct {
	BaseModel
	Name        string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Code        string `gorm:"column:code;type:varchar(64);not null;uniqueIndex:uk_roles_code" json:"code"`
	Description string `gorm:"column:description;type:varchar(255);not null;default:''" json:"description"`
}

func (Role) TableName() string { return "roles" }

// User 员工账号（门店端登录）
type User struct {
	BaseModel
	Username     string `gorm:"column:username;type:varchar(64);not null;uniqueIndex:uk_users_username" json:"username"`
	PasswordHash string `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Name         string `gorm:"column:name;type:varchar(64);not null;default:''" json:"name"`
	RoleID       uint64 `gorm:"column:role_id;not null;index:idx_users_role_id" json:"role_id"`
	IsActive     bool   `gorm:"column:is_active;not null;default:1;index:idx_users_is_active" json:"is_active"`
}

func (User) TableName() string { return "users" }
