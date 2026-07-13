package httpapi

import (
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vip-system/internal/models"
)

// InventoryAnalysisHandler 库存分析
type InventoryAnalysisHandler struct {
	deps Dependencies
}

func NewInventoryAnalysisHandler(deps Dependencies) *InventoryAnalysisHandler {
	return &InventoryAnalysisHandler{deps: deps}
}

// Overview 库存分析概览（按日期范围统计出入库/消耗/售卖）
// GET /api/v1/inventory/analysis/overview?start=2026-04-01&end=2026-04-30
func (h *InventoryAnalysisHandler) Overview(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" {
		startStr = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	}
	if endStr == "" {
		endStr = time.Now().Format("2006-01-02")
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 格式错误，应为 YYYY-MM-DD")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 格式错误，应为 YYYY-MM-DD")
		return
	}
	end := endDay.Add(24 * time.Hour)

	// 库存快照：价值/低库存
	var items []models.InventoryItem
	if err := h.deps.DB.Where("is_active = 1").Find(&items).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	totalValue := int64(0)
	low := make([]gin.H, 0)
	for _, it := range items {
		totalValue += it.CostCents * it.StockQty
		if it.WarnStockQty > 0 && it.StockQty <= it.WarnStockQty {
			low = append(low, gin.H{
				"id":             it.ID,
				"type":           it.Type,
				"name":           it.Name,
				"category":       it.Category,
				"unit":           it.Unit,
				"stock_qty":      it.StockQty,
				"warn_stock_qty": it.WarnStockQty,
				"cost_cents":     it.CostCents,
			})
		}
	}

	// 期间统计：purchase / consume / sale
	type mvRow struct {
		ItemID uint64
		Qty    int64
	}
	var purchaseRows []mvRow
	_ = h.deps.DB.Table("inventory_movements").
		Select("item_id, COALESCE(SUM(qty_delta),0) AS qty").
		Where("reason = ? AND occurred_at >= ? AND occurred_at < ?", models.InventoryMovementReasonPurchase, start, end).
		Group("item_id").Find(&purchaseRows).Error

	var consumeRows []mvRow
	_ = h.deps.DB.Table("inventory_movements").
		Select("item_id, COALESCE(SUM(qty_delta),0) AS qty").
		Where("reason = ? AND occurred_at >= ? AND occurred_at < ?", models.InventoryMovementReasonConsume, start, end).
		Group("item_id").Find(&consumeRows).Error

	var saleRows []mvRow
	_ = h.deps.DB.Table("inventory_movements").
		Select("item_id, COALESCE(SUM(qty_delta),0) AS qty").
		Where("reason = ? AND occurred_at >= ? AND occurred_at < ?", models.InventoryMovementReasonSale, start, end).
		Group("item_id").Find(&saleRows).Error

	imap := map[uint64]models.InventoryItem{}
	for _, it := range items {
		imap[it.ID] = it
	}

	topConsume := make([]gin.H, 0)
	for _, r := range consumeRows {
		if r.Qty == 0 {
			continue
		}
		it := imap[r.ItemID]
		q := -r.Qty // consume 出库为负
		if q < 0 {
			q = 0
		}
		topConsume = append(topConsume, gin.H{
			"item_id": r.ItemID, "name": it.Name, "type": it.Type, "qty": q, "cost_cents": it.CostCents,
			"amount_cents": it.CostCents * q,
		})
	}
	// 简单排序（前端也可排）
	sort.Slice(topConsume, func(i, j int) bool {
		return topConsume[i]["amount_cents"].(int64) > topConsume[j]["amount_cents"].(int64)
	})
	if len(topConsume) > 20 {
		topConsume = topConsume[:20]
	}

	topSale := make([]gin.H, 0)
	for _, r := range saleRows {
		if r.Qty == 0 {
			continue
		}
		it := imap[r.ItemID]
		q := -r.Qty
		if q < 0 {
			q = 0
		}
		topSale = append(topSale, gin.H{
			"item_id": r.ItemID, "name": it.Name, "type": it.Type, "qty": q,
			"revenue_cents": it.SalePriceCents * q,
		})
	}
	sort.Slice(topSale, func(i, j int) bool { return topSale[i]["revenue_cents"].(int64) > topSale[j]["revenue_cents"].(int64) })
	if len(topSale) > 20 {
		topSale = topSale[:20]
	}

	// 汇总
	sumQty := func(rows []mvRow) int64 {
		s := int64(0)
		for _, r := range rows {
			s += r.Qty
		}
		return s
	}
	purchaseQty := sumQty(purchaseRows)
	consumeQty := -sumQty(consumeRows)
	saleQty := -sumQty(saleRows)

	OK(c, gin.H{
		"start":             startStr,
		"end":               endStr,
		"stock_value_cents": totalValue,
		"low_stock_list":    low,
		"purchase_qty":      purchaseQty,
		"consume_qty":       consumeQty,
		"sale_qty":          saleQty,
		"top_consumes":      topConsume,
		"top_sales":         topSale,
	})
}
