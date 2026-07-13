package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// RBACHandler 权限与角色管理
type RBACHandler struct {
	deps Dependencies
}

func NewRBACHandler(deps Dependencies) *RBACHandler {
	return &RBACHandler{deps: deps}
}

// Permissions 列出所有权限点
func (h *RBACHandler) Permissions(c *gin.Context) {
	var rows []models.Permission
	if err := h.deps.DB.Order("`group` ASC, id ASC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

// Roles 列出所有角色
func (h *RBACHandler) Roles(c *gin.Context) {
	var rows []models.Role
	if err := h.deps.DB.Order("id ASC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type roleCreateReq struct {
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	var req roleCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Code) == "" {
		Fail(c, CodeBadRequest, "name/code 不能为空")
		return
	}
	m := models.Role{Name: strings.TrimSpace(req.Name), Code: strings.TrimSpace(req.Code), Description: strings.TrimSpace(req.Description)}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeBadRequest, "创建失败")
		return
	}
	OK(c, m)
}

// GetRolePermissions 获取角色权限
func (h *RBACHandler) GetRolePermissions(c *gin.Context) {
	roleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || roleID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var rows []models.RolePermission
	if err := h.deps.DB.Where("role_id = ?", roleID).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	codes := make([]string, 0, len(rows))
	for _, r := range rows {
		codes = append(codes, r.PermissionCode)
	}
	OK(c, codes)
}

// SetRolePermissions 设置角色权限（覆盖式）
func (h *RBACHandler) SetRolePermissions(c *gin.Context) {
	roleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || roleID == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req []string
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	// 覆盖式写入
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}
		for _, code := range req {
			code = strings.TrimSpace(code)
			if code == "" {
				continue
			}
			if err := tx.Create(&models.RolePermission{RoleID: roleID, PermissionCode: code}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Users 列出用户（用于分配角色）
func (h *RBACHandler) Users(c *gin.Context) {
	var rows []models.User
	if err := h.deps.DB.Order("id ASC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type userRoleUpdateReq struct {
	RoleID uint64 `json:"role_id"`
}

func (h *RBACHandler) UpdateUserRole(c *gin.Context) {
	uid, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || uid == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req userRoleUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.RoleID == 0 {
		Fail(c, CodeBadRequest, "role_id 不能为空")
		return
	}
	if err := h.deps.DB.Model(&models.User{}).Where("id = ?", uid).Update("role_id", req.RoleID).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
