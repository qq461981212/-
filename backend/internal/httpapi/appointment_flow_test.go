package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"vip-system/internal/models"
)

func TestAppointmentPendingThenConfirmLocksTimeRange(t *testing.T) {
	r, g, token, baseDate := setupDemoRouterWithDB(t)
	var receivedMu sync.Mutex
	received := make([]map[string]any, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			t.Fatalf("webhook method=%s, want POST", req.Method)
		}
		var payload map[string]any
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatalf("decode webhook payload: %v", err)
		}
		receivedMu.Lock()
		received = append(received, payload)
		receivedMu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	if err := g.Create(&models.NotificationChannel{Name: "单测通知通道", Type: models.NotificationChannelTypeWebhook, EndpointURL: server.URL, IsActive: true}).Error; err != nil {
		t.Fatalf("create notification channel: %v", err)
	}
	start := baseDate.Add(15 * time.Hour)
	end := start.Add(90 * time.Minute)
	note := "unit-test-pending-confirm"

	body := `{"phone":"13888880001","name":"预约测试","technician_id":1,"start_at":"` + start.Format(time.RFC3339) + `","items":[{"service_item_id":1,"quantity":1}],"note":"` + note + `"}`
	resp := doJSON(t, r, "", http.MethodPost, "/api/v1/public/appointments", body)
	if resp.Code != CodeOK {
		t.Fatalf("create pending code=%d msg=%s body=%v", resp.Code, resp.Message, resp.Data)
	}
	var appt models.Appointment
	if err := g.Where("note = ?", note).First(&appt).Error; err != nil {
		t.Fatalf("query appointment: %v", err)
	}
	if appt.Status != models.AppointmentStatusPending {
		t.Fatalf("status=%s, want pending", appt.Status)
	}
	if appt.GuestPhone != "13888880001" || appt.GuestName != "预约测试" {
		t.Fatalf("appointment customer snapshot name=%q phone=%q", appt.GuestName, appt.GuestPhone)
	}
	if !appt.EndAt.Equal(appt.StartAt) {
		t.Fatalf("pending end_at=%s start_at=%s, want equal placeholder", appt.EndAt, appt.StartAt)
	}
	publicListResp := doJSON(t, r, publicToken(t, "13888880001"), http.MethodGet, "/api/v1/public/appointments?phone=13888880001", "")
	publicRows := listData(t, "/api/v1/public/appointments", publicListResp.Data)
	if len(publicRows) == 0 {
		t.Fatalf("public appointments empty")
	}
	publicRow := dataMap(t, publicRows[0])
	if techName, _ := publicRow["technician_name"].(string); techName == "" {
		t.Fatalf("public appointment technician_name empty row=%#v", publicRow)
	}
	publicItems := listData(t, "/api/v1/public/appointments.items", publicRow["items"])
	if len(publicItems) == 0 {
		t.Fatalf("public appointment items empty row=%#v", publicRow)
	}
	if serviceName, _ := dataMap(t, publicItems[0])["service_name"].(string); serviceName == "" {
		t.Fatalf("public appointment service_name empty items=%#v", publicItems)
	}
	var staffNotice models.NotificationOutbox
	if err := g.Where("kind = ? AND target = ?", "appointment_pending_staff", "13900020001").First(&staffNotice).Error; err != nil {
		t.Fatalf("staff pending notification: %v", err)
	}
	if staffNotice.Status != models.NotificationStatusSent {
		t.Fatalf("staff notice status=%s, want sent", staffNotice.Status)
	}
	if staffNotice.SentAt == nil {
		t.Fatalf("staff notice sent_at is nil")
	}

	confirmBody := `{"status":"confirmed","end_at":"` + end.Format(time.RFC3339) + `"}`
	confirmResp := doJSON(t, r, token, http.MethodPut, "/api/v1/appointments/"+strconv.FormatUint(appt.ID, 10), confirmBody)
	if confirmResp.Code != CodeOK {
		t.Fatalf("confirm code=%d msg=%s body=%v", confirmResp.Code, confirmResp.Message, confirmResp.Data)
	}
	var customerNotice models.NotificationOutbox
	if err := g.Where("kind = ? AND target = ?", "appointment_confirmed_customer", "13888880001").First(&customerNotice).Error; err != nil {
		t.Fatalf("customer confirmed notification: %v", err)
	}
	if customerNotice.Status != models.NotificationStatusSent {
		t.Fatalf("customer notice status=%s, want sent", customerNotice.Status)
	}
	if customerNotice.SentAt == nil {
		t.Fatalf("customer notice sent_at is nil")
	}
	receivedMu.Lock()
	gotKinds := map[string]bool{}
	for _, payload := range received {
		if kind, _ := payload["kind"].(string); kind != "" {
			gotKinds[kind] = true
		}
	}
	receivedMu.Unlock()
	for _, want := range []string{"appointment_pending_staff", "appointment_confirmed_customer"} {
		if !gotKinds[want] {
			t.Fatalf("webhook kinds=%#v missing %s", gotKinds, want)
		}
	}

	conflictStart := start.Add(30 * time.Minute)
	conflictBody := `{"phone":"13888880002","name":"冲突测试","technician_id":1,"start_at":"` + conflictStart.Format(time.RFC3339) + `","items":[{"service_item_id":1,"quantity":1}],"note":"unit-test-conflict"}`
	conflictResp := doJSON(t, r, "", http.MethodPost, "/api/v1/public/appointments", conflictBody)
	if conflictResp.Code == CodeOK || !strings.Contains(conflictResp.Message, "已有预约") {
		t.Fatalf("conflict code=%d msg=%s body=%v", conflictResp.Code, conflictResp.Message, conflictResp.Data)
	}
}

func TestPendingAppointmentStartBlocksDuplicateAndAvailability(t *testing.T) {
	r, g, _, _ := setupDemoRouterWithDB(t)
	day := time.Now().In(time.Local).AddDate(0, 0, 1)
	start := time.Date(day.Year(), day.Month(), day.Day(), 20, 30, 0, 0, time.Local)

	body := `{"phone":"13888881001","name":"待确认占位","technician_id":1,"start_at":"` + start.Format(time.RFC3339) + `","items":[{"service_item_id":1,"quantity":1}],"note":"unit-test-pending-start-lock"}`
	resp := doJSON(t, r, "", http.MethodPost, "/api/v1/public/appointments", body)
	if resp.Code != CodeOK {
		t.Fatalf("create pending code=%d msg=%s body=%v", resp.Code, resp.Message, resp.Data)
	}
	var appt models.Appointment
	if err := g.Where("note = ?", "unit-test-pending-start-lock").First(&appt).Error; err != nil {
		t.Fatalf("created pending appointment: %v", err)
	}

	duplicateBody := `{"phone":"13888881002","name":"重复待确认","technician_id":1,"start_at":"` + start.Format(time.RFC3339) + `","items":[{"service_item_id":1,"quantity":1}],"note":"unit-test-pending-start-duplicate"}`
	duplicateResp := doJSON(t, r, "", http.MethodPost, "/api/v1/public/appointments", duplicateBody)
	if duplicateResp.Code == CodeOK || !strings.Contains(duplicateResp.Message, "已有预约") {
		t.Fatalf("duplicate pending code=%d msg=%s body=%v", duplicateResp.Code, duplicateResp.Message, duplicateResp.Data)
	}

	path := "/api/v1/public/availability?technician_id=1&date=" + start.Format("2006-01-02")
	availabilityResp := doJSON(t, r, "", http.MethodGet, path, "")
	if availabilityResp.Code != CodeOK {
		t.Fatalf("availability code=%d msg=%s body=%#v", availabilityResp.Code, availabilityResp.Message, availabilityResp.Data)
	}
	data := dataMap(t, availabilityResp.Data)
	slots := listData(t, path, data["slots"])
	blockedSlot := availabilitySlotByLabel(t, slots, "20:30")
	available, _ := blockedSlot["available"].(bool)
	reason, _ := blockedSlot["reason"].(string)
	if available || !strings.Contains(reason, "已有预约") {
		t.Fatalf("slot 20:30 available=%v reason=%q row=%#v", available, reason, blockedSlot)
	}

	excludePath := path + "&exclude_appointment_id=" + strconv.FormatUint(appt.ID, 10)
	excludeResp := doJSON(t, r, "", http.MethodGet, excludePath, "")
	if excludeResp.Code != CodeOK {
		t.Fatalf("availability exclude code=%d msg=%s body=%#v", excludeResp.Code, excludeResp.Message, excludeResp.Data)
	}
	excludeSlots := listData(t, excludePath, dataMap(t, excludeResp.Data)["slots"])
	excludedSlot := availabilitySlotByLabel(t, excludeSlots, "20:30")
	if available, _ := excludedSlot["available"].(bool); !available {
		t.Fatalf("excluded slot 20:30 available=false row=%#v", excludedSlot)
	}
}

func availabilitySlotByLabel(t *testing.T, slots []any, label string) map[string]any {
	t.Helper()
	for _, it := range slots {
		row := dataMap(t, it)
		if got, _ := row["time"].(string); got == label {
			return row
		}
	}
	t.Fatalf("slot %s not found slots=%#v", label, slots)
	return nil
}

func TestSchedulingAvailabilityBlocksPendingAppointmentInsideRange(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)
	day := time.Now().In(time.Local).AddDate(0, 0, 1)
	start := time.Date(day.Year(), day.Month(), day.Day(), 20, 30, 0, 0, time.Local)
	appt := models.Appointment{
		GuestName:    "排班检查待确认",
		GuestPhone:   "13888882001",
		TechnicianID: 1,
		StartAt:      start,
		EndAt:        start,
		Status:       models.AppointmentStatusPending,
	}
	if err := g.Create(&appt).Error; err != nil {
		t.Fatalf("create pending appointment: %v", err)
	}

	checkStart := start.Add(-30 * time.Minute)
	checkEnd := start.Add(30 * time.Minute)
	path := "/api/v1/scheduling/availability?technician_id=1&start_at=" + url.QueryEscape(checkStart.Format(time.RFC3339)) + "&end_at=" + url.QueryEscape(checkEnd.Format(time.RFC3339))
	resp := doJSON(t, r, token, http.MethodGet, path, "")
	if resp.Code != CodeOK {
		t.Fatalf("availability code=%d msg=%s body=%#v", resp.Code, resp.Message, resp.Data)
	}
	data := dataMap(t, resp.Data)
	ok, _ := data["ok"].(bool)
	reason, _ := data["reason"].(string)
	if ok || !strings.Contains(reason, "已有预约") {
		t.Fatalf("availability ok=%v reason=%q data=%#v", ok, reason, data)
	}
}

func TestServiceRecordCompletesAppointmentAndUpdatesMemberCRM(t *testing.T) {
	r, g, token, baseDate := setupDemoRouterWithDB(t)

	var appt models.Appointment
	if err := g.Where("note = ?", "DEMO-APPT-001").First(&appt).Error; err != nil {
		t.Fatalf("demo appointment: %v", err)
	}
	if appt.MemberID == nil || *appt.MemberID == 0 {
		t.Fatalf("demo appointment member empty")
	}
	finishedAt := baseDate.Add(12*time.Hour + 30*time.Minute)
	body := `{"appointment_id":` + strconv.FormatUint(appt.ID, 10) + `,"finished_at":"` + finishedAt.Format(time.RFC3339) + `","actual_pay_cents":18800,"preference_note":"喜欢显白裸粉和细闪","contraindication_note":"眼尾易敏感","next_suggestion":"下次可尝试短款猫眼","image_urls":["/uploads/images/test.png"]}`
	resp := doJSON(t, r, token, http.MethodPost, "/api/v1/service_records", body)
	if resp.Code != CodeOK {
		t.Fatalf("create service record code=%d msg=%s body=%v", resp.Code, resp.Message, resp.Data)
	}

	var completed models.Appointment
	if err := g.First(&completed, appt.ID).Error; err != nil {
		t.Fatalf("completed appointment: %v", err)
	}
	if completed.Status != models.AppointmentStatusCompleted {
		t.Fatalf("appointment status=%s, want completed", completed.Status)
	}

	var member models.Member
	if err := g.First(&member, *appt.MemberID).Error; err != nil {
		t.Fatalf("member: %v", err)
	}
	if member.ServiceCount != 1 || member.TotalSpendCents != 18800 || member.LastVisitAt == nil {
		t.Fatalf("member crm stats count=%d spend=%d last=%v", member.ServiceCount, member.TotalSpendCents, member.LastVisitAt)
	}
	if !strings.Contains(member.Preferences, "显白裸粉") || !strings.Contains(member.Contraindications, "眼尾易敏感") || !strings.Contains(member.Note, "短款猫眼") {
		t.Fatalf("member crm text preference=%q contraindication=%q note=%q", member.Preferences, member.Contraindications, member.Note)
	}

	day := baseDate.Format("2006-01-02")
	overviewResp := doJSON(t, r, token, http.MethodGet, "/api/v1/dashboard/overview?date="+day, "")
	overview := dataMap(t, overviewResp.Data)
	if got := numberID(t, overview["service_income_cents"]); got != 18800 {
		t.Fatalf("service_income_cents=%d, want 18800 overview=%#v", got, overview)
	}
	if got := numberID(t, overview["completed_services_count"]); got != 1 {
		t.Fatalf("completed_services_count=%d, want 1 overview=%#v", got, overview)
	}

	topResp := doJSON(t, r, token, http.MethodGet, "/api/v1/analytics/top_services?start="+day+"&end="+day+"&limit=5", "")
	topData := dataMap(t, topResp.Data)
	if source, _ := topData["source"].(string); source != "service_records" {
		t.Fatalf("top services source=%q, want service_records data=%#v", source, topData)
	}
	rows := listData(t, "/api/v1/analytics/top_services", topResp.Data)
	if len(rows) == 0 {
		t.Fatalf("top services empty")
	}
	first := dataMap(t, rows[0])
	if got := numberID(t, first["pay_cents"]); got != 18800 {
		t.Fatalf("top service pay_cents=%d, want 18800 row=%#v", got, first)
	}

	apptListResp := doJSON(t, r, token, http.MethodGet, "/api/v1/appointments?date="+day, "")
	apptRows := listData(t, "/api/v1/appointments", apptListResp.Data)
	var apptRow map[string]any
	for _, it := range apptRows {
		row := dataMap(t, it)
		if numberID(t, row["id"]) == appt.ID {
			apptRow = row
			break
		}
	}
	if apptRow == nil {
		t.Fatalf("completed appointment not returned in list: %#v", apptRows)
	}
	memberBrief := dataMap(t, apptRow["member"])
	if prefs, _ := memberBrief["preferences"].(string); !strings.Contains(prefs, "显白裸粉") {
		t.Fatalf("appointment member preferences=%q row=%#v", prefs, memberBrief)
	}
	lastService := dataMap(t, apptRow["last_service"])
	if suggestion, _ := lastService["next_suggestion"].(string); !strings.Contains(suggestion, "短款猫眼") {
		t.Fatalf("appointment last_service next_suggestion=%q row=%#v", suggestion, lastService)
	}
	apptItems := listData(t, "/api/v1/appointments.items", apptRow["items"])
	if len(apptItems) == 0 {
		t.Fatalf("appointment items empty row=%#v", apptRow)
	}
	itemRow := dataMap(t, apptItems[0])
	if serviceName, _ := itemRow["service_name"].(string); serviceName == "" {
		t.Fatalf("appointment item service_name empty row=%#v", itemRow)
	}
}

func TestDashboardKPIsRepeatRateIncludesServiceRecordsWithoutOrders(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	var level models.MemberLevel
	if err := g.Where("is_default = 1").First(&level).Error; err != nil {
		t.Fatalf("default level: %v", err)
	}
	member := models.Member{Name: "单测服务复购客", Phone: "13877770001", Gender: "unknown", MemberLevelID: level.ID, IsActive: true}
	if err := g.Create(&member).Error; err != nil {
		t.Fatalf("create member: %v", err)
	}

	start := time.Date(2030, 1, 10, 0, 0, 0, 0, time.Local)
	before := start.AddDate(0, 0, -5)
	inRange := start.Add(12 * time.Hour)
	records := []models.ServiceRecord{
		{MemberID: &member.ID, GuestName: member.Name, GuestPhone: member.Phone, TechnicianID: 1, FinishedAt: &before, ActualPayCents: 16800, DurationMinutes: 70},
		{MemberID: &member.ID, GuestName: member.Name, GuestPhone: member.Phone, TechnicianID: 1, FinishedAt: &inRange, ActualPayCents: 18800, DurationMinutes: 80},
	}
	if err := g.Create(&records).Error; err != nil {
		t.Fatalf("create service records: %v", err)
	}

	day := start.Format("2006-01-02")
	resp := doJSON(t, r, token, http.MethodGet, "/api/v1/dashboard/kpis?start="+day+"&end="+day, "")
	if resp.Code != CodeOK {
		t.Fatalf("dashboard kpis code=%d msg=%s body=%#v", resp.Code, resp.Message, resp.Data)
	}
	data := dataMap(t, resp.Data)
	if got := numberID(t, data["customers_total"]); got != 1 {
		t.Fatalf("customers_total=%d, want 1 data=%#v", got, data)
	}
	if got := numberID(t, data["returning_customers"]); got != 1 {
		t.Fatalf("returning_customers=%d, want 1 data=%#v", got, data)
	}
	if got := numberID(t, data["new_customers"]); got != 0 {
		t.Fatalf("new_customers=%d, want 0 data=%#v", got, data)
	}
	if repeat, _ := data["repeat_rate"].(float64); repeat != 1 {
		t.Fatalf("repeat_rate=%v, want 1 data=%#v", repeat, data)
	}
}

func TestServiceRecordDefaultsActualPayFromServicePrice(t *testing.T) {
	r, g, token, baseDate := setupDemoRouterWithDB(t)

	var member models.Member
	if err := g.Where("phone = ?", "13900010001").First(&member).Error; err != nil {
		t.Fatalf("member: %v", err)
	}
	var item models.ServiceItem
	if err := g.Where("name = ?", "日式单色美甲").First(&item).Error; err != nil {
		t.Fatalf("service item: %v", err)
	}
	wantPay := item.PriceCents
	if item.MemberPriceCents > 0 {
		wantPay = item.MemberPriceCents
	}
	finishedAt := baseDate.Add(16 * time.Hour)
	body := `{"member_id":` + strconv.FormatUint(member.ID, 10) + `,"technician_id":1,"finished_at":"` + finishedAt.Format(time.RFC3339) + `","items":[{"service_item_id":` + strconv.FormatUint(item.ID, 10) + `,"quantity":1}],"preference_note":"默认金额单测"}`
	resp := doJSON(t, r, token, http.MethodPost, "/api/v1/service_records", body)
	if resp.Code != CodeOK {
		t.Fatalf("create service record code=%d msg=%s body=%v", resp.Code, resp.Message, resp.Data)
	}

	data := dataMap(t, resp.Data)
	recordID := numberID(t, data["id"])
	var record models.ServiceRecord
	if err := g.First(&record, recordID).Error; err != nil {
		t.Fatalf("record: %v", err)
	}
	if record.ActualPayCents != wantPay {
		t.Fatalf("actual_pay_cents=%d, want %d", record.ActualPayCents, wantPay)
	}
	var updated models.Member
	if err := g.First(&updated, member.ID).Error; err != nil {
		t.Fatalf("updated member: %v", err)
	}
	if updated.TotalSpendCents != wantPay || updated.ServiceCount != 1 {
		t.Fatalf("member stats spend=%d count=%d, want spend=%d count=1", updated.TotalSpendCents, updated.ServiceCount, wantPay)
	}
}

func TestStaffCreatedAppointmentBindsCustomerByPhone(t *testing.T) {
	r, g, token, baseDate := setupDemoRouterWithDB(t)
	start := baseDate.AddDate(0, 0, 1).Add(10 * time.Hour)
	phone := "13866660001"
	body := `{"guest_phone":"` + phone + `","guest_name":"微信预约新客","technician_id":1,"start_at":"` + start.Format(time.RFC3339) + `","items":[{"service_item_id":1,"quantity":1}],"note":"staff-created-customer-bind"}`
	resp := doJSON(t, r, token, http.MethodPost, "/api/v1/appointments", body)
	if resp.Code != CodeOK {
		t.Fatalf("create staff appointment code=%d msg=%s data=%#v", resp.Code, resp.Message, resp.Data)
	}
	apptData := dataMap(t, resp.Data)
	memberID := numberID(t, apptData["member_id"])
	if memberID == 0 {
		t.Fatalf("appointment member_id empty data=%#v", apptData)
	}

	var member models.Member
	if err := g.First(&member, memberID).Error; err != nil {
		t.Fatalf("created member: %v", err)
	}
	if member.Phone != phone || member.Name != "微信预约新客" {
		t.Fatalf("member snapshot name=%q phone=%q", member.Name, member.Phone)
	}

	apptID := numberID(t, apptData["id"])
	finishedAt := start.Add(90 * time.Minute)
	recordBody := `{"appointment_id":` + strconv.FormatUint(apptID, 10) + `,"finished_at":"` + finishedAt.Format(time.RFC3339) + `","actual_pay_cents":16800,"preference_note":"喜欢自然裸色","next_suggestion":"下次可尝试日式渐变"}`
	recordResp := doJSON(t, r, token, http.MethodPost, "/api/v1/service_records", recordBody)
	if recordResp.Code != CodeOK {
		t.Fatalf("create service record code=%d msg=%s data=%#v", recordResp.Code, recordResp.Message, recordResp.Data)
	}

	var updated models.Member
	if err := g.First(&updated, memberID).Error; err != nil {
		t.Fatalf("updated member: %v", err)
	}
	if updated.ServiceCount != 1 || updated.TotalSpendCents != 16800 || updated.LastVisitAt == nil {
		t.Fatalf("member stats count=%d spend=%d last=%v", updated.ServiceCount, updated.TotalSpendCents, updated.LastVisitAt)
	}
	if !strings.Contains(updated.Preferences, "自然裸色") || !strings.Contains(updated.Note, "日式渐变") {
		t.Fatalf("member crm text preferences=%q note=%q", updated.Preferences, updated.Note)
	}
}

func TestPublicAvailabilityBlocksConfirmedAppointmentRange(t *testing.T) {
	r, g, _, _ := setupDemoRouterWithDB(t)
	day := time.Now().In(time.Local).AddDate(0, 0, 1)
	start := time.Date(day.Year(), day.Month(), day.Day(), 15, 0, 0, 0, time.Local)
	appt := models.Appointment{
		GuestName:    "可用时段测试",
		GuestPhone:   "13877770001",
		TechnicianID: 1,
		StartAt:      start,
		EndAt:        start.Add(90 * time.Minute),
		Status:       models.AppointmentStatusConfirmed,
	}
	if err := g.Create(&appt).Error; err != nil {
		t.Fatalf("create appointment: %v", err)
	}

	path := "/api/v1/public/availability?technician_id=1&date=" + start.Format("2006-01-02")
	resp := doJSON(t, r, "", http.MethodGet, path, "")
	if resp.Code != CodeOK {
		t.Fatalf("availability code=%d msg=%s body=%#v", resp.Code, resp.Message, resp.Data)
	}
	data := dataMap(t, resp.Data)
	slots := listData(t, path, data["slots"])
	availability := map[string]bool{}
	for _, it := range slots {
		row := dataMap(t, it)
		label, _ := row["time"].(string)
		available, _ := row["available"].(bool)
		availability[label] = available
	}
	for _, label := range []string{"15:00", "15:30", "16:00"} {
		if availability[label] {
			t.Fatalf("slot %s available=true, want blocked slots=%#v", label, availability)
		}
	}
	if !availability["16:30"] {
		t.Fatalf("slot 16:30 available=false, want available slots=%#v", availability)
	}
}

func doJSON(t *testing.T, r http.Handler, token, method, path, body string) Resp {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s %s http=%d body=%s", method, path, w.Code, w.Body.String())
	}
	var resp Resp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode resp: %v body=%s", err, w.Body.String())
	}
	return resp
}
