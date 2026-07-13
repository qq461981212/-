package httpapi

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vip-system/internal/models"
)

// InventoryHandler 库存/耗材管理
type InventoryHandler struct {
	deps Dependencies
}

func NewInventoryHandler(deps Dependencies) *InventoryHandler {
	return &InventoryHandler{deps: deps}
}

// ---------- 物品 CRUD ----------

type inventoryItemCreateReq struct {
	Type           models.InventoryItemType `json:"type"` // product/material
	Name           string                   `json:"name"`
	Category       string                   `json:"category"`
	Unit           string                   `json:"unit"`
	Barcode        string                   `json:"barcode"`
	CostCents      int64                    `json:"cost_cents"`
	SalePriceCents int64                    `json:"sale_price_cents"`
	WarnStockQty   int64                    `json:"warn_stock_qty"`
	StockQty       int64                    `json:"stock_qty"` // 允许录入初始库存
}

type inventoryItemUpdateReq struct {
	Name           *string `json:"name"`
	Category       *string `json:"category"`
	Unit           *string `json:"unit"`
	Barcode        *string `json:"barcode"`
	CostCents      *int64  `json:"cost_cents"`
	SalePriceCents *int64  `json:"sale_price_cents"`
	WarnStockQty   *int64  `json:"warn_stock_qty"`
	IsActive       *bool   `json:"is_active"`
}

// ListItems 物品列表
// GET /api/v1/inventory/items?type=material&keyword=xx
func (h *InventoryHandler) ListItems(c *gin.Context) {
	t := strings.TrimSpace(c.Query("type"))
	keyword := strings.TrimSpace(c.Query("keyword"))

	q := h.deps.DB.Model(&models.InventoryItem{})
	if t != "" {
		q = q.Where("type = ?", t)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR barcode LIKE ?", like, like)
	}

	var rows []models.InventoryItem
	if err := q.Order("id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

// CreateItem 新增物品（可带初始库存，会生成一条 adjust 流水）
func (h *InventoryHandler) CreateItem(c *gin.Context) {
	var req inventoryItemCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.Type != models.InventoryItemTypeProduct && req.Type != models.InventoryItemTypeMaterial {
		Fail(c, CodeBadRequest, "type 必须为 product/material")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	if strings.TrimSpace(req.Unit) == "" {
		req.Unit = "件"
	}

	now := time.Now()
	var created models.InventoryItem
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		created = models.InventoryItem{
			Type:           req.Type,
			Name:           strings.TrimSpace(req.Name),
			Category:       strings.TrimSpace(req.Category),
			Unit:           strings.TrimSpace(req.Unit),
			Barcode:        strings.TrimSpace(req.Barcode),
			CostCents:      req.CostCents,
			SalePriceCents: req.SalePriceCents,
			StockQty:       0,
			WarnStockQty:   req.WarnStockQty,
			IsActive:       true,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}

		// 初始库存：用 adjust 记录
		if req.StockQty != 0 {
			before := int64(0)
			after := req.StockQty
			if after < 0 {
				after = 0
			}
			if err := tx.Model(&models.InventoryItem{}).Where("id = ?", created.ID).
				Update("stock_qty", after).Error; err != nil {
				return err
			}
			mv := models.InventoryMovement{
				ItemID:     created.ID,
				Type:       models.InventoryMovementTypeAdjust,
				Reason:     models.InventoryMovementReasonAdjust,
				QtyDelta:   after - before,
				BeforeQty:  before,
				AfterQty:   after,
				OccurredAt: now,
				Note:       "初始化库存",
			}
			if err := tx.Create(&mv).Error; err != nil {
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

func (h *InventoryHandler) GetItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var m models.InventoryItem
	if err := h.deps.DB.First(&m, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "物品不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, m)
}

func (h *InventoryHandler) UpdateItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req inventoryItemUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Category != nil {
		updates["category"] = strings.TrimSpace(*req.Category)
	}
	if req.Unit != nil {
		updates["unit"] = strings.TrimSpace(*req.Unit)
	}
	if req.Barcode != nil {
		updates["barcode"] = strings.TrimSpace(*req.Barcode)
	}
	if req.CostCents != nil {
		updates["cost_cents"] = *req.CostCents
	}
	if req.SalePriceCents != nil {
		updates["sale_price_cents"] = *req.SalePriceCents
	}
	if req.WarnStockQty != nil {
		updates["warn_stock_qty"] = *req.WarnStockQty
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		Fail(c, CodeBadRequest, "没有可更新字段")
		return
	}
	if err := h.deps.DB.Model(&models.InventoryItem{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "更新失败")
		return
	}
	var m models.InventoryItem
	_ = h.deps.DB.First(&m, id).Error
	OK(c, m)
}

// ---------- 流水 ----------

// ListMovements 流水列表
// GET /api/v1/inventory/movements?item_id=1&date=2026-04-20
func (h *InventoryHandler) ListMovements(c *gin.Context) {
	itemIDStr := strings.TrimSpace(c.Query("item_id"))
	dateStr := strings.TrimSpace(c.Query("date"))

	q := h.deps.DB.Model(&models.InventoryMovement{})
	if itemIDStr != "" {
		itemID, _ := strconv.ParseUint(itemIDStr, 10, 64)
		if itemID > 0 {
			q = q.Where("item_id = ?", itemID)
		}
	}
	if dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("occurred_at >= ? AND occurred_at < ?", start, end)
		}
	}

	var rows []models.InventoryMovement
	if err := q.Order("occurred_at DESC, id DESC").Limit(500).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type movementCreateReq struct {
	ItemID     uint64                         `json:"item_id"`
	Type       models.InventoryMovementType   `json:"type"`        // in/out/adjust
	Reason     models.InventoryMovementReason `json:"reason"`      // purchase/consume/adjust/...
	QtyDelta   int64                          `json:"qty_delta"`   // 入库为正，出库为负
	OccurredAt string                         `json:"occurred_at"` // RFC3339
	Note       string                         `json:"note"`
}

// CreateMovement 新增库存流水（并更新库存）
func (h *InventoryHandler) CreateMovement(c *gin.Context) {
	var req movementCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.ItemID == 0 {
		Fail(c, CodeBadRequest, "item_id 不能为空")
		return
	}
	if req.QtyDelta == 0 {
		Fail(c, CodeBadRequest, "qty_delta 不能为 0")
		return
	}
	occurredAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.OccurredAt))
	if err != nil {
		Fail(c, CodeBadRequest, "occurred_at 格式错误，应为 RFC3339")
		return
	}

	// 约束：type 与 qty_delta 方向一致
	if req.Type == models.InventoryMovementTypeIn && req.QtyDelta < 0 {
		Fail(c, CodeBadRequest, "入库 qty_delta 必须为正数")
		return
	}
	if req.Type == models.InventoryMovementTypeOut && req.QtyDelta > 0 {
		Fail(c, CodeBadRequest, "出库 qty_delta 必须为负数")
		return
	}

	var created models.InventoryMovement
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var item models.InventoryItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, req.ItemID).Error; err != nil {
			return err
		}

		before := item.StockQty
		after := before + req.QtyDelta
		if after < 0 {
			// 库存不足
			return &apiError{msg: "库存不足"}
		}

		if err := tx.Model(&models.InventoryItem{}).Where("id = ?", item.ID).Update("stock_qty", after).Error; err != nil {
			return err
		}

		created = models.InventoryMovement{
			ItemID:     item.ID,
			Type:       req.Type,
			Reason:     req.Reason,
			QtyDelta:   req.QtyDelta,
			BeforeQty:  before,
			AfterQty:   after,
			OccurredAt: occurredAt,
			Note:       strings.TrimSpace(req.Note),
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if strings.Contains(err.Error(), "库存不足") {
			Fail(c, CodeBadRequest, "库存不足")
			return
		}
		Fail(c, CodeInternal, "操作失败")
		return
	}
	// 业务级审计：库存调整/出入库（记录前后库存与流水）
	WriteAuditLog(h.deps.DB, h.deps.Logger, c,
		"inventory_movement",
		"inventory_item",
		req.ItemID,
		map[string]any{"stock_qty": created.BeforeQty},
		map[string]any{"stock_qty": created.AfterQty, "movement": created},
		strings.TrimSpace(req.Note),
	)
	OK(c, created)
}

// ---------- 服务项目耗材配置 ----------

// GetServiceItemMaterials 获取服务项目耗材配置
// GET /api/v1/inventory/service_item_materials?service_item_id=1
func (h *InventoryHandler) GetServiceItemMaterials(c *gin.Context) {
	serviceItemIDStr := strings.TrimSpace(c.Query("service_item_id"))
	serviceItemID, _ := strconv.ParseUint(serviceItemIDStr, 10, 64)
	if serviceItemID == 0 {
		Fail(c, CodeBadRequest, "service_item_id 参数错误")
		return
	}

	var rows []models.ServiceItemMaterial
	if err := h.deps.DB.Where("service_item_id = ?", serviceItemID).
		Order("id ASC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

type serviceItemMaterialReq struct {
	InventoryItemID uint64 `json:"inventory_item_id"`
	Qty             int64  `json:"qty"`
}

// SetServiceItemMaterials 设置服务项目耗材配置（覆盖式）
// PUT /api/v1/inventory/service_item_materials/:service_item_id
func (h *InventoryHandler) SetServiceItemMaterials(c *gin.Context) {
	serviceItemID, err := strconv.ParseUint(c.Param("service_item_id"), 10, 64)
	if err != nil || serviceItemID == 0 {
		Fail(c, CodeBadRequest, "service_item_id 参数错误")
		return
	}

	var req []serviceItemMaterialReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}

	// 覆盖式写入，简单可靠
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("service_item_id = ?", serviceItemID).Delete(&models.ServiceItemMaterial{}).Error; err != nil {
			return err
		}
		for _, r := range req {
			if r.InventoryItemID == 0 {
				continue
			}
			qty := r.Qty
			if qty <= 0 {
				qty = 1
			}
			row := models.ServiceItemMaterial{
				ServiceItemID:   serviceItemID,
				InventoryItemID: r.InventoryItemID,
				Qty:             qty,
			}
			if err := tx.Create(&row).Error; err != nil {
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
