package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// CustomerTagHandler 客户标签管理
type CustomerTagHandler struct {
	deps Dependencies
}

func NewCustomerTagHandler(deps Dependencies) *CustomerTagHandler {
	return &CustomerTagHandler{deps: deps}
}

// List
// GET /api/v1/customer_tags?keyword=xxx
func (h *CustomerTagHandler) List(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	q := h.deps.DB.Model(&models.CustomerTag{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ?", like)
	}
	var rows []models.CustomerTag
	if err := q.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type tagUpsertReq struct {
	Name string `json:"name"`
}

// Create
// POST /api/v1/customer_tags
func (h *CustomerTagHandler) Create(c *gin.Context) {
	var req tagUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	row := models.CustomerTag{Name: name}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeBadRequest, "创建失败（可能已存在）")
		return
	}
	OK(c, row)
}

// Update
// PUT /api/v1/customer_tags/:id
func (h *CustomerTagHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req tagUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		Fail(c, CodeBadRequest, "name 不能为空")
		return
	}
	if err := h.deps.DB.Model(&models.CustomerTag{}).Where("id = ?", id).Update("name", name).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Delete
// DELETE /api/v1/customer_tags/:id
func (h *CustomerTagHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("tag_id = ?", id).Delete(&models.MemberTagRelation{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&models.CustomerTag{}).Error
	})
	if err != nil {
		Fail(c, CodeInternal, "删除失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
