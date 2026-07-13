package models

// CareConfig 会员关怀配置（单例）
type CareConfig struct {
	BaseModel
	DormantDays int32 `gorm:"column:dormant_days;not null;default:30" json:"dormant_days"`
	IsActive    bool  `gorm:"column:is_active;not null;default:1" json:"is_active"`
}

func (CareConfig) TableName() string { return "care_configs" }
