package httpapi

import (
	"net/http"
	"strconv"
	"testing"

	"vip-system/internal/models"
)

func TestNotificationChannelCreateHonorsInactiveFlag(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	resp := doJSON(t, r, token, http.MethodPost, "/api/v1/notifications/channels", `{"name":"停用通道单测","type":"webhook","endpoint_url":"https://example.com/disabled","is_active":false}`)
	if resp.Code != CodeOK {
		t.Fatalf("create channel code=%d msg=%s body=%#v", resp.Code, resp.Message, resp.Data)
	}
	id := numberID(t, dataMap(t, resp.Data)["id"])
	var ch models.NotificationChannel
	if err := g.First(&ch, id).Error; err != nil {
		t.Fatalf("query channel: %v", err)
	}
	if ch.IsActive {
		t.Fatalf("channel is_active=true, want false")
	}
}

func TestNotificationOutboxFilters(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	ch1 := models.NotificationChannel{Name: "通知筛选单测 A", Type: models.NotificationChannelTypeWebhook, IsActive: true}
	ch2 := models.NotificationChannel{Name: "通知筛选单测 B", Type: models.NotificationChannelTypeSMSHTTP, IsActive: true}
	if err := g.Create(&ch1).Error; err != nil {
		t.Fatalf("create channel 1: %v", err)
	}
	if err := g.Create(&ch2).Error; err != nil {
		t.Fatalf("create channel 2: %v", err)
	}

	rows := []models.NotificationOutbox{
		{
			ChannelID:   ch1.ID,
			Kind:        "appointment_confirmed_customer",
			Target:      "13899990001",
			Title:       "预约已确认",
			PayloadJSON: `{"appointment_id":1}`,
			Status:      models.NotificationStatusFailed,
			LastError:   "unit test failed",
		},
		{
			ChannelID:   ch1.ID,
			Kind:        "appointment_pending_staff",
			Target:      "13999990001",
			Title:       "新预约待确认",
			PayloadJSON: `{"appointment_id":2}`,
			Status:      models.NotificationStatusPending,
		},
		{
			ChannelID:   ch2.ID,
			Kind:        "appointment_confirmed_customer",
			Target:      "13899990002",
			Title:       "预约已确认",
			PayloadJSON: `{"appointment_id":3}`,
			Status:      models.NotificationStatusSent,
		},
	}
	if err := g.Create(&rows).Error; err != nil {
		t.Fatalf("create outbox rows: %v", err)
	}

	path := "/api/v1/notifications/outbox?status=failed&kind=appointment_confirmed_customer&target=90001&channel_id=" + strconv.FormatUint(ch1.ID, 10)
	resp := requestOK(t, r, token, http.MethodGet, path, "")
	list := listData(t, path, resp.Data)
	if len(list) != 1 {
		t.Fatalf("filtered list len=%d, want 1 data=%#v", len(list), resp.Data)
	}
	row := dataMap(t, list[0])
	if got := numberID(t, row["channel_id"]); got != ch1.ID {
		t.Fatalf("channel_id=%d, want %d row=%#v", got, ch1.ID, row)
	}
	if got, _ := row["status"].(string); got != "failed" {
		t.Fatalf("status=%q, want failed row=%#v", got, row)
	}
	if got, _ := row["target"].(string); got != "13899990001" {
		t.Fatalf("target=%q, want 13899990001 row=%#v", got, row)
	}

	badResp := doJSON(t, r, token, http.MethodGet, "/api/v1/notifications/outbox?status=unknown", "")
	if badResp.Code != CodeBadRequest {
		t.Fatalf("bad status code=%d, want %d", badResp.Code, CodeBadRequest)
	}
}
