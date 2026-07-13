package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"vip-system/internal/models"
)

// PurchaseHandler 供应商/采购单
type PurchaseHandler struct {
	deps Dependencies
}

func NewPurchaseHandler(deps Dependencies) *PurchaseHandler {
	return &PurchaseHandler{deps: deps}
}

// ----------- 供应商 -----------

type supplierCreateReq struct {
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
	Note    string `json:"note"`
}

func (h *PurchaseHandler) ListSuppliers(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	q := h.deps.DB.Model(&models.InventorySupplier{})
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR phone LIKE ? OR contact LIKE ?", like, like, like)
	}
	var rows []models.InventorySupplier
	if err := q.Order("is_active DESC, id DESC").Limit(500).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, gin.H{"list": rows})
}

func (h *PurchaseHandler) CreateSupplier(c *gin.Context) {
	var req supplierCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "名称不能为空")
		return
	}
	row := models.InventorySupplier{
		Name:     strings.TrimSpace(req.Name),
		Contact:  strings.TrimSpace(req.Contact),
		Phone:    strings.TrimSpace(req.Phone),
		Address:  strings.TrimSpace(req.Address),
		Note:     strings.TrimSpace(req.Note),
		IsActive: true,
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, row)
}

type supplierUpdateReq struct {
	Name     *string `json:"name"`
	Contact  *string `json:"contact"`
	Phone    *string `json:"phone"`
	Address  *string `json:"address"`
	Note     *string `json:"note"`
	IsActive *bool   `json:"is_active"`
}

func (h *PurchaseHandler) UpdateSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req supplierUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Contact != nil {
		updates["contact"] = strings.TrimSpace(*req.Contact)
	}
	if req.Phone != nil {
		updates["phone"] = strings.TrimSpace(*req.Phone)
	}
	if req.Address != nil {
		updates["address"] = strings.TrimSpace(*req.Address)
	}
	if req.Note != nil {
		updates["note"] = strings.TrimSpace(*req.Note)
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if len(updates) == 0 {
		OK(c, gin.H{"ok": true})
		return
	}
	if err := h.deps.DB.Model(&models.InventorySupplier{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		Fail(c, CodeInternal, "保存失败")
		return
	}
	var s models.InventorySupplier
	_ = h.deps.DB.First(&s, id).Error
	OK(c, s)
}

// ----------- 采购单 -----------

type purchaseItemReq struct {
	InventoryItemID uint64 `json:"inventory_item_id"`
	Quantity        int64  `json:"quantity"`
	UnitCostCents   int64  `json:"unit_cost_cents"`
}

type purchaseCreateReq struct {
	SupplierID *uint64           `json:"supplier_id"`
	OccurredAt string            `json:"occurred_at"` // RFC3339，留空=now
	Note       string            `json:"note"`
	Items      []purchaseItemReq `json:"items"`
}

func (h *PurchaseHandler) CreatePurchase(c *gin.Context) {
	var req purchaseCreateReq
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

	itemIDs := make([]uint64, 0, len(req.Items))
	for _, it := range req.Items {
		if it.InventoryItemID > 0 {
			itemIDs = append(itemIDs, it.InventoryItemID)
		}
	}
	var invItems []models.InventoryItem
	if err := h.deps.DB.Where("id IN ?", itemIDs).Find(&invItems).Error; err != nil {
		Fail(c, CodeInternal, "读取物品失败")
		return
	}
	invMap := map[uint64]models.InventoryItem{}
	for _, it := range invItems {
		invMap[it.ID] = it
	}

	total := int64(0)
	itemsToCreate := make([]models.PurchaseOrderItem, 0, len(req.Items))
	for _, it := range req.Items {
		if it.InventoryItemID == 0 {
			continue
		}
		if _, ok := invMap[it.InventoryItemID]; !ok {
			Fail(c, CodeBadRequest, "存在无效的物品")
			return
		}
		qty := it.Quantity
		if qty <= 0 {
			qty = 1
		}
		unit := it.UnitCostCents
		if unit < 0 {
			unit = 0
		}
		sub := unit * qty
		total += sub
		itemsToCreate = append(itemsToCreate, models.PurchaseOrderItem{
			InventoryItemID: it.InventoryItemID,
			Quantity:        qty,
			UnitCostCents:   unit,
			SubtotalCents:   sub,
		})
	}
	if len(itemsToCreate) == 0 {
		Fail(c, CodeBadRequest, "items 不能为空")
		return
	}

	var created models.PurchaseOrder
	err := h.deps.DB.Transaction(func(tx *gorm.DB) error {
		created = models.PurchaseOrder{
			SupplierID:     req.SupplierID,
			Status:         models.PurchaseOrderStatusDraft,
			OccurredAt:     occurredAt,
			TotalCostCents: total,
			Note:           strings.TrimSpace(req.Note),
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}
		for i := range itemsToCreate {
			itemsToCreate[i].PurchaseOrderID = created.ID
			if err := tx.Create(&itemsToCreate[i]).Error; err != nil {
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

func (h *PurchaseHandler) ListPurchases(c *gin.Context) {
	status := strings.TrimSpace(c.Query("status"))
	dateStr := strings.TrimSpace(c.Query("date")) // YYYY-MM-DD
	q := h.deps.DB.Model(&models.PurchaseOrder{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("occurred_at >= ? AND occurred_at < ?", start, end)
		}
	}
	var rows []models.PurchaseOrder
	if err := q.Order("id DESC").Limit(500).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	// supplier map
	sids := make([]uint64, 0)
	for _, r := range rows {
		if r.SupplierID != nil && *r.SupplierID > 0 {
			sids = append(sids, *r.SupplierID)
		}
	}
	var sups []models.InventorySupplier
	if len(sids) > 0 {
		_ = h.deps.DB.Where("id IN ?", sids).Find(&sups).Error
	}
	smap := map[uint64]models.InventorySupplier{}
	for _, s := range sups {
		smap[s.ID] = s
	}

	out := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		sn := ""
		if r.SupplierID != nil {
			sn = smap[*r.SupplierID].Name
		}
		out = append(out, gin.H{
			"id":               r.ID,
			"status":           r.Status,
			"occurred_at":      r.OccurredAt,
			"supplier_id":      r.SupplierID,
			"supplier_name":    sn,
			"total_cost_cents": r.TotalCostCents,
			"note":             r.Note,
			"created_at":       r.CreatedAt,
		})
	}
	OK(c, gin.H{"list": out})
}

// ExportPurchasesCSV 导出采购单（已入库）CSV
// GET /api/v1/inventory/purchases/export.csv?date=2026-04-20
func (h *PurchaseHandler) ExportPurchasesCSV(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	var rows []models.PurchaseOrder
	if err := h.deps.DB.Where("status = ? AND occurred_at >= ? AND occurred_at < ?", models.PurchaseOrderStatusReceived, dayStart, dayEnd).
		Order("id DESC").Limit(5000).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "导出失败")
		return
	}

	sids := make([]uint64, 0)
	for _, r := range rows {
		if r.SupplierID != nil && *r.SupplierID > 0 {
			sids = append(sids, *r.SupplierID)
		}
	}
	var sups []models.InventorySupplier
	if len(sids) > 0 {
		_ = h.deps.DB.Where("id IN ?", sids).Find(&sups).Error
	}
	smap := map[uint64]models.InventorySupplier{}
	for _, s := range sups {
		smap[s.ID] = s
	}

	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"采购单ID", "状态", "时间", "供应商", "金额(元)", "备注"})
	for _, r := range rows {
		sn := ""
		if r.SupplierID != nil {
			sn = smap[*r.SupplierID].Name
		}
		_ = w.Write([]string{
			fmt.Sprintf("%d", r.ID),
			string(r.Status),
			r.OccurredAt.Format("2006-01-02 15:04:05"),
			sn,
			fmt.Sprintf("%.2f", float64(r.TotalCostCents)/100.0),
			r.Note,
		})
	}
	w.Flush()

	filename := fmt.Sprintf("采购_%s.csv", dayStart.Format("2006-01-02"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(200, "text/csv; charset=utf-8", buf.Bytes())
}

func (h *PurchaseHandler) GetPurchase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var po models.PurchaseOrder
	if err := h.deps.DB.First(&po, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "采购单不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}
	var items []models.PurchaseOrderItem
	_ = h.deps.DB.Where("purchase_order_id = ?", po.ID).Order("id ASC").Find(&items).Error

	var sup models.InventorySupplier
	if po.SupplierID != nil && *po.SupplierID > 0 {
		_ = h.deps.DB.First(&sup, *po.SupplierID).Error
	}
	invIDs := make([]uint64, 0, len(items))
	for _, it := range items {
		invIDs = append(invIDs, it.InventoryItemID)
	}
	var invs []models.InventoryItem
	if len(invIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", invIDs).Find(&invs).Error
	}
	OK(c, gin.H{"purchase": po, "items": items, "supplier": sup, "inventory_items": invs})
}

// ReceivePurchase 采购入库（将库存加上，并生成 purchase 流水）
// POST /api/v1/inventory/purchases/:id/receive
func (h *PurchaseHandler) ReceivePurchase(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var before models.PurchaseOrder
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var po models.PurchaseOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&po, id).Error; err != nil {
			return err
		}
		before = po
		if po.Status != models.PurchaseOrderStatusDraft {
			return &apiError{msg: "仅支持对草稿采购单入库"}
		}
		var items []models.PurchaseOrderItem
		if err := tx.Where("purchase_order_id = ?", po.ID).Order("id ASC").Find(&items).Error; err != nil {
			return err
		}
		if len(items) == 0 {
			return &apiError{msg: "采购单明细为空"}
		}
		for _, it := range items {
			if it.InventoryItemID == 0 || it.Quantity <= 0 {
				continue
			}
			var inv models.InventoryItem
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inv, it.InventoryItemID).Error; err != nil {
				return err
			}
			before := inv.StockQty
			after := before + it.Quantity
			if err := tx.Model(&models.InventoryItem{}).Where("id = ?", inv.ID).Update("stock_qty", after).Error; err != nil {
				return err
			}
			mv := models.InventoryMovement{
				ItemID:            inv.ID,
				Type:              models.InventoryMovementTypeIn,
				Reason:            models.InventoryMovementReasonPurchase,
				QtyDelta:          it.Quantity,
				BeforeQty:         before,
				AfterQty:          after,
				OccurredAt:        po.OccurredAt,
				RelatedPurchaseID: &po.ID,
				Note:              "采购入库",
			}
			if err := tx.Create(&mv).Error; err != nil {
				return err
			}
		}
		return tx.Model(&models.PurchaseOrder{}).Where("id = ?", po.ID).
			Update("status", models.PurchaseOrderStatusReceived).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "入库失败")
		return
	}
	// 业务级审计：采购入库（记录采购单前后状态）
	var after models.PurchaseOrder
	_ = h.deps.DB.First(&after, id).Error
	WriteAuditLog(h.deps.DB, h.deps.Logger, c,
		"purchase_receive",
		"purchase_order",
		id,
		before,
		after,
		"确认入库",
	)
	OK(c, gin.H{"ok": true})
}
