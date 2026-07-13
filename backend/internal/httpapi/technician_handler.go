package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// TechnicianHandler 技师管理（基础 CRUD）
type TechnicianHandler struct {
	deps Dependencies
}

func NewTechnicianHandler(deps Dependencies) *TechnicianHandler {
	return &TechnicianHandler{deps: deps}
}

type technicianCreateReq struct {
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	AvatarURL string `json:"avatar_url"`
	Skills    string `json:"skills"`
}

type technicianUpdateReq struct {
	Name      *string `json:"name"`
	Phone     *string `json:"phone"`
	AvatarURL *string `json:"avatar_url"`
	Skills    *string `json:"skills"`
	IsActive  *bool   `json:"is_active"`
}

func (h *TechnicianHandler) List(c *gin.Context) {
	var rows []models.Technician
	if err := h.deps.DB.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

func (h *TechnicianHandler) Create(c *gin.Context) {
	var req technicianCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "技师姓名不能为空")
		return
	}
	m := models.Technician{
		Name:      strings.TrimSpace(req.Name),
		Phone:     strings.TrimSpace(req.Phone),
		AvatarURL: strings.TrimSpace(req.AvatarURL),
		Skills:    strings.TrimSpace(req.Skills),
		IsActive:  true,
	}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeBadRequest, "创建失败")
		return
	}
	OK(c, m)
}

func (h *TechnicianHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var m models.Technician
	if err := h.deps.DB.First(&m, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "技师不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, m)
}

func (h *TechnicianHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req technicianUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.AvatarURL != nil {
		updates["avatar_url"] = strings.TrimSpace(*req.AvatarURL)
	}
	if req.Skills != nil {
		updates["skills"] = strings.TrimSpace(*req.Skills)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}
	if err := h.deps.DB.Model(&models.Technician{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	var m models.Technician
	_ = h.deps.DB.First(&m, id).Error
	OK(c, m)
}
