package models

import "time"

// PublicAuthCode 顾客端手机号验证码。
type PublicAuthCode struct {
	BaseModel

	Phone   string `gorm:"column:phone;type:varchar(32);not null;index:idx_public_auth_codes_phone" json:"phone"`
	Purpose string `gorm:"column:purpose;type:varchar(32);not null;default:'customer';index:idx_public_auth_codes_purpose" json:"purpose"`

	CodeHash     string     `gorm:"column:code_hash;type:varchar(255);not null" json:"-"`
	ExpiresAt    time.Time  `gorm:"column:expires_at;not null;index:idx_public_auth_codes_expires_at" json:"expires_at"`
	UsedAt       *time.Time `gorm:"column:used_at" json:"used_at"`
	AttemptCount int32      `gorm:"column:attempt_count;not null;default:0" json:"attempt_count"`
}

func (PublicAuthCode) TableName() string { return "public_auth_codes" }
