package models

import "time"

// AppointmentStatus 预约状态
// - pending: 待确认（顾客/员工提交了开始时间，尚未锁定结束时间）
// - confirmed: 已确认（员工选择结束时间后锁定时间段）
// - booked: 已预约（历史兼容，语义等同 confirmed）
// - arrived: 已到店
// - in_service: 服务中
// - cancelled: 已取消
// - no_show: 爽约
// - completed: 已完成（服务完成，后续可关联订单）
type AppointmentStatus string

const (
	AppointmentStatusPending   AppointmentStatus = "pending"
	AppointmentStatusConfirmed AppointmentStatus = "confirmed"
	AppointmentStatusBooked    AppointmentStatus = "booked"
	AppointmentStatusArrived   AppointmentStatus = "arrived"
	AppointmentStatusInService AppointmentStatus = "in_service"
	AppointmentStatusCancelled AppointmentStatus = "cancelled"
	AppointmentStatusNoShow    AppointmentStatus = "no_show"
	AppointmentStatusCompleted AppointmentStatus = "completed"
)

// Appointment 预约单
type Appointment struct {
	BaseModel

	// 会员/散客：member_id 可为空（散客）；散客信息存 guest_name/guest_phone
	MemberID   *uint64 `gorm:"column:member_id;index:idx_appointments_member_id" json:"member_id"`
	GuestName  string  `gorm:"column:guest_name;type:varchar(64);not null;default:''" json:"guest_name"`
	GuestPhone string  `gorm:"column:guest_phone;type:varchar(32);not null;default:'';index:idx_appointments_guest_phone" json:"guest_phone"`

	// 可选关联款式（用于预约沟通/开单参考）
	StyleID *uint64 `gorm:"column:style_id;index:idx_appointments_style_id" json:"style_id"`

	TechnicianID uint64 `gorm:"column:technician_id;not null;index:idx_appointments_technician_id" json:"technician_id"`

	// 预约时间段。待确认预约仅使用 StartAt；EndAt 临时等于 StartAt，员工确认时再写入真实结束时间。
	StartAt time.Time `gorm:"column:start_at;not null;index:idx_appointments_start_at" json:"start_at"`
	EndAt   time.Time `gorm:"column:end_at;not null;index:idx_appointments_end_at" json:"end_at"`

	Status AppointmentStatus `gorm:"column:status;type:varchar(32);not null;default:'pending';index:idx_appointments_status" json:"status"`

	// 履约时间点（用于“开始/结束服务”细化）
	ArrivedAt  *time.Time `gorm:"column:arrived_at;index:idx_appointments_arrived_at" json:"arrived_at"`
	StartedAt  *time.Time `gorm:"column:started_at;index:idx_appointments_started_at" json:"started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at;index:idx_appointments_finished_at" json:"finished_at"`

	// 线下记账：可记录预约定金（如门店要求到店前转账/到店支付）
	DepositCents int64 `gorm:"column:deposit_cents;not null;default:0" json:"deposit_cents"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (Appointment) TableName() string { return "appointments" }

// AppointmentItem 预约项目（一个预约可包含多个项目）
type AppointmentItem struct {
	BaseModel
	AppointmentID uint64 `gorm:"column:appointment_id;not null;index:idx_appointment_items_appointment_id" json:"appointment_id"`
	ServiceItemID uint64 `gorm:"column:service_item_id;not null;index:idx_appointment_items_service_item_id" json:"service_item_id"`
	Quantity      int32  `gorm:"column:quantity;not null;default:1" json:"quantity"`
}

func (AppointmentItem) TableName() string { return "appointment_items" }
