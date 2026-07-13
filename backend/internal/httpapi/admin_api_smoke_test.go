package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"vip-system/internal/models"
	"vip-system/internal/seed"
)

func setupDemoRouter(t *testing.T) (*gin.Engine, string, time.Time) {
	t.Helper()
	r, _, token, baseDate := setupDemoRouterWithDB(t)
	return r, token, baseDate
}

func setupDemoRouterWithDB(t *testing.T) (*gin.Engine, *gorm.DB, string, time.Time) {
	t.Helper()
	g := setupTestDB(t)
	baseDate := time.Date(2026, 6, 8, 0, 0, 0, 0, time.Local)
	if err := seed.InitAdminIfEmpty(g, "admin", "admin123", zap.NewNop()); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	if _, err := seed.InitDemoData(g, baseDate); err != nil {
		t.Fatalf("seed demo: %v", err)
	}

	deps := Dependencies{
		DB:                  g,
		JWTSecret:           []byte("test-secret-please-change"),
		Logger:              zap.NewNop(),
		PublicAuthDebug:     true,
		InventoryAutoDeduct: true,
		UploadDir:           t.TempDir(),
		UploadMaxBytes:      5 << 20,
	}

	r := gin.New()
	r.Use(RequestIDMiddleware())
	RegisterRoutes(r, deps)

	body := bytes.NewBufferString(`{"username":"admin","password":"admin123"}`)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("login http=%d body=%s", w.Code, w.Body.String())
	}
	resp := decodeResp(t, w)
	if resp.Code != CodeOK {
		t.Fatalf("login code=%d body=%s", resp.Code, w.Body.String())
	}
	loginData := dataMap(t, resp.Data)
	token, _ := loginData["token"].(string)
	if token == "" {
		t.Fatalf("login token empty: %s", w.Body.String())
	}
	return r, g, token, baseDate
}

func decodeResp(t *testing.T, w *httptest.ResponseRecorder) struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
} {
	t.Helper()
	var resp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    any    `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode json: %v body=%s", err, w.Body.String())
	}
	return resp
}

func requestOK(t *testing.T, r *gin.Engine, token, method, path, body string) struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
} {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s %s http=%d body=%s", method, path, w.Code, w.Body.String())
	}
	resp := decodeResp(t, w)
	if resp.Code != CodeOK {
		t.Fatalf("%s %s code=%d msg=%s body=%s", method, path, resp.Code, resp.Message, w.Body.String())
	}
	return resp
}

func TestAdminPageReadAPIsSmoke(t *testing.T) {
	r, token, baseDate := setupDemoRouter(t)
	day := baseDate.Format("2006-01-02")
	month := baseDate.Format("2006-01")
	start := baseDate.AddDate(0, 0, -7).Format("2006-01-02")
	end := baseDate.AddDate(0, 0, 1).Format("2006-01-02")

	cases := []struct {
		name string
		path string
	}{
		{"dashboard overview", "/api/v1/dashboard/overview?date=" + day},
		{"dashboard kpis", "/api/v1/dashboard/kpis?start=" + start + "&end=" + end},
		{"alarms", "/api/v1/alarms"},
		{"analytics payment share", "/api/v1/analytics/payment_share?date=" + day},
		{"analytics top services", "/api/v1/analytics/top_services?start=" + start + "&end=" + end},
		{"analytics top technicians", "/api/v1/analytics/top_technicians?start=" + start + "&end=" + end},
		{"analytics hourly flow", "/api/v1/analytics/hourly_flow?date=" + day},
		{"analytics members", "/api/v1/analytics/member_analysis?start=" + start + "&end=" + end},
		{"members", "/api/v1/members?page=1&page_size=20"},
		{"member levels", "/api/v1/member_levels"},
		{"member segments", "/api/v1/member_segments"},
		{"care config", "/api/v1/care/config"},
		{"reminders", "/api/v1/reminders?date=" + day + "&days=30"},
		{"services categories", "/api/v1/services/categories"},
		{"services items", "/api/v1/services/items"},
		{"technicians", "/api/v1/technicians"},
		{"appointments", "/api/v1/appointments?date=" + day},
		{"service records", "/api/v1/service_records?date=" + day},
		{"scheduling workstations", "/api/v1/scheduling/workstations"},
		{"scheduling shift templates", "/api/v1/scheduling/shift_templates"},
		{"scheduling schedules", "/api/v1/scheduling/schedules?start=" + day + "&end=" + day},
		{"scheduling leaves", "/api/v1/scheduling/leaves?start=" + day + "&end=" + day},
		{"scheduling availability", "/api/v1/scheduling/availability?technician_id=1&start_at=2026-06-08T20:00:00%2B08:00&end_at=2026-06-08T21:00:00%2B08:00"},
		{"orders", "/api/v1/orders?page=1&page_size=20&date=" + day},
		{"inventory items", "/api/v1/inventory/items"},
		{"inventory movements", "/api/v1/inventory/movements?date=" + day},
		{"inventory analysis", "/api/v1/inventory/analysis/overview?start=" + start + "&end=" + end},
		{"inventory suppliers", "/api/v1/inventory/suppliers"},
		{"inventory purchases", "/api/v1/inventory/purchases?date=" + day},
		{"inventory stocktakes", "/api/v1/inventory/stocktakes"},
		{"service materials", "/api/v1/inventory/service_item_materials?service_item_id=1"},
		{"styles", "/api/v1/styles"},
		{"style categories", "/api/v1/style_categories"},
		{"package products", "/api/v1/package_products"},
		{"coupon templates", "/api/v1/coupon_templates"},
		{"ledger categories", "/api/v1/ledger/categories"},
		{"ledger entries", "/api/v1/ledger/entries?page=1&page_size=20"},
		{"shifts current", "/api/v1/shifts/current?date=" + day},
		{"shifts detail", "/api/v1/shifts/detail?date=" + day},
		{"commission rules", "/api/v1/commission_rules"},
		{"reports technician commissions", "/api/v1/reports/technician_commissions?month=" + month},
		{"reports technician performance", "/api/v1/reports/technician_performance?start=" + start + "&end=" + end},
		{"reports liabilities", "/api/v1/reports/liabilities"},
		{"reconcile day", "/api/v1/reconcile/day?date=" + day},
		{"payroll period", "/api/v1/payroll/period?month=" + month},
		{"store", "/api/v1/store"},
		{"rules", "/api/v1/settings/rules"},
		{"customer tags", "/api/v1/customer_tags"},
		{"recharge campaigns", "/api/v1/recharge_campaigns"},
		{"recharge quote", "/api/v1/recharge_campaigns/quote?pay_cents=100000"},
		{"marketing campaigns", "/api/v1/marketing_campaigns"},
		{"notifications channels", "/api/v1/notifications/channels"},
		{"notifications outbox", "/api/v1/notifications/outbox"},
		{"employees", "/api/v1/employees"},
		{"rbac permissions", "/api/v1/rbac/permissions"},
		{"rbac roles", "/api/v1/rbac/roles"},
		{"rbac users", "/api/v1/rbac/users"},
		{"audit logs", "/api/v1/audit/logs"},
		{"operation logs", "/api/v1/operation_logs?page=1&page_size=20"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requestOK(t, r, token, http.MethodGet, tc.path, "")
		})
	}
}

func TestAlarmVisibilityByRole(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)
	seedFreshServerException(t, g)
	linkLowBalanceMemberToTechnician(t, g, 3)

	ownerResp := requestOK(t, r, token, http.MethodGet, "/api/v1/alarms", "")
	assertAlarmTypes(t, ownerResp.Data, []string{AlarmTypeStockLow, AlarmTypeServer}, []string{AlarmTypeWalletLow})

	managerToken := createDemoUserToken(t, g, r, "manager-alarm", "manager")
	managerResp := requestOK(t, r, managerToken, http.MethodGet, "/api/v1/alarms", "")
	assertAlarmTypes(t, managerResp.Data, []string{AlarmTypeWalletLow, AlarmTypeStockLow}, []string{AlarmTypeServer})

	techToken := createDemoTechnicianToken(t, g, r, "tech-alarm", 3)
	techResp := requestOK(t, r, techToken, http.MethodGet, "/api/v1/alarms", "")
	assertAlarmTypes(t, techResp.Data, []string{AlarmTypeWalletLow}, []string{AlarmTypeStockLow, AlarmTypeServer})
}

func TestPublicAlarmRequiresPhoneTokenAndOnlyShowsOwnWalletAlarm(t *testing.T) {
	r, _, _ := setupDemoRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/alarms?phone=13900010005", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), `"code":40100`) {
		t.Fatalf("public alarms without token body=%s", w.Body.String())
	}

	token := publicToken(t, "13900010005")
	resp := requestOK(t, r, token, http.MethodGet, "/api/v1/public/alarms?phone=13900010005", "")
	assertAlarmTypes(t, resp.Data, []string{AlarmTypeWalletLow}, []string{AlarmTypeStockLow, AlarmTypeServer})

	data := dataMap(t, resp.Data)
	rows := listData(t, "/api/v1/public/alarms", data["list"])
	if len(rows) == 0 {
		t.Fatalf("expected own wallet alarm")
	}
	for _, it := range rows {
		row := dataMap(t, it)
		if phone, _ := row["phone"].(string); phone != "13900010005" {
			t.Fatalf("public alarm leaked phone=%s row=%#v", phone, row)
		}
	}
}

func createDemoUserToken(t *testing.T, g *gorm.DB, r *gin.Engine, username, roleCode string) string {
	t.Helper()
	var role models.Role
	if err := g.Where("code = ?", roleCode).First(&role).Error; err != nil {
		t.Fatalf("role %s: %v", roleCode, err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("pass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	user := models.User{Username: username, PasswordHash: string(hash), Name: username, RoleID: role.ID, IsActive: true}
	if err := g.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	body := fmt.Sprintf(`{"username":"%s","password":"pass123"}`, username)
	resp := requestOK(t, r, "", http.MethodPost, "/api/v1/auth/login", body)
	data := dataMap(t, resp.Data)
	token, _ := data["token"].(string)
	if token == "" {
		t.Fatalf("empty token for %s", username)
	}
	return token
}

func createDemoTechnicianToken(t *testing.T, g *gorm.DB, r *gin.Engine, username string, technicianID uint64) string {
	t.Helper()
	token := createDemoUserToken(t, g, r, username, "technician")
	var user models.User
	if err := g.Where("username = ?", username).First(&user).Error; err != nil {
		t.Fatalf("created user: %v", err)
	}
	if err := g.Create(&models.Employee{
		Name:         username,
		Phone:        "13999990003",
		Position:     "技师",
		UserID:       &user.ID,
		TechnicianID: &technicianID,
		IsActive:     true,
		Note:         "unit-test",
	}).Error; err != nil {
		t.Fatalf("create employee: %v", err)
	}
	return token
}

func seedFreshServerException(t *testing.T, g *gorm.DB) {
	t.Helper()
	if err := g.Create(&models.OperationLog{
		UserID:      1,
		RoleCode:    "owner",
		Method:      "GET",
		Path:        "/api/v1/unit-test-error",
		StatusCode:  500,
		RequestBody: `{}`,
		Note:        "unit-test-server-alarm",
		OccurredAt:  time.Now(),
	}).Error; err != nil {
		t.Fatalf("seed server exception: %v", err)
	}
}

func linkLowBalanceMemberToTechnician(t *testing.T, g *gorm.DB, technicianID uint64) {
	t.Helper()
	var m models.Member
	if err := g.Where("phone = ?", "13900010005").First(&m).Error; err != nil {
		t.Fatalf("low balance member: %v", err)
	}
	start := time.Now().Add(-2 * time.Hour)
	end := start.Add(time.Hour)
	if err := g.Create(&models.Appointment{
		MemberID:     &m.ID,
		GuestName:    m.Name,
		GuestPhone:   m.Phone,
		TechnicianID: technicianID,
		StartAt:      start,
		EndAt:        end,
		Status:       models.AppointmentStatusCompleted,
		Note:         "unit-test-wallet-alarm-link",
	}).Error; err != nil {
		t.Fatalf("link member to technician: %v", err)
	}
}

func publicToken(t *testing.T, phone string) string {
	t.Helper()
	now := time.Now()
	claims := jwt.MapClaims{
		"typ":     "public_auth",
		"phone":   phone,
		"purpose": publicAuthPurpose,
		"exp":     now.Add(time.Hour).Unix(),
		"iat":     now.Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret-please-change"))
	if err != nil {
		t.Fatalf("public token: %v", err)
	}
	return token
}

func assertAlarmTypes(t *testing.T, data any, wantPresent, wantAbsent []string) {
	t.Helper()
	obj := dataMap(t, data)
	rows := listData(t, "/api/v1/alarms", obj["list"])
	seen := map[string]int{}
	for _, it := range rows {
		row := dataMap(t, it)
		typ, _ := row["type"].(string)
		seen[typ]++
	}
	for _, typ := range wantPresent {
		if seen[typ] == 0 {
			t.Fatalf("missing alarm type %s; seen=%v rows=%#v", typ, seen, rows)
		}
	}
	for _, typ := range wantAbsent {
		if seen[typ] > 0 {
			t.Fatalf("unexpected alarm type %s; seen=%v rows=%#v", typ, seen, rows)
		}
	}
}

func TestDemoSeedIsIdempotent(t *testing.T) {
	g := setupTestDB(t)
	baseDate := time.Date(2026, 6, 8, 0, 0, 0, 0, time.Local)
	if err := seed.InitAdminIfEmpty(g, "admin", "admin123", zap.NewNop()); err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	first, err := seed.InitDemoData(g, baseDate)
	if err != nil {
		t.Fatalf("first seed demo: %v", err)
	}
	second, err := seed.InitDemoData(g, baseDate)
	if err != nil {
		t.Fatalf("second seed demo: %v", err)
	}
	if *first != *second {
		t.Fatalf("summary changed after reseed: first=%+v second=%+v", *first, *second)
	}
}

func TestDemoDataFeedsPrimaryLists(t *testing.T) {
	r, token, baseDate := setupDemoRouter(t)
	day := baseDate.Format("2006-01-02")

	checks := []struct {
		name string
		path string
		key  string
		min  float64
	}{
		{"members", "/api/v1/members?page=1&page_size=20", "total", 6},
		{"orders", "/api/v1/orders?page=1&page_size=20&date=" + day, "total", 3},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			resp := requestOK(t, r, token, http.MethodGet, c.path, "")
			data := dataMap(t, resp.Data)
			got, _ := data[c.key].(float64)
			if got < c.min {
				t.Fatalf("%s %s=%v want >= %v", c.path, c.key, got, c.min)
			}
		})
	}

	listChecks := []struct {
		name string
		path string
		min  int
	}{
		{"suppliers", "/api/v1/inventory/suppliers", 3},
		{"inventory", "/api/v1/inventory/items", 5},
		{"technicians", "/api/v1/technicians", 4},
		{"services", "/api/v1/services/items", 5},
		{"styles", "/api/v1/styles", 3},
	}
	for _, c := range listChecks {
		t.Run(c.name, func(t *testing.T) {
			resp := requestOK(t, r, token, http.MethodGet, c.path, "")
			list := listData(t, c.path, resp.Data)
			if len(list) < c.min {
				t.Fatalf("%s list len=%d want >= %d", c.path, len(list), c.min)
			}
		})
	}
}

func TestAdminCreateUpdateSmoke(t *testing.T) {
	r, token, baseDate := setupDemoRouter(t)
	stamp := baseDate.Format("20060102")

	createMember := fmt.Sprintf(`{"name":"测试会员%s","phone":"1399999%s","gender":"unknown","source":"unit-test","note":"smoke"}`, stamp, stamp[len(stamp)-4:])
	resp := requestOK(t, r, token, http.MethodPost, "/api/v1/members", createMember)
	data := dataMap(t, resp.Data)
	member, ok := data["member"].(map[string]any)
	if !ok {
		t.Fatalf("member response missing member: %#v", resp.Data)
	}
	memberID := numberID(t, member["id"])
	requestOK(t, r, token, http.MethodGet, fmt.Sprintf("/api/v1/members/%d", memberID), "")
	requestOK(t, r, token, http.MethodPost, fmt.Sprintf("/api/v1/members/%d/recharge_orders", memberID), `{"pay_cents":10000,"gift_cents":1000,"payment_method":"cash","note":"smoke recharge"}`)
	requestOK(t, r, token, http.MethodPost, fmt.Sprintf("/api/v1/members/%d/points_adjust", memberID), `{"delta":88,"note":"smoke points"}`)

	requestOK(t, r, token, http.MethodPost, "/api/v1/inventory/suppliers", `{"name":"单测供应商","contact":"QA","phone":"021-99990000","note":"smoke"}`)
	requestOK(t, r, token, http.MethodPost, "/api/v1/customer_tags", `{"name":"单测标签"}`)
	requestOK(t, r, token, http.MethodPost, "/api/v1/member_segments", `{"name":"单测分组","keyword":"测试","tags_csv":"单测标签"}`)
	requestOK(t, r, token, http.MethodPost, "/api/v1/ledger/entries", `{"type":"income","category_id":1,"amount_cents":12345,"payment_method":"cash","occurred_at":"2026-06-08T12:00:00+08:00","note":"smoke ledger"}`)
	requestOK(t, r, token, http.MethodPut, "/api/v1/settings/rules", `{"allow_manual_discount":true,"rounding_rule":"none","deposit_enabled":false,"default_deposit_cents":0,"default_deposit_rate":0,"refund_enabled":true,"refund_fee_rate":0.02,"refund_max_days":30}`)
	requestOK(t, r, token, http.MethodPut, "/api/v1/care/config", `{"dormant_days":45,"is_active":true}`)
}

func dataMap(t *testing.T, data any) map[string]any {
	t.Helper()
	m, ok := data.(map[string]any)
	if !ok {
		t.Fatalf("data is not object: %#v", data)
	}
	return m
}

func listData(t *testing.T, path string, data any) []any {
	t.Helper()
	if list, ok := data.([]any); ok {
		return list
	}
	m, ok := data.(map[string]any)
	if !ok {
		t.Fatalf("%s data is neither list nor object: %#v", path, data)
	}
	if list, ok := m["list"].([]any); ok {
		return list
	}
	if list, ok := m["rows"].([]any); ok {
		return list
	}
	t.Fatalf("%s missing list-like data: %#v", path, data)
	return nil
}

func numberID(t *testing.T, v any) uint64 {
	t.Helper()
	switch x := v.(type) {
	case float64:
		return uint64(x)
	case int:
		return uint64(x)
	case uint64:
		return x
	default:
		t.Fatalf("not an id: %#v", v)
	}
	return 0
}
