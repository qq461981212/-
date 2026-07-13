package models

import "time"

// AuditLog 业务级审计日志（结构化留痕）
// 用于记录关键业务动作的 before/after、原因等（例如：改价、退款、库存调整）
type AuditLog struct {
	BaseModel

	UserID   uint64 `gorm:"column:user_id;not null;default:0;index:idx_audit_logs_user_id" json:"user_id"`
	RoleCode string `gorm:"column:role_code;type:varchar(64);not null;default:'';index:idx_audit_logs_role_code" json:"role_code"`

	Action   string `gorm:"column:action;type:varchar(64);not null;index:idx_audit_logs_action" json:"action"`
	Entity   string `gorm:"column:entity;type:varchar(64);not null;index:idx_audit_logs_entity" json:"entity"`
	EntityID uint64 `gorm:"column:entity_id;not null;default:0;index:idx_audit_logs_entity_id" json:"entity_id"`

	Reason string `gorm:"column:reason;type:varchar(255);not null;default:''" json:"reason"`

	BeforeJSON string `gorm:"column:before_json;type:longtext;not null" json:"before_json"`
	AfterJSON  string `gorm:"column:after_json;type:longtext;not null" json:"after_json"`

	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_audit_logs_occurred_at" json:"occurred_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }
