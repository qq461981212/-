package httpapi

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

func isConfirmedAppointmentStatus(status models.AppointmentStatus) bool {
	return status == models.AppointmentStatusConfirmed || status == models.AppointmentStatusBooked
}

func fillAppointmentCustomerSnapshot(db *gorm.DB, appt *models.Appointment) {
	if appt == nil || appt.MemberID == nil || *appt.MemberID == 0 {
		return
	}
	if strings.TrimSpace(appt.GuestName) != "" && strings.TrimSpace(appt.GuestPhone) != "" {
		return
	}
	var member models.Member
	if err := db.First(&member, *appt.MemberID).Error; err != nil {
		return
	}
	if strings.TrimSpace(appt.GuestName) == "" {
		appt.GuestName = member.Name
	}
	if strings.TrimSpace(appt.GuestPhone) == "" {
		appt.GuestPhone = member.Phone
	}
}

func notifyPendingAppointmentForStaff(db *gorm.DB, appt models.Appointment) {
	target := appointmentTechnicianTarget(db, appt.TechnicianID)
	enqueueAppointmentNotification(db, "appointment_pending_staff", appt, target, "新预约待确认", nil)
}

func notifyConfirmedAppointmentForCustomer(db *gorm.DB, appt models.Appointment) {
	target, memberID := appointmentCustomerTarget(db, appt)
	enqueueAppointmentNotification(db, "appointment_confirmed_customer", appt, target, "预约已确认", memberID)
}

func appointmentTechnicianTarget(db *gorm.DB, technicianID uint64) string {
	if technicianID == 0 {
		return ""
	}
	var tech models.Technician
	if err := db.First(&tech, technicianID).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(tech.Phone)
}

func appointmentCustomerTarget(db *gorm.DB, appt models.Appointment) (string, *uint64) {
	if strings.TrimSpace(appt.GuestPhone) != "" {
		return strings.TrimSpace(appt.GuestPhone), appt.MemberID
	}
	if appt.MemberID == nil || *appt.MemberID == 0 {
		return "", nil
	}
	var member models.Member
	if err := db.First(&member, *appt.MemberID).Error; err != nil {
		return "", appt.MemberID
	}
	return strings.TrimSpace(member.Phone), appt.MemberID
}

func enqueueAppointmentNotification(db *gorm.DB, kind string, appt models.Appointment, target string, title string, memberID *uint64) {
	target = strings.TrimSpace(target)
	if target == "" {
		return
	}
	var ch models.NotificationChannel
	if readyChannel, err := firstReadyNotificationChannel(db); err != nil {
		return
	} else {
		ch = readyChannel
	}
	payload := map[string]any{
		"appointment_id": appt.ID,
		"member_id":      appt.MemberID,
		"guest_name":     appt.GuestName,
		"guest_phone":    appt.GuestPhone,
		"technician_id":  appt.TechnicianID,
		"start_at":       appt.StartAt,
		"end_at":         appt.EndAt,
		"status":         appt.Status,
	}
	b, _ := json.Marshal(payload)
	out := models.NotificationOutbox{
		ChannelID:   ch.ID,
		Kind:        kind,
		MemberID:    memberID,
		Target:      target,
		Title:       title,
		PayloadJSON: string(b),
		Status:      models.NotificationStatusPending,
	}
	if err := db.Create(&out).Error; err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	code, _, err := sendToChannel(ctx, ch, map[string]any{
		"kind":      out.Kind,
		"member_id": out.MemberID,
		"target":    out.Target,
		"title":     out.Title,
		"payload":   payload,
	})
	if err != nil || code < 200 || code >= 300 {
		msg := "http status not ok"
		if err != nil {
			msg = err.Error()
		}
		_ = db.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
			"status":     models.NotificationStatusFailed,
			"last_error": msg,
		}).Error
		return
	}
	now := time.Now()
	_ = db.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
		"status":     models.NotificationStatusSent,
		"sent_at":    &now,
		"last_error": "",
	}).Error
}
