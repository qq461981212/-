package seed

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

// TVDemoSummary reports data ensured for the big-screen view date.
type TVDemoSummary struct {
	Date           string `json:"date"`
	Orders         int    `json:"orders"`
	Appointments   int    `json:"appointments"`
	ServiceRecords int    `json:"service_records"`
	PendingOrders  int    `json:"pending_orders"`
	Refunds        int    `json:"refunds"`
	NewMembers     int    `json:"new_members"`
}

// InitTVDemoData creates a dense same-day dataset for /tv visual checks.
func InitTVDemoData(db *gorm.DB, day time.Time) (*TVDemoSummary, error) {
	if day.IsZero() {
		day = time.Now()
	}
	day = dayStart(day)
	summary := &TVDemoSummary{Date: day.Format("2006-01-02")}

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

		members, err := seedMonthlyMembers(tx, day.AddDate(0, -2, 0), []models.MemberLevel{regular, vip, svip})
		if err != nil {
			return err
		}
		newMembers, err := seedTVNewMembers(tx, day, []models.MemberLevel{regular, vip, svip})
		if err != nil {
			return err
		}
		members = append(members, newMembers...)
		summary.NewMembers = len(newMembers)

		techs, err := seedDemoTechnicians(tx, day)
		if err != nil {
			return err
		}
		services, err := seedDemoServices(tx)
		if err != nil {
			return err
		}
		inventory, err := seedDemoInventory(tx, day)
		if err != nil {
			return err
		}
		styles, err := seedDemoStyles(tx, services)
		if err != nil {
			return err
		}
		if len(members) == 0 || len(techs) == 0 || len(services) == 0 {
			return fmt.Errorf("tv demo needs members, technicians and services")
		}

		events := buildTVEvents(day, members, techs, services, inventory, styles)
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
				if err := recomputeMonthlyMemberStats(tx, event.Member.ID); err != nil {
					return err
				}
			}
			if err := ensureMonthlyInventoryMovements(tx, event, order.ID, inventory); err != nil {
				return err
			}
			summary.Orders++
			summary.Appointments++
			summary.ServiceRecords++
		}

		pendingOrders, err := ensureTVPendingOrders(tx, day, members, techs, services)
		if err != nil {
			return err
		}
		refunds, err := ensureTVRefunds(tx, day, members, techs, services)
		if err != nil {
			return err
		}
		pipeline, err := ensureTVPipelineAppointments(tx, day, members, techs, services, styles)
		if err != nil {
			return err
		}
		summary.PendingOrders = pendingOrders
		summary.Refunds = refunds
		summary.Appointments += pipeline
		return nil
	})
	if err != nil {
		return nil, err
	}
	return summary, nil
}

func seedTVNewMembers(db *gorm.DB, day time.Time, levels []models.MemberLevel) ([]models.Member, error) {
	names := []string{"乔一桐", "郁清秋", "黎小鱼", "舒可可", "安若晨", "纪南星", "祝晚音", "石甜甜"}
	out := make([]models.Member, 0, len(names))
	for i, name := range names {
		phone := fmt.Sprintf("136%08d", 26070900+i)
		birthday := time.Date(1994+i%7, time.Month(1+i%12), 3+i%20, 0, 0, 0, 0, time.Local)
		row := models.Member{
			Name:          name,
			Phone:         phone,
			Gender:        "female",
			Birthday:      &birthday,
			MemberLevelID: levels[i%len(levels)].ID,
			Source:        []string{"今日公众号预约", "门店路过", "朋友推荐", "小红书种草"}[i%4],
			Note:          "TV-DEMO 今日新增客户",
			Preferences:   []string{"新客偏自然款", "想尝试猫眼", "护理体验客户", "喜欢显白短甲"}[i%4],
			IsActive:      true,
		}
		member, err := ensureMonthlyMember(db, row, day.Add(time.Duration(9+i)*time.Hour))
		if err != nil {
			return nil, err
		}
		if err := tagMember(db, member.ID, "月度演示", "活动敏感"); err != nil {
			return nil, err
		}
		out = append(out, member)
	}
	return out, nil
}

func buildTVEvents(day time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem, inventory []models.InventoryItem, styles []models.Style) []monthlyEvent {
	hourBuckets := []struct {
		Hour  int
		Count int
	}{
		{9, 1}, {10, 3}, {11, 4}, {12, 2}, {13, 5}, {14, 6}, {15, 5},
		{16, 4}, {17, 5}, {18, 4}, {19, 3}, {20, 2}, {21, 1},
	}
	events := make([]monthlyEvent, 0, 45)
	idx := 0
	for _, bucket := range hourBuckets {
		for j := 0; j < bucket.Count; j++ {
			minute := []int{0, 8, 16, 24, 32, 40}[j%6]
			start := day.Add(time.Duration(bucket.Hour)*time.Hour + time.Duration(minute)*time.Minute)
			member := &members[(idx*5+j)%len(members)]
			if idx%13 == 0 {
				member = nil
			}
			guestName := ""
			guestPhone := ""
			if member == nil {
				guestName = fmt.Sprintf("大屏散客-%02d", idx+1)
				guestPhone = fmt.Sprintf("135%08d", 26070900+idx)
			}
			eventServices := monthlyServiceBundle(idx, 20, services)
			duration := monthlyDuration(eventServices, idx, 20)
			product := monthlyProduct(idx+2, inventory)
			total, serviceTotal := monthlyTotal(member != nil, eventServices, product)
			pay := applyMonthlyDiscount(total, 20, day.Day()+idx%3, len(eventServices) > 1)
			servicePay := pay
			if product != nil && total > 0 {
				servicePay = max64(0, pay-(pay*product.SalePriceCents/total))
			}
			key := fmt.Sprintf("TV-DEMO-%s-%03d", day.Format("20060102"), idx+1)
			events = append(events, monthlyEvent{
				Key: key, MonthIndex: 20, OrderIndex: idx, At: start, Member: member,
				GuestName: guestName, GuestPhone: guestPhone, Tech: techs[(idx+j)%len(techs)],
				Services: eventServices, StyleID: ptrStyle(styles, idx%maxInt(1, len(styles))),
				Product: product, Payment: monthlyPayment(idx, 20), TotalCents: total,
				PayCents: pay, ServicePay: min64(serviceTotal, servicePay),
				Discount: max64(0, total-pay), DurationMins: duration,
			})
			idx++
		}
	}
	return events
}

func ensureTVPendingOrders(db *gorm.DB, day time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem) (int, error) {
	count := 5
	for i := 0; i < count; i++ {
		member := members[(i*7)%len(members)]
		svc := services[(i+1)%len(services)]
		at := day.Add(time.Duration(18+i) * time.Hour)
		receipt := fmt.Sprintf("TV-DEMO-PENDING-%s-%02d", day.Format("20060102"), i+1)
		total := svc.PriceCents
		if svc.MemberPriceCents > 0 {
			total = svc.MemberPriceCents
		}
		var row models.Order
		err := db.Where("receipt_no = ?", receipt).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return i, err
		}
		if err == gorm.ErrRecordNotFound {
			row = models.Order{
				ReceiptNo: receipt, TechnicianID: techs[i%len(techs)].ID, MemberID: &member.ID,
				GuestName: member.Name, GuestPhone: member.Phone, Source: "pos", Status: models.OrderStatusPending,
				PaymentMethod: models.PaymentMethodOther, TotalCents: total, PayCents: total,
				CommissionCents: total / 5, Note: "TV-DEMO 大屏挂单",
			}
			row.CreatedAt = at
			row.UpdatedAt = at
			if err := db.Create(&row).Error; err != nil {
				return i, err
			}
		} else {
			if err := db.Model(&models.Order{}).Where("id = ?", row.ID).Updates(map[string]any{
				"technician_id": techs[i%len(techs)].ID,
				"member_id":     member.ID,
				"guest_name":    member.Name,
				"guest_phone":   member.Phone,
				"status":        models.OrderStatusPending,
				"paid_at":       nil,
				"total_cents":   total,
				"pay_cents":     total,
				"note":          "TV-DEMO 大屏挂单",
			}).Error; err != nil {
				return i, err
			}
			if err := db.Where("order_id = ?", row.ID).Delete(&models.OrderItem{}).Error; err != nil {
				return i, err
			}
		}
		if err := db.Create(&models.OrderItem{
			OrderID: row.ID, ServiceItemID: svc.ID, TechnicianID: techs[i%len(techs)].ID, Quantity: 1,
			UnitPriceCents: total, SubtotalCents: total, AllocatedPayCents: 0,
			ManualFeeCents: svc.ManualFeeCents, CommissionCents: svc.ManualFeeCents,
		}).Error; err != nil {
			return i, err
		}
	}
	return count, nil
}

func ensureTVRefunds(db *gorm.DB, day time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem) (int, error) {
	count := 2
	for i := 0; i < count; i++ {
		member := members[(i*9+3)%len(members)]
		svc := services[(i+2)%len(services)]
		refundedAt := day.Add(time.Duration(15+i*2) * time.Hour)
		receipt := fmt.Sprintf("TV-DEMO-REFUND-%s-%02d", day.Format("20060102"), i+1)
		total := svc.PriceCents
		if svc.MemberPriceCents > 0 {
			total = svc.MemberPriceCents
		}
		var row models.Order
		err := db.Where("receipt_no = ?", receipt).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return i, err
		}
		if err == gorm.ErrRecordNotFound {
			row = models.Order{
				ReceiptNo: receipt, TechnicianID: techs[i%len(techs)].ID, MemberID: &member.ID,
				GuestName: member.Name, GuestPhone: member.Phone, Source: "pos", Status: models.OrderStatusRefunded,
				PaymentMethod: models.PaymentMethodWeChat, PaidAt: &refundedAt, RefundedAt: &refundedAt,
				RefundCents: total, RefundMethod: string(models.PaymentMethodWeChat), RefundOccurredAt: &refundedAt,
				TotalCents: total, PayCents: total, CommissionCents: total / 5, Note: "TV-DEMO 大屏退款",
			}
			row.CreatedAt = refundedAt
			row.UpdatedAt = refundedAt
			if err := db.Create(&row).Error; err != nil {
				return i, err
			}
		} else if err := db.Model(&models.Order{}).Where("id = ?", row.ID).Updates(map[string]any{
			"status":             models.OrderStatusRefunded,
			"refunded_at":        &refundedAt,
			"refund_cents":       total,
			"refund_method":      string(models.PaymentMethodWeChat),
			"refund_occurred_at": &refundedAt,
			"note":               "TV-DEMO 大屏退款",
		}).Error; err != nil {
			return i, err
		}
	}
	return count, nil
}

func ensureTVPipelineAppointments(db *gorm.DB, day time.Time, members []models.Member, techs []models.Technician, services []models.ServiceItem, styles []models.Style) (int, error) {
	count := 8
	for i := 0; i < count; i++ {
		member := members[(i*4+1)%len(members)]
		tech := techs[i%len(techs)]
		svc := services[(i+2)%len(services)]
		start := day.Add(time.Duration(10+i) * time.Hour)
		status := models.AppointmentStatusPending
		end := start
		if i%3 != 0 {
			status = models.AppointmentStatusConfirmed
			end = start.Add(time.Duration(maxInt(60, int(svc.DurationMinutes))) * time.Minute)
		}
		note := fmt.Sprintf("TV-DEMO-PIPELINE-%s-%02d", day.Format("20060102"), i+1)
		var row models.Appointment
		err := db.Where("note = ?", note).First(&row).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return i, err
		}
		if err == gorm.ErrRecordNotFound {
			row = models.Appointment{
				MemberID: &member.ID, GuestName: member.Name, GuestPhone: member.Phone, StyleID: ptrStyle(styles, i),
				TechnicianID: tech.ID, StartAt: start, EndAt: end, Status: status, Note: note,
			}
			if err := db.Create(&row).Error; err != nil {
				return i, err
			}
		} else if err := db.Model(&models.Appointment{}).Where("id = ?", row.ID).Updates(map[string]any{
			"member_id": member.ID, "guest_name": member.Name, "guest_phone": member.Phone,
			"style_id": ptrStyle(styles, i), "technician_id": tech.ID, "start_at": start, "end_at": end, "status": status,
		}).Error; err != nil {
			return i, err
		}
		if err := db.Where("appointment_id = ?", row.ID).Delete(&models.AppointmentItem{}).Error; err != nil {
			return i, err
		}
		if err := db.Create(&models.AppointmentItem{AppointmentID: row.ID, ServiceItemID: svc.ID, Quantity: 1}).Error; err != nil {
			return i, err
		}
	}
	return count, nil
}
