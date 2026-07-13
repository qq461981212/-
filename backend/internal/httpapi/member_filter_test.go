package httpapi

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"vip-system/internal/models"
)

func TestMemberListSupportsCRMFilters(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	var target models.Member
	if err := g.Where("phone = ?", "13900010001").First(&target).Error; err != nil {
		t.Fatalf("target member: %v", err)
	}
	lastVisitAt := time.Now().AddDate(0, 0, -80)
	if err := g.Model(&models.Member{}).Where("id = ?", target.ID).Updates(map[string]any{
		"service_count":     4,
		"total_spend_cents": 68800,
		"last_visit_at":     lastVisitAt,
	}).Error; err != nil {
		t.Fatalf("update target crm stats: %v", err)
	}

	resp := doJSON(t, r, token, http.MethodGet, "/api/v1/members?min_service_count=3&min_spend_cents=50000&dormant_days=45", "")
	if resp.Code != CodeOK {
		t.Fatalf("member list code=%d msg=%s body=%v", resp.Code, resp.Message, resp.Data)
	}
	rows := listData(t, "/api/v1/members", resp.Data)
	if len(rows) != 1 {
		t.Fatalf("rows len=%d, want 1 rows=%#v", len(rows), rows)
	}
	row := dataMap(t, rows[0])
	if got := numberID(t, row["id"]); got != target.ID {
		t.Fatalf("member id=%d, want %d row=%#v", got, target.ID, row)
	}

	segmentResp := doJSON(t, r, token, http.MethodPost, "/api/v1/member_segments", `{"name":"单测高价值沉睡","min_service_count":3,"min_spend_cents":50000,"dormant_days":45}`)
	if segmentResp.Code != CodeOK {
		t.Fatalf("create segment code=%d msg=%s body=%v", segmentResp.Code, segmentResp.Message, segmentResp.Data)
	}
	segmentID := numberID(t, dataMap(t, segmentResp.Data)["id"])
	segListResp := doJSON(t, r, token, http.MethodGet, "/api/v1/members?segment_id="+strconv.FormatUint(segmentID, 10), "")
	if segListResp.Code != CodeOK {
		t.Fatalf("segment member list code=%d msg=%s body=%v", segListResp.Code, segListResp.Message, segListResp.Data)
	}
	segRows := listData(t, "/api/v1/members?segment_id", segListResp.Data)
	if len(segRows) != 1 {
		t.Fatalf("segment rows len=%d, want 1 rows=%#v", len(segRows), segRows)
	}
	segRow := dataMap(t, segRows[0])
	if got := numberID(t, segRow["id"]); got != target.ID {
		t.Fatalf("segment member id=%d, want %d row=%#v", got, target.ID, segRow)
	}
}

func TestRemindersDormantUsesMemberLastVisitAt(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	var target models.Member
	if err := g.Where("phone = ?", "13900010001").First(&target).Error; err != nil {
		t.Fatalf("target member: %v", err)
	}
	oldVisit := time.Now().AddDate(0, 0, -80)
	if err := g.Model(&models.Member{}).Where("id = ?", target.ID).Updates(map[string]any{
		"last_visit_at":     oldVisit,
		"service_count":     5,
		"total_spend_cents": 88000,
		"preferences":       "裸粉色",
		"contraindications": "酒精敏感",
	}).Error; err != nil {
		t.Fatalf("update target last visit: %v", err)
	}
	var recent models.Member
	if err := g.Where("phone = ?", "13900010002").First(&recent).Error; err != nil {
		t.Fatalf("recent member: %v", err)
	}
	if err := g.Model(&models.Member{}).Where("id = ?", recent.ID).Update("last_visit_at", time.Now()).Error; err != nil {
		t.Fatalf("update recent last visit: %v", err)
	}
	if err := g.Model(&models.CareConfig{}).Where("1 = 1").Updates(map[string]any{"dormant_days": 45, "is_active": true}).Error; err != nil {
		t.Fatalf("update care config: %v", err)
	}

	resp := doJSON(t, r, token, http.MethodGet, "/api/v1/reminders?days=7", "")
	if resp.Code != CodeOK {
		t.Fatalf("reminders code=%d msg=%s body=%#v", resp.Code, resp.Message, resp.Data)
	}
	data := dataMap(t, resp.Data)
	rows := listData(t, "/api/v1/reminders.dormant", data["dormant"])
	seenTarget := false
	seenRecent := false
	for _, it := range rows {
		row := dataMap(t, it)
		id := numberID(t, row["member_id"])
		if id == target.ID {
			seenTarget = true
			if got := numberID(t, row["service_count"]); got != 5 {
				t.Fatalf("service_count=%d, want 5 row=%#v", got, row)
			}
			if got := numberID(t, row["total_spend_cents"]); got != 88000 {
				t.Fatalf("total_spend_cents=%d, want 88000 row=%#v", got, row)
			}
		}
		if id == recent.ID {
			seenRecent = true
		}
	}
	if !seenTarget {
		t.Fatalf("target member missing from dormant rows=%#v", rows)
	}
	if seenRecent {
		t.Fatalf("recent member should not be dormant rows=%#v", rows)
	}
}

func TestRemindersExpiringRowsIncludeMemberAndAssetNames(t *testing.T) {
	r, g, token, _ := setupDemoRouterWithDB(t)

	var member models.Member
	if err := g.Where("phone = ?", "13900010001").First(&member).Error; err != nil {
		t.Fatalf("member: %v", err)
	}
	expireAt := time.Now().AddDate(0, 0, 3)
	product := models.PackageProduct{Name: "单测手部护理次卡", TotalTimes: 6, PriceCents: 58800, IsActive: true}
	if err := g.Create(&product).Error; err != nil {
		t.Fatalf("create package product: %v", err)
	}
	pkg := models.MemberPackage{
		MemberID:       member.ID,
		ProductID:      product.ID,
		TotalTimes:     6,
		RemainingTimes: 2,
		BoughtAt:       time.Now().AddDate(0, 0, -20),
		ExpiresAt:      &expireAt,
		Status:         "active",
	}
	if err := g.Create(&pkg).Error; err != nil {
		t.Fatalf("create member package: %v", err)
	}
	tmpl := models.CouponTemplate{Name: "单测生日礼券", Type: models.CouponTypeAmount, AmountCents: 5000, ValidDays: 30, IsActive: true}
	if err := g.Create(&tmpl).Error; err != nil {
		t.Fatalf("create coupon template: %v", err)
	}
	coupon := models.MemberCoupon{
		MemberID:   member.ID,
		TemplateID: tmpl.ID,
		Code:       "UNIT-REMINDER-EXPIRING",
		Status:     models.CouponStatusUnused,
		IssuedAt:   time.Now().AddDate(0, 0, -5),
		ExpiresAt:  &expireAt,
	}
	if err := g.Create(&coupon).Error; err != nil {
		t.Fatalf("create member coupon: %v", err)
	}

	day := time.Now().Format("2006-01-02")
	resp := doJSON(t, r, token, http.MethodGet, "/api/v1/reminders?date="+day+"&days=10", "")
	if resp.Code != CodeOK {
		t.Fatalf("reminders code=%d msg=%s body=%#v", resp.Code, resp.Message, resp.Data)
	}
	payload := dataMap(t, resp.Data)
	pkgRows := listData(t, "/api/v1/reminders.packages_expiring", payload["packages_expiring"])
	foundPackage := false
	for _, it := range pkgRows {
		row := dataMap(t, it)
		if numberID(t, row["id"]) != pkg.ID {
			continue
		}
		foundPackage = true
		if got, _ := row["name"].(string); got != member.Name {
			t.Fatalf("package member name=%q, want %q row=%#v", got, member.Name, row)
		}
		if got, _ := row["phone"].(string); got != member.Phone {
			t.Fatalf("package phone=%q, want %q row=%#v", got, member.Phone, row)
		}
		if got, _ := row["product_name"].(string); got != product.Name {
			t.Fatalf("product_name=%q, want %q row=%#v", got, product.Name, row)
		}
	}
	if !foundPackage {
		t.Fatalf("created package missing from reminders rows=%#v", pkgRows)
	}

	couponRows := listData(t, "/api/v1/reminders.coupons_expiring", payload["coupons_expiring"])
	foundCoupon := false
	for _, it := range couponRows {
		row := dataMap(t, it)
		if numberID(t, row["id"]) != coupon.ID {
			continue
		}
		foundCoupon = true
		if got, _ := row["name"].(string); got != member.Name {
			t.Fatalf("coupon member name=%q, want %q row=%#v", got, member.Name, row)
		}
		if got, _ := row["phone"].(string); got != member.Phone {
			t.Fatalf("coupon phone=%q, want %q row=%#v", got, member.Phone, row)
		}
		if got, _ := row["template_name"].(string); got != tmpl.Name {
			t.Fatalf("template_name=%q, want %q row=%#v", got, tmpl.Name, row)
		}
	}
	if !foundCoupon {
		t.Fatalf("created coupon missing from reminders rows=%#v", couponRows)
	}
}
