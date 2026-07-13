package models

import "time"

// OperationLog 操作日志（审计）
type OperationLog struct {
	BaseModel

	UserID   uint64 `gorm:"column:user_id;not null;default:0;index:idx_operation_logs_user_id" json:"user_id"`
	RoleCode string `gorm:"column:role_code;type:varchar(64);not null;default:'';index:idx_operation_logs_role_code" json:"role_code"`

	Method string `gorm:"column:method;type:varchar(16);not null" json:"method"`
	Path   string `gorm:"column:path;type:varchar(255);not null;index:idx_operation_logs_path" json:"path"`

	StatusCode int32 `gorm:"column:status_code;not null;default:0" json:"status_code"`

	// 请求体快照（JSON/表单等，截断保存）
	RequestBody string `gorm:"column:request_body;type:text;not null" json:"request_body"`

	// 备注（例如：multipart 跳过等）
	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`

	OccurredAt time.Time `gorm:"column:occurred_at;not null;index:idx_operation_logs_occurred_at" json:"occurred_at"`
}

func (OperationLog) TableName() string { return "operation_logs" }
