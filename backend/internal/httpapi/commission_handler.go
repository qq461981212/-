package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// CommissionRuleHandler 提成规则管理（一期先做后台接口，前端界面后续补）
type CommissionRuleHandler struct {
	deps Dependencies
}

func NewCommissionRuleHandler(deps Dependencies) *CommissionRuleHandler {
	return &CommissionRuleHandler{deps: deps}
}

type tierReq struct {
	MinAmountCents int64   `json:"min_amount_cents"`
	Rate           float64 `json:"rate"`
}

type commissionRuleCreateReq struct {
	Name  string    `json:"name"`
	Tiers []tierReq `json:"tiers"`
}

type commissionRuleUpdateReq struct {
	Name  *string   `json:"name"`
	Tiers []tierReq `json:"tiers"` // 传空数组则清空阶梯
}

// List 提成规则列表
func (h *CommissionRuleHandler) List(c *gin.Context) {
	var rows []models.CommissionRule
	if err := h.deps.DB.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

// Get 规则详情（含阶梯）
func (h *CommissionRuleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var rule models.CommissionRule
	if err := h.deps.DB.First(&rule, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "规则不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var tiers []models.CommissionRuleTier
	_ = h.deps.DB.Where("rule_id = ?", rule.ID).Order("min_amount_cents ASC").Find(&tiers).Error
	OK(c, gin.H{"rule": rule, "tiers": tiers})
}

// Create 创建规则（technician_monthly）
func (h *CommissionRuleHandler) Create(c *gin.Context) {
	var req commissionRuleCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "规则名称不能为空")
		return
	}

	var created models.CommissionRule
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		created = models.CommissionRule{
			Name:     strings.TrimSpace(req.Name),
			Type:     models.CommissionRuleTypeTechnicianMonthly,
			IsActive: false,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		for _, t := range req.Tiers {
			row := models.CommissionRuleTier{
				RuleID:         created.ID,
				MinAmountCents: t.MinAmountCents,
				Rate:           t.Rate,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, created)
}

// Update 更新规则（名称、阶梯）
func (h *CommissionRuleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req commissionRuleUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if req.Name != nil {
			if err := tx.Model(&models.CommissionRule{}).Where("id = ?", id).
				Update("name", strings.TrimSpace(*req.Name)).Error; err != nil {
				return err
			}
		}

		// 直接替换 tiers（简单可靠）
		if req.Tiers != nil {
			if err := tx.Where("rule_id = ?", id).Delete(&models.CommissionRuleTier{}).Error; err != nil {
				return err
			}
			for _, t := range req.Tiers {
				row := models.CommissionRuleTier{
					RuleID:         id,
					MinAmountCents: t.MinAmountCents,
					Rate:           t.Rate,
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Activate 启用某条规则（同类型仅允许一条启用）
func (h *CommissionRuleHandler) Activate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		// 先全部置为 0
		if err := tx.Model(&models.CommissionRule{}).
			Where("type = ?", models.CommissionRuleTypeTechnicianMonthly).
			Update("is_active", false).Error; err != nil {
			return err
		}
		// 再启用目标
		if err := tx.Model(&models.CommissionRule{}).
			Where("id = ?", id).
			Update("is_active", true).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "启用失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
