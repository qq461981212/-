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

	"vip-system/internal/models"
)

// LedgerHandler 台账（收入/支出）
type LedgerHandler struct {
	deps Dependencies
}

func NewLedgerHandler(deps Dependencies) *LedgerHandler {
	return &LedgerHandler{deps: deps}
}

// ---------- 分类 ----------

type ledgerCategoryCreateReq struct {
	Type models.LedgerType `json:"type"` // income/expense
	Name string            `json:"name"`
	Sort int32             `json:"sort"`
}

func (h *LedgerHandler) ListCategories(c *gin.Context) {
	t := strings.TrimSpace(c.Query("type"))
	q := h.deps.DB.Model(&models.LedgerCategory{})
	if t != "" {
		q = q.Where("type = ?", t)
	}
	var rows []models.LedgerCategory
	if err := q.Order("sort DESC, id DESC").Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	OK(c, rows)
}

func (h *LedgerHandler) CreateCategory(c *gin.Context) {
	var req ledgerCategoryCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.Type != models.LedgerTypeIncome && req.Type != models.LedgerTypeExpense {
		Fail(c, CodeBadRequest, "type 必须为 income/expense")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		Fail(c, CodeBadRequest, "分类名称不能为空")
		return
	}
	m := models.LedgerCategory{
		Type:     req.Type,
		Name:     strings.TrimSpace(req.Name),
		Sort:     req.Sort,
		IsActive: true,
	}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, m)
}

// ---------- 台账流水 ----------

type ledgerEntryCreateReq struct {
	Type           models.LedgerType    `json:"type"` // income/expense
	CategoryID     uint64               `json:"category_id"`
	AmountCents    int64                `json:"amount_cents"`
	PaymentMethod  models.PaymentMethod `json:"payment_method"`
	OccurredAt     string               `json:"occurred_at"` // RFC3339
	Note           string               `json:"note"`
	RelatedOrderID *uint64              `json:"related_order_id"`
}

// List 流水列表
// GET /api/v1/ledger/entries?type=income&date=2026-04-20&page=1&page_size=50
func (h *LedgerHandler) ListEntries(c *gin.Context) {
	t := strings.TrimSpace(c.Query("type"))
	dateStr := strings.TrimSpace(c.Query("date"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}

	q := h.deps.DB.Model(&models.LedgerEntry{})
	if t != "" {
		q = q.Where("type = ?", t)
	}
	if dateStr != "" {
		d, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("occurred_at >= ? AND occurred_at < ?", start, end)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	var rows []models.LedgerEntry
	if err := q.Order("occurred_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}

	OK(c, gin.H{
		"list":      rows,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ExportEntriesCSV 导出台账流水 CSV
// GET /api/v1/ledger/entries/export.csv?type=income&date=2026-04-20
func (h *LedgerHandler) ExportEntriesCSV(c *gin.Context) {
	t := strings.TrimSpace(c.Query("type"))
	dateStr := strings.TrimSpace(c.Query("date"))

	q := h.deps.DB.Table("ledger_entries le").
		Select("le.id, le.type, le.category_id, le.amount_cents, le.payment_method, le.occurred_at, le.note, le.related_order_id, lc.name AS category_name").
		Joins("LEFT JOIN ledger_categories lc ON lc.id = le.category_id")
	if t != "" {
		q = q.Where("le.type = ?", t)
	}
	if dateStr != "" {
		if d, err := time.Parse("2006-01-02", dateStr); err == nil {
			start := d
			end := d.Add(24 * time.Hour)
			q = q.Where("le.occurred_at >= ? AND le.occurred_at < ?", start, end)
		}
	}

	type row struct {
		ID             uint64
		Type           string
		CategoryID     uint64
		CategoryName   string
		AmountCents    int64
		PaymentMethod  string
		OccurredAt     time.Time
		Note           string
		RelatedOrderID *uint64
	}
	var rows []row
	if err := q.Order("le.occurred_at DESC, le.id DESC").Limit(5000).Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "导出失败")
		return
	}

	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"ID", "类型", "时间", "分类", "金额(元)", "方式", "关联订单", "备注"})
	for _, r := range rows {
		ro := ""
		if r.RelatedOrderID != nil && *r.RelatedOrderID > 0 {
			ro = strconv.FormatUint(*r.RelatedOrderID, 10)
		}
		cat := r.CategoryName
		if strings.TrimSpace(cat) == "" {
			cat = fmt.Sprintf("#%d", r.CategoryID)
		}
		_ = w.Write([]string{
			strconv.FormatUint(r.ID, 10),
			r.Type,
			r.OccurredAt.Format("2006-01-02 15:04:05"),
			cat,
			fmt.Sprintf("%.2f", float64(r.AmountCents)/100.0),
			r.PaymentMethod,
			ro,
			r.Note,
		})
	}
	w.Flush()

	filename := "ledger.csv"
	if dateStr != "" {
		filename = fmt.Sprintf("台账_%s_%s.csv", t, dateStr)
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(200, "text/csv; charset=utf-8", buf.Bytes())
}

// Create 新增流水（手工录入）
func (h *LedgerHandler) CreateEntry(c *gin.Context) {
	var req ledgerEntryCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	if req.Type != models.LedgerTypeIncome && req.Type != models.LedgerTypeExpense {
		Fail(c, CodeBadRequest, "type 必须为 income/expense")
		return
	}
	if req.CategoryID == 0 {
		Fail(c, CodeBadRequest, "分类不能为空")
		return
	}
	if req.AmountCents <= 0 {
		Fail(c, CodeBadRequest, "金额必须大于 0")
		return
	}
	occurredAt, err := time.Parse(time.RFC3339, strings.TrimSpace(req.OccurredAt))
	if err != nil {
		Fail(c, CodeBadRequest, "occurred_at 格式错误，应为 RFC3339")
		return
	}
	pm := req.PaymentMethod
	if pm == "" {
		pm = models.PaymentMethodCash
	}

	// 分类存在性校验
	var cat models.LedgerCategory
	if err := h.deps.DB.First(&cat, req.CategoryID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			Fail(c, CodeBadRequest, "分类不存在")
			return
		}
		Fail(c, CodeInternal, "查询失败")
		return
	}

	m := models.LedgerEntry{
		Type:           req.Type,
		CategoryID:     req.CategoryID,
		AmountCents:    req.AmountCents,
		PaymentMethod:  pm,
		OccurredAt:     occurredAt,
		Note:           strings.TrimSpace(req.Note),
		RelatedOrderID: req.RelatedOrderID,
	}
	if err := h.deps.DB.Create(&m).Error; err != nil {
		Fail(c, CodeInternal, "创建失败")
		return
	}
	OK(c, m)
}
