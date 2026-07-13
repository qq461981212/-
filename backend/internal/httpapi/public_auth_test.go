package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"vip-system/internal/models"
)

func TestPublicMemberCenterRequiresVerifiedPhoneToken(t *testing.T) {
	g := setupTestDB(t)
	var level models.MemberLevel
	_ = g.Where("is_default = 1").First(&level).Error
	m := models.Member{Name: "A", Phone: "13800000000", Gender: "unknown", MemberLevelID: level.ID, IsActive: true}
	if err := g.Create(&m).Error; err != nil {
		t.Fatalf("create member: %v", err)
	}
	_ = g.Create(&models.MemberWallet{MemberID: m.ID, BalanceCents: 12300, GiftCents: 100}).Error
	_ = g.Create(&models.MemberPoints{MemberID: m.ID, Points: 88}).Error
	product := models.PackageProduct{Name: "单测护理次卡", TotalTimes: 6, PriceCents: 58800, IsActive: true}
	if err := g.Create(&product).Error; err != nil {
		t.Fatalf("create package product: %v", err)
	}
	expiresAt := time.Now().AddDate(0, 1, 0)
	if err := g.Create(&models.MemberPackage{
		MemberID:       m.ID,
		ProductID:      product.ID,
		TotalTimes:     6,
		RemainingTimes: 3,
		BoughtAt:       time.Now(),
		ExpiresAt:      &expiresAt,
		Status:         "active",
	}).Error; err != nil {
		t.Fatalf("create member package: %v", err)
	}
	tech := models.Technician{Name: "阿禾", Phone: "13900001111", IsActive: true}
	if err := g.Create(&tech).Error; err != nil {
		t.Fatalf("create technician: %v", err)
	}
	service := models.ServiceItem{Name: "自然款美睫", DurationMinutes: 90, PriceCents: 26800, IsActive: true}
	if err := g.Create(&service).Error; err != nil {
		t.Fatalf("create service item: %v", err)
	}
	startedAt := time.Now().Add(-25 * time.Hour)
	finishedAt := startedAt.Add(90 * time.Minute)
	record := models.ServiceRecord{
		MemberID:        &m.ID,
		GuestName:       m.Name,
		GuestPhone:      m.Phone,
		TechnicianID:    tech.ID,
		StartedAt:       &startedAt,
		FinishedAt:      &finishedAt,
		DurationMinutes: 90,
		ActualPayCents:  26800,
		PreferenceNote:  "喜欢自然款",
		NextSuggestion:  "下次可尝试短款猫眼",
	}
	if err := g.Create(&record).Error; err != nil {
		t.Fatalf("create service record: %v", err)
	}
	if err := g.Create(&models.ServiceRecordItem{ServiceRecordID: record.ID, ServiceItemID: service.ID, Quantity: 1, PayCents: 26800}).Error; err != nil {
		t.Fatalf("create service record item: %v", err)
	}
	if err := g.Create(&models.ServiceRecordImage{ServiceRecordID: record.ID, URL: "/uploads/test-service.jpg"}).Error; err != nil {
		t.Fatalf("create service record image: %v", err)
	}

	deps := Dependencies{DB: g, JWTSecret: []byte("test-secret-please-change"), Logger: zap.NewNop(), PublicAuthDebug: true}
	portal := NewPublicPortalHandler(deps)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/public/member_center?phone=13800000000", nil)
	portal.MemberCenter(c)
	if !strings.Contains(w.Body.String(), `"code":40100`) {
		t.Fatalf("member center without token body=%s", w.Body.String())
	}

	auth := NewPublicAuthHandler(deps)
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/public/auth_codes", bytes.NewBufferString(`{"phone":"13800000000"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	auth.SendCode(c)
	if w.Code != 200 {
		t.Fatalf("send code http=%d body=%s", w.Code, w.Body.String())
	}
	var sendResp Resp
	if err := json.Unmarshal(w.Body.Bytes(), &sendResp); err != nil {
		t.Fatalf("decode send: %v", err)
	}
	sendData := sendResp.Data.(map[string]any)
	code, _ := sendData["debug_code"].(string)
	if code == "" {
		t.Fatalf("debug code empty: %s", w.Body.String())
	}

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/api/v1/public/auth_verify", bytes.NewBufferString(`{"phone":"13800000000","code":"`+code+`"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	auth.VerifyCode(c)
	var verifyResp Resp
	if err := json.Unmarshal(w.Body.Bytes(), &verifyResp); err != nil {
		t.Fatalf("decode verify: %v", err)
	}
	verifyData := verifyResp.Data.(map[string]any)
	token, _ := verifyData["token"].(string)
	if token == "" {
		t.Fatalf("token empty: %s", w.Body.String())
	}

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/public/member_center?phone=13800000000", nil)
	c.Request.Header.Set("Authorization", "Bearer "+token)
	portal.MemberCenter(c)
	if !strings.Contains(w.Body.String(), `"points":88`) {
		t.Fatalf("member center with token body=%s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"package_products"`) || !strings.Contains(w.Body.String(), "单测护理次卡") {
		t.Fatalf("member center missing package product map body=%s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"service_records"`) ||
		!strings.Contains(w.Body.String(), "自然款美睫") ||
		!strings.Contains(w.Body.String(), "阿禾") ||
		!strings.Contains(w.Body.String(), "/uploads/test-service.jpg") {
		t.Fatalf("member center missing service record history body=%s", w.Body.String())
	}
}

func TestOperationLogRedactsSensitiveJSON(t *testing.T) {
	got := redactRequestBody([]byte(`{"phone":"13800000000","password":"admin123","nested":{"token":"abc","name":"A"}}`))
	if strings.Contains(got, "13800000000") || strings.Contains(got, "admin123") || strings.Contains(got, "abc") {
		t.Fatalf("not redacted: %s", got)
	}
	if !strings.Contains(got, "138****0000") {
		t.Fatalf("phone not masked: %s", got)
	}
}
