package httpapi

import (
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// SettingsHandler 规则配置（折扣/抹零/定金/退款）
type SettingsHandler struct {
	deps Dependencies
}

func NewSettingsHandler(deps Dependencies) *SettingsHandler {
	return &SettingsHandler{deps: deps}
}

// RulesConfigKey 系统设置 key
const RulesConfigKey = "rules_config"

// RoundingRule 抹零规则
// - none: 不抹零
// - floor_yuan: 向下抹到元（例如 12.9 -> 12.0）
// - floor_jiao: 向下抹到角（例如 12.95 -> 12.9）
// - round_yuan: 四舍五入到元
type RoundingRule string

const (
	RoundingRuleNone      RoundingRule = "none"
	RoundingRuleFloorYuan RoundingRule = "floor_yuan"
	RoundingRuleFloorJiao RoundingRule = "floor_jiao"
	RoundingRuleRoundYuan RoundingRule = "round_yuan"
)

// RulesConfig 规则配置（单店版一套全局规则）
type RulesConfig struct {
	// 折扣/改价
	AllowManualDiscount bool `json:"allow_manual_discount"`

	// 抹零
	RoundingRule RoundingRule `json:"rounding_rule"`

	// 定金（预约金）
	DepositEnabled      bool    `json:"deposit_enabled"`
	DefaultDepositCents int64   `json:"default_deposit_cents"`
	DefaultDepositRate  float64 `json:"default_deposit_rate"` // 0~1（可选），若>0优先使用比例

	// 退款规则（先占位，退款功能在“订单能力”模块落地）
	RefundEnabled bool    `json:"refund_enabled"`
	RefundFeeRate float64 `json:"refund_fee_rate"` // 0~1
	RefundMaxDays int32   `json:"refund_max_days"` // <=0 表示不限制

	// 积分抵现（可选）
	PointsRedeemEnabled bool  `json:"points_redeem_enabled"`
	PointsPerYuan       int64 `json:"points_per_yuan"`    // 多少积分抵 1 元（例如 100）
	PointsMaxPercent    int32 `json:"points_max_percent"` // 单笔最高抵扣比例（0~100）

	// 提成扩展（用于“商品/充值/套餐售卖”提成与协作分佣）
	ProductCommissionRate        float64 `json:"product_commission_rate"`         // 0~1
	RechargeCommissionRate       float64 `json:"recharge_commission_rate"`        // 0~1
	PackageSaleCommissionRate    float64 `json:"package_sale_commission_rate"`    // 0~1
	PackageConsumeCommissionRate float64 `json:"package_consume_commission_rate"` // 0~1（按套餐抵扣金额计算的提成）
	EnableCollaboration          bool    `json:"enable_collaboration"`            // true=按明细技师分别计算提成
}

func defaultRulesConfig() RulesConfig {
	return RulesConfig{
		AllowManualDiscount: true,
		RoundingRule:        RoundingRuleNone,
		DepositEnabled:      false,
		DefaultDepositCents: 0,
		DefaultDepositRate:  0,
		RefundEnabled:       false,
		RefundFeeRate:       0,
		RefundMaxDays:       0,
		PointsRedeemEnabled: false,
		PointsPerYuan:       100,
		PointsMaxPercent:    30,

		ProductCommissionRate:        0.05,
		RechargeCommissionRate:       0.02,
		PackageSaleCommissionRate:    0.02,
		PackageConsumeCommissionRate: 0.1,
		EnableCollaboration:          true,
	}
}

// GetRules 获取规则配置
func (h *SettingsHandler) GetRules(c *gin.Context) {
	cfg, err := GetRulesConfig(h.deps.DB)
	if err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, cfg)
}

// UpdateRules 更新规则配置（全量覆盖）
func (h *SettingsHandler) UpdateRules(c *gin.Context) {
	var req RulesConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	// 简单兜底
	if strings.TrimSpace(string(req.RoundingRule)) == "" {
		req.RoundingRule = RoundingRuleNone
	}
	b, _ := json.Marshal(req)

	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var row models.SystemSetting
		if err := tx.Where("`key` = ?", RulesConfigKey).First(&row).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				row = models.SystemSetting{Key: RulesConfigKey, ValueJSON: string(b)}
				return tx.Create(&row).Error
			}
			return err
		}
		return tx.Model(&models.SystemSetting{}).Where("id = ?", row.ID).Update("value_json", string(b)).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}
	h.GetRules(c)
}

// GetRulesConfig 供业务逻辑读取规则配置
func GetRulesConfig(db *gorm.DB) (RulesConfig, error) {
	var row models.SystemSetting
	if err := db.Where("`key` = ?", RulesConfigKey).First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return defaultRulesConfig(), nil
		}
		return RulesConfig{}, err
	}
	var cfg RulesConfig
	if err := json.Unmarshal([]byte(row.ValueJSON), &cfg); err != nil {
		// 解析失败时降级为默认配置，避免影响业务
		return defaultRulesConfig(), nil
	}
	// 再次兜底
	if cfg.RoundingRule == "" {
		cfg.RoundingRule = RoundingRuleNone
	}
	return cfg, nil
}
