package seed

import (
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

// MonthlyDemoSummary reports rows ensured by InitMonthlyDemoData.
type MonthlyDemoSummary struct {
	Months             int `json:"months"`
	Members            int `json:"members"`
	Appointments       int `json:"appointments"`
	Orders             int `json:"orders"`
	ServiceRecords     int `json:"service_records"`
	LedgerEntries      int `json:"ledger_entries"`
	InventoryMovements int `json:"inventory_movements"`
	Pipeline           int `json:"pipeline_appointments"`
}

type monthlyEvent struct {
	Key          string
	MonthIndex   int
	OrderIndex   int
	At           time.Time
	Member       *models.Member
	GuestName    string
	GuestPhone   string
	Tech         models.Technician
	Services     []models.ServiceItem
	StyleID      *uint64
	Product      *models.InventoryItem
	Payment      models.PaymentMethod
	TotalCents   int64
	PayCents     int64
	ServicePay   int64
	Discount     int64
	DurationMins int
}

// InitMonthlyDemoData seeds repeatable business activity from startMonth to end.
// It never clears existing data and keys all generated rows with MONTHLY-DEMO.
func InitMonthlyDemoData(db *gorm.DB, startMonth, end time.Time) (*MonthlyDemoSummary, error) {
	if startMonth.IsZero() {
		startMonth = time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local)
	}
	if end.IsZero() {
		end = time.Now()
	}
	startMonth = monthStart(startMonth)
	endMonth := monthStart(end)
	if endMonth.Before(startMonth) {
		endMonth = startMonth
	}

	summary := &MonthlyDemoSummary{}
	err := db.Transaction(func(tx *gorm.DB) error {
		regular, err := ensureMemberLevel(tx, "普通会员", 1.00, 0, true)
		if err != nil {
			return err
		}
		vip, err := ensureMemberLevel(tx, "银卡会员", 0.95, 1, false)
		if err != nil {
			return err
		}
		svip, err := ensureMemberLevel(tx, "金卡会员", 0.90, 1.5, false)
		if err != nil {
			return err
		}

		for _, tag := range []string{"月度演示", "高复购", "猫眼偏好", "自然睫毛", "护理偏好", "活动敏感", "沉睡预警"} {
			if _, err := ensureCustomerTag(tx, tag); err != nil {
				return err
			}
		}
		if _, err := ensureMemberSegment(tx, "月度演示客户", "", "月度演示"); err != nil {
			return err
		}
		if _, err := ensureMemberSegment(tx, "活动敏感客户", "", "活动敏感"); err != nil {
			return err
		}

		members, err := seedMonthlyMembers(tx, startMonth, []models.MemberLevel{regular, vip, svip})
		if err != nil {
			return err
		}
		summary.Members = len(members)

		techs, err := seedDemoTechnicians(tx, end)
		if err != nil {
			return err
		}
		services, err := seedDemoServices(tx)
		if err != nil {
			return err
		}
		inventory, err := seedDemoInventory(tx, end)
		if err != nil {
			return err
		}
		styles, err := seedDemoStyles(tx, services)
		if err != nil {
			return err
		}
		if len(members) == 0 || len(techs) == 0 || len(services) == 0 {
			return fmt.Errorf("monthly demo needs members, technicians and services")
		}

		expenseCats, incomeCat, err := ensureMonthlyLedgerCategories(tx)
		if err != nil {
			return err
		}

		memberIDs := map[uint64]bool{}
		for month := startMonth; !month.After(endMonth); month = month.AddDate(0, 1, 0) {
			monthIdx := monthDiff(startMonth, month)
			summary.Months++
			events := buildMonthlyEvents(month, monthIdx, end, members, techs, services, inventory, styles)
			for _, event := range events {
				appointment, err := ensureMonthlyAppointment(tx, event)
				if err != nil {
					return err
				}
				order, err := ensureMonthlyOrder(tx, event, appointment.ID)
				if err != nil {
					return err
				}
				if _, err := ensureMonthlyServiceRecord(tx, event, appointment.ID, order.ID); err != nil {
					return err
				}
				if event.Member != nil {
					memberIDs[event.Member.ID] = true
				}
				if err := ensureMonthlyInventoryMovements(tx, event, order.ID, inventory); err != nil {
					return err
				}
				summary.Appointments++
				summary.Orders++
				summary.ServiceRecords++
				summary.InventoryMovements += 1
				if event.Product != nil {
					summary.InventoryMovements += 1
				}
			}
			if err := ensureMonthlyLedger(tx, month, monthIdx, expenseCats, incomeCat); err != nil {
				return err
			}
			summary.LedgerEntries += 4
		}

		for id := range memberIDs {
			if err := recomputeMonthlyMemberStats(tx, id); err != nil {
				return err
			}
		}
		pipeline, err := ensureMonthlyPipelineAppointments(tx, end, members, techs, services, styles)
		if err != nil {
			return err
		}
		summary.Pipeline = pipeline
		summary.Appointments += pipeline
		return nil
	})
	if err != nil {
		return nil, err
	}
	return summary, nil
}

func seedMonthlyMembers(db *gorm.DB, start time.Time, levels []models.MemberLevel) ([]models.Member, error) {
	names := []string{
		"陆知夏", "沈南初", "温予棠", "宋清梨", "江月白", "许南栀", "林照眠", "周晚晴",
		"陈半夏", "顾星禾", "唐鹿鸣", "叶听澜", "何若溪", "苏小满", "姜知意", "梁浅",
		"赵云舒", "韩静姝", "夏安然", "孟以宁", "白芷晴", "程软软", "余念安", "秦若羽",
		"邱晚棠", "罗一禾", "丁若乔", "范清欢", "钟可颂", "魏予甜", "潘雨眠", "马星言",
		"高以沫", "田暖暖", "袁知微", "贺一宁", "薛云朵", "蒋南烟", "邓希希", "龙小雅",
	}
	prefs := []string{"偏爱裸粉和短甲", "喜欢猫眼晕染", "偏自然仙子毛", "喜欢法式细闪", "常做手部护理", "活动价会主动复购"}
	out := make([]models.Member, 0, len(names))
	for i, name := range names {
		level := levels[i%len(levels)]
		phone := fmt.Sprintf("137%08d", 25060000+i)
		createdAt := start.AddDate(0, i%14, (i*3)%24).Add(time.Duration(10+i%8) * time.Hour)
		birthday := time.Date(1991+i%9, time.Month(1+i%12), 2+i%24, 0, 0, 0, 0, time.Local)
		row := models.Member{
			Name:          name,
			Phone:         phone,
			Gender:        "female",
			Birthday:      &birthday,
			MemberLevelID: level.ID,
			Source:        []string{"公众号预约", "老客转介绍", "小红书", "大众点评", "微信私聊"}[i%5],
			Note:          "MONTHLY-DEMO 客户档案",
			Preferences:   prefs[i%len(prefs)],
			IsActive:      true,
		}
		member, err := ensureMonthlyMember(db, row, createdAt)
		if err != nil {
			return nil, err
		}
		tags := []string{"月度演示"}
		switch i % 6 {
		case 0:
			tags = append(tags, "高复购", "猫眼偏好")
		case 1:
			tags = append(tags, "自然睫毛")
		case 2:
			tags = append(tags, "护理偏好")
		case 3:
			tags = append(tags, "活动敏感")
		case 4:
			tags = append(tags, "沉睡预警")
		}
		if err := tagMember(db, member.ID, tags...); err != nil {
			return nil, err
		}
		out = append(out, member)
	}
	return out, nil
}

func ensureMonthlyMember(db *gorm.DB, it models.Member, createdAt time.Time) (models.Member, error) {
	var row models.Member
	err := db.Where("phone = ?", it.Phone).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	if err == gorm.ErrRecordNotFound {
		it.CreatedAt = createdAt
		it.UpdatedAt = createdAt
		return it, db.Create(&it).Error
	}
	err = db.Model(&models.Member{}).Where("id = ?", row.ID).Updates(map[string]any{
		"name":            it.Name,
		"gender":          it.Gender,
		"birthday":        it.Birthday,
		"member_level_id": it.MemberLevelID,
		"source":          it.Source,
		"preferences":     mergeMonthlyText(row.Preferences, it.Preferences, 255),
		"is_active":       true,
	}).Error
	if err != nil {
		return row, err
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func buildMonthlyEvents(month time.Time, monthIdx int, end time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem, inventory []models.InventoryItem, styles []models.Style) []monthlyEvent {
	limitDay := daysInMonth(month)
	if sameMonth(month, end) {
		limitDay = maxInt(1, minInt(limitDay, end.Day()))
	}
	target := 9 + monthIdx + (monthIdx%4)*2
	if sameMonth(month, end) {
		target = minInt(target, maxInt(5, limitDay+2))
	}
	events := make([]monthlyEvent, 0, target)
	for i := 0; i < target; i++ {
		day := 1 + ((i*3 + monthIdx*2) % limitDay)
		hour := 10 + ((i + monthIdx) % 9)
		minute := []int{0, 10, 20, 30, 40, 50}[(i+monthIdx)%6]
		start := time.Date(month.Year(), month.Month(), day, hour, minute, 0, 0, time.Local)
		if start.After(end) {
			start = end.Add(-2 * time.Hour)
		}

		tech := techs[(i+monthIdx)%len(techs)]
		eventServices := monthlyServiceBundle(i, monthIdx, services)
		duration := monthlyDuration(eventServices, i, monthIdx)
		finish := start.Add(time.Duration(duration) * time.Minute)
		member := &members[(i*3+monthIdx)%len(members)]
		guestName := ""
		guestPhone := ""
		if (i+monthIdx)%9 == 0 {
			member = nil
			guestName = fmt.Sprintf("散客-%02d月%02d", int(month.Month()), i+1)
			guestPhone = fmt.Sprintf("138%08d", 25060000+monthIdx*100+i)
		}

		product := monthlyProduct(i, inventory)
		total, serviceTotal := monthlyTotal(member != nil, eventServices, product)
		pay := applyMonthlyDiscount(total, monthIdx, day, len(eventServices) > 1)
		servicePay := pay
		if product != nil && total > 0 {
			productPart := pay * product.SalePriceCents / total
			servicePay = max64(0, pay-productPart)
		}
		key := fmt.Sprintf("MONTHLY-DEMO-%04d%02d-%03d", month.Year(), month.Month(), i+1)
		styleID := ptrStyle(styles, (i+monthIdx)%maxInt(1, len(styles)))
		events = append(events, monthlyEvent{
			Key: key, MonthIndex: monthIdx, OrderIndex: i, At: start, Member: member,
			GuestName: guestName, GuestPhone: guestPhone, Tech: tech, Services: eventServices,
			StyleID: styleID, Product: product, Payment: monthlyPayment(i, monthIdx),
			TotalCents: total, PayCents: pay, ServicePay: min64(serviceTotal, servicePay),
			Discount: max64(0, total-pay), DurationMins: duration,
		})
		_ = finish
	}
	return events
}

func monthlyServiceBundle(i, monthIdx int, services []models.ServiceItem) []models.ServiceItem {
	if len(services) == 0 {
		return nil
	}
	pick := func(idx int) models.ServiceItem { return services[idx%len(services)] }
	switch (i + monthIdx) % 7 {
	case 0:
		return []models.ServiceItem{pick(1), pick(4)}
	case 3:
		return []models.ServiceItem{pick(0), pick(4)}
	case 5:
		return []models.ServiceItem{pick(2), pick(4)}
	default:
		return []models.ServiceItem{pick(i + monthIdx)}
	}
}

func monthlyDuration(services []models.ServiceItem, i, monthIdx int) int {
	total := 0
	for _, svc := range services {
		total += int(svc.DurationMinutes)
	}
	if total <= 0 {
		total = 70
	}
	delta := []int{-12, -5, 0, 8, 16, 22}[(i+monthIdx)%6]
	return maxInt(35, total+delta)
}

func monthlyProduct(i int, inventory []models.InventoryItem) *models.InventoryItem {
	if i%6 != 2 {
		return nil
	}
	for idx := range inventory {
		if inventory[idx].Type == models.InventoryItemTypeProduct && inventory[idx].SalePriceCents > 0 {
			return &inventory[idx]
		}
	}
	return nil
}

func monthlyTotal(hasMember bool, services []models.ServiceItem, product *models.InventoryItem) (int64, int64) {
	serviceTotal := int64(0)
	for _, svc := range services {
		price := svc.PriceCents
		if hasMember && svc.MemberPriceCents > 0 {
			price = svc.MemberPriceCents
		}
		serviceTotal += price
	}
	total := serviceTotal
	if product != nil {
		total += product.SalePriceCents
	}
	return total, serviceTotal
}

func applyMonthlyDiscount(total int64, monthIdx, day int, combo bool) int64 {
	discount := int64(0)
	if combo {
		discount += total / 10
	}
	if monthIdx%3 == 1 {
		discount += total * 6 / 100
	}
	if day == 8 || day == 18 || day == 28 {
		discount += 3000
	}
	pay := total - discount
	pay = int64(math.Round(float64(pay)/100.0)) * 100
	return max64(6800, pay)
}

func monthlyPayment(i, monthIdx int) models.PaymentMethod {
	methods := []models.PaymentMethod{models.PaymentMethodWeChat, models.PaymentMethodAlipay, models.PaymentMethodCash, models.PaymentMethodBank, models.PaymentMethodMixed}
	return methods[(i+monthIdx)%len(methods)]
}

func ensureMonthlyAppointment(db *gorm.DB, event monthlyEvent) (models.Appointment, error) {
	start := event.At
	finish := event.At.Add(time.Duration(event.DurationMins) * time.Minute)
	var memberID *uint64
	name := event.GuestName
	phone := event.GuestPhone
	if event.Member != nil {
		memberID = &event.Member.ID
		name = event.Member.Name
		phone = event.Member.Phone
	}
	note := "APPT-" + event.Key
	var row models.Appointment
	err := db.Where("note = ?", note).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	payload := map[string]any{
		"member_id":     memberID,
		"guest_name":    name,
		"guest_phone":   phone,
		"style_id":      event.StyleID,
		"technician_id": event.Tech.ID,
		"start_at":      start,
		"end_at":        finish,
		"status":        models.AppointmentStatusCompleted,
		"arrived_at":    &start,
		"started_at":    &start,
		"finished_at":   &finish,
		"deposit_cents": int64(0),
		"note":          note,
	}
	if err == gorm.ErrRecordNotFound {
		row = models.Appointment{
			MemberID: memberID, GuestName: name, GuestPhone: phone, StyleID: event.StyleID,
			TechnicianID: event.Tech.ID, StartAt: start, EndAt: finish, Status: models.AppointmentStatusCompleted,
			ArrivedAt: &start, StartedAt: &start, FinishedAt: &finish, Note: note,
		}
		row.CreatedAt = start.Add(-24 * time.Hour)
		row.UpdatedAt = finish
		if err := db.Create(&row).Error; err != nil {
			return row, err
		}
	} else {
		if err := db.Model(&models.Appointment{}).Where("id = ?", row.ID).Updates(payload).Error; err != nil {
			return row, err
		}
		if err := db.Where("appointment_id = ?", row.ID).Delete(&models.AppointmentItem{}).Error; err != nil {
			return row, err
		}
	}
	for _, svc := range event.Services {
		if err := db.Create(&models.AppointmentItem{AppointmentID: row.ID, ServiceItemID: svc.ID, Quantity: 1}).Error; err != nil {
			return row, err
		}
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func ensureMonthlyOrder(db *gorm.DB, event monthlyEvent, appointmentID uint64) (models.Order, error) {
	paidAt := event.At.Add(time.Duration(event.DurationMins+8) * time.Minute)
	var memberID *uint64
	name := event.GuestName
	phone := event.GuestPhone
	if event.Member != nil {
		memberID = &event.Member.ID
		name = event.Member.Name
		phone = event.Member.Phone
	}
	receipt := event.Key
	manual := int64(0)
	for _, svc := range event.Services {
		manual += svc.ManualFeeCents
	}
	commission := event.PayCents/5 + manual
	var row models.Order
	err := db.Where("receipt_no = ?", receipt).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	updates := map[string]any{
		"technician_id":    event.Tech.ID,
		"member_id":        memberID,
		"guest_name":       name,
		"guest_phone":      phone,
		"source":           "appointment",
		"appointment_id":   &appointmentID,
		"style_id":         event.StyleID,
		"status":           models.OrderStatusPaid,
		"payment_method":   event.Payment,
		"paid_at":          &paidAt,
		"total_cents":      event.TotalCents,
		"discount_cents":   event.Discount,
		"rounding_cents":   int64(0),
		"pay_cents":        event.PayCents,
		"commission_cents": commission,
		"note":             "MONTHLY-DEMO 月度经营演示订单",
	}
	if err == gorm.ErrRecordNotFound {
		row = models.Order{
			ReceiptNo: receipt, TechnicianID: event.Tech.ID, MemberID: memberID, GuestName: name, GuestPhone: phone,
			Source: "appointment", AppointmentID: &appointmentID, StyleID: event.StyleID, Status: models.OrderStatusPaid,
			PaymentMethod: event.Payment, PaidAt: &paidAt, TotalCents: event.TotalCents, DiscountCents: event.Discount,
			PayCents: event.PayCents, CommissionCents: commission, Note: "MONTHLY-DEMO 月度经营演示订单",
		}
		row.CreatedAt = paidAt
		row.UpdatedAt = paidAt
		if err := db.Create(&row).Error; err != nil {
			return row, err
		}
	} else {
		if err := db.Model(&models.Order{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			return row, err
		}
		if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderItem{}).Error; err != nil {
			return row, err
		}
		if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderProductItem{}).Error; err != nil {
			return row, err
		}
		if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderPayment{}).Error; err != nil {
			return row, err
		}
	}
	if err := createMonthlyOrderItems(db, row.ID, event); err != nil {
		return row, err
	}
	if err := createMonthlyOrderPayments(db, row.ID, event.Payment, event.PayCents, paidAt); err != nil {
		return row, err
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func createMonthlyOrderItems(db *gorm.DB, orderID uint64, event monthlyEvent) error {
	total := int64(0)
	for _, svc := range event.Services {
		price := svc.PriceCents
		if event.Member != nil && svc.MemberPriceCents > 0 {
			price = svc.MemberPriceCents
		}
		total += price
	}
	if event.Product != nil {
		total += event.Product.SalePriceCents
	}
	remaining := event.PayCents
	for i, svc := range event.Services {
		price := svc.PriceCents
		if event.Member != nil && svc.MemberPriceCents > 0 {
			price = svc.MemberPriceCents
		}
		allocated := event.PayCents * price / max64(1, total)
		if i == len(event.Services)-1 && event.Product == nil {
			allocated = remaining
		}
		remaining -= allocated
		if err := db.Create(&models.OrderItem{
			OrderID: orderID, ServiceItemID: svc.ID, TechnicianID: event.Tech.ID, Quantity: 1,
			UnitPriceCents: price, SubtotalCents: price, AllocatedPayCents: allocated,
			ManualFeeCents: svc.ManualFeeCents, CommissionCents: allocated/5 + svc.ManualFeeCents,
		}).Error; err != nil {
			return err
		}
	}
	if event.Product != nil {
		allocated := max64(0, remaining)
		if err := db.Create(&models.OrderProductItem{
			OrderID: orderID, InventoryItemID: event.Product.ID, TechnicianID: event.Tech.ID, Quantity: 1,
			UnitPriceCents: event.Product.SalePriceCents, SubtotalCents: event.Product.SalePriceCents,
			AllocatedPayCents: allocated, CommissionCents: allocated / 10,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func createMonthlyOrderPayments(db *gorm.DB, orderID uint64, method models.PaymentMethod, amount int64, at time.Time) error {
	if method != models.PaymentMethodMixed {
		return db.Create(&models.OrderPayment{OrderID: orderID, Method: method, AmountCents: amount, OccurredAt: at, Note: "MONTHLY-DEMO 支付"}).Error
	}
	first := amount / 2
	if err := db.Create(&models.OrderPayment{OrderID: orderID, Method: models.PaymentMethodWeChat, AmountCents: first, OccurredAt: at, Note: "MONTHLY-DEMO 组合支付"}).Error; err != nil {
		return err
	}
	return db.Create(&models.OrderPayment{OrderID: orderID, Method: models.PaymentMethodCash, AmountCents: amount - first, OccurredAt: at, Note: "MONTHLY-DEMO 组合支付"}).Error
}

func ensureMonthlyServiceRecord(db *gorm.DB, event monthlyEvent, appointmentID, orderID uint64) (models.ServiceRecord, error) {
	start := event.At
	finish := event.At.Add(time.Duration(event.DurationMins) * time.Minute)
	var memberID *uint64
	name := event.GuestName
	phone := event.GuestPhone
	if event.Member != nil {
		memberID = &event.Member.ID
		name = event.Member.Name
		phone = event.Member.Phone
	}
	note := "SR-" + event.Key
	pref := []string{"本次偏好：裸粉短甲", "本次偏好：猫眼晕染", "本次偏好：自然卷翘", "本次偏好：法式细闪", "本次偏好：护理后保湿"}[(event.OrderIndex+event.MonthIndex)%5]
	contra := ""
	if (event.OrderIndex+event.MonthIndex)%11 == 0 {
		contra = "胶水气味敏感，需加强通风"
	}
	next := []string{"建议 3 周后补色", "建议下次尝试奶茶法式", "建议 4 周后补睫", "建议活动期做手部护理", "建议提前预留 2 小时"}[(event.OrderIndex+event.MonthIndex)%5]

	var row models.ServiceRecord
	err := db.Where("note = ?", note).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return row, err
	}
	updates := map[string]any{
		"appointment_id":        &appointmentID,
		"order_id":              &orderID,
		"member_id":             memberID,
		"guest_name":            name,
		"guest_phone":           phone,
		"technician_id":         event.Tech.ID,
		"started_at":            &start,
		"finished_at":           &finish,
		"duration_minutes":      int32(event.DurationMins),
		"actual_pay_cents":      event.ServicePay,
		"preference_note":       pref,
		"contraindication_note": contra,
		"next_suggestion":       next,
		"note":                  note,
	}
	if err == gorm.ErrRecordNotFound {
		row = models.ServiceRecord{
			AppointmentID: &appointmentID, OrderID: &orderID, MemberID: memberID, GuestName: name, GuestPhone: phone,
			TechnicianID: event.Tech.ID, StartedAt: &start, FinishedAt: &finish, DurationMinutes: int32(event.DurationMins),
			ActualPayCents: event.ServicePay, PreferenceNote: pref, ContraindicationNote: contra, NextSuggestion: next, Note: note,
		}
		row.CreatedAt = finish
		row.UpdatedAt = finish
		if err := db.Create(&row).Error; err != nil {
			return row, err
		}
	} else {
		if err := db.Model(&models.ServiceRecord{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
			return row, err
		}
		if err := db.Where("service_record_id = ?", row.ID).Delete(&models.ServiceRecordItem{}).Error; err != nil {
			return row, err
		}
	}
	remaining := event.ServicePay
	for i, svc := range event.Services {
		pay := event.ServicePay / int64(len(event.Services))
		if i == len(event.Services)-1 {
			pay = remaining
		}
		remaining -= pay
		if err := db.Create(&models.ServiceRecordItem{ServiceRecordID: row.ID, ServiceItemID: svc.ID, Quantity: 1, PayCents: pay}).Error; err != nil {
			return row, err
		}
	}
	if memberID != nil && *memberID > 0 {
		if err := applyMonthlyServiceRecordToMember(db, *memberID, pref, contra, next); err != nil {
			return row, err
		}
	}
	_ = db.First(&row, row.ID).Error
	return row, nil
}

func applyMonthlyServiceRecordToMember(db *gorm.DB, memberID uint64, pref, contra, next string) error {
	var member models.Member
	if err := db.First(&member, memberID).Error; err != nil {
		return err
	}
	updates := map[string]any{
		"preferences": mergeMonthlyText(member.Preferences, strings.TrimPrefix(pref, "本次偏好："), 255),
		"note":        mergeMonthlyText(member.Note, "下次建议："+next, 255),
	}
	if contra != "" {
		updates["contraindications"] = mergeMonthlyText(member.Contraindications, contra, 255)
	}
	return db.Model(&models.Member{}).Where("id = ?", memberID).Updates(updates).Error
}

func ensureMonthlyInventoryMovements(db *gorm.DB, event monthlyEvent, orderID uint64, inventory []models.InventoryItem) error {
	consume := firstMaterial(inventory, event.OrderIndex+event.MonthIndex)
	if consume != nil {
		note := "MONTHLY-DEMO-CONSUME-" + event.Key
		before := int64(300 - event.MonthIndex*8 - event.OrderIndex)
		after := before - 1
		if err := ensureInventoryMovement(db, consume.ID, models.InventoryMovementTypeOut, models.InventoryMovementReasonConsume, -1, before, after, event.At.Add(time.Duration(event.DurationMins)*time.Minute), note); err != nil {
			return err
		}
		_ = db.Model(&models.InventoryMovement{}).Where("note = ?", note).Update("related_order_id", orderID).Error
	}
	if event.Product != nil {
		note := "MONTHLY-DEMO-SALE-" + event.Key
		before := int64(120 - event.MonthIndex*2 - event.OrderIndex/3)
		after := before - 1
		if err := ensureInventoryMovement(db, event.Product.ID, models.InventoryMovementTypeOut, models.InventoryMovementReasonSale, -1, before, after, event.At.Add(time.Duration(event.DurationMins+8)*time.Minute), note); err != nil {
			return err
		}
		_ = db.Model(&models.InventoryMovement{}).Where("note = ?", note).Update("related_order_id", orderID).Error
	}
	return nil
}

func firstMaterial(inventory []models.InventoryItem, offset int) *models.InventoryItem {
	materials := make([]models.InventoryItem, 0)
	for _, it := range inventory {
		if it.Type == models.InventoryItemTypeMaterial {
			materials = append(materials, it)
		}
	}
	if len(materials) == 0 {
		return nil
	}
	return &materials[offset%len(materials)]
}

func ensureMonthlyLedgerCategories(db *gorm.DB) (map[string]models.LedgerCategory, models.LedgerCategory, error) {
	expenseNames := map[string]int32{"房租水电": 20, "营销投放": 30, "耗材采购": 40}
	expense := map[string]models.LedgerCategory{}
	for name, sort := range expenseNames {
		cat, err := ensureLedgerCategory(db, models.LedgerTypeExpense, name, sort)
		if err != nil {
			return nil, models.LedgerCategory{}, err
		}
		expense[name] = cat
	}
	income, err := ensureLedgerCategory(db, models.LedgerTypeIncome, "团购平台结算", 20)
	if err != nil {
		return nil, models.LedgerCategory{}, err
	}
	return expense, income, nil
}

func ensureMonthlyLedger(db *gorm.DB, month time.Time, monthIdx int, expense map[string]models.LedgerCategory, income models.LedgerCategory) error {
	ym := month.Format("200601")
	rows := []struct {
		note   string
		typ    models.LedgerType
		catID  uint64
		amount int64
		method models.PaymentMethod
		day    int
	}{
		{fmt.Sprintf("MONTHLY-DEMO-LEDGER-%s-RENT", ym), models.LedgerTypeExpense, expense["房租水电"].ID, 480000 + int64(monthIdx%3)*20000, models.PaymentMethodBank, 2},
		{fmt.Sprintf("MONTHLY-DEMO-LEDGER-%s-MARKETING", ym), models.LedgerTypeExpense, expense["营销投放"].ID, 80000 + int64(monthIdx)*9000, models.PaymentMethodWeChat, 9},
		{fmt.Sprintf("MONTHLY-DEMO-LEDGER-%s-PURCHASE", ym), models.LedgerTypeExpense, expense["耗材采购"].ID, 160000 + int64(monthIdx%5)*26000, models.PaymentMethodBank, 16},
		{fmt.Sprintf("MONTHLY-DEMO-LEDGER-%s-GROUPON", ym), models.LedgerTypeIncome, income.ID, 88000 + int64(monthIdx%6)*12000, models.PaymentMethodWeChat, 23},
	}
	for _, row := range rows {
		at := month.AddDate(0, 0, minInt(row.day, daysInMonth(month))-1).Add(15 * time.Hour)
		if err := ensureLedgerEntry(db, row.note, row.typ, row.catID, row.amount, row.method, at); err != nil {
			return err
		}
	}
	return nil
}

func ensureMonthlyPipelineAppointments(db *gorm.DB, now time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem, styles []models.Style) (int, error) {
	if len(members) < 4 || len(techs) == 0 || len(services) == 0 {
		return 0, nil
	}
	count := 0
	base := dayStart(now)
	statuses := []models.AppointmentStatus{models.AppointmentStatusPending, models.AppointmentStatusConfirmed, models.AppointmentStatusConfirmed, models.AppointmentStatusPending}
	for i, status := range statuses {
		member := members[(i*5)%len(members)]
		tech := techs[i%len(techs)]
		svc := services[(i+1)%len(services)]
		start := base.AddDate(0, 0, i/2).Add(time.Duration(11+i*2) * time.Hour)
		end := start
		if status != models.AppointmentStatusPending {
			end = start.Add(time.Duration(maxInt(60, int(svc.DurationMinutes))) * time.Minute)
		}
		note := fmt.Sprintf("MONTHLY-DEMO-PIPELINE-%s-%02d", base.Format("20060102"), i+1)
		var row models.Appointment
		err := db.Where("note = ?", note).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return count, err
		}
		if err == gorm.ErrRecordNotFound {
			row = models.Appointment{
				MemberID: &member.ID, GuestName: member.Name, GuestPhone: member.Phone, StyleID: ptrStyle(styles, i),
				TechnicianID: tech.ID, StartAt: start, EndAt: end, Status: status, Note: note,
			}
			if err := db.Create(&row).Error; err != nil {
				return count, err
			}
		} else {
			if err := db.Model(&models.Appointment{}).Where("id = ?", row.ID).Updates(map[string]any{
				"member_id": member.ID, "guest_name": member.Name, "guest_phone": member.Phone, "style_id": ptrStyle(styles, i),
				"technician_id": tech.ID, "start_at": start, "end_at": end, "status": status,
			}).Error; err != nil {
				return count, err
			}
			if err := db.Where("appointment_id = ?", row.ID).Delete(&models.AppointmentItem{}).Error; err != nil {
				return count, err
			}
		}
		if err := db.Create(&models.AppointmentItem{AppointmentID: row.ID, ServiceItemID: svc.ID, Quantity: 1}).Error; err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func recomputeMonthlyMemberStats(tx *gorm.DB, memberID uint64) error {
	var count int64
	if err := tx.Model(&models.ServiceRecord{}).Where("member_id = ?", memberID).Count(&count).Error; err != nil {
		return err
	}
	var total int64
	if err := tx.Model(&models.ServiceRecord{}).Where("member_id = ?", memberID).Select("COALESCE(SUM(actual_pay_cents),0)").Scan(&total).Error; err != nil {
		return err
	}
	var last models.ServiceRecord
	var lastAt *time.Time
	if err := tx.Where("member_id = ?", memberID).Order("COALESCE(finished_at, started_at, created_at) DESC, id DESC").First(&last).Error; err == nil {
		if last.FinishedAt != nil {
			lastAt = last.FinishedAt
		} else if last.StartedAt != nil {
			lastAt = last.StartedAt
		} else {
			lastAt = &last.CreatedAt
		}
	} else if err != gorm.ErrRecordNotFound {
		return err
	}
	return tx.Model(&models.Member{}).Where("id = ?", memberID).Updates(map[string]any{
		"service_count": count, "total_spend_cents": total, "last_visit_at": lastAt,
	}).Error
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

func monthDiff(start, month time.Time) int {
	return (month.Year()-start.Year())*12 + int(month.Month()-start.Month())
}

func daysInMonth(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
}

func sameMonth(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month()
}

func mergeMonthlyText(existing, addition string, maxLen int) string {
	existing = strings.TrimSpace(existing)
	addition = strings.TrimSpace(addition)
	if addition == "" {
		return truncateMonthlyRunes(existing, maxLen)
	}
	for _, part := range strings.Split(existing, "；") {
		if strings.TrimSpace(part) == addition {
			return truncateMonthlyRunes(existing, maxLen)
		}
	}
	if existing == "" {
		return truncateMonthlyRunes(addition, maxLen)
	}
	return truncateMonthlyRunes(existing+"；"+addition, maxLen)
}

func truncateMonthlyRunes(s string, maxLen int) string {
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	return string(r[:maxLen])
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
