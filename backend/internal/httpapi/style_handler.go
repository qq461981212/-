package httpapi

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// StyleHandler 款式库/作品集
type StyleHandler struct {
	deps Dependencies
}

func NewStyleHandler(deps Dependencies) *StyleHandler {
	return &StyleHandler{deps: deps}
}

// -------- 分类 --------

type styleCategoryCreateReq struct {
	Name string `json:"name"`
	Sort int32  `json:"sort"`
}

func (h *StyleHandler) ListCategories(c *gin.Context) {
	var rows []models.StyleCategory
	if err := h.deps.DB.Order("sort DESC, id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

func (h *StyleHandler) CreateCategory(c *gin.Context) {
	var req styleCategoryCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "分类名称不能为空")
		return
	}
	m := models.StyleCategory{Name: strings.TrimSpace(req.Name), Sort: req.Sort, IsActive: true}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, m)
}

// -------- 款式 --------

type styleCreateReq struct {
	CategoryID      uint64   `json:"category_id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	MinPriceCents   int64    `json:"min_price_cents"`
	MaxPriceCents   int64    `json:"max_price_cents"`
	DurationMinutes int32    `json:"duration_minutes"`
	ServiceItemID   *uint64  `json:"service_item_id"`
	Images          []string `json:"images"` // URL 列表
	Tags            []string `json:"tags"`   // 标签名称列表
}

type styleUpdateReq struct {
	CategoryID      *uint64  `json:"category_id"`
	Name            *string  `json:"name"`
	Description     *string  `json:"description"`
	MinPriceCents   *int64   `json:"min_price_cents"`
	MaxPriceCents   *int64   `json:"max_price_cents"`
	DurationMinutes *int32   `json:"duration_minutes"`
	ServiceItemID   *uint64  `json:"service_item_id"`
	IsActive        *bool    `json:"is_active"`
	Images          []string `json:"images"` // 覆盖式
	Tags            []string `json:"tags"`   // 覆盖式
}

// List 款式列表
// GET /api/v1/styles?category_id=1&keyword=xx
func (h *StyleHandler) List(c *gin.Context) {
	categoryIDStr := strings.TrimSpace(c.Query("category_id"))
	keyword := strings.TrimSpace(c.Query("keyword"))

	q := h.deps.DB.Model(&models.Style{})
	if categoryIDStr != "" {
		cid, _ := strconv.ParseUint(categoryIDStr, 10, 64)
		if cid > 0 {
			q = q.Where("category_id = ?", cid)
		}
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ?", like)
	}

	var rows []models.Style
	if err := q.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

// Get 款式详情（含图片与标签）
func (h *StyleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var st models.Style
	if err := h.deps.DB.First(&st, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "款式不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var imgs []models.StyleImage
	_ = h.deps.DB.Where("style_id = ?", st.ID).Order("sort ASC, id ASC").Find(&imgs).Error

	// 标签
	var rels []models.StyleTagRelation
	_ = h.deps.DB.Where("style_id = ?", st.ID).Find(&rels).Error
	tagIDs := make([]uint64, 0, len(rels))
	for _, r := range rels {
		tagIDs = append(tagIDs, r.TagID)
	}
	var tags []models.StyleTag
	if len(tagIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", tagIDs).Find(&tags).Error
	}

	OK(c, gin.H{"style": st, "images": imgs, "tags": tags})
}

// Create 创建款式（图片/标签覆盖式写入）
func (h *StyleHandler) Create(c *gin.Context) {
	var req styleCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.CategoryID == 0 {
		Fail(c, CodeBadRequest, "分类不能为空")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	if req.DurationMinutes <= 0 {
		req.DurationMinutes = 60
	}

	var created models.Style
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		created = models.Style{
			CategoryID:      req.CategoryID,
			Name:            strings.TrimSpace(req.Name),
			Description:     strings.TrimSpace(req.Description),
			MinPriceCents:   req.MinPriceCents,
			MaxPriceCents:   req.MaxPriceCents,
			DurationMinutes: req.DurationMinutes,
			ServiceItemID:   req.ServiceItemID,
			IsActive:        true,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}

		if err := h.replaceStyleImages(tx, created.ID, req.Images); err != nil {
			return err
		}
		if err := h.replaceStyleTags(tx, created.ID, req.Tags); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, created)
}

// Update 更新款式（图片/标签覆盖式写入）
func (h *StyleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}

	var req styleUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	updates := map[string]any{}
	if req.CategoryID != nil && *req.CategoryID > 0 {
		updates["category_id"] = *req.CategoryID
	}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		updates["description"] = strings.TrimSpace(*req.Description)
	}
	if req.MinPriceCents != nil {
		updates["min_price_cents"] = *req.MinPriceCents
	}
	if req.MaxPriceCents != nil {
		updates["max_price_cents"] = *req.MaxPriceCents
	}
	if req.DurationMinutes != nil && *req.DurationMinutes > 0 {
		updates["duration_minutes"] = *req.DurationMinutes
	}
	if req.ServiceItemID != nil {
		updates["service_item_id"] = req.ServiceItemID
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&models.Style{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
		}
		if req.Images != nil {
			if err := h.replaceStyleImages(tx, id, req.Images); err != nil {
				return err
			}
		}
		if req.Tags != nil {
			if err := h.replaceStyleTags(tx, id, req.Tags); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}

	var st models.Style
	_ = h.deps.DB.First(&st, id).Error
	OK(c, st)
}

// ---- helpers ----

func (h *StyleHandler) replaceStyleImages(tx *gorm.DB, styleID uint64, urls []string) error {
	if err := tx.Where("style_id = ?", styleID).Delete(&models.StyleImage{}).Error; err != nil {
		return err
	}
	for i, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		row := models.StyleImage{StyleID: styleID, URL: u, Sort: int32(1000 - i)}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

func (h *StyleHandler) replaceStyleTags(tx *gorm.DB, styleID uint64, names []string) error {
	// 清空关联
	if err := tx.Where("style_id = ?", styleID).Delete(&models.StyleTagRelation{}).Error; err != nil {
		return err
	}

	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}

		// upsert tag
		var tag models.StyleTag
		if err := tx.Where("name = ?", n).First(&tag).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				tag = models.StyleTag{Name: n}
				if err := tx.Create(&tag).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}

		rel := models.StyleTagRelation{StyleID: styleID, TagID: tag.ID}
		if err := tx.Create(&rel).Error; err != nil {
			return err
		}
	}
	return nil
}
