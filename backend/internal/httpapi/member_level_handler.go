package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// MemberLevelHandler 会员等级管理
type MemberLevelHandler struct {
	deps Dependencies
}

func NewMemberLevelHandler(deps Dependencies) *MemberLevelHandler {
	return &MemberLevelHandler{deps: deps}
}

func (h *MemberLevelHandler) List(c *gin.Context) {
	var rows []models.MemberLevel
	if err := h.deps.DB.Order("is_default DESC, id ASC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type memberLevelCreateReq struct {
	Name         string  `json:"name"`
	DiscountRate float64 `json:"discount_rate"`
	PointsRate   float64 `json:"points_rate"`
	IsDefault    bool    `json:"is_default"`
	IsActive     bool    `json:"is_active"`
}

func (h *MemberLevelHandler) Create(c *gin.Context) {
	var req memberLevelCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	if req.DiscountRate <= 0 || req.DiscountRate > 1 {
		req.DiscountRate = 1
	}
	m := models.MemberLevel{
		Name:         strings.TrimSpace(req.Name),
		DiscountRate: req.DiscountRate,
		PointsRate:   req.PointsRate,
		IsDefault:    req.IsDefault,
		IsActive:     true,
	}
	if req.IsActive == false {
		m.IsActive = false
	}

	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if m.IsDefault {
			if err := tx.Model(&models.MemberLevel{}).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		return tx.Create(&m).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, m)
}

type memberLevelUpdateReq struct {
	Name         *string  `json:"name"`
	DiscountRate *float64 `json:"discount_rate"`
	PointsRate   *float64 `json:"points_rate"`
	IsDefault    *bool    `json:"is_default"`
	IsActive     *bool    `json:"is_active"`
}

func (h *MemberLevelHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req memberLevelUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.DiscountRate != nil {
		r := *req.DiscountRate
		if r <= 0 || r > 1 {
			r = 1
		}
		updates["discount_rate"] = r
	}
	if req.PointsRate != nil {
		updates["points_rate"] = *req.PointsRate
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if req.IsDefault != nil && *req.IsDefault {
			if err := tx.Model(&models.MemberLevel{}).Update("is_default", false).Error; err != nil {
				return err
			}
			updates["is_default"] = true
		} else if req.IsDefault != nil {
			updates["is_default"] = false
		}
		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&models.MemberLevel{}).Where("id = ?", id).Updates(updates).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	var m models.MemberLevel
	_ = h.deps.DB.First(&m, id).Error
	OK(c, m)
}
