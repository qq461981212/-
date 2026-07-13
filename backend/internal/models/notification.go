package models

import "time"

type NotificationChannelType string

const (
	NotificationChannelTypeWebhook NotificationChannelType = "webhook"  // 通用 Webhook
	NotificationChannelTypeSMSHTTP NotificationChannelType = "sms_http" // 短信 HTTP 网关（可对接任意服务商）
)

type NotificationChannel struct {
	BaseModel
	Name string                  `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Type NotificationChannelType `gorm:"column:type;type:varchar(32);not null;index:idx_notification_channels_type" json:"type"`

	EndpointURL string `gorm:"column:endpoint_url;type:varchar(255);not null;default:''" json:"endpoint_url"`
	IsActive    bool   `gorm:"column:is_active;not null;default:1;index:idx_notification_channels_is_active" json:"is_active"`
	Note        string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (NotificationChannel) TableName() string { return "notification_channels" }

type NotificationStatus string

const (
	NotificationStatusPending NotificationStatus = "pending"
	NotificationStatusSent    NotificationStatus = "sent"
	NotificationStatusFailed  NotificationStatus = "failed"
)

type NotificationOutbox struct {
	BaseModel
	ChannelID uint64 `gorm:"column:channel_id;not null;index:idx_notification_outbox_channel_id" json:"channel_id"`

	Kind     string  `gorm:"column:kind;type:varchar(32);not null;index:idx_notification_outbox_kind" json:"kind"`
	MemberID *uint64 `gorm:"column:member_id;index:idx_notification_outbox_member_id" json:"member_id"`

	Target string `gorm:"column:target;type:varchar(64);not null;default:''" json:"target"` // 手机号等
	Title  string `gorm:"column:title;type:varchar(64);not null;default:''" json:"title"`

	PayloadJSON string             `gorm:"column:payload_json;type:longtext;not null" json:"payload_json"`
	Status      NotificationStatus `gorm:"column:status;type:varchar(16);not null;default:'pending';index:idx_notification_outbox_status" json:"status"`
	LastError   string             `gorm:"column:last_error;type:varchar(255);not null;default:''" json:"last_error"`

	SentAt *time.Time `gorm:"column:sent_at" json:"sent_at"`
}

func (NotificationOutbox) TableName() string { return "notification_outbox" }
