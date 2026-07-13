package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

func firstReadyNotificationChannel(db *gorm.DB) (models.NotificationChannel, error) {
	var ch models.NotificationChannel
	err := db.Where("is_active = 1 AND TRIM(endpoint_url) <> ?", "").Order("id DESC").First(&ch).Error
	return ch, err
}

func notificationChannelReady(ch models.NotificationChannel) bool {
	return ch.ID > 0 && ch.IsActive && strings.TrimSpace(ch.EndpointURL) != ""
}

func sendToChannel(ctx context.Context, ch models.NotificationChannel, payload any) (int, string, error) {
	if strings.TrimSpace(ch.EndpointURL) == "" {
		return 0, "", &apiError{msg: "通道 endpoint_url 为空"}
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", ch.EndpointURL, bytes.NewReader(b))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	return resp.StatusCode, resp.Status, nil
}
