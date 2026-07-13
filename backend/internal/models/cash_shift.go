package models

import "time"

// CashShiftStatus 交班状态
type CashShiftStatus string

const (
	CashShiftStatusOpen      CashShiftStatus = "open"
	CashShiftStatusClosed    CashShiftStatus = "closed"
	CashShiftStatusConfirmed CashShiftStatus = "confirmed"
)

// CashShift 日结/交班（按天）
//
// 说明：
// - shift_date 为“当天日期”，用于唯一标识一天
// - expected_cash_cents 按口径计算：opening_cash + 当天现金收入 - 当天现金支出
// - cash_diff_cents = closing_cash - expected_cash
type CashShift struct {
	BaseModel

	ShiftDate time.Time       `gorm:"column:shift_date;type:date;not null;uniqueIndex:uk_cash_shifts_shift_date" json:"shift_date"`
	Status    CashShiftStatus `gorm:"column:status;type:varchar(16);not null;default:'open';index:idx_cash_shifts_status" json:"status"`

	OpenedAt    time.Time  `gorm:"column:opened_at;not null" json:"opened_at"`
	ClosedAt    *time.Time `gorm:"column:closed_at" json:"closed_at"`
	ConfirmedAt *time.Time `gorm:"column:confirmed_at" json:"confirmed_at"`

	OpeningCashCents  int64 `gorm:"column:opening_cash_cents;not null;default:0" json:"opening_cash_cents"`
	ClosingCashCents  int64 `gorm:"column:closing_cash_cents;not null;default:0" json:"closing_cash_cents"`
	ExpectedCashCents int64 `gorm:"column:expected_cash_cents;not null;default:0" json:"expected_cash_cents"`
	CashDiffCents     int64 `gorm:"column:cash_diff_cents;not null;default:0" json:"cash_diff_cents"`

	Note        string `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
	ConfirmNote string `gorm:"column:confirm_note;type:varchar(255);not null;default:''" json:"confirm_note"`
}

func (CashShift) TableName() string { return "cash_shifts" }
