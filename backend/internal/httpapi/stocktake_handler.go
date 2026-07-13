package httpapi

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vip-system/internal/models"
)

// StocktakeHandler 盘点单
type StocktakeHandler struct {
	deps Dependencies
}

func NewStocktakeHandler(deps Dependencies) *StocktakeHandler {
	return &StocktakeHandler{deps: deps}
}

// List
// GET /api/v1/inventory/stocktakes?date=2026-04-20
func (h *StocktakeHandler) List(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	q := h.deps.DB.Model(&models.Stocktake{})
	if dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("occurred_at >= ? AND occurred_at < ?", start, end)
		}
	}
	var rows []models.Stocktake
	if err := q.Order("occurred_at DESC, id DESC").Limit(200).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

type stocktakeCreateItem struct {
	ItemID     uint64 `json:"item_id"`
	CountedQty int64  `json:"counted_qty"`
	Reason     string `json:"reason"`
}

type stocktakeCreateReq struct {
	OccurredAt string                `json:"occurred_at"` // RFC3339
	Note       string                `json:"note"`
	Items      []stocktakeCreateItem `json:"items"`
}

// Create
// POST /api/v1/inventory/stocktakes
func (h *StocktakeHandler) Create(c *gin.Context) {
	var req stocktakeCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if len(req.Items) == 0 {
		Fail(c, CodeBadRequest, "items 不能为空")
		return
	}
	occurredAt := time.Now()
	if strings.TrimSpace(req.OccurredAt) != "" {
		t, err := time.Parse(time.RFC3339, strings.TrimSpace(req.OccurredAt))
		if err != nil {
			Fail(c, CodeBadRequest, "occurred_at 格式错误，应为 RFC3339")
			return
		}
		occurredAt = t
	}
	note := strings.TrimSpace(req.Note)

	var created models.Stocktake
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		created = models.Stocktake{
			OccurredAt: occurredAt,
			Status:     "draft",
			Note:       note,
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		for _, it := range req.Items {
			if it.ItemID == 0 {
				return &apiError{msg: "item_id 不能为空"}
			}
			var item models.InventoryItem
			if err := tx.First(&item, it.ItemID).Error; err != nil {
				return &apiError{msg: "存在无效物品"}
			}
			systemQty := item.StockQty
			counted := it.CountedQty
			diff := counted - systemQty
			row := models.StocktakeItem{
				StocktakeID: created.ID,
				ItemID:      it.ItemID,
				SystemQty:   systemQty,
				CountedQty:  counted,
				DiffQty:     diff,
				Reason:      strings.TrimSpace(it.Reason),
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, created)
}

// Get
// GET /api/v1/inventory/stocktakes/:id
func (h *StocktakeHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var st models.Stocktake
	if err := h.deps.DB.First(&st, id).Error; err != nil {
		Fail(c, CodeBadRequest, "盘点单不存在")
		return
	}
	var items []models.StocktakeItem
	_ = h.deps.DB.Where("stocktake_id = ?", id).Order("id ASC").Find(&items).Error

	// 附上物品信息（名称/单位）
	itemIDs := make([]uint64, 0, len(items))
	for _, it := range items {
		itemIDs = append(itemIDs, it.ItemID)
	}
	var invItems []models.InventoryItem
	if len(itemIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", itemIDs).Find(&invItems).Error
	}
	m := map[uint64]models.InventoryItem{}
	for _, it := range invItems {
		m[it.ID] = it
	}

	OK(c, gin.H{"stocktake": st, "items": items, "inventory_items": m})
}

// Apply 应用盘点：写入库存变更流水并更新库存数量
// POST /api/v1/inventory/stocktakes/:id/apply
func (h *StocktakeHandler) Apply(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	now := time.Now()
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var st models.Stocktake
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&st, id).Error; err != nil {
			return err
		}
		if st.Status == "applied" {
			return &apiError{msg: "盘点单已应用"}
		}
		var items []models.StocktakeItem
		if err := tx.Where("stocktake_id = ?", st.ID).Order("id ASC").Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return &apiError{msg: "盘点单明细为空"}
		}

		for _, it := range items {
			if it.DiffQty == 0 {
				continue
			}
			var inv models.InventoryItem
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inv, it.ItemID).Error; err != nil {
				return err
			}
			before := inv.StockQty
			after := it.CountedQty
			// 更新库存为盘点值
			if err := tx.Model(&models.InventoryItem{}).Where("id = ?", inv.ID).Update("stock_qty", after).Error; err != nil {
				return err
			}
			mvType := models.InventoryMovementTypeAdjust
			if it.DiffQty > 0 {
				mvType = models.InventoryMovementTypeIn
			} else if it.DiffQty < 0 {
				mvType = models.InventoryMovementTypeOut
			}
			note := fmt.Sprintf("盘点单#%d %s", st.ID, strings.TrimSpace(it.Reason))
			mv := models.InventoryMovement{
				ItemID:     inv.ID,
				Type:       mvType,
				Reason:     models.InventoryMovementReasonAdjust,
				QtyDelta:   it.DiffQty,
				BeforeQty:  before,
				AfterQty:   after,
				OccurredAt: st.OccurredAt,
				Note:       note,
			}
			if err := tx.Create(&mv).Error; err != nil {
				return err
			}
		}

		return tx.Model(&models.Stocktake{}).Where("id = ?", st.ID).Updates(map[string]any{
			"status":     "applied",
			"applied_at": &now,
		}).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "应用失败")
		return
	}
	OK(c, gin.H{"ok": true})
}
