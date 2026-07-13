package models

import "time"

// ServiceRecord 服务履约记录。
//
// 它和订单分工不同：订单解决财务与收银，服务记录沉淀客户偏好、效果图、耗时和下次建议。
type ServiceRecord struct {
	BaseModel

	AppointmentID *uint64 `gorm:"column:appointment_id;index:idx_service_records_appointment_id" json:"appointment_id"`
	OrderID       *uint64 `gorm:"column:order_id;index:idx_service_records_order_id" json:"order_id"`

	MemberID   *uint64 `gorm:"column:member_id;index:idx_service_records_member_id" json:"member_id"`
	GuestName  string  `gorm:"column:guest_name;type:varchar(64);not null;default:''" json:"guest_name"`
	GuestPhone string  `gorm:"column:guest_phone;type:varchar(32);not null;default:'';index:idx_service_records_guest_phone" json:"guest_phone"`

	TechnicianID uint64 `gorm:"column:technician_id;not null;index:idx_service_records_technician_id" json:"technician_id"`

	StartedAt       *time.Time `gorm:"column:started_at;index:idx_service_records_started_at" json:"started_at"`
	FinishedAt      *time.Time `gorm:"column:finished_at;index:idx_service_records_finished_at" json:"finished_at"`
	DurationMinutes int32      `gorm:"column:duration_minutes;not null;default:0" json:"duration_minutes"`

	ActualPayCents int64 `gorm:"column:actual_pay_cents;not null;default:0;index:idx_service_records_actual_pay_cents" json:"actual_pay_cents"`

	PreferenceNote       string `gorm:"column:preference_note;type:varchar(500);not null;default:''" json:"preference_note"`
	ContraindicationNote string `gorm:"column:contraindication_note;type:varchar(500);not null;default:''" json:"contraindication_note"`
	NextSuggestion       string `gorm:"column:next_suggestion;type:varchar(500);not null;default:''" json:"next_suggestion"`
	Note                 string `gorm:"column:note;type:varchar(500);not null;default:''" json:"note"`
}

func (ServiceRecord) TableName() string { return "service_records" }

// ServiceRecordItem 服务记录项目明细。
type ServiceRecordItem struct {
	BaseModel
	ServiceRecordID uint64 `gorm:"column:service_record_id;not null;index:idx_service_record_items_record_id" json:"service_record_id"`
	ServiceItemID   uint64 `gorm:"column:service_item_id;not null;index:idx_service_record_items_service_item_id" json:"service_item_id"`
	Quantity        int32  `gorm:"column:quantity;not null;default:1" json:"quantity"`
	PayCents        int64  `gorm:"column:pay_cents;not null;default:0" json:"pay_cents"`
}

func (ServiceRecordItem) TableName() string { return "service_record_items" }

// ServiceRecordImage 服务效果图。
type ServiceRecordImage struct {
	BaseModel
	ServiceRecordID uint64 `gorm:"column:service_record_id;not null;index:idx_service_record_images_record_id" json:"service_record_id"`
	URL             string `gorm:"column:url;type:varchar(255);not null" json:"url"`
	Sort            int32  `gorm:"column:sort;not null;default:0;index:idx_service_record_images_sort" json:"sort"`
}

func (ServiceRecordImage) TableName() string { return "service_record_images" }
