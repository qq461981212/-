package models

import "time"

// BaseModel 通用字段：命名遵循 created_at / updated_at
type BaseModel struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	CreatedAt time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}
