package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"

	"vip-system/internal/models"
)

// ReportHandler 报表（一期：技师月业绩/提成汇总）
type ReportHandler struct {
	deps Dependencies
}

func NewReportHandler(deps Dependencies) *ReportHandler {
	return &ReportHandler{deps: deps}
}

func writeXlsx(c *gin.Context, filename string, f *excelize.File) {
	buf, err := f.WriteToBuffer()
	if err != nil {
		Fail(c, CodeInternal, "生成 Excel 失败")
		return
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

// Liabilities 储值负债视角（当前快照）
// GET /api/v1/reports/liabilities
func (h *ReportHandler) Liabilities(c *gin.Context) {
	// 钱包负债
	type wRow struct {
		MemberID     uint64
		BalanceCents int64
		GiftCents    int64
	}
	var wrows []wRow
	if err := h.deps.DB.Table("member_wallets").
		Select("member_id, balance_cents, gift_cents").
		Find(&wrows).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	wmap := map[uint64]wRow{}
	walletTotal := int64(0)
	for _, r := range wrows {
		wmap[r.MemberID] = r
		walletTotal += r.BalanceCents + r.GiftCents
	}

	// 套餐负债（按剩余次数估算金额：remaining_times * (price / total_times)，gift_times 视为赠送不计入金额）
	type mpRow struct {
		MemberID       uint64
		ProductID      uint64
		TotalTimes     int32
		RemainingTimes int32
		Status         string
		ExpiresAt      *time.Time
	}
	var mps []mpRow
	_ = h.deps.DB.Table("member_packages").
		Select("member_id, product_id, total_times, remaining_times, status, expires_at").
		Where("status = ?", "active").
		Find(&mps).Error

	pids := make([]uint64, 0, len(mps))
	for _, r := range mps {
		pids = append(pids, r.ProductID)
	}
	var prods []models.PackageProduct
	if len(pids) > 0 {
		_ = h.deps.DB.Where("id IN ?", pids).Find(&prods).Error
	}
	pmap := map[uint64]models.PackageProduct{}
	for _, p := range prods {
		pmap[p.ID] = p
	}

	type pkgAgg struct {
		RemainTimes int64
		AmountCents int64
	}
	pkgByMember := map[uint64]pkgAgg{}
	packageTotal := int64(0)
	for _, r := range mps {
		if r.RemainingTimes <= 0 {
			continue
		}
		p := pmap[r.ProductID]
		den := int64(p.TotalTimes)
		if den <= 0 {
			continue
		}
		unit := p.PriceCents / den
		amt := int64(r.RemainingTimes) * unit
		a := pkgByMember[r.MemberID]
		a.RemainTimes += int64(r.RemainingTimes)
		a.AmountCents += amt
		pkgByMember[r.MemberID] = a
		packageTotal += amt
	}

	// 会员信息
	mids := make([]uint64, 0, len(wmap)+len(pkgByMember))
	seen := map[uint64]bool{}
	for mid := range wmap {
		seen[mid] = true
		mids = append(mids, mid)
	}
	for mid := range pkgByMember {
		if !seen[mid] {
			mids = append(mids, mid)
		}
	}
	var members []models.Member
	if len(mids) > 0 {
		_ = h.deps.DB.Where("id IN ?", mids).Find(&members).Error
	}
	mmap := map[uint64]models.Member{}
	for _, m := range members {
		mmap[m.ID] = m
	}

	// 输出：按负债金额倒序（钱包+套餐估算）
	type line struct {
		MemberID       uint64
		Name           string
		Phone          string
		BalanceCents   int64
		GiftCents      int64
		PkgTimes       int64
		PkgAmountCents int64
		TotalCents     int64
	}
	lines := make([]line, 0, len(mids))
	for _, mid := range mids {
		w := wmap[mid]
		p := pkgByMember[mid]
		m := mmap[mid]
		total := w.BalanceCents + w.GiftCents + p.AmountCents
		lines = append(lines, line{
			MemberID:       mid,
			Name:           m.Name,
			Phone:          m.Phone,
			BalanceCents:   w.BalanceCents,
			GiftCents:      w.GiftCents,
			PkgTimes:       p.RemainTimes,
			PkgAmountCents: p.AmountCents,
			TotalCents:     total,
		})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].TotalCents > lines[j].TotalCents })

	out := make([]gin.H, 0, len(lines))
	for _, r := range lines {
		out = append(out, gin.H{
			"member_id":     r.MemberID,
			"name":          r.Name,
			"phone":         r.Phone,
			"balance_cents": r.BalanceCents,
			"gift_cents":    r.GiftCents,
			"package_times": r.PkgTimes,
			"package_cents": r.PkgAmountCents,
			"total_cents":   r.TotalCents,
		})
	}
	OK(c, gin.H{
		"wallet_total_cents":  walletTotal,
		"package_total_cents": packageTotal,
		"total_cents":         walletTotal + packageTotal,
		"list":                out,
	})
}

// LiabilitiesCSV 导出负债 CSV
// GET /api/v1/reports/liabilities.csv
func (h *ReportHandler) LiabilitiesCSV(c *gin.Context) {
	// 复用 Liabilities 逻辑：直接调用并拦截 OK？
	// 为避免改动响应链，这里简单再跑一遍查询（与 Liabilities 保持一致）。
	// （性能足够：行数=会员数）

	// 钱包
	type wRow struct {
		MemberID     uint64
		BalanceCents int64
		GiftCents    int64
	}
	var wrows []wRow
	_ = h.deps.DB.Table("member_wallets").Select("member_id, balance_cents, gift_cents").Find(&wrows).Error
	wmap := map[uint64]wRow{}
	for _, r := range wrows {
		wmap[r.MemberID] = r
	}

	// 套餐
	type mpRow struct {
		MemberID       uint64
		ProductID      uint64
		RemainingTimes int32
		Status         string
	}
	var mps []mpRow
	_ = h.deps.DB.Table("member_packages").
		Select("member_id, product_id, remaining_times, status").
		Where("status = ?", "active").Find(&mps).Error
	pids := make([]uint64, 0, len(mps))
	for _, r := range mps {
		pids = append(pids, r.ProductID)
	}
	var prods []models.PackageProduct
	if len(pids) > 0 {
		_ = h.deps.DB.Where("id IN ?", pids).Find(&prods).Error
	}
	pmap := map[uint64]models.PackageProduct{}
	for _, p := range prods {
		pmap[p.ID] = p
	}
	type pkgAgg struct {
		Times int64
		Cents int64
	}
	pkgByMember := map[uint64]pkgAgg{}
	for _, r := range mps {
		if r.RemainingTimes <= 0 {
			continue
		}
		p := pmap[r.ProductID]
		den := int64(p.TotalTimes)
		if den <= 0 {
			continue
		}
		unit := p.PriceCents / den
		amt := int64(r.RemainingTimes) * unit
		a := pkgByMember[r.MemberID]
		a.Times += int64(r.RemainingTimes)
		a.Cents += amt
		pkgByMember[r.MemberID] = a
	}

	mids := make([]uint64, 0, len(wmap)+len(pkgByMember))
	seen := map[uint64]bool{}
	for mid := range wmap {
		seen[mid] = true
		mids = append(mids, mid)
	}
	for mid := range pkgByMember {
		if !seen[mid] {
			mids = append(mids, mid)
		}
	}
	var members []models.Member
	if len(mids) > 0 {
		_ = h.deps.DB.Where("id IN ?", mids).Find(&members).Error
	}
	mmap := map[uint64]models.Member{}
	for _, m := range members {
		mmap[m.ID] = m
	}

	type line struct {
		MemberID uint64
		Name     string
		Phone    string
		Bal      int64
		Gift     int64
		PkgTimes int64
		PkgCents int64
		Total    int64
	}
	lines := make([]line, 0, len(mids))
	for _, mid := range mids {
		w := wmap[mid]
		p := pkgByMember[mid]
		m := mmap[mid]
		total := w.BalanceCents + w.GiftCents + p.Cents
		lines = append(lines, line{MemberID: mid, Name: m.Name, Phone: m.Phone, Bal: w.BalanceCents, Gift: w.GiftCents, PkgTimes: p.Times, PkgCents: p.Cents, Total: total})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].Total > lines[j].Total })

	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	_ = w.Write([]string{"会员ID", "姓名", "手机号", "余额(元)", "赠送金(元)", "套餐剩余次数", "套餐估算金额(元)", "合计负债(元)"})
	for _, r := range lines {
		_ = w.Write([]string{
			fmt.Sprintf("%d", r.MemberID),
			r.Name,
			r.Phone,
			fmt.Sprintf("%.2f", float64(r.Bal)/100.0),
			fmt.Sprintf("%.2f", float64(r.Gift)/100.0),
			fmt.Sprintf("%d", r.PkgTimes),
			fmt.Sprintf("%.2f", float64(r.PkgCents)/100.0),
			fmt.Sprintf("%.2f", float64(r.Total)/100.0),
		})
	}
	w.Flush()
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=\"储值负债.csv\"")
	c.Data(200, "text/csv; charset=utf-8", buf.Bytes())
}

// TechnicianPerformanceRange 技师绩效（按日期范围，含支付方式拆分）
// GET /api/v1/reports/technician_performance?start=2026-04-01&end=2026-04-30
func (h *ReportHandler) TechnicianPerformanceRange(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		Fail(c, CodeBadRequest, "start/end 参数不能为空（YYYY-MM-DD）")
		return
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	// end 为“包含结束日”，所以 +1 天作为区间上界
	end := endDay.Add(24 * time.Hour)
	if end.Before(start) {
		Fail(c, CodeBadRequest, "end 不能早于 start")
		return
	}

	// 技师列表（仅启用）
	var techs []models.Technician
	if err := h.deps.DB.Where("is_active = 1").Order("id ASC").Find(&techs).Error; err != nil {
		Fail(c, CodeInternal, "查询技师失败")
		return
	}

	// 订单汇总：按主技师聚合
	type oRow struct {
		TechnicianID    uint64
		OrderCount      int64
		PayCents        int64
		CommissionCents int64
	}
	var orows []oRow
	if err := h.deps.DB.Model(&models.Order{}).
		Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(pay_cents),0) AS pay_cents, COALESCE(SUM(commission_cents),0) AS commission_cents").
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
		Group("technician_id").Find(&orows).Error; err != nil {
		Fail(c, CodeInternal, "查询订单汇总失败")
		return
	}
	omap := map[uint64]oRow{}
	for _, r := range orows {
		omap[r.TechnicianID] = r
	}

	// 支付方式拆分：基于 order_payments，按“订单主技师”汇总
	type pRow struct {
		TechnicianID uint64
		Method       string
		AmountCents  int64
	}
	var prows []pRow
	if err := h.deps.DB.Table("order_payments op").
		Select("o.technician_id AS technician_id, op.method AS method, COALESCE(SUM(op.amount_cents),0) AS amount_cents").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("o.technician_id, op.method").
		Find(&prows).Error; err != nil {
		Fail(c, CodeInternal, "查询支付方式汇总失败")
		return
	}
	pmap := map[uint64]map[string]int64{}
	for _, r := range prows {
		if _, ok := pmap[r.TechnicianID]; !ok {
			pmap[r.TechnicianID] = map[string]int64{}
		}
		pmap[r.TechnicianID][r.Method] = r.AmountCents
	}

	// 服务明细拆分：按“明细技师”汇总（服务次数/实付口径/提成）
	type svcRow struct {
		TechnicianID uint64
		Qty          int64
		PayCents     int64
		Commission   int64
	}
	var svcRows []svcRow
	_ = h.deps.DB.Table("order_items oi").
		Select("oi.technician_id AS technician_id, COALESCE(SUM(oi.quantity),0) AS qty, COALESCE(SUM(oi.allocated_pay_cents),0) AS pay_cents, COALESCE(SUM(oi.commission_cents),0) AS commission").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("oi.technician_id").Find(&svcRows).Error
	svcAgg := map[uint64]svcRow{}
	for _, r := range svcRows {
		svcAgg[r.TechnicianID] = r
	}

	// 商品售卖拆分：按“商品行技师”汇总
	type prodRow struct {
		TechnicianID uint64
		Qty          int64
		PayCents     int64
		Commission   int64
	}
	var prodRows []prodRow
	_ = h.deps.DB.Table("order_product_items opi").
		Select("opi.technician_id AS technician_id, COALESCE(SUM(opi.quantity),0) AS qty, COALESCE(SUM(opi.allocated_pay_cents),0) AS pay_cents, COALESCE(SUM(opi.commission_cents),0) AS commission").
		Joins("JOIN orders o ON o.id = opi.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("opi.technician_id").Find(&prodRows).Error
	prodAgg := map[uint64]prodRow{}
	for _, r := range prodRows {
		prodAgg[r.TechnicianID] = r
	}

	// 充值拆分：按 recharge_orders.technician_id 汇总
	type rcRow struct {
		TechnicianID uint64
		PayCents     int64
		Commission   int64
	}
	var rcRows []rcRow
	_ = h.deps.DB.Table("recharge_orders ro").
		Select("ro.technician_id AS technician_id, COALESCE(SUM(ro.pay_cents),0) AS pay_cents, COALESCE(SUM(ro.commission_cents),0) AS commission").
		Where("ro.status = 'paid' AND ro.paid_at >= ? AND ro.paid_at < ?", start, end).
		Group("ro.technician_id").Find(&rcRows).Error
	rcAgg := map[uint64]rcRow{}
	for _, r := range rcRows {
		rcAgg[r.TechnicianID] = r
	}

	// 套餐售卖拆分：按 package_orders.technician_id 汇总
	type pkgRow struct {
		TechnicianID uint64
		PayCents     int64
		Commission   int64
	}
	var pkgRows []pkgRow
	_ = h.deps.DB.Table("package_orders po").
		Select("po.technician_id AS technician_id, COALESCE(SUM(po.pay_cents),0) AS pay_cents, COALESCE(SUM(po.commission_cents),0) AS commission").
		Where("po.status = 'paid' AND po.paid_at >= ? AND po.paid_at < ?", start, end).
		Group("po.technician_id").Find(&pkgRows).Error
	pkgAgg := map[uint64]pkgRow{}
	for _, r := range pkgRows {
		pkgAgg[r.TechnicianID] = r
	}

	// 项目结构（每个技师 Top3 项目，按次数）
	type mixRow struct {
		TechnicianID  uint64
		ServiceItemID uint64
		Qty           int64
		PayCents      int64
	}
	var mixRows []mixRow
	_ = h.deps.DB.Table("order_items oi").
		Select("oi.technician_id AS technician_id, oi.service_item_id AS service_item_id, COALESCE(SUM(oi.quantity),0) AS qty, COALESCE(SUM(oi.allocated_pay_cents),0) AS pay_cents").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("oi.technician_id, oi.service_item_id").Find(&mixRows).Error
	// service names
	svcIDs := make([]uint64, 0, len(mixRows))
	svcSeen := map[uint64]bool{}
	for _, r := range mixRows {
		if !svcSeen[r.ServiceItemID] {
			svcSeen[r.ServiceItemID] = true
			svcIDs = append(svcIDs, r.ServiceItemID)
		}
	}
	var svcList []models.ServiceItem
	if len(svcIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", svcIDs).Find(&svcList).Error
	}
	svcName := map[uint64]string{}
	for _, s := range svcList {
		svcName[s.ID] = s.Name
	}
	mixByTech := map[uint64][]mixRow{}
	for _, r := range mixRows {
		mixByTech[r.TechnicianID] = append(mixByTech[r.TechnicianID], r)
	}
	for tid := range mixByTech {
		sort.Slice(mixByTech[tid], func(i, j int) bool { return mixByTech[tid][i].Qty > mixByTech[tid][j].Qty })
		if len(mixByTech[tid]) > 3 {
			mixByTech[tid] = mixByTech[tid][:3]
		}
	}

	out := make([]gin.H, 0, len(techs))
	for _, t := range techs {
		o := omap[t.ID]
		p := pmap[t.ID]
		avg := int64(0)
		if o.OrderCount > 0 {
			avg = o.PayCents / o.OrderCount
		}
		out = append(out, gin.H{
			"technician_id":                 t.ID,
			"technician_name":               t.Name,
			"order_count":                   o.OrderCount,
			"pay_cents":                     o.PayCents,
			"commission_cents":              o.CommissionCents,
			"avg_order_cents":               avg,
			"payments":                      p,
			"service_qty":                   svcAgg[t.ID].Qty,
			"service_pay_cents":             svcAgg[t.ID].PayCents,
			"service_commission_cents":      svcAgg[t.ID].Commission,
			"product_qty":                   prodAgg[t.ID].Qty,
			"product_pay_cents":             prodAgg[t.ID].PayCents,
			"product_commission_cents":      prodAgg[t.ID].Commission,
			"recharge_pay_cents":            rcAgg[t.ID].PayCents,
			"recharge_commission_cents":     rcAgg[t.ID].Commission,
			"package_sale_pay_cents":        pkgAgg[t.ID].PayCents,
			"package_sale_commission_cents": pkgAgg[t.ID].Commission,
			"top_services": func() []gin.H {
				ms := mixByTech[t.ID]
				out2 := make([]gin.H, 0, len(ms))
				for _, r := range ms {
					out2 = append(out2, gin.H{
						"service_item_id": r.ServiceItemID,
						"service_name":    svcName[r.ServiceItemID],
						"qty":             r.Qty,
						"pay_cents":       r.PayCents,
					})
				}
				return out2
			}(),
		})
	}

	OK(c, gin.H{"start": startStr, "end": endStr, "list": out})
}

// TechnicianCommissionMonthly 技师月业绩/提成汇总
// GET /api/v1/reports/technician_commissions?month=2026-04
func (h *ReportHandler) TechnicianCommissionMonthly(c *gin.Context) {
	monthStr := strings.TrimSpace(c.Query("month"))
	if monthStr == "" {
		now := time.Now()
		monthStr = now.Format("2006-01")
	}

	monthStart, err := time.ParseInLocation("2006-01", monthStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "month 参数格式错误，应为 YYYY-MM")
		return
	}
	monthEnd := monthStart.AddDate(0, 1, 0)

	// 先取技师列表（仅启用）
	var techs []models.Technician
	if err := h.deps.DB.Where("is_active = 1").Order("id ASC").Find(&techs).Error; err != nil {
		Fail(c, CodeInternal, "查询技师失败")
		return
	}

	// 聚合订单：pay_cents / commission_cents / count
	type row struct {
		TechnicianID    uint64 `json:"technician_id"`
		OrderCount      int64  `json:"order_count"`
		PayCents        int64  `json:"pay_cents"`
		CommissionCents int64  `json:"commission_cents"`
	}
	var rows []row
	if err := h.deps.DB.Model(&models.Order{}).
		Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(pay_cents),0) AS pay_cents, COALESCE(SUM(commission_cents),0) AS commission_cents").
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, monthStart, monthEnd).
		Group("technician_id").
		Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询订单汇总失败")
		return
	}

	rowMap := map[uint64]row{}
	for _, r := range rows {
		rowMap[r.TechnicianID] = r
	}

	// 合并输出
	out := make([]gin.H, 0, len(techs))
	for _, t := range techs {
		r := rowMap[t.ID]
		out = append(out, gin.H{
			"technician_id":    t.ID,
			"technician_name":  t.Name,
			"order_count":      r.OrderCount,
			"pay_cents":        r.PayCents,
			"commission_cents": r.CommissionCents,
		})
	}

	OK(c, gin.H{
		"month": monthStr,
		"list":  out,
	})
}

// TechnicianCommissionMonthlyExport 技师月业绩/提成导出（Excel）
// GET /api/v1/reports/technician_commissions.xlsx?month=2026-04
func (h *ReportHandler) TechnicianCommissionMonthlyExport(c *gin.Context) {
	monthStr := strings.TrimSpace(c.Query("month"))
	if monthStr == "" {
		now := time.Now()
		monthStr = now.Format("2006-01")
	}
	monthStart, err := time.ParseInLocation("2006-01", monthStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "month 参数格式错误，应为 YYYY-MM")
		return
	}
	monthEnd := monthStart.AddDate(0, 1, 0)

	var techs []models.Technician
	if err := h.deps.DB.Where("is_active = 1").Order("id ASC").Find(&techs).Error; err != nil {
		Fail(c, CodeInternal, "查询技师失败")
		return
	}

	type row struct {
		TechnicianID    uint64
		OrderCount      int64
		PayCents        int64
		CommissionCents int64
	}
	var rows []row
	if err := h.deps.DB.Model(&models.Order{}).
		Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(pay_cents),0) AS pay_cents, COALESCE(SUM(commission_cents),0) AS commission_cents").
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, monthStart, monthEnd).
		Group("technician_id").
		Find(&rows).Error; err != nil {
		Fail(c, CodeInternal, "查询订单汇总失败")
		return
	}
	rowMap := map[uint64]row{}
	for _, r := range rows {
		rowMap[r.TechnicianID] = r
	}

	f := excelize.NewFile()
	sheet := "技师提成"
	f.SetSheetName("Sheet1", sheet)
	_ = f.SetColWidth(sheet, "A", "F", 18)

	headers := []string{"月份", "技师ID", "技师", "订单数", "实收(元)", "提成(元)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	for idx, t := range techs {
		r := rowMap[t.ID]
		rowNum := idx + 2
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", rowNum), monthStr)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", rowNum), t.ID)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), t.Name)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), r.OrderCount)
		_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", rowNum), float64(r.PayCents)/100.0)
		_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", rowNum), float64(r.CommissionCents)/100.0)
	}

	filename := fmt.Sprintf("技师提成_%s.xlsx", monthStr)
	writeXlsx(c, filename, f)
}

// TechnicianPerformanceRangeExport 技师绩效导出（Excel）
// GET /api/v1/reports/technician_performance.xlsx?start=2026-04-01&end=2026-04-30
func (h *ReportHandler) TechnicianPerformanceRangeExport(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		Fail(c, CodeBadRequest, "start/end 参数不能为空（YYYY-MM-DD）")
		return
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	end := endDay.Add(24 * time.Hour)
	if end.Before(start) {
		Fail(c, CodeBadRequest, "end 不能早于 start")
		return
	}

	// 复用 JSON 接口的统计逻辑：直接调用同样查询（保持口径一致）
	// 技师列表
	var techs []models.Technician
	if err := h.deps.DB.Where("is_active = 1").Order("id ASC").Find(&techs).Error; err != nil {
		Fail(c, CodeInternal, "查询技师失败")
		return
	}

	// 主技师订单汇总
	type oRow struct {
		TechnicianID    uint64
		OrderCount      int64
		PayCents        int64
		CommissionCents int64
	}
	var orows []oRow
	if err := h.deps.DB.Model(&models.Order{}).
		Select("technician_id, COUNT(*) AS order_count, COALESCE(SUM(pay_cents),0) AS pay_cents, COALESCE(SUM(commission_cents),0) AS commission_cents").
		Where("status = ? AND paid_at >= ? AND paid_at < ?", models.OrderStatusPaid, start, end).
		Group("technician_id").Find(&orows).Error; err != nil {
		Fail(c, CodeInternal, "查询订单汇总失败")
		return
	}
	omap := map[uint64]oRow{}
	for _, r := range orows {
		omap[r.TechnicianID] = r
	}

	// 支付方式拆分
	type pRow struct {
		TechnicianID uint64
		Method       string
		AmountCents  int64
	}
	var prows []pRow
	_ = h.deps.DB.Table("order_payments op").
		Select("o.technician_id AS technician_id, op.method AS method, COALESCE(SUM(op.amount_cents),0) AS amount_cents").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("o.technician_id, op.method").
		Find(&prows).Error
	pmap := map[uint64]map[string]int64{}
	for _, r := range prows {
		if _, ok := pmap[r.TechnicianID]; !ok {
			pmap[r.TechnicianID] = map[string]int64{}
		}
		pmap[r.TechnicianID][r.Method] = r.AmountCents
	}

	// 服务/商品/充值/套餐售卖拆分 + Top 项目
	type svcRow struct {
		TechnicianID              uint64
		Qty, PayCents, Commission int64
	}
	var svcRows []svcRow
	_ = h.deps.DB.Table("order_items oi").
		Select("oi.technician_id AS technician_id, COALESCE(SUM(oi.quantity),0) AS qty, COALESCE(SUM(oi.allocated_pay_cents),0) AS pay_cents, COALESCE(SUM(oi.commission_cents),0) AS commission").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("oi.technician_id").Find(&svcRows).Error
	svcAgg := map[uint64]svcRow{}
	for _, r := range svcRows {
		svcAgg[r.TechnicianID] = r
	}
	type prodRow struct {
		TechnicianID              uint64
		Qty, PayCents, Commission int64
	}
	var prodRows []prodRow
	_ = h.deps.DB.Table("order_product_items opi").
		Select("opi.technician_id AS technician_id, COALESCE(SUM(opi.quantity),0) AS qty, COALESCE(SUM(opi.allocated_pay_cents),0) AS pay_cents, COALESCE(SUM(opi.commission_cents),0) AS commission").
		Joins("JOIN orders o ON o.id = opi.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("opi.technician_id").Find(&prodRows).Error
	prodAgg := map[uint64]prodRow{}
	for _, r := range prodRows {
		prodAgg[r.TechnicianID] = r
	}
	type rcRow struct {
		TechnicianID         uint64
		PayCents, Commission int64
	}
	var rcRows []rcRow
	_ = h.deps.DB.Table("recharge_orders ro").
		Select("ro.technician_id AS technician_id, COALESCE(SUM(ro.pay_cents),0) AS pay_cents, COALESCE(SUM(ro.commission_cents),0) AS commission").
		Where("ro.status = 'paid' AND ro.paid_at >= ? AND ro.paid_at < ?", start, end).
		Group("ro.technician_id").Find(&rcRows).Error
	rcAgg := map[uint64]rcRow{}
	for _, r := range rcRows {
		rcAgg[r.TechnicianID] = r
	}
	type pkgRow struct {
		TechnicianID         uint64
		PayCents, Commission int64
	}
	var pkgRows []pkgRow
	_ = h.deps.DB.Table("package_orders po").
		Select("po.technician_id AS technician_id, COALESCE(SUM(po.pay_cents),0) AS pay_cents, COALESCE(SUM(po.commission_cents),0) AS commission").
		Where("po.status = 'paid' AND po.paid_at >= ? AND po.paid_at < ?", start, end).
		Group("po.technician_id").Find(&pkgRows).Error
	pkgAgg := map[uint64]pkgRow{}
	for _, r := range pkgRows {
		pkgAgg[r.TechnicianID] = r
	}
	type mixRow struct {
		TechnicianID, ServiceItemID uint64
		Qty, PayCents               int64
	}
	var mixRows []mixRow
	_ = h.deps.DB.Table("order_items oi").
		Select("oi.technician_id AS technician_id, oi.service_item_id AS service_item_id, COALESCE(SUM(oi.quantity),0) AS qty, COALESCE(SUM(oi.allocated_pay_cents),0) AS pay_cents").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ?", models.OrderStatusPaid, start, end).
		Group("oi.technician_id, oi.service_item_id").Find(&mixRows).Error
	svcIDs := make([]uint64, 0, len(mixRows))
	svcSeen := map[uint64]bool{}
	for _, r := range mixRows {
		if !svcSeen[r.ServiceItemID] {
			svcSeen[r.ServiceItemID] = true
			svcIDs = append(svcIDs, r.ServiceItemID)
		}
	}
	var svcList []models.ServiceItem
	if len(svcIDs) > 0 {
		_ = h.deps.DB.Where("id IN ?", svcIDs).Find(&svcList).Error
	}
	svcName := map[uint64]string{}
	for _, s := range svcList {
		svcName[s.ID] = s.Name
	}
	mixByTech := map[uint64][]mixRow{}
	for _, r := range mixRows {
		mixByTech[r.TechnicianID] = append(mixByTech[r.TechnicianID], r)
	}
	for tid := range mixByTech {
		sort.Slice(mixByTech[tid], func(i, j int) bool { return mixByTech[tid][i].Qty > mixByTech[tid][j].Qty })
		if len(mixByTech[tid]) > 3 {
			mixByTech[tid] = mixByTech[tid][:3]
		}
	}

	f := excelize.NewFile()
	sheet := "绩效拆分"
	f.SetSheetName("Sheet1", sheet)
	_ = f.SetColWidth(sheet, "A", "U", 18)

	headers := []string{
		"开始", "结束", "技师ID", "技师",
		"订单数", "订单实收(元)", "订单提成(元)", "客单价(元)",
		"服务次数", "服务实付(元)", "服务提成(元)",
		"商品数量", "商品实付(元)", "商品提成(元)",
		"充值实收(元)", "充值提成(元)",
		"套餐售卖(元)", "套餐提成(元)",
		"Top项目",
		"现金", "微信", "支付宝", "银行卡", "余额", "其他",
	}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	methodCols := []string{"cash", "wechat", "alipay", "bank", "balance", "other"}
	for idx, t := range techs {
		o := omap[t.ID]
		avg := int64(0)
		if o.OrderCount > 0 {
			avg = o.PayCents / o.OrderCount
		}
		top := ""
		for i, r := range mixByTech[t.ID] {
			if i > 0 {
				top += "；"
			}
			name := svcName[r.ServiceItemID]
			if name == "" {
				name = fmt.Sprintf("#%d", r.ServiceItemID)
			}
			top += fmt.Sprintf("%s×%d", name, r.Qty)
		}
		p := pmap[t.ID]
		rowNum := idx + 2
		row := []any{
			startStr, endStr, t.ID, t.Name,
			o.OrderCount, float64(o.PayCents) / 100.0, float64(o.CommissionCents) / 100.0, float64(avg) / 100.0,
			svcAgg[t.ID].Qty, float64(svcAgg[t.ID].PayCents) / 100.0, float64(svcAgg[t.ID].Commission) / 100.0,
			prodAgg[t.ID].Qty, float64(prodAgg[t.ID].PayCents) / 100.0, float64(prodAgg[t.ID].Commission) / 100.0,
			float64(rcAgg[t.ID].PayCents) / 100.0, float64(rcAgg[t.ID].Commission) / 100.0,
			float64(pkgAgg[t.ID].PayCents) / 100.0, float64(pkgAgg[t.ID].Commission) / 100.0,
			top,
		}
		for _, m := range methodCols {
			row = append(row, float64(p[m])/100.0)
		}
		for i, v := range row {
			cell, _ := excelize.CoordinatesToCellName(i+1, rowNum)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}

	filename := fmt.Sprintf("技师绩效_%s_%s.xlsx", startStr, endStr)
	writeXlsx(c, filename, f)
}

// ShiftCashDetailExport 交班差异明细（现金口径）导出（Excel）
// GET /api/v1/reports/shift_cash_detail.xlsx?date=2026-04-20
func (h *ReportHandler) ShiftCashDetailExport(c *gin.Context) {
	dateStr := strings.TrimSpace(c.Query("date"))
	dayStart, dayEnd, err := parseDayRange(dateStr)
	if err != nil {
		Fail(c, CodeBadRequest, err.Error())
		return
	}

	// 现金订单收入
	type cashOrder struct {
		OrderID     uint64
		OccurredAt  time.Time
		AmountCents int64
	}
	var cashOrders []cashOrder
	_ = h.deps.DB.Table("order_payments op").
		Select("op.order_id AS order_id, op.occurred_at AS occurred_at, op.amount_cents AS amount_cents").
		Joins("JOIN orders o ON o.id = op.order_id").
		Where("o.status = ? AND o.paid_at >= ? AND o.paid_at < ? AND op.method = ?",
			models.OrderStatusPaid, dayStart, dayEnd, models.PaymentMethodCash).
		Order("op.occurred_at ASC").Find(&cashOrders).Error

	// 现金退款
	type cashRefund struct {
		OrderID     uint64
		OccurredAt  time.Time
		RefundCents int64
		FeeCents    int64
	}
	var cashRefunds []cashRefund
	_ = h.deps.DB.Table("order_refunds").
		Select("order_id, occurred_at, refund_cents, fee_cents").
		Where("occurred_at >= ? AND occurred_at < ? AND method = ?", dayStart, dayEnd, models.PaymentMethodCash).
		Order("occurred_at ASC").Find(&cashRefunds).Error

	// 现金台账
	var cashLedgerIn []models.LedgerEntry
	_ = h.deps.DB.Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
		models.LedgerTypeIncome, models.PaymentMethodCash, dayStart, dayEnd).Order("occurred_at ASC").Find(&cashLedgerIn).Error
	var cashLedgerOut []models.LedgerEntry
	_ = h.deps.DB.Where("type = ? AND payment_method = ? AND occurred_at >= ? AND occurred_at < ?",
		models.LedgerTypeExpense, models.PaymentMethodCash, dayStart, dayEnd).Order("occurred_at ASC").Find(&cashLedgerOut).Error

	f := excelize.NewFile()
	f.DeleteSheet("Sheet1")
	makeSheet := func(name string, headers []string, rows [][]any) {
		f.NewSheet(name)
		_ = f.SetColWidth(name, "A", "H", 22)
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			_ = f.SetCellValue(name, cell, h)
		}
		for r, row := range rows {
			for c2, v := range row {
				cell, _ := excelize.CoordinatesToCellName(c2+1, r+2)
				_ = f.SetCellValue(name, cell, v)
			}
		}
	}

	rows1 := make([][]any, 0, len(cashOrders))
	for _, r := range cashOrders {
		rows1 = append(rows1, []any{r.OccurredAt.Format("2006-01-02 15:04:05"), r.OrderID, float64(r.AmountCents) / 100.0})
	}
	makeSheet("现金订单收入", []string{"时间", "订单ID", "金额(元)"}, rows1)

	rows2 := make([][]any, 0, len(cashRefunds))
	for _, r := range cashRefunds {
		rows2 = append(rows2, []any{r.OccurredAt.Format("2006-01-02 15:04:05"), r.OrderID, float64(r.RefundCents) / 100.0, float64(r.FeeCents) / 100.0})
	}
	makeSheet("现金退款", []string{"时间", "订单ID", "退款(元)", "手续费(元)"}, rows2)

	rows3 := make([][]any, 0, len(cashLedgerIn))
	for _, r := range cashLedgerIn {
		rows3 = append(rows3, []any{r.OccurredAt.Format("2006-01-02 15:04:05"), float64(r.AmountCents) / 100.0, r.CategoryID, r.Note})
	}
	makeSheet("现金台账收入", []string{"时间", "金额(元)", "分类ID", "备注"}, rows3)

	rows4 := make([][]any, 0, len(cashLedgerOut))
	for _, r := range cashLedgerOut {
		rows4 = append(rows4, []any{r.OccurredAt.Format("2006-01-02 15:04:05"), float64(r.AmountCents) / 100.0, r.CategoryID, r.Note})
	}
	makeSheet("现金台账支出", []string{"时间", "金额(元)", "分类ID", "备注"}, rows4)

	f.SetActiveSheet(0)
	filename := fmt.Sprintf("交班差异明细_%s.xlsx", dayStart.Format("2006-01-02"))
	writeXlsx(c, filename, f)
}

// InventoryAnalysisExport 库存分析导出（Excel）
// GET /api/v1/reports/inventory_analysis.xlsx?start=2026-04-01&end=2026-04-30
func (h *ReportHandler) InventoryAnalysisExport(c *gin.Context) {
	startStr := strings.TrimSpace(c.Query("start"))
	endStr := strings.TrimSpace(c.Query("end"))
	if startStr == "" || endStr == "" {
		Fail(c, CodeBadRequest, "start/end 参数不能为空（YYYY-MM-DD）")
		return
	}
	start, err := time.ParseInLocation("2006-01-02", startStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "start 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	endDay, err := time.ParseInLocation("2006-01-02", endStr, time.Local)
	if err != nil {
		Fail(c, CodeBadRequest, "end 参数格式错误，应为 YYYY-MM-DD")
		return
	}
	end := endDay.Add(24 * time.Hour)

	// 库存快照 + 低库存
	var items []models.InventoryItem
	if err := h.deps.DB.Where("is_active = 1").Find(&items).Error; err != nil {
		Fail(c, CodeInternal, "查询失败")
		return
	}
	totalValue := int64(0)
	lowRows := make([][]any, 0)
	for _, it := range items {
		totalValue += it.CostCents * it.StockQty
		if it.WarnStockQty > 0 && it.StockQty <= it.WarnStockQty {
			lowRows = append(lowRows, []any{it.ID, it.Type, it.Name, it.Category, it.StockQty, it.WarnStockQty, it.Unit, float64(it.CostCents) / 100.0})
		}
	}

	type mvRow struct {
		ItemID uint64
		Qty    int64
	}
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

	type consumeLine struct {
		ItemID      uint64
		Name        string
		Qty         int64
		CostCents   int64
		AmountCents int64
	}
	cons := make([]consumeLine, 0)
	for _, r := range consumeRows {
		q := -r.Qty
		if q <= 0 {
			continue
		}
		it := imap[r.ItemID]
		cons = append(cons, consumeLine{ItemID: r.ItemID, Name: it.Name, Qty: q, CostCents: it.CostCents, AmountCents: it.CostCents * q})
	}
	sort.Slice(cons, func(i, j int) bool { return cons[i].AmountCents > cons[j].AmountCents })
	if len(cons) > 50 {
		cons = cons[:50]
	}

	type saleLine struct {
		ItemID       uint64
		Name         string
		Qty          int64
		PriceCents   int64
		RevenueCents int64
	}
	sales := make([]saleLine, 0)
	for _, r := range saleRows {
		q := -r.Qty
		if q <= 0 {
			continue
		}
		it := imap[r.ItemID]
		sales = append(sales, saleLine{ItemID: r.ItemID, Name: it.Name, Qty: q, PriceCents: it.SalePriceCents, RevenueCents: it.SalePriceCents * q})
	}
	sort.Slice(sales, func(i, j int) bool { return sales[i].RevenueCents > sales[j].RevenueCents })
	if len(sales) > 50 {
		sales = sales[:50]
	}

	f := excelize.NewFile()
	f.DeleteSheet("Sheet1")

	overviewSheet := "概览"
	f.NewSheet(overviewSheet)
	_ = f.SetColWidth(overviewSheet, "A", "D", 24)
	_ = f.SetCellValue(overviewSheet, "A1", "开始")
	_ = f.SetCellValue(overviewSheet, "B1", startStr)
	_ = f.SetCellValue(overviewSheet, "A2", "结束")
	_ = f.SetCellValue(overviewSheet, "B2", endStr)
	_ = f.SetCellValue(overviewSheet, "A3", "库存金额（成本，元）")
	_ = f.SetCellValue(overviewSheet, "B3", float64(totalValue)/100.0)

	lowSheet := "低库存"
	f.NewSheet(lowSheet)
	_ = f.SetColWidth(lowSheet, "A", "H", 18)
	headers := []string{"ID", "类型", "名称", "分类", "库存", "预警线", "单位", "成本(元)"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(lowSheet, cell, h)
	}
	for i, r := range lowRows {
		for j, v := range r {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			_ = f.SetCellValue(lowSheet, cell, v)
		}
	}

	consumeSheet := "耗材消耗Top"
	f.NewSheet(consumeSheet)
	_ = f.SetColWidth(consumeSheet, "A", "F", 18)
	cHeaders := []string{"物品ID", "名称", "数量", "成本(元)", "消耗金额(元)"}
	for i, h := range cHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(consumeSheet, cell, h)
	}
	for i, r := range cons {
		row := []any{r.ItemID, r.Name, r.Qty, float64(r.CostCents) / 100.0, float64(r.AmountCents) / 100.0}
		for j, v := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			_ = f.SetCellValue(consumeSheet, cell, v)
		}
	}

	saleSheet := "商品售卖Top"
	f.NewSheet(saleSheet)
	_ = f.SetColWidth(saleSheet, "A", "F", 18)
	sHeaders := []string{"物品ID", "名称", "数量", "售价(元)", "销售额(元)"}
	for i, h := range sHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(saleSheet, cell, h)
	}
	for i, r := range sales {
		row := []any{r.ItemID, r.Name, r.Qty, float64(r.PriceCents) / 100.0, float64(r.RevenueCents) / 100.0}
		for j, v := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			_ = f.SetCellValue(saleSheet, cell, v)
		}
	}

	f.SetActiveSheet(0)
	filename := fmt.Sprintf("库存分析_%s_%s.xlsx", startStr, endStr)
	writeXlsx(c, filename, f)
}
