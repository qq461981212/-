package models

import "time"

// Workstation 工位/房间
type Workstation struct {
	BaseModel
	Name     string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Room     string `gorm:"column:room;type:varchar(64);not null;default:''" json:"room"`
	IsActive bool   `gorm:"column:is_active;not null;default:1;index:idx_workstations_is_active" json:"is_active"`
}

func (Workstation) TableName() string { return "workstations" }

// ShiftTemplate 班次模板
type ShiftTemplate struct {
	BaseModel
	Name      string `gorm:"column:name;type:varchar(64);not null" json:"name"`
	StartTime string `gorm:"column:start_time;type:varchar(8);not null;default:'10:00'" json:"start_time"` // HH:MM
	EndTime   string `gorm:"column:end_time;type:varchar(8);not null;default:'22:00'" json:"end_time"`     // HH:MM
	IsActive  bool   `gorm:"column:is_active;not null;default:1;index:idx_shift_templates_is_active" json:"is_active"`
}

func (ShiftTemplate) TableName() string { return "shift_templates" }

// TechnicianSchedule 技师排班
type TechnicianSchedule struct {
	BaseModel
	TechnicianID    uint64  `gorm:"column:technician_id;not null;index:idx_technician_schedules_technician_id" json:"technician_id"`
	WorkstationID   *uint64 `gorm:"column:workstation_id;index:idx_technician_schedules_workstation_id" json:"workstation_id"`
	ShiftTemplateID *uint64 `gorm:"column:shift_template_id;index:idx_technician_schedules_shift_template_id" json:"shift_template_id"`

	StartAt time.Time `gorm:"column:start_at;not null;index:idx_technician_schedules_start_at" json:"start_at"`
	EndAt   time.Time `gorm:"column:end_at;not null;index:idx_technician_schedules_end_at" json:"end_at"`
	Note    string    `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (TechnicianSchedule) TableName() string { return "technician_schedules" }

// TechnicianLeave 请假/休息
type TechnicianLeave struct {
	BaseModel
	TechnicianID uint64    `gorm:"column:technician_id;not null;index:idx_technician_leaves_technician_id" json:"technician_id"`
	StartAt      time.Time `gorm:"column:start_at;not null;index:idx_technician_leaves_start_at" json:"start_at"`
	EndAt        time.Time `gorm:"column:end_at;not null;index:idx_technician_leaves_end_at" json:"end_at"`
	Reason       string    `gorm:"column:reason;type:varchar(255);not null;default:''" json:"reason"`
	Status       string    `gorm:"column:status;type:varchar(32);not null;default:'approved';index:idx_technician_leaves_status" json:"status"` // approved/cancelled
}

func (TechnicianLeave) TableName() string { return "technician_leaves" }
