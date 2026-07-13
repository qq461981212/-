package seed

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

// DemoSummary reports how much demo data is present after seeding.
type DemoSummary struct {
	Members       int64
	Technicians   int64
	ServiceItems  int64
	Orders        int64
	Appointments  int64
	Inventory     int64
	Suppliers     int64
	Purchases     int64
	Styles        int64
	LedgerEntries int64
}

// InitDemoData seeds a repeatable demo dataset for local development and tests.
// It updates rows identified by stable demo names/phones/receipt numbers and
// creates missing rows without clearing user-owned data.
func InitDemoData(db *gorm.DB, baseDate time.Time) (*DemoSummary, error) {
	if baseDate.IsZero() {
		baseDate = time.Now()
	}
	baseDate = dayStart(baseDate)

	var out DemoSummary
	err := db.Transaction(func(tx *gorm.DB) error {
		levelRegular, err := ensureMemberLevel(tx, "普通会员", 1.00, 0, true)
		if err != nil {
			return err
		}
		levelVIP, err := ensureMemberLevel(tx, "银卡会员", 0.95, 1, false)
		if err != nil {
			return err
		}
		levelSVIP, err := ensureMemberLevel(tx, "金卡会员", 0.90, 1.5, false)
		if err != nil {
			return err
		}

		tags := []string{"常客", "高价值", "美睫偏好", "生日月", "需回访"}
		for _, name := range tags {
			if _, err := ensureCustomerTag(tx, name); err != nil {
				return err
			}
		}

		members, err := seedDemoMembers(tx, baseDate, levelRegular, levelVIP, levelSVIP)
		if err != nil {
			return err
		}
		if err := tagMember(tx, members[0].ID, "常客", "高价值"); err != nil {
			return err
		}
		if err := tagMember(tx, members[1].ID, "美睫偏好"); err != nil {
			return err
		}
		if err := tagMember(tx, members[2].ID, "生日月", "需回访"); err != nil {
			return err
		}

		if _, err := ensureMemberSegment(tx, "高价值客户", "", "高价值"); err != nil {
			return err
		}
		if _, err := ensureMemberSegment(tx, "本月生日", "", "生日月"); err != nil {
			return err
		}

		techs, err := seedDemoTechnicians(tx, baseDate)
		if err != nil {
			return err
		}
		if err := seedDemoScheduling(tx, baseDate, techs); err != nil {
			return err
		}

		serviceItems, err := seedDemoServices(tx)
		if err != nil {
			return err
		}

		inventoryItems, err := seedDemoInventory(tx, baseDate)
		if err != nil {
			return err
		}
		suppliers, err := seedDemoSuppliers(tx)
		if err != nil {
			return err
		}
		if err := seedDemoPurchases(tx, baseDate, suppliers, inventoryItems); err != nil {
			return err
		}
		if err := seedDemoServiceMaterials(tx, serviceItems, inventoryItems); err != nil {
			return err
		}

		styles, err := seedDemoStyles(tx, serviceItems)
		if err != nil {
			return err
		}

		if err := seedDemoAppointments(tx, baseDate, members, techs, serviceItems, styles); err != nil {
			return err
		}
		if err := seedDemoOrders(tx, baseDate, members, techs, serviceItems, inventoryItems, styles); err != nil {
			return err
		}
		if err := seedDemoMemberAssets(tx, baseDate, members, techs, serviceItems); err != nil {
			return err
		}
		if err := seedDemoFinance(tx, baseDate); err != nil {
			return err
		}
		if err := seedDemoSystem(tx, baseDate, members); err != nil {
			return err
		}

		out = demoSummary(tx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func dayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func ptrUint64(v uint64) *uint64 {
	if v == 0 {
		return nil
	}
	return &v
}

func ptrTime(v time.Time) *time.Time { return &v }

func ensureMemberLevel(db *gorm.DB, name string, discount float64, points float64, def bool) (models.MemberLevel, error) {
	var row models.MemberLevel
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.MemberLevel{Name: name, DiscountRate: discount, PointsRate: points, IsDefault: def, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.MemberLevel{}).Where("id = ?", row.ID).Updates(map[string]any{
		"discount_rate": discount,
		"points_rate":   points,
		"is_default":    def,
		"is_active":     true,
	}).Error
	if err != nil {
		return row, err
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func ensureCustomerTag(db *gorm.DB, name string) (models.CustomerTag, error) {
	var row models.CustomerTag
	err := db.Where("name = ?", name).First(&row).Error
	if err == nil {
		return row, nil
	}
	if err != gorm.ErrRecordNotFound {
		return row, err
	}
	row = models.CustomerTag{Name: name}
	return row, db.Create(&row).Error
}

func ensureMemberSegment(db *gorm.DB, name, keyword, tagsCSV string) (models.MemberSegment, error) {
	var row models.MemberSegment
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.MemberSegment{Name: name, Keyword: keyword, TagsCSV: tagsCSV, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.MemberSegment{}).Where("id = ?", row.ID).Updates(map[string]any{
		"keyword":   keyword,
		"tags_csv":  tagsCSV,
		"is_active": true,
	}).Error
	return row, err
}

func tagMember(db *gorm.DB, memberID uint64, names ...string) error {
	for _, name := range names {
		tag, err := ensureCustomerTag(db, name)
		if err != nil {
			return err
		}
		var cnt int64
		if err := db.Model(&models.MemberTagRelation{}).Where("member_id = ? AND tag_id = ?", memberID, tag.ID).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt == 0 {
			if err := db.Create(&models.MemberTagRelation{MemberID: memberID, TagID: tag.ID}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func seedDemoMembers(db *gorm.DB, base time.Time, regular, vip, svip models.MemberLevel) ([]models.Member, error) {
	type row struct {
		Name        string
		Phone       string
		Gender      string
		LevelID     uint64
		Source      string
		Note        string
		Birthday    time.Time
		CreatedDays int
		Balance     int64
		Gift        int64
		Points      int64
	}
	rows := []row{
		{"林小满", "13900010001", "female", svip.ID, "老客转介绍", "偏爱显白裸粉，预约前提醒预留猫眼胶", base.AddDate(-28, 0, 3), -120, 268000, 28000, 3680},
		{"周予安", "13900010002", "female", vip.ID, "小红书", "睫毛偏自然款，眼尾容易敏感", base.AddDate(-26, 0, 8), -86, 86000, 12000, 920},
		{"陈南枝", "13900010003", "female", regular.ID, "附近到店", "本月生日，适合推护理套餐", base.AddDate(-24, 0, 0), -42, 32000, 0, 260},
		{"顾清禾", "13900010004", "female", vip.ID, "朋友推荐", "喜欢法式和细闪，不做夸张钻饰", base.AddDate(-30, 0, 18), -210, 128000, 18000, 1860},
		{"许星遥", "13900010005", "unknown", regular.ID, "大众点评", "首次体验后需回访", base.AddDate(-22, 0, 12), -14, 0, 0, 80},
		{"唐若宁", "13900010006", "female", svip.ID, "门店活动", "固定周五晚到店", base.AddDate(-29, 0, 22), -300, 412000, 52000, 6150},
	}

	out := make([]models.Member, 0, len(rows))
	for _, it := range rows {
		var m models.Member
		err := db.Where("phone = ?", it.Phone).First(&m).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
		createdAt := base.AddDate(0, 0, it.CreatedDays).Add(10 * time.Hour)
		if err == gorm.ErrRecordNotFound {
			m = models.Member{
				Name:          it.Name,
				Phone:         it.Phone,
				Gender:        it.Gender,
				Birthday:      ptrTime(it.Birthday),
				MemberLevelID: it.LevelID,
				Source:        it.Source,
				Note:          it.Note,
				Preferences:   "演示偏好",
				IsActive:      true,
			}
			m.CreatedAt = createdAt
			m.UpdatedAt = createdAt
			if err := db.Create(&m).Error; err != nil {
				return nil, err
			}
		} else {
			if err := db.Model(&models.Member{}).Where("id = ?", m.ID).Updates(map[string]any{
				"name":            it.Name,
				"gender":          it.Gender,
				"birthday":        ptrTime(it.Birthday),
				"member_level_id": it.LevelID,
				"source":          it.Source,
				"note":            it.Note,
				"preferences":     "演示偏好",
				"is_active":       true,
			}).Error; err != nil {
				return nil, err
			}
			_ = db.First(&m, m.ID).Error
		}
		if err := ensureWallet(db, m.ID, it.Balance, it.Gift); err != nil {
			return nil, err
		}
		if err := ensurePoints(db, m.ID, it.Points); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func ensureWallet(db *gorm.DB, memberID uint64, balance, gift int64) error {
	var row models.MemberWallet
	err := db.Where("member_id = ?", memberID).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.MemberWallet{MemberID: memberID, BalanceCents: balance, GiftCents: gift}
		return db.Create(&row).Error
	}
	return db.Model(&models.MemberWallet{}).Where("id = ?", row.ID).Updates(map[string]any{
		"balance_cents": balance,
		"gift_cents":    gift,
	}).Error
}

func ensurePoints(db *gorm.DB, memberID uint64, points int64) error {
	var row models.MemberPoints
	err := db.Where("member_id = ?", memberID).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.MemberPoints{MemberID: memberID, Points: points}
		return db.Create(&row).Error
	}
	return db.Model(&models.MemberPoints{}).Where("id = ?", row.ID).Update("points", points).Error
}

func seedDemoTechnicians(db *gorm.DB, base time.Time) ([]models.Technician, error) {
	rows := []models.Technician{
		{Name: "苏念", Phone: "13900020001", Skills: "日式美甲,猫眼,手绘", IsActive: true},
		{Name: "沈乔", Phone: "13900020002", Skills: "美睫,自然款,仙子毛", IsActive: true},
		{Name: "姜禾", Phone: "13900020003", Skills: "护理,法式,延长", IsActive: true},
		{Name: "陆晚", Phone: "13900020004", Skills: "款式设计,晕染,高级感", IsActive: true},
	}
	out := make([]models.Technician, 0, len(rows))
	for i, it := range rows {
		var row models.Technician
		err := db.Where("phone = ?", it.Phone).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
		if err == gorm.ErrRecordNotFound {
			it.CreatedAt = base.AddDate(0, -4, i).Add(9 * time.Hour)
			it.UpdatedAt = it.CreatedAt
			if err := db.Create(&it).Error; err != nil {
				return nil, err
			}
			row = it
		} else {
			if err := db.Model(&models.Technician{}).Where("id = ?", row.ID).Updates(map[string]any{
				"name":      it.Name,
				"skills":    it.Skills,
				"is_active": true,
			}).Error; err != nil {
				return nil, err
			}
			_ = db.First(&row, row.ID).Error
		}
		if err := ensureEmployee(db, row, base); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func ensureEmployee(db *gorm.DB, tech models.Technician, base time.Time) error {
	var row models.Employee
	err := db.Where("phone = ?", tech.Phone).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	joined := base.AddDate(-1, 0, 0)
	if err == gorm.ErrRecordNotFound {
		row = models.Employee{
			Name:         tech.Name,
			Phone:        tech.Phone,
			Position:     "美甲美睫技师",
			JoinedAt:     &joined,
			TechnicianID: &tech.ID,
			IsActive:     true,
			Note:         "演示员工",
		}
		return db.Create(&row).Error
	}
	return db.Model(&models.Employee{}).Where("id = ?", row.ID).Updates(map[string]any{
		"name":          tech.Name,
		"position":      "美甲美睫技师",
		"joined_at":     &joined,
		"technician_id": &tech.ID,
		"is_active":     true,
		"note":          "演示员工",
	}).Error
}

func seedDemoServices(db *gorm.DB) ([]models.ServiceItem, error) {
	catNail, err := ensureServiceCategory(db, "美甲", 100)
	if err != nil {
		return nil, err
	}
	catLash, err := ensureServiceCategory(db, "美睫", 90)
	if err != nil {
		return nil, err
	}
	catCare, err := ensureServiceCategory(db, "手足护理", 80)
	if err != nil {
		return nil, err
	}
	rows := []models.ServiceItem{
		{CategoryID: catNail.ID, Name: "日式单色美甲", DurationMinutes: 70, PriceCents: 19800, MemberPriceCents: 17800, CostCents: 2600, ManualFeeCents: 3000, Description: "显白通勤款", IsActive: true},
		{CategoryID: catNail.ID, Name: "猫眼晕染套餐", DurationMinutes: 100, PriceCents: 32800, MemberPriceCents: 29800, CostCents: 4200, ManualFeeCents: 4500, Description: "热门猫眼和渐变晕染", IsActive: true},
		{CategoryID: catLash.ID, Name: "自然款美睫", DurationMinutes: 90, PriceCents: 26800, MemberPriceCents: 23800, CostCents: 3600, ManualFeeCents: 4200, Description: "自然放大双眼", IsActive: true},
		{CategoryID: catLash.ID, Name: "仙子毛加密", DurationMinutes: 120, PriceCents: 39800, MemberPriceCents: 35800, CostCents: 5800, ManualFeeCents: 5200, Description: "轻盈浓密款", IsActive: true},
		{CategoryID: catCare.ID, Name: "手部深层护理", DurationMinutes: 45, PriceCents: 12800, MemberPriceCents: 10800, CostCents: 1800, ManualFeeCents: 1800, Description: "基础护理和保湿", IsActive: true},
	}
	out := make([]models.ServiceItem, 0, len(rows))
	for _, it := range rows {
		row, err := ensureServiceItem(db, it)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func ensureServiceCategory(db *gorm.DB, name string, sort int32) (models.ServiceCategory, error) {
	var row models.ServiceCategory
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.ServiceCategory{Name: name, Sort: sort, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.ServiceCategory{}).Where("id = ?", row.ID).Updates(map[string]any{"sort": sort, "is_active": true}).Error
	return row, err
}

func ensureServiceItem(db *gorm.DB, it models.ServiceItem) (models.ServiceItem, error) {
	var row models.ServiceItem
	err := db.Where("name = ?", it.Name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		return it, db.Create(&it).Error
	}
	err = db.Model(&models.ServiceItem{}).Where("id = ?", row.ID).Updates(map[string]any{
		"category_id":        it.CategoryID,
		"duration_minutes":   it.DurationMinutes,
		"price_cents":        it.PriceCents,
		"member_price_cents": it.MemberPriceCents,
		"cost_cents":         it.CostCents,
		"manual_fee_cents":   it.ManualFeeCents,
		"description":        it.Description,
		"is_active":          true,
	}).Error
	if err != nil {
		return row, err
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func seedDemoInventory(db *gorm.DB, base time.Time) ([]models.InventoryItem, error) {
	rows := []models.InventoryItem{
		{Type: models.InventoryItemTypeMaterial, Name: "裸粉色凝胶", Category: "甲油胶", Unit: "瓶", Barcode: "D-MAT-001", CostCents: 3600, SalePriceCents: 0, StockQty: 28, WarnStockQty: 8, IsActive: true},
		{Type: models.InventoryItemTypeMaterial, Name: "猫眼磁粉胶", Category: "甲油胶", Unit: "瓶", Barcode: "D-MAT-002", CostCents: 5200, SalePriceCents: 0, StockQty: 16, WarnStockQty: 6, IsActive: true},
		{Type: models.InventoryItemTypeMaterial, Name: "自然款睫毛 C翘", Category: "美睫耗材", Unit: "盒", Barcode: "D-MAT-003", CostCents: 6800, SalePriceCents: 0, StockQty: 3, WarnStockQty: 5, IsActive: true},
		{Type: models.InventoryItemTypeProduct, Name: "护手精华油", Category: "零售商品", Unit: "支", Barcode: "D-PROD-001", CostCents: 2600, SalePriceCents: 6800, StockQty: 22, WarnStockQty: 6, IsActive: true},
		{Type: models.InventoryItemTypeProduct, Name: "睫毛清洁泡泡", Category: "零售商品", Unit: "瓶", Barcode: "D-PROD-002", CostCents: 3200, SalePriceCents: 8800, StockQty: 18, WarnStockQty: 6, IsActive: true},
	}
	out := make([]models.InventoryItem, 0, len(rows))
	for _, it := range rows {
		row, err := ensureInventoryItem(db, it)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
		if err := ensureInventoryMovement(db, row.ID, models.InventoryMovementTypeAdjust, models.InventoryMovementReasonAdjust, row.StockQty, 0, row.StockQty, base.Add(-72*time.Hour), "DEMO-INIT-"+row.Barcode); err != nil {
			return nil, err
		}
	}
	if len(out) >= 3 {
		if err := ensureInventoryMovement(db, out[0].ID, models.InventoryMovementTypeOut, models.InventoryMovementReasonConsume, -3, out[0].StockQty+3, out[0].StockQty, base.Add(13*time.Hour), "DEMO-CONSUME-001"); err != nil {
			return nil, err
		}
		if err := ensureInventoryMovement(db, out[1].ID, models.InventoryMovementTypeOut, models.InventoryMovementReasonConsume, -2, out[1].StockQty+2, out[1].StockQty, base.Add(15*time.Hour), "DEMO-CONSUME-002"); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func ensureInventoryItem(db *gorm.DB, it models.InventoryItem) (models.InventoryItem, error) {
	var row models.InventoryItem
	err := db.Where("barcode = ?", it.Barcode).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		return it, db.Create(&it).Error
	}
	err = db.Model(&models.InventoryItem{}).Where("id = ?", row.ID).Updates(map[string]any{
		"type":             it.Type,
		"name":             it.Name,
		"category":         it.Category,
		"unit":             it.Unit,
		"cost_cents":       it.CostCents,
		"sale_price_cents": it.SalePriceCents,
		"stock_qty":        it.StockQty,
		"warn_stock_qty":   it.WarnStockQty,
		"is_active":        true,
	}).Error
	if err != nil {
		return row, err
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func ensureInventoryMovement(db *gorm.DB, itemID uint64, typ models.InventoryMovementType, reason models.InventoryMovementReason, delta, before, after int64, at time.Time, note string) error {
	var cnt int64
	if err := db.Model(&models.InventoryMovement{}).Where("note = ?", note).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	return db.Create(&models.InventoryMovement{
		ItemID: itemID, Type: typ, Reason: reason, QtyDelta: delta,
		BeforeQty: before, AfterQty: after, OccurredAt: at, Note: note,
	}).Error
}

func seedDemoSuppliers(db *gorm.DB) ([]models.InventorySupplier, error) {
	rows := []models.InventorySupplier{
		{Name: "星野甲艺供应链", Contact: "孟经理", Phone: "021-66000001", Address: "上海市静安区演示路 18 号", Note: "甲油胶和工具主供应商", IsActive: true},
		{Name: "森目美睫耗材", Contact: "赵小姐", Phone: "021-66000002", Address: "上海市闵行区样例路 66 号", Note: "睫毛和胶水供应", IsActive: true},
		{Name: "云朵零售精品", Contact: "何主管", Phone: "021-66000003", Address: "杭州市西湖区演示街 9 号", Note: "零售商品补货", IsActive: true},
	}
	out := make([]models.InventorySupplier, 0, len(rows))
	for _, it := range rows {
		var row models.InventorySupplier
		err := db.Where("name = ?", it.Name).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&it).Error; err != nil {
				return nil, err
			}
			row = it
		} else {
			if err := db.Model(&models.InventorySupplier{}).Where("id = ?", row.ID).Updates(map[string]any{
				"contact":   it.Contact,
				"phone":     it.Phone,
				"address":   it.Address,
				"note":      it.Note,
				"is_active": true,
			}).Error; err != nil {
				return nil, err
			}
			_ = db.First(&row, row.ID).Error
		}
		out = append(out, row)
	}
	return out, nil
}

func seedDemoPurchases(db *gorm.DB, base time.Time, suppliers []models.InventorySupplier, items []models.InventoryItem) error {
	if len(suppliers) == 0 || len(items) < 2 {
		return nil
	}
	return ensurePurchase(db, "DEMO-PO-001", suppliers[0].ID, base.Add(-48*time.Hour), []models.PurchaseOrderItem{
		{InventoryItemID: items[0].ID, Quantity: 12, UnitCostCents: items[0].CostCents, SubtotalCents: 12 * items[0].CostCents},
		{InventoryItemID: items[1].ID, Quantity: 8, UnitCostCents: items[1].CostCents, SubtotalCents: 8 * items[1].CostCents},
	})
}

func ensurePurchase(db *gorm.DB, note string, supplierID uint64, at time.Time, items []models.PurchaseOrderItem) error {
	var po models.PurchaseOrder
	err := db.Where("note = ?", note).First(&po).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	total := int64(0)
	for _, it := range items {
		total += it.SubtotalCents
	}
	if err == nil {
		return db.Model(&models.PurchaseOrder{}).Where("id = ?", po.ID).Updates(map[string]any{
			"supplier_id":      &supplierID,
			"status":           models.PurchaseOrderStatusReceived,
			"occurred_at":      at,
			"total_cost_cents": total,
		}).Error
	}
	po = models.PurchaseOrder{SupplierID: &supplierID, Status: models.PurchaseOrderStatusReceived, OccurredAt: at, TotalCostCents: total, Note: note}
	if err := db.Create(&po).Error; err != nil {
		return err
	}
	for _, it := range items {
		it.PurchaseOrderID = po.ID
		if err := db.Create(&it).Error; err != nil {
			return err
		}
		if err := ensureInventoryMovement(db, it.InventoryItemID, models.InventoryMovementTypeIn, models.InventoryMovementReasonPurchase, it.Quantity, 0, it.Quantity, at, fmt.Sprintf("%s-ITEM-%d", note, it.InventoryItemID)); err != nil {
			return err
		}
	}
	return nil
}

func seedDemoServiceMaterials(db *gorm.DB, services []models.ServiceItem, items []models.InventoryItem) error {
	if len(services) == 0 || len(items) == 0 {
		return nil
	}
	pairs := []struct {
		ServiceID uint64
		ItemID    uint64
		Qty       int64
	}{
		{services[0].ID, items[0].ID, 1},
		{services[1].ID, items[1].ID, 1},
		{services[2].ID, items[2].ID, 1},
	}
	for _, p := range pairs {
		var row models.ServiceItemMaterial
		err := db.Where("service_item_id = ? AND inventory_item_id = ?", p.ServiceID, p.ItemID).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}
		if err == gorm.ErrRecordNotFound {
			if err := db.Create(&models.ServiceItemMaterial{ServiceItemID: p.ServiceID, InventoryItemID: p.ItemID, Qty: p.Qty}).Error; err != nil {
				return err
			}
		} else if err := db.Model(&models.ServiceItemMaterial{}).Where("id = ?", row.ID).Update("qty", p.Qty).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDemoStyles(db *gorm.DB, services []models.ServiceItem) ([]models.Style, error) {
	cat, err := ensureStyleCategory(db, "热门款式", 100)
	if err != nil {
		return nil, err
	}
	var serviceID *uint64
	if len(services) > 1 {
		serviceID = &services[1].ID
	}
	rows := []models.Style{
		{CategoryID: cat.ID, Name: "银河猫眼晕染", Description: "通透银灰猫眼，适合冷调穿搭", MinPriceCents: 29800, MaxPriceCents: 39800, DurationMinutes: 100, ServiceItemID: serviceID, IsActive: true},
		{CategoryID: cat.ID, Name: "奶茶法式短甲", Description: "干净耐看，日常通勤友好", MinPriceCents: 19800, MaxPriceCents: 28800, DurationMinutes: 80, ServiceItemID: ptrUint64(services[0].ID), IsActive: true},
		{CategoryID: cat.ID, Name: "自然仙子毛", Description: "清透自然，不压眼", MinPriceCents: 26800, MaxPriceCents: 35800, DurationMinutes: 90, ServiceItemID: ptrUint64(services[2].ID), IsActive: true},
	}
	out := make([]models.Style, 0, len(rows))
	for _, it := range rows {
		row, err := ensureStyle(db, it)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
		if err := replaceStyleDemoMeta(db, row.ID, []string{"/uploads/demo/style-" + fmt.Sprint(row.ID) + ".jpg"}, []string{"显白", "热门"}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func ensureStyleCategory(db *gorm.DB, name string, sort int32) (models.StyleCategory, error) {
	var row models.StyleCategory
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.StyleCategory{Name: name, Sort: sort, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.StyleCategory{}).Where("id = ?", row.ID).Updates(map[string]any{"sort": sort, "is_active": true}).Error
	return row, err
}

func ensureStyle(db *gorm.DB, it models.Style) (models.Style, error) {
	var row models.Style
	err := db.Where("name = ?", it.Name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		return it, db.Create(&it).Error
	}
	err = db.Model(&models.Style{}).Where("id = ?", row.ID).Updates(map[string]any{
		"category_id":      it.CategoryID,
		"description":      it.Description,
		"min_price_cents":  it.MinPriceCents,
		"max_price_cents":  it.MaxPriceCents,
		"duration_minutes": it.DurationMinutes,
		"service_item_id":  it.ServiceItemID,
		"is_active":        true,
	}).Error
	if err != nil {
		return row, err
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func replaceStyleDemoMeta(db *gorm.DB, styleID uint64, urls []string, tags []string) error {
	if err := db.Where("style_id = ?", styleID).Delete(&models.StyleImage{}).Error; err != nil {
		return err
	}
	for i, u := range urls {
		if err := db.Create(&models.StyleImage{StyleID: styleID, URL: u, Sort: int32(100 - i)}).Error; err != nil {
			return err
		}
	}
	if err := db.Where("style_id = ?", styleID).Delete(&models.StyleTagRelation{}).Error; err != nil {
		return err
	}
	for _, name := range tags {
		var tag models.StyleTag
		err := db.Where("name = ?", name).First(&tag).Error
		if err == gorm.ErrRecordNotFound {
			tag = models.StyleTag{Name: name}
			if err := db.Create(&tag).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if err := db.Create(&models.StyleTagRelation{StyleID: styleID, TagID: tag.ID}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDemoAppointments(db *gorm.DB, base time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem, styles []models.Style) error {
	if len(members) < 3 || len(techs) < 2 || len(services) < 3 {
		return nil
	}
	return ensureAppointment(db, "DEMO-APPT-001", members[0], techs[0], []models.ServiceItem{services[1]}, ptrStyle(styles, 0), base.Add(11*time.Hour), models.AppointmentStatusConfirmed)
}

func ptrStyle(styles []models.Style, idx int) *uint64 {
	if len(styles) <= idx {
		return nil
	}
	return &styles[idx].ID
}

func ensureAppointment(db *gorm.DB, note string, member models.Member, tech models.Technician, services []models.ServiceItem, styleID *uint64, start time.Time, status models.AppointmentStatus) error {
	var row models.Appointment
	err := db.Where("note = ?", note).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	end := start
	for _, s := range services {
		end = end.Add(time.Duration(s.DurationMinutes) * time.Minute)
	}
	if err == gorm.ErrRecordNotFound {
		row = models.Appointment{MemberID: &member.ID, GuestName: member.Name, GuestPhone: member.Phone, TechnicianID: tech.ID, StyleID: styleID, StartAt: start, EndAt: end, Status: status, Note: note}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	} else {
		if err := db.Model(&models.Appointment{}).Where("id = ?", row.ID).Updates(map[string]any{
			"member_id":     &member.ID,
			"guest_name":    member.Name,
			"guest_phone":   member.Phone,
			"technician_id": tech.ID,
			"style_id":      styleID,
			"start_at":      start,
			"end_at":        end,
			"status":        status,
		}).Error; err != nil {
			return err
		}
		if err := db.Where("appointment_id = ?", row.ID).Delete(&models.AppointmentItem{}).Error; err != nil {
			return err
		}
	}
	for _, s := range services {
		if err := db.Create(&models.AppointmentItem{AppointmentID: row.ID, ServiceItemID: s.ID, Quantity: 1}).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedDemoOrders(db *gorm.DB, base time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem, inventory []models.InventoryItem, styles []models.Style) error {
	if len(members) < 4 || len(techs) < 3 || len(services) < 4 || len(inventory) < 5 {
		return nil
	}
	orders := []struct {
		Receipt string
		Member  *models.Member
		Guest   string
		Phone   string
		Tech    models.Technician
		Items   []models.ServiceItem
		Product *models.InventoryItem
		Method  models.PaymentMethod
		PaidAt  time.Time
		Status  models.OrderStatus
		StyleID *uint64
	}{
		{"DEMO-ORDER-001", &members[0], "", "", techs[0], []models.ServiceItem{services[1]}, &inventory[3], models.PaymentMethodWeChat, base.Add(12*time.Hour + 30*time.Minute), models.OrderStatusPaid, ptrStyle(styles, 0)},
		{"DEMO-ORDER-002", &members[1], "", "", techs[1], []models.ServiceItem{services[2]}, nil, models.PaymentMethodCash, base.Add(14 * time.Hour), models.OrderStatusPaid, ptrStyle(styles, 2)},
		{"DEMO-ORDER-003", &members[2], "", "", techs[2], []models.ServiceItem{services[4]}, &inventory[4], models.PaymentMethodAlipay, base.Add(-24*time.Hour + 16*time.Hour), models.OrderStatusPaid, nil},
		{"DEMO-ORDER-004", nil, "散客-王小姐", "13888880001", techs[3], []models.ServiceItem{services[0], services[4]}, nil, models.PaymentMethodMixed, base.Add(17 * time.Hour), models.OrderStatusPaid, ptrStyle(styles, 1)},
		{"DEMO-ORDER-005", &members[3], "", "", techs[0], []models.ServiceItem{services[0]}, nil, models.PaymentMethodCash, base.Add(19 * time.Hour), models.OrderStatusPending, nil},
	}
	for _, o := range orders {
		if err := ensureOrder(db, o.Receipt, o.Member, o.Guest, o.Phone, o.Tech, o.Items, o.Product, o.Method, o.PaidAt, o.Status, o.StyleID); err != nil {
			return err
		}
	}
	return nil
}

func ensureOrder(db *gorm.DB, receipt string, member *models.Member, guestName, guestPhone string, tech models.Technician, services []models.ServiceItem, product *models.InventoryItem, method models.PaymentMethod, paidAt time.Time, status models.OrderStatus, styleID *uint64) error {
	var row models.Order
	err := db.Where("receipt_no = ?", receipt).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}

	total := int64(0)
	manual := int64(0)
	for _, s := range services {
		total += s.PriceCents
		manual += s.ManualFeeCents
	}
	if product != nil {
		total += product.SalePriceCents
	}
	pay := total
	commission := pay/5 + manual
	var memberID *uint64
	if member != nil {
		memberID = &member.ID
		guestName = member.Name
		guestPhone = member.Phone
	}
	var paidPtr *time.Time
	if status == models.OrderStatusPaid {
		paidPtr = &paidAt
	}

	if err == gorm.ErrRecordNotFound {
		row = models.Order{
			ReceiptNo: receipt, TechnicianID: tech.ID, MemberID: memberID, GuestName: guestName, GuestPhone: guestPhone,
			Source: "pos", StyleID: styleID, Status: status, PaymentMethod: method, PaidAt: paidPtr,
			TotalCents: total, PayCents: pay, CommissionCents: commission, Note: "演示订单",
		}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	} else {
		if err := db.Model(&models.Order{}).Where("id = ?", row.ID).Updates(map[string]any{
			"technician_id":    tech.ID,
			"member_id":        memberID,
			"guest_name":       guestName,
			"guest_phone":      guestPhone,
			"style_id":         styleID,
			"status":           status,
			"payment_method":   method,
			"paid_at":          paidPtr,
			"total_cents":      total,
			"pay_cents":        pay,
			"commission_cents": commission,
			"note":             "演示订单",
		}).Error; err != nil {
			return err
		}
		if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderItem{}).Error; err != nil {
			return err
		}
		if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderPayment{}).Error; err != nil {
			return err
		}
		if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderProductItem{}).Error; err != nil {
			return err
		}
	}
	for _, s := range services {
		sub := s.PriceCents
		if err := db.Create(&models.OrderItem{
			OrderID: row.ID, ServiceItemID: s.ID, TechnicianID: tech.ID, Quantity: 1,
			UnitPriceCents: s.PriceCents, SubtotalCents: sub, AllocatedPayCents: sub,
			ManualFeeCents: s.ManualFeeCents, CommissionCents: sub/5 + s.ManualFeeCents,
		}).Error; err != nil {
			return err
		}
	}
	if product != nil {
		if err := db.Create(&models.OrderProductItem{
			OrderID: row.ID, InventoryItemID: product.ID, TechnicianID: tech.ID, Quantity: 1,
			UnitPriceCents: product.SalePriceCents, SubtotalCents: product.SalePriceCents,
			AllocatedPayCents: product.SalePriceCents, CommissionCents: product.SalePriceCents / 10,
		}).Error; err != nil {
			return err
		}
		_ = ensureInventoryMovement(db, product.ID, models.InventoryMovementTypeOut, models.InventoryMovementReasonSale, -1, product.StockQty+1, product.StockQty, paidAt, "DEMO-SALE-"+receipt)
	}
	if status == models.OrderStatusPaid {
		if method == models.PaymentMethodMixed {
			p1 := pay / 2
			if err := createOrderPayment(db, row.ID, models.PaymentMethodCash, p1, paidAt); err != nil {
				return err
			}
			if err := createOrderPayment(db, row.ID, models.PaymentMethodWeChat, pay-p1, paidAt); err != nil {
				return err
			}
		} else {
			if err := createOrderPayment(db, row.ID, method, pay, paidAt); err != nil {
				return err
			}
		}
	}
	return nil
}

func createOrderPayment(db *gorm.DB, orderID uint64, method models.PaymentMethod, amount int64, at time.Time) error {
	return db.Create(&models.OrderPayment{OrderID: orderID, Method: method, AmountCents: amount, OccurredAt: at, Note: "演示支付"}).Error
}

func seedDemoMemberAssets(db *gorm.DB, base time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem) error {
	if len(members) < 2 || len(techs) == 0 || len(services) == 0 {
		return nil
	}
	prod, err := ensurePackageProduct(db, "手部护理 6 次卡", &services[4%len(services)].ID, 6, 58800, 1, 180)
	if err != nil {
		return err
	}
	if err := ensureMemberPackage(db, members[0].ID, prod.ID, 7, 5, base.AddDate(0, 0, -12), base.AddDate(0, 4, 0)); err != nil {
		return err
	}
	tpl, err := ensureCouponTemplate(db, "新客护理抵扣券", models.CouponTypeAmount, 5000, 0, 12800, 45)
	if err != nil {
		return err
	}
	if err := ensureMemberCoupon(db, members[1].ID, tpl.ID, "DEMO-CP-0001", base.AddDate(0, 0, -5), base.AddDate(0, 0, 14)); err != nil {
		return err
	}
	if err := ensureRechargeCampaign(db, "会员日充值赠送", base); err != nil {
		return err
	}
	return ensureWalletTransactions(db, base, members[0], techs[0])
}

func ensurePackageProduct(db *gorm.DB, name string, serviceID *uint64, times int32, price int64, gift int32, days int32) (models.PackageProduct, error) {
	var row models.PackageProduct
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.PackageProduct{Name: name, ServiceItemID: serviceID, TotalTimes: times, PriceCents: price, GiftTimes: gift, ValidDays: days, IsActive: true, Note: "演示套餐"}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.PackageProduct{}).Where("id = ?", row.ID).Updates(map[string]any{
		"service_item_id": serviceID,
		"total_times":     times,
		"price_cents":     price,
		"gift_times":      gift,
		"valid_days":      days,
		"is_active":       true,
		"note":            "演示套餐",
	}).Error
	return row, err
}

func ensureMemberPackage(db *gorm.DB, memberID, productID uint64, total, remaining int32, boughtAt, expiresAt time.Time) error {
	var row models.MemberPackage
	err := db.Where("member_id = ? AND product_id = ?", memberID, productID).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.MemberPackage{MemberID: memberID, ProductID: productID, TotalTimes: total, RemainingTimes: remaining, BoughtAt: boughtAt, ExpiresAt: &expiresAt, Status: "active", Note: "演示会员套餐"}
		return db.Create(&row).Error
	}
	return db.Model(&models.MemberPackage{}).Where("id = ?", row.ID).Updates(map[string]any{
		"total_times":     total,
		"remaining_times": remaining,
		"bought_at":       boughtAt,
		"expires_at":      &expiresAt,
		"status":          "active",
	}).Error
}

func ensureCouponTemplate(db *gorm.DB, name string, typ models.CouponType, amount int64, rate float64, minSpend int64, validDays int32) (models.CouponTemplate, error) {
	var row models.CouponTemplate
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.CouponTemplate{Name: name, Type: typ, AmountCents: amount, DiscountRate: rate, MinSpendCents: minSpend, ValidDays: validDays, IsActive: true, AllowStackManualDiscount: true, AllowStackPackage: true, AllowStackPoints: true, Note: "演示卡券"}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.CouponTemplate{}).Where("id = ?", row.ID).Updates(map[string]any{
		"type":                        typ,
		"amount_cents":                amount,
		"discount_rate":               rate,
		"min_spend_cents":             minSpend,
		"valid_days":                  validDays,
		"is_active":                   true,
		"allow_stack_manual_discount": true,
		"allow_stack_package":         true,
		"allow_stack_points":          true,
	}).Error
	return row, err
}

func ensureMemberCoupon(db *gorm.DB, memberID, templateID uint64, code string, issuedAt, expiresAt time.Time) error {
	var row models.MemberCoupon
	err := db.Where("code = ?", code).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.MemberCoupon{MemberID: memberID, TemplateID: templateID, Code: code, Status: models.CouponStatusUnused, IssuedAt: issuedAt, ExpiresAt: &expiresAt, Note: "演示卡券"}
		return db.Create(&row).Error
	}
	return db.Model(&models.MemberCoupon{}).Where("id = ?", row.ID).Updates(map[string]any{
		"member_id":   memberID,
		"template_id": templateID,
		"status":      models.CouponStatusUnused,
		"issued_at":   issuedAt,
		"expires_at":  &expiresAt,
		"used_at":     nil,
	}).Error
}

func ensureRechargeCampaign(db *gorm.DB, name string, base time.Time) error {
	var row models.RechargeCampaign
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	start := base.AddDate(0, -1, 0)
	end := base.AddDate(0, 2, 0)
	if err == gorm.ErrRecordNotFound {
		row = models.RechargeCampaign{Name: name, StartAt: &start, EndAt: &end, DayOfMonth: 8, IsActive: true, Note: "演示充值活动"}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	} else if err := db.Model(&models.RechargeCampaign{}).Where("id = ?", row.ID).Updates(map[string]any{"start_at": &start, "end_at": &end, "day_of_month": 8, "is_active": true}).Error; err != nil {
		return err
	}
	if err := db.Where("campaign_id = ?", row.ID).Delete(&models.RechargeCampaignTier{}).Error; err != nil {
		return err
	}
	return db.Create(&[]models.RechargeCampaignTier{
		{CampaignID: row.ID, PayCentsThreshold: 50000, GiftCents: 5000},
		{CampaignID: row.ID, PayCentsThreshold: 100000, GiftCents: 15000},
	}).Error
}

func ensureWalletTransactions(db *gorm.DB, base time.Time, member models.Member, tech models.Technician) error {
	var cnt int64
	if err := db.Model(&models.RechargeOrder{}).Where("note = ?", "DEMO-RECHARGE-001").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt == 0 {
		paidAt := base.AddDate(0, 0, -7).Add(18 * time.Hour)
		if err := db.Create(&models.RechargeOrder{MemberID: member.ID, TechnicianID: tech.ID, PayCents: 100000, GiftCents: 15000, CommissionCents: 3000, PaymentMethod: models.PaymentMethodWeChat, Status: "paid", PaidAt: &paidAt, Note: "DEMO-RECHARGE-001"}).Error; err != nil {
			return err
		}
		if err := db.Create(&models.WalletTransaction{MemberID: member.ID, Type: models.WalletTxnTypeRecharge, DeltaCents: 115000, BalanceAfterCents: 268000, GiftAfterCents: 28000, Note: "DEMO-RECHARGE-001", OccurredAt: paidAt}).Error; err != nil {
			return err
		}
	}
	var pcnt int64
	if err := db.Model(&models.PointsTransaction{}).Where("note = ?", "DEMO-POINTS-001").Count(&pcnt).Error; err != nil {
		return err
	}
	if pcnt == 0 {
		return db.Create(&models.PointsTransaction{MemberID: member.ID, Type: models.PointsTxnTypeEarn, Delta: 300, After: 3680, Note: "DEMO-POINTS-001", OccurredAt: base.AddDate(0, 0, -3).Add(18 * time.Hour)}).Error
	}
	return nil
}

func seedDemoFinance(db *gorm.DB, base time.Time) error {
	incomeCat, err := ensureLedgerCategory(db, models.LedgerTypeIncome, "其他收入", 10)
	if err != nil {
		return err
	}
	expenseCat, err := ensureLedgerCategory(db, models.LedgerTypeExpense, "营销费用", 10)
	if err != nil {
		return err
	}
	if err := ensureLedgerEntry(db, "DEMO-LEDGER-IN-001", models.LedgerTypeIncome, incomeCat.ID, 6800, models.PaymentMethodCash, base.Add(10*time.Hour)); err != nil {
		return err
	}
	if err := ensureLedgerEntry(db, "DEMO-LEDGER-OUT-001", models.LedgerTypeExpense, expenseCat.ID, 12000, models.PaymentMethodCash, base.Add(20*time.Hour)); err != nil {
		return err
	}
	if err := ensureCashShift(db, base); err != nil {
		return err
	}
	return nil
}

func ensureLedgerCategory(db *gorm.DB, typ models.LedgerType, name string, sort int32) (models.LedgerCategory, error) {
	var row models.LedgerCategory
	err := db.Where("type = ? AND name = ?", typ, name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.LedgerCategory{Type: typ, Name: name, Sort: sort, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.LedgerCategory{}).Where("id = ?", row.ID).Updates(map[string]any{"sort": sort, "is_active": true}).Error
	return row, err
}

func ensureLedgerEntry(db *gorm.DB, note string, typ models.LedgerType, catID uint64, amount int64, method models.PaymentMethod, at time.Time) error {
	var row models.LedgerEntry
	err := db.Where("note = ?", note).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.LedgerEntry{Type: typ, CategoryID: catID, AmountCents: amount, PaymentMethod: method, OccurredAt: at, Note: note}
		return db.Create(&row).Error
	}
	return db.Model(&models.LedgerEntry{}).Where("id = ?", row.ID).Updates(map[string]any{
		"type": typ, "category_id": catID, "amount_cents": amount, "payment_method": method, "occurred_at": at,
	}).Error
}

func ensureCashShift(db *gorm.DB, base time.Time) error {
	shiftDate := dayStart(base)
	var row models.CashShift
	err := db.Where("shift_date = ?", shiftDate).First(&row).Error
	if err == nil || err != gorm.ErrRecordNotFound {
		return err
	}
	row = models.CashShift{ShiftDate: shiftDate, Status: models.CashShiftStatusOpen, OpenedAt: base.Add(9 * time.Hour), OpeningCashCents: 50000, Note: "演示开班"}
	return db.Create(&row).Error
}

func seedDemoScheduling(db *gorm.DB, base time.Time, techs []models.Technician) error {
	ws, err := ensureWorkstation(db, "一号美甲桌", "前厅")
	if err != nil {
		return err
	}
	st, err := ensureShiftTemplate(db, "早班", "10:00", "18:00")
	if err != nil {
		return err
	}
	for i, tech := range techs {
		start := base.Add(time.Duration(10+i) * time.Hour)
		end := start.Add(8 * time.Hour)
		if err := ensureSchedule(db, fmt.Sprintf("DEMO-SCHEDULE-%d", tech.ID), tech.ID, ws.ID, st.ID, start, end); err != nil {
			return err
		}
	}
	return nil
}

func ensureWorkstation(db *gorm.DB, name, room string) (models.Workstation, error) {
	var row models.Workstation
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.Workstation{Name: name, Room: room, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.Workstation{}).Where("id = ?", row.ID).Updates(map[string]any{"room": room, "is_active": true}).Error
	return row, err
}

func ensureShiftTemplate(db *gorm.DB, name, start, end string) (models.ShiftTemplate, error) {
	var row models.ShiftTemplate
	err := db.Where("name = ?", name).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.ShiftTemplate{Name: name, StartTime: start, EndTime: end, IsActive: true}
		return row, db.Create(&row).Error
	}
	err = db.Model(&models.ShiftTemplate{}).Where("id = ?", row.ID).Updates(map[string]any{"start_time": start, "end_time": end, "is_active": true}).Error
	return row, err
}

func ensureSchedule(db *gorm.DB, note string, techID, workstationID, shiftTemplateID uint64, start, end time.Time) error {
	var row models.TechnicianSchedule
	err := db.Where("note = ?", note).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.TechnicianSchedule{TechnicianID: techID, WorkstationID: &workstationID, ShiftTemplateID: &shiftTemplateID, StartAt: start, EndAt: end, Note: note}
		return db.Create(&row).Error
	}
	return db.Model(&models.TechnicianSchedule{}).Where("id = ?", row.ID).Updates(map[string]any{
		"technician_id":     techID,
		"workstation_id":    &workstationID,
		"shift_template_id": &shiftTemplateID,
		"start_at":          start,
		"end_at":            end,
	}).Error
}

func seedDemoSystem(db *gorm.DB, base time.Time, members []models.Member) error {
	if err := ensureStore(db); err != nil {
		return err
	}
	if err := ensureCareConfig(db); err != nil {
		return err
	}
	ch, err := ensureNotificationChannel(db)
	if err != nil {
		return err
	}
	if len(members) > 0 {
		if err := ensureOutbox(db, ch.ID, members[0], base); err != nil {
			return err
		}
		if err := ensureReview(db, members[0], base); err != nil {
			return err
		}
	}
	if err := ensureStocktake(db, base); err != nil {
		return err
	}
	if err := ensureAuditLog(db, base); err != nil {
		return err
	}
	return ensureOperationLog(db, base)
}

func ensureStore(db *gorm.DB) error {
	var row models.Store
	err := db.First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	values := map[string]any{
		"name":           "HM 美甲美睫管理演示店",
		"phone":          "021-66886688",
		"address":        "上海市静安区灵感路 88 号 2F",
		"business_hours": "10:00-22:00",
		"notice":         "欢迎预约体验，演示数据可重复生成。",
	}
	if err == gorm.ErrRecordNotFound {
		row = models.Store{Name: values["name"].(string), Phone: values["phone"].(string), Address: values["address"].(string), BusinessHours: values["business_hours"].(string), Notice: values["notice"].(string)}
		return db.Create(&row).Error
	}
	return db.Model(&models.Store{}).Where("id = ?", row.ID).Updates(values).Error
}

func ensureCareConfig(db *gorm.DB) error {
	var row models.CareConfig
	err := db.First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		return db.Create(&models.CareConfig{DormantDays: 30, IsActive: true}).Error
	}
	return db.Model(&models.CareConfig{}).Where("id = ?", row.ID).Updates(map[string]any{"dormant_days": 30, "is_active": true}).Error
}

func ensureNotificationChannel(db *gorm.DB) (models.NotificationChannel, error) {
	var row models.NotificationChannel
	err := db.Where("name = ?", "演示 Webhook").First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.NotificationChannel{Name: "演示 Webhook", Type: models.NotificationChannelTypeWebhook, EndpointURL: "https://example.com/webhook", IsActive: false, Note: "演示通道，不会真实发送"}
		if err := db.Create(&row).Error; err != nil {
			return row, err
		}
		err = db.Model(&models.NotificationChannel{}).Where("id = ?", row.ID).Update("is_active", false).Error
		row.IsActive = false
		return row, err
	}
	err = db.Model(&models.NotificationChannel{}).Where("id = ?", row.ID).Updates(map[string]any{"type": models.NotificationChannelTypeWebhook, "endpoint_url": "https://example.com/webhook", "is_active": false, "note": "演示通道，不会真实发送"}).Error
	return row, err
}

func ensureOutbox(db *gorm.DB, channelID uint64, member models.Member, base time.Time) error {
	var cnt int64
	if err := db.Model(&models.NotificationOutbox{}).Where("title = ?", "DEMO-生日提醒").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	return db.Create(&models.NotificationOutbox{ChannelID: channelID, Kind: "birthday", MemberID: &member.ID, Target: member.Phone, Title: "DEMO-生日提醒", PayloadJSON: `{"message":"生日月客户关怀"}`, Status: models.NotificationStatusPending}).Error
}

func ensureReview(db *gorm.DB, member models.Member, base time.Time) error {
	var cnt int64
	if err := db.Model(&models.Review{}).Where("content = ?", "DEMO-服务很细致，颜色也很显白。").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	return db.Create(&models.Review{MemberID: &member.ID, Phone: member.Phone, Rating: 5, Content: "DEMO-服务很细致，颜色也很显白。", ImagesCSV: "/uploads/demo/review-1.jpg", IsPublic: true}).Error
}

func ensureStocktake(db *gorm.DB, base time.Time) error {
	var item models.InventoryItem
	if err := db.Where("barcode = ?", "D-MAT-001").First(&item).Error; err != nil {
		return nil
	}
	var row models.Stocktake
	err := db.Where("note = ?", "DEMO-STOCKTAKE-001").First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		row = models.Stocktake{OccurredAt: base.AddDate(0, 0, -1).Add(21 * time.Hour), Status: "draft", Note: "DEMO-STOCKTAKE-001"}
		if err := db.Create(&row).Error; err != nil {
			return err
		}
	} else if err := db.Where("stocktake_id = ?", row.ID).Delete(&models.StocktakeItem{}).Error; err != nil {
		return err
	}
	return db.Create(&models.StocktakeItem{StocktakeID: row.ID, ItemID: item.ID, SystemQty: item.StockQty, CountedQty: item.StockQty - 1, DiffQty: -1, Reason: "sample"}).Error
}

func ensureAuditLog(db *gorm.DB, base time.Time) error {
	var cnt int64
	if err := db.Model(&models.AuditLog{}).Where("action = ?", "demo_seed").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	return db.Create(&models.AuditLog{Action: "demo_seed", Entity: "system", Reason: "演示数据初始化", BeforeJSON: `{}`, AfterJSON: `{"ok":true}`, OccurredAt: base}).Error
}

func ensureOperationLog(db *gorm.DB, base time.Time) error {
	var cnt int64
	if err := db.Model(&models.OperationLog{}).Where("path = ?", "/api/v1/demo_seed").Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return ensureDemoServerExceptionLog(db, base)
	}
	if err := db.Create(&models.OperationLog{Method: "POST", Path: "/api/v1/demo_seed", StatusCode: 200, RequestBody: `{}`, Note: "演示操作日志", OccurredAt: base}).Error; err != nil {
		return err
	}
	return ensureDemoServerExceptionLog(db, base)
}

func ensureDemoServerExceptionLog(db *gorm.DB, base time.Time) error {
	const note = "DEMO-SERVER-EXCEPTION-001"
	var row models.OperationLog
	err := db.Where("note = ?", note).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	at := time.Now().Add(-15 * time.Minute)
	if err == gorm.ErrRecordNotFound {
		return db.Create(&models.OperationLog{
			UserID:      1,
			RoleCode:    "owner",
			Method:      "GET",
			Path:        "/api/v1/orders",
			StatusCode:  500,
			RequestBody: "",
			Note:        note,
			OccurredAt:  at,
		}).Error
	}
	return db.Model(&models.OperationLog{}).Where("id = ?", row.ID).Updates(map[string]any{
		"user_id":     1,
		"role_code":   "owner",
		"method":      "GET",
		"path":        "/api/v1/orders",
		"status_code": int32(500),
		"occurred_at": at,
	}).Error
}

func demoSummary(db *gorm.DB) DemoSummary {
	var s DemoSummary
	_ = db.Model(&models.Member{}).Where("phone LIKE ?", "139000100%").Count(&s.Members).Error
	_ = db.Model(&models.Technician{}).Where("phone LIKE ?", "139000200%").Count(&s.Technicians).Error
	_ = db.Model(&models.ServiceItem{}).Where("name IN ?", []string{"日式单色美甲", "猫眼晕染套餐", "自然款美睫", "仙子毛加密", "手部深层护理"}).Count(&s.ServiceItems).Error
	_ = db.Model(&models.Order{}).Where("receipt_no LIKE ?", "DEMO-ORDER-%").Count(&s.Orders).Error
	_ = db.Model(&models.Appointment{}).Where("note LIKE ?", "DEMO-APPT-%").Count(&s.Appointments).Error
	_ = db.Model(&models.InventoryItem{}).Where("barcode LIKE ?", "D-%").Count(&s.Inventory).Error
	_ = db.Model(&models.InventorySupplier{}).Where("name IN ?", []string{"星野甲艺供应链", "森目美睫耗材", "云朵零售精品"}).Count(&s.Suppliers).Error
	_ = db.Model(&models.PurchaseOrder{}).Where("note LIKE ?", "DEMO-PO-%").Count(&s.Purchases).Error
	_ = db.Model(&models.Style{}).Where("name IN ?", []string{"银河猫眼晕染", "奶茶法式短甲", "自然仙子毛"}).Count(&s.Styles).Error
	_ = db.Model(&models.LedgerEntry{}).Where("note LIKE ?", "DEMO-LEDGER-%").Count(&s.LedgerEntries).Error
	return s
}

func findByName[T any](rows []T, getName func(T) string, name string) (T, bool) {
	var zero T
	for _, row := range rows {
		if strings.EqualFold(getName(row), name) {
			return row, true
		}
	}
	return zero, false
}
