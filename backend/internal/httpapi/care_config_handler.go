package httpapi

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

type CareConfigHandler struct {
	deps Dependencies
}

func NewCareConfigHandler(deps Dependencies) *CareConfigHandler {
	return &CareConfigHandler{deps: deps}
}

func (h *CareConfigHandler) Get(c *gin.Context) {
	var cfg models.CareConfig
	if err := h.deps.DB.First(&cfg).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			cfg = models.CareConfig{DormantDays: 30, IsActive: true}
			_ = h.deps.DB.Create(&cfg).Error
		}
	}
	OK(c, cfg)
}

type careUpdateReq struct {
	DormantDays *int32 `json:"dormant_days"`
	IsActive    *bool  `json:"is_active"`
}

func (h *CareConfigHandler) Update(c *gin.Context) {
	var req careUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	var cfg models.CareConfig
	if err := h.deps.DB.First(&cfg).Error; err != nil {
		cfg = models.CareConfig{DormantDays: 30, IsActive: true}
		_ = h.deps.DB.Create(&cfg).Error
	}
	updates := map[string]any{}
	if req.DormantDays != nil {
		v := *req.DormantDays
		if v < 1 {
			v = 1
		}
		if v > 3650 {
			v = 3650
		}
		updates["dormant_days"] = v
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if err := h.deps.DB.Model(&models.CareConfig{}).Where("id = ?", cfg.ID).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
