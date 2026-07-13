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

type PayrollHandler struct {
	deps Dependencies
}

func NewPayrollHandler(deps Dependencies) *PayrollHandler {
	return &PayrollHandler{deps: deps}
}

func monthRange(month string) (time.Time, time.Time, error) {
	t, err := time.ParseInLocation("2006-01", month, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("month 参数格式错误，应为 YYYY-MM")
	}
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, 0)
	return start, end, nil
}

// GetOrGenerate 获取/生成工资单（按月）
// GET /api/v1/payroll/period?month=2026-04
func (h *PayrollHandler) GetOrGenerate(c *gin.Context) {
	month := strings.TrimSpace(c.Query("month"))
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	start, end, err := monthRange(month)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	var period models.PayrollPeriod
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		// period
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("month = ?", month).First(&period).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				period = models.PayrollPeriod{Month: month, Status: models.PayrollPeriodStatusOpen}
				if err := tx.Create(&period).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
		// 仅 open 允许重新生成
		if period.Status != models.PayrollPeriodStatusOpen {
			return nil
		}

		// 计算：订单聚合
		type oRow struct {
			TechnicianID    uint64
			OrderCount      int64
			PayCents        int64
			CommissionCents int64
		}
		var orows []oRow
		if err := tx.Model(&models.Order{}).
			Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(pay_cents),0) AS pay_cents, COALESCE(SUM(commission_cents),0) AS commission_cents").
			Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
			Group("technician_id").Find(&orows).Error; err != nil {
			return err
		}
		omap := map[uint64]oRow{}
		for _, r := range orows {
			omap[r.TechnicianID] = r
		}

		// 手工费：按 order_items
		type mRow struct {
			TechnicianID   uint64
			ManualFeeCents int64
		}
		var mrows []mRow
		_ = tx.Table("order_items oi").
			Select("oi.technician_id AS technician_id, COALESCE(SUM(oi.manual_fee_cents),0) AS manual_fee_cents").
			Joins("JOIN orders o ON o.id = oi.order_id").
			Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
			Group("oi.technician_id").Find(&mrows).Error
		mmap := map[uint64]int64{}
		for _, r := range mrows {
			mmap[r.TechnicianID] = r.ManualFeeCents
		}

		// 技师列表（启用）
		var techs []models.Technician
		if err := tx.Where("is_active = 1").Order("id ASC").Find(&techs).Error; err != nil {
			return err
		}

		// 清理旧 items
		_ = tx.Where("period_id = ?", period.ID).Delete(&models.PayrollItem{}).Error

		for _, t := range techs {
			o := omap[t.ID]
			if o.OrderCount == 0 && o.PayCents == 0 && o.CommissionCents == 0 && mmap[t.ID] == 0 {
				continue
			}
			item := models.PayrollItem{
				PeriodID:        period.ID,
				TechnicianID:    t.ID,
				OrderCount:      o.OrderCount,
				PayCents:        o.PayCents,
				ManualFeeCents:  mmap[t.ID],
				CommissionCents: o.CommissionCents,
				BaseSalaryCents: 0,
				AdjustCents:     0,
				PayableCents:    o.CommissionCents,
				Note:            "",
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, CodeInternal, "生成失败")
		return
	}

	var items []models.PayrollItem
	_ = h.deps.DB.Where("period_id = ?", period.ID).Order("payable_cents DESC").Find(&items).Error
	tids := make([]uint64, 0, len(items))
	for _, it := range items {
		tids = append(tids, it.TechnicianID)
	}
	var techs []models.Technician
	if len(tids) > 0 {
		_ = h.deps.DB.Where("id IN ?", tids).Find(&techs).Error
	}
	tmap := map[uint64]models.Technician{}
	for _, t := range techs {
		tmap[t.ID] = t
	}
	out := make([]gin.H, 0, len(items))
	total := int64(0)
	for _, it := range items {
		total += it.PayableCents
		out = append(out, gin.H{
			"id":                it.ID,
			"technician_id":     it.TechnicianID,
			"technician_name":   tmap[it.TechnicianID].Name,
			"order_count":       it.OrderCount,
			"pay_cents":         it.PayCents,
			"manual_fee_cents":  it.ManualFeeCents,
			"commission_cents":  it.CommissionCents,
			"base_salary_cents": it.BaseSalaryCents,
			"adjust_cents":      it.AdjustCents,
			"payable_cents":     it.PayableCents,
			"note":              it.Note,
		})
	}
	OK(c, gin.H{"period": period, "total_payable_cents": total, "list": out})
}

type payrollItemUpdateReq struct {
	BaseSalaryCents *int64  `json:"base_salary_cents"`
	AdjustCents     *int64  `json:"adjust_cents"`
	Note            *string `json:"note"`
}

// UpdateItem 更新工资项（open 才允许）
func (h *PayrollHandler) UpdateItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		Fail(c, CodeBadRequest, "id 参数错误")
		return
	}
	var req payrollItemUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	err = h.deps.DB.Transaction(func(tx *gorm.DB) error {
		var it models.PayrollItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&it, id).Error; err != nil {
			return err
		}
		var p models.PayrollPeriod
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, it.PeriodID).Error; err != nil {
			return err
		}
		if p.Status != models.PayrollPeriodStatusOpen {
			return &apiError{msg: "该工资单已锁定/已发放，禁止修改"}
		}

		if req.BaseSalaryCents != nil {
			it.BaseSalaryCents = *req.BaseSalaryCents
		}
		if req.AdjustCents != nil {
			it.AdjustCents = *req.AdjustCents
		}
		if req.Note != nil {
			it.Note = strings.TrimSpace(*req.Note)
		}
		it.PayableCents = it.CommissionCents + it.BaseSalaryCents + it.AdjustCents
		return tx.Save(&it).Error
	})
	if err != nil {
		if ae, ok := err.(*apiError); ok {
			Fail(c, CodeBadRequest, ae.msg)
			return
		}
		Fail(c, CodeInternal, "保存失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Lock 锁定工资单
// POST /api/v1/payroll/period/lock?month=2026-04
func (h *PayrollHandler) Lock(c *gin.Context) {
	month := strings.TrimSpace(c.Query("month"))
	if month == "" {
		Fail(c, CodeBadRequest, "month 不能为空")
		return
	}
	now := time.Now()
	if err := h.deps.DB.Model(&models.PayrollPeriod{}).
		Where("month = ? AND status = ?", month, models.PayrollPeriodStatusOpen).
		Updates(map[string]any{"status": models.PayrollPeriodStatusLocked, "locked_at": &now}).Error; err != nil {
		Fail(c, CodeInternal, "锁定失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// Pay 标记已发放
// POST /api/v1/payroll/period/pay?month=2026-04
func (h *PayrollHandler) Pay(c *gin.Context) {
	month := strings.TrimSpace(c.Query("month"))
	if month == "" {
		Fail(c, CodeBadRequest, "month 不能为空")
		return
	}
	now := time.Now()
	if err := h.deps.DB.Model(&models.PayrollPeriod{}).
		Where("month = ? AND status IN ?", month, []models.PayrollPeriodStatus{models.PayrollPeriodStatusLocked, models.PayrollPeriodStatusOpen}).
		Updates(map[string]any{"status": models.PayrollPeriodStatusPaid, "paid_at": &now}).Error; err != nil {
		Fail(c, CodeInternal, "操作失败")
		return
	}
	OK(c, gin.H{"ok": true})
}

// ExportCSV 导出工资单 CSV
// GET /api/v1/payroll/period/export.csv?month=2026-04
func (h *PayrollHandler) ExportCSV(c *gin.Context) {
	month := strings.TrimSpace(c.Query("month"))
	if month == "" {
		month = time.Now().Format("2006-01")
	}
	var p models.PayrollPeriod
	if err := h.deps.DB.Where("month = ?", month).First(&p).Error; err != nil {
		Fail(c, CodeBadRequest, "工资单不存在")
		return
	}
	var items []models.PayrollItem
	_ = h.deps.DB.Where("period_id = ?", p.ID).Order("payable_cents DESC").Find(&items).Error
	tids := make([]uint64, 0, len(items))
	for _, it := range items {
		tids = append(tids, it.TechnicianID)
	}
	var techs []models.Technician
	if len(tids) > 0 {
		_ = h.deps.DB.Where("id IN ?", tids).Find(&techs).Error
	}
	tmap := map[uint64]models.Technician{}
	for _, t := range techs {
		tmap[t.ID] = t
	}

	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"月份", "技师", "订单数", "实收(元)", "手工费(元)", "提成(元)", "底薪(元)", "调整(元)", "应发(元)", "备注"})
	for _, it := range items {
		_ = w.Write([]string{
			month,
			tmap[it.TechnicianID].Name,
			fmt.Sprintf("%d", it.OrderCount),
			fmt.Sprintf("%.2f", float64(it.PayCents)/100.0),
			fmt.Sprintf("%.2f", float64(it.ManualFeeCents)/100.0),
			fmt.Sprintf("%.2f", float64(it.CommissionCents)/100.0),
			fmt.Sprintf("%.2f", float64(it.BaseSalaryCents)/100.0),
			fmt.Sprintf("%.2f", float64(it.AdjustCents)/100.0),
			fmt.Sprintf("%.2f", float64(it.PayableCents)/100.0),
			it.Note,
		})
	}
	w.Flush()
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"工资单_%s.csv\"", month))
	c.Data(200, "text/csv; charset=utf-8", buf.Bytes())
}
