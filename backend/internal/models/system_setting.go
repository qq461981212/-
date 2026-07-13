package models

// SystemSetting 系统设置（单店版：用于存储规则配置等 KV）
type SystemSetting struct {
	BaseModel
	Key       string `gorm:"column:key;type:varchar(64);not null;uniqueIndex:uk_system_settings_key" json:"key"`
	ValueJSON string `gorm:"column:value_json;type:text;not null" json:"value_json"`
}

func (SystemSetting) TableName() string { return "system_settings" }
