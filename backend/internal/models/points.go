package models

import "time"

// MemberPoints 积分账户
type MemberPoints struct {
	BaseModel
	MemberID uint64 `gorm:"column:member_id;not null;uniqueIndex:uk_member_points_member_id" json:"member_id"`
	Points   int64  `gorm:"column:points;not null;default:0" json:"points"`
}

func (MemberPoints) TableName() string { return "member_points" }

// PointsTxnType 积分流水类型
type PointsTxnType string

const (
	PointsTxnTypeEarn   PointsTxnType = "earn"
	PointsTxnTypeSpend  PointsTxnType = "spend"
	PointsTxnTypeAdjust PointsTxnType = "adjust"
)

// PointsTransaction 积分明细
type PointsTransaction struct {
	BaseModel
	MemberID       uint64        `gorm:"column:member_id;not null;index:idx_points_transactions_member_id" json:"member_id"`
	Type           PointsTxnType `gorm:"column:type;type:varchar(32);not null;index:idx_points_transactions_type" json:"type"`
	Delta          int64         `gorm:"column:delta;not null;default:0" json:"delta"`
	After          int64         `gorm:"column:after;not null;default:0" json:"after"`
	RelatedOrderID *uint64       `gorm:"column:related_order_id;index:idx_points_transactions_related_order_id" json:"related_order_id"`
	Note           string        `gorm:"column:note;type:varchar(255);not null;default:''" json:"note"`
	OccurredAt     time.Time     `gorm:"column:occurred_at;not null;index:idx_points_transactions_occurred_at" json:"occurred_at"`
}

func (PointsTransaction) TableName() string { return "points_transactions" }
