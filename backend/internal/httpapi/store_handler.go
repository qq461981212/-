package httpapi

import (
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// StoreHandler 门店信息（单店版）
type StoreHandler struct {
	deps Dependencies
}

func NewStoreHandler(deps Dependencies) *StoreHandler {
	return &StoreHandler{deps: deps}
}

// Get 获取门店信息（默认取第一条）
func (h *StoreHandler) Get(c *gin.Context) {
	var s models.Store
	if err := h.deps.DB.Order("id ASC").First(&s).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			OK(c, models.Store{})
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, s)
}

type storeUpdateReq struct {
	Name          *string `json:"name"`
	Phone         *string `json:"phone"`
	Address       *string `json:"address"`
	BusinessHours *string `json:"business_hours"`
	Notice        *string `json:"notice"`
	LogoURL       *string `json:"logo_url"`
}

// Update 更新门店信息（单店版：更新第一条，不存在则创建）
func (h *StoreHandler) Update(c *gin.Context) {
	var req storeUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var s models.Store
		if err := tx.Order("id ASC").First(&s).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				s = models.Store{}
				if err := tx.Create(&s).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		updates := map[string]any{}
		if req.Name != nil {
			updates["name"] = strings.TrimSpace(*req.Name)
		}
		if req.Phone != nil {
			updates["phone"] = strings.TrimSpace(*req.Phone)
		}
		if req.Address != nil {
			updates["address"] = strings.TrimSpace(*req.Address)
		}
		if req.BusinessHours != nil {
			updates["business_hours"] = strings.TrimSpace(*req.BusinessHours)
		}
		if req.Notice != nil {
			updates["notice"] = strings.TrimSpace(*req.Notice)
		}
		if req.LogoURL != nil {
			updates["logo_url"] = strings.TrimSpace(*req.LogoURL)
		}

		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&models.Store{}).Where("id = ?", s.ID).Updates(updates).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}

	h.Get(c)
}
