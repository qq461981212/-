package models

import "time"

type PayrollPeriodStatus string

const (
	PayrollPeriodStatusOpen   PayrollPeriodStatus = "open"
	PayrollPeriodStatusLocked PayrollPeriodStatus = "locked"
	PayrollPeriodStatusPaid   PayrollPeriodStatus = "paid"
)

// PayrollPeriod 工资期（按月）
type PayrollPeriod struct {
	BaseModel
	Month  string              `gorm:"column:month;type:varchar(7);not null;uniqueIndex:uk_payroll_periods_month" json:"month"` // YYYY-MM
	Status PayrollPeriodStatus `gorm:"column:status;type:varchar(16);not null;default:'open';index:idx_payroll_periods_status" json:"status"`

	LockedAt *time.Time `gorm:"column:locked_at" json:"locked_at"`
	PaidAt   *time.Time `gorm:"column:paid_at" json:"paid_at"`
	Note     string     `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (PayrollPeriod) TableName() string { return "payroll_periods" }

// PayrollItem 工资明细（按技师）
type PayrollItem struct {
	BaseModel
	PeriodID     uint64 `gorm:"column:period_id;not null;index:idx_payroll_items_period_id" json:"period_id"`
	TechnicianID uint64 `gorm:"column:technician_id;not null;index:idx_payroll_items_technician_id" json:"technician_id"`

	OrderCount int64 `gorm:"column:order_count;not null;default:0" json:"order_count"`
	PayCents   int64 `gorm:"column:pay_cents;not null;default:0" json:"pay_cents"`

	ManualFeeCents  int64 `gorm:"column:manual_fee_cents;not null;default:0" json:"manual_fee_cents"`
	CommissionCents int64 `gorm:"column:commission_cents;not null;default:0" json:"commission_cents"`

	BaseSalaryCents int64 `gorm:"column:base_salary_cents;not null;default:0" json:"base_salary_cents"`
	AdjustCents     int64 `gorm:"column:adjust_cents;not null;default:0" json:"adjust_cents"`
	PayableCents    int64 `gorm:"column:payable_cents;not null;default:0" json:"payable_cents"`

	Note string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
}

func (PayrollItem) TableName() string { return "payroll_items" }
