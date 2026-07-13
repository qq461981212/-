package models

// Permission 权限点（可配置）
// code 为稳定标识（如：members.read / orders.refund）
type Permission struct {
	BaseModel
	Code     string `gorm:"column:code;type:varchar(64);not null;uniqueIndex:uk_permissions_code" json:"code"`
	Name     string `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Group    string `gorm:"column:group;type:varchar(64);not null;default:'';index:idx_permissions_group" json:"group"`
	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_permissions_is_active" json:"is_active"`
}

func (Permission) TableName() string { return "permissions" }

// RolePermission 角色-权限
type RolePermission struct {
	BaseModel
	RoleID         uint64 `gorm:"column:role_id;not null;index:idx_role_permissions_role_id" json:"role_id"`
	PermissionCode string `gorm:"column:permission_code;type:varchar(64);not null;index:idx_role_permissions_permission_code" json:"permission_code"`
}

func (RolePermission) TableName() string { return "role_permissions" }
