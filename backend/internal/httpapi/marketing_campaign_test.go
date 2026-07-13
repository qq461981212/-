package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"vip-system/internal/models"
)

func TestMarketingCampaignRefreshCustomersSelectsCRMTargets(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	var target models.Member
	if err := g.Where("phone = ?", "13900010001").First(&target).Error; err != nil {
		t.Fatalf("target member: %v", err)
	}
	lastVisitAt := time.Now().AddDate(0, 0, -75)
	if err := g.Model(&models.Member{}).Where("id = ?", target.ID).Updates(map[string]any{
		"service_count":     3,
		"total_spend_cents": 58800,
		"last_visit_at":     lastVisitAt,
		"preferences":       "喜欢冷调猫眼和短甲",
		"contraindications": "指缘易干",
	}).Error; err != nil {
		t.Fatalf("update target crm stats: %v", err)
	}
	var serviceItem models.ServiceItem
	if err := g.First(&serviceItem).Error; err != nil {
		t.Fatalf("query service item: %v", err)
	}
	serviceFinishedAt := time.Now().AddDate(0, 0, -60)
	record := models.ServiceRecord{
		MemberID:             &target.ID,
		GuestName:            target.Name,
		GuestPhone:           target.Phone,
		TechnicianID:         1,
		FinishedAt:           &serviceFinishedAt,
		DurationMinutes:      95,
		ActualPayCents:       32800,
		PreferenceNote:       "上次做猫眼晕染",
		ContraindicationNote: "指缘易干",
		NextSuggestion:       "下次可推护理",
	}
	if err := g.Create(&record).Error; err != nil {
		t.Fatalf("create service record: %v", err)
	}
	if err := g.Create(&models.ServiceRecordItem{ServiceRecordID: record.ID, ServiceItemID: serviceItem.ID, Quantity: 1, PayCents: 32800}).Error; err != nil {
		t.Fatalf("create service record item: %v", err)
	}

	body := `{"name":"沉睡高价值客户唤醒","goal":"wake_dormant","offer_text":"护理项目立减50元","status":"draft","tags_csv":"高价值","dormant_days":45,"min_service_count":2,"min_spend_cents":50000}`
	createResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns", body)
	if createResp.Code != CodeOK {
		t.Fatalf("create campaign code=%d msg=%s body=%#v", createResp.Code, createResp.Message, createResp.Data)
	}
	campaignID := numberID(t, dataMap(t, createResp.Data)["id"])
	var created models.MarketingCampaign
	if err := g.First(&created, campaignID).Error; err != nil {
		t.Fatalf("query campaign: %v", err)
	}
	if _, err := NewMarketingCampaignHandler(Dependencies{DB: g}).selectCampaignMembers(created); err != nil {
		t.Fatalf("select campaign members: %v", err)
	}

	refreshResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/refresh_customers", "")
	if refreshResp.Code != CodeOK {
		t.Fatalf("refresh campaign code=%d msg=%s body=%#v", refreshResp.Code, refreshResp.Message, refreshResp.Data)
	}
	refreshData := dataMap(t, refreshResp.Data)
	if got := numberID(t, refreshData["count"]); got != 1 {
		t.Fatalf("refresh count=%d, want 1 data=%#v", got, refreshData)
	}

	customersResp := doJSON(t, r, token, http.MethodGet, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/customers", "")
	rows := listData(t, "/api/v1/marketing_campaigns/customers", customersResp.Data)
	if len(rows) != 1 {
		t.Fatalf("customers len=%d, want 1 rows=%#v", len(rows), rows)
	}
	row := dataMap(t, rows[0])
	if got := numberID(t, row["member_id"]); got != target.ID {
		t.Fatalf("member_id=%d, want %d row=%#v", got, target.ID, row)
	}
	if phone, _ := row["phone"].(string); phone != target.Phone {
		t.Fatalf("phone=%s, want %s row=%#v", phone, target.Phone, row)
	}
	if got := numberID(t, row["service_count"]); got != 3 {
		t.Fatalf("service_count=%d, want 3 row=%#v", got, row)
	}
	if got := numberID(t, row["total_spend_cents"]); got != 58800 {
		t.Fatalf("total_spend_cents=%d, want 58800 row=%#v", got, row)
	}
	if prefs, _ := row["preferences"].(string); !strings.Contains(prefs, "冷调猫眼") {
		t.Fatalf("preferences=%q missing 冷调猫眼 row=%#v", prefs, row)
	}
	if contraindications, _ := row["contraindications"].(string); !strings.Contains(contraindications, "指缘易干") {
		t.Fatalf("contraindications=%q missing 指缘易干 row=%#v", contraindications, row)
	}
	if summary, _ := row["last_service_summary"].(string); !strings.Contains(summary, serviceItem.Name) {
		t.Fatalf("last_service_summary=%q missing %q row=%#v", summary, serviceItem.Name, row)
	}
	if got := numberID(t, row["last_service_duration_minutes"]); got != 95 {
		t.Fatalf("last_service_duration_minutes=%d, want 95 row=%#v", got, row)
	}
	if got := numberID(t, row["last_service_pay_cents"]); got != 32800 {
		t.Fatalf("last_service_pay_cents=%d, want 32800 row=%#v", got, row)
	}
	reason, _ := row["reason"].(string)
	for _, want := range []string{"45 天未到店", "累计消费 ≥ ¥500", "服务次数 ≥ 2", "标签：高价值"} {
		if !strings.Contains(reason, want) {
			t.Fatalf("reason=%q missing %q", reason, want)
		}
	}

	statusResp := doJSON(t, r, token, http.MethodPut, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/customers/"+strconv.FormatUint(target.ID, 10), `{"status":"contacted","note":"已微信沟通"}`)
	if statusResp.Code != CodeOK {
		t.Fatalf("status code=%d msg=%s", statusResp.Code, statusResp.Message)
	}

	customersResp = doJSON(t, r, token, http.MethodGet, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/customers", "")
	rows = listData(t, "/api/v1/marketing_campaigns/customers", customersResp.Data)
	row = dataMap(t, rows[0])
	if status, _ := row["status"].(string); status != "contacted" {
		t.Fatalf("status=%s, want contacted row=%#v", status, row)
	}
}

func TestMarketingCampaignSendNotificationsMarksCustomersContacted(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	var target models.Member
	if err := g.Where("phone = ?", "13900010001").First(&target).Error; err != nil {
		t.Fatalf("target member: %v", err)
	}
	if err := g.Model(&models.Member{}).Where("id = ?", target.ID).Updates(map[string]any{
		"service_count":     3,
		"total_spend_cents": 68800,
		"last_visit_at":     time.Now().AddDate(0, 0, -80),
	}).Error; err != nil {
		t.Fatalf("update target crm stats: %v", err)
	}

	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			t.Fatalf("webhook method=%s, want POST", req.Method)
		}
		if err := json.NewDecoder(req.Body).Decode(&received); err != nil {
			t.Fatalf("decode webhook payload: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	if err := g.Create(&models.NotificationChannel{
		Name:        "营销活动单测通道",
		Type:        models.NotificationChannelTypeWebhook,
		EndpointURL: server.URL,
		IsActive:    true,
	}).Error; err != nil {
		t.Fatalf("create notification channel: %v", err)
	}

	createResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns", `{"name":"单测沉睡唤醒","goal":"wake_dormant","offer_text":"护理立减50元","status":"active","dormant_days":45,"min_service_count":2}`)
	if createResp.Code != CodeOK {
		t.Fatalf("create campaign code=%d msg=%s body=%#v", createResp.Code, createResp.Message, createResp.Data)
	}
	campaignID := numberID(t, dataMap(t, createResp.Data)["id"])

	refreshResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/refresh_customers", "")
	if refreshResp.Code != CodeOK {
		t.Fatalf("refresh campaign code=%d msg=%s body=%#v", refreshResp.Code, refreshResp.Message, refreshResp.Data)
	}

	sendResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/send_notifications", `{"status":"targeted","title":"本周护理活动","message":"护理立减50元，欢迎预约"}`)
	if sendResp.Code != CodeOK {
		t.Fatalf("send code=%d msg=%s body=%#v", sendResp.Code, sendResp.Message, sendResp.Data)
	}
	sendData := dataMap(t, sendResp.Data)
	if got := numberID(t, sendData["total"]); got != 1 {
		t.Fatalf("total=%d, want 1 data=%#v", got, sendData)
	}
	if got := numberID(t, sendData["sent"]); got != 1 {
		t.Fatalf("sent=%d, want 1 data=%#v", got, sendData)
	}
	if got := numberID(t, sendData["failed"]); got != 0 {
		t.Fatalf("failed=%d, want 0 data=%#v", got, sendData)
	}

	var out models.NotificationOutbox
	if err := g.Where("kind = ? AND target = ?", "marketing_campaign", target.Phone).First(&out).Error; err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	if out.Status != models.NotificationStatusSent {
		t.Fatalf("outbox status=%s, want sent", out.Status)
	}
	if out.SentAt == nil {
		t.Fatalf("outbox sent_at is nil")
	}

	var customer models.CampaignCustomer
	if err := g.Where("campaign_id = ? AND member_id = ?", campaignID, target.ID).First(&customer).Error; err != nil {
		t.Fatalf("query campaign customer: %v", err)
	}
	if customer.Status != models.CampaignCustomerStatusContacted {
		t.Fatalf("customer status=%s, want contacted", customer.Status)
	}
	if received["kind"] != "marketing_campaign" {
		t.Fatalf("webhook kind=%#v, want marketing_campaign payload=%#v", received["kind"], received)
	}
}

func TestMarketingCampaignSendNotificationsRequiresActiveChannel(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)
	if err := g.Model(&models.NotificationChannel{}).Where("1 = 1").Update("is_active", false).Error; err != nil {
		t.Fatalf("disable channels: %v", err)
	}

	var target models.Member
	if err := g.Where("phone = ?", "13900010001").First(&target).Error; err != nil {
		t.Fatalf("target member: %v", err)
	}
	if err := g.Model(&models.Member{}).Where("id = ?", target.ID).Updates(map[string]any{
		"service_count": 2,
		"last_visit_at": time.Now().AddDate(0, 0, -70),
	}).Error; err != nil {
		t.Fatalf("update target crm stats: %v", err)
	}

	createResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns", `{"name":"无通道活动","goal":"wake_dormant","offer_text":"到店礼","status":"active","dormant_days":45,"min_service_count":2}`)
	if createResp.Code != CodeOK {
		t.Fatalf("create campaign code=%d msg=%s body=%#v", createResp.Code, createResp.Message, createResp.Data)
	}
	campaignID := numberID(t, dataMap(t, createResp.Data)["id"])
	refreshResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/refresh_customers", "")
	if refreshResp.Code != CodeOK {
		t.Fatalf("refresh campaign code=%d msg=%s body=%#v", refreshResp.Code, refreshResp.Message, refreshResp.Data)
	}

	sendResp := doJSON(t, r, token, http.MethodPost, "/api/v1/marketing_campaigns/"+strconv.FormatUint(campaignID, 10)+"/send_notifications", `{"status":"targeted"}`)
	if sendResp.Code != CodeBadRequest {
		t.Fatalf("send code=%d, want %d msg=%s body=%#v", sendResp.Code, CodeBadRequest, sendResp.Message, sendResp.Data)
	}
	if !strings.Contains(sendResp.Message, "通知通道") {
		t.Fatalf("message=%q, want mention 通知通道", sendResp.Message)
	}
}
