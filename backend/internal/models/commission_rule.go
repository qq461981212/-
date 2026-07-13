package models

// CommissionRuleType 提成规则类型
// 当前先做：technician_monthly（技师月业绩阶梯提成）
type CommissionRuleType string

const (
	CommissionRuleTypeTechnicianMonthly CommissionRuleType = "technician_monthly"
)

// CommissionRule 提成规则（全局生效的一套规则）
type CommissionRule struct {
	BaseModel
	Name     string             `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Type     CommissionRuleType `gorm:"column:type;type:varchar(64);not null;index:idx_commission_rules_type" json:"type"`
	IsActive bool               `gorm:"column:is_active;not null;default:0;index:idx_commission_rules_is_active" json:"is_active"`
}

func (CommissionRule) TableName() string { return "commission_rules" }

// CommissionRuleTier 阶梯：按“月累计实付金额（分）”匹配
// 规则：选择满足 monthly_total >= min_amount_cents 的最大一档，取其 rate
type CommissionRuleTier struct {
	BaseModel
	RuleID         uint64  `gorm:"column:rule_id;not null;index:idx_commission_rule_tiers_rule_id" json:"rule_id"`
	MinAmountCents int64   `gorm:"column:min_amount_cents;not null;default:0;index:idx_commission_rule_tiers_min_amount" json:"min_amount_cents"`
	Rate           float64 `gorm:"column:rate;type:decimal(6,4);not null;default:0.0000" json:"rate"` // 0.3000 = 30%
}

func (CommissionRuleTier) TableName() string { return "commission_rule_tiers" }
