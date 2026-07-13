package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"vip-system/internal/db"
	"vip-system/internal/models"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	g, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrateAll(g); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// 默认会员等级
	if err := g.Create(&models.MemberLevel{Name: "默认", DiscountRate: 1, PointsRate: 0, IsDefault: true, IsActive: true}).Error; err != nil {
		t.Fatalf("seed member level: %v", err)
	}
	// 打开退款规则（默认关闭）
	cfg := defaultRulesConfig()
	cfg.RefundEnabled = true
	cfg.RefundFeeRate = 0.02 // 2%
	b, _ := json.Marshal(cfg)
	if err := g.Create(&models.SystemSetting{Key: RulesConfigKey, ValueJSON: string(b)}).Error; err != nil {
		t.Fatalf("seed rules: %v", err)
	}
	return g
}

func TestRefundSplit_MixedWithBalance(t *testing.T) {
	g := setupTestDB(t)

	// member + wallet
	var level models.MemberLevel
	_ = g.Where("is_default = 1").First(&level).Error
	m := models.Member{Name: "A", Phone: "13800000000", Gender: "unknown", MemberLevelID: level.ID, IsActive: true}
	if err := g.Create(&m).Error; err != nil {
		t.Fatalf("create member: %v", err)
	}
	_ = g.Create(&models.MemberWallet{MemberID: m.ID, BalanceCents: 0, GiftCents: 0}).Error

	now := time.Now()
	paidAt := now.Add(-time.Hour)
	o := models.Order{
		MemberID:      &m.ID,
		Status:        models.OrderStatusPaid,
		PaymentMethod: models.PaymentMethodMixed,
		PaidAt:        &paidAt,
		TotalCents:    10000,
		PayCents:      10000,
	}
	if err := g.Create(&o).Error; err != nil {
		t.Fatalf("create order: %v", err)
	}
	// payments：现金3000 + 微信5000 + 余额2000
	pays := []models.OrderPayment{
		{OrderID: o.ID, Method: models.PaymentMethodCash, AmountCents: 3000, OccurredAt: paidAt},
		{OrderID: o.ID, Method: models.PaymentMethodWeChat, AmountCents: 5000, OccurredAt: paidAt},
		{OrderID: o.ID, Method: models.PaymentMethodBalance, AmountCents: 2000, OccurredAt: paidAt},
	}
	for _, p := range pays {
		if err := g.Create(&p).Error; err != nil {
			t.Fatalf("create payment: %v", err)
		}
	}

	h := NewOrderHandler(Dependencies{DB: g, JWTSecret: []byte("x"), Logger: zap.NewNop()})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := bytes.NewBufferString(`{"refund_method":"cash","note":"t"}`)
	c.Request = httptest.NewRequest("POST", "/api/v1/orders/1/refund", body)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.Refund(c)
	if w.Code != 200 {
		t.Fatalf("http code=%d body=%s", w.Code, w.Body.String())
	}

	// order updated
	var o2 models.Order
	_ = g.First(&o2, o.ID).Error
	if o2.Status != models.OrderStatusRefunded {
		t.Fatalf("order status=%s", o2.Status)
	}
	if o2.RefundFeeCents != 200 || o2.RefundCents != 9800 {
		t.Fatalf("refund=%d fee=%d", o2.RefundCents, o2.RefundFeeCents)
	}

	// refund details sum + 原路退金额
	var rs []models.OrderRefund
	_ = g.Where("order_id = ?", o.ID).Order("id ASC").Find(&rs).Error
	if len(rs) != 3 {
		t.Fatalf("refund rows=%d", len(rs))
	}
	sumRefund, sumFee := int64(0), int64(0)
	balanceRefund := int64(0)
	for _, r := range rs {
		sumRefund += r.RefundCents
		sumFee += r.FeeCents
		if r.Method == models.PaymentMethodBalance {
			balanceRefund += r.RefundCents
		}
	}
	if sumRefund != 9800 || sumFee != 200 {
		t.Fatalf("sum refund=%d fee=%d", sumRefund, sumFee)
	}
	// 余额严格原路退
	var w2 models.MemberWallet
	_ = g.Where("member_id = ?", m.ID).First(&w2).Error
	if w2.BalanceCents != balanceRefund {
		t.Fatalf("wallet balance=%d want=%d", w2.BalanceCents, balanceRefund)
	}
}

func TestRefundSplit_NoPaymentDetailsFallbackMethod(t *testing.T) {
	g := setupTestDB(t)

	var level models.MemberLevel
	_ = g.Where("is_default = 1").First(&level).Error
	m := models.Member{Name: "B", Phone: "13800000001", Gender: "unknown", MemberLevelID: level.ID, IsActive: true}
	_ = g.Create(&m).Error
	_ = g.Create(&models.MemberWallet{MemberID: m.ID, BalanceCents: 0, GiftCents: 0}).Error

	now := time.Now()
	paidAt := now.Add(-time.Hour)
	o := models.Order{
		MemberID:      &m.ID,
		Status:        models.OrderStatusPaid,
		PaymentMethod: models.PaymentMethodCash,
		PaidAt:        &paidAt,
		TotalCents:    10000,
		PayCents:      10000,
	}
	_ = g.Create(&o).Error

	h := NewOrderHandler(Dependencies{DB: g, JWTSecret: []byte("x"), Logger: zap.NewNop()})
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	body := bytes.NewBufferString(`{"refund_method":"balance","note":"t"}`)
	c.Request = httptest.NewRequest("POST", "/api/v1/orders/1/refund", body)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: "1"}}

	h.Refund(c)
	if w.Code != 200 {
		t.Fatalf("http code=%d body=%s", w.Code, w.Body.String())
	}

	var rs []models.OrderRefund
	_ = g.Where("order_id = ?", o.ID).Find(&rs).Error
	if len(rs) != 1 {
		t.Fatalf("refund rows=%d", len(rs))
	}
	if rs[0].Method != models.PaymentMethodBalance {
		t.Fatalf("method=%s", rs[0].Method)
	}
	// 余额退回
	var w2 models.MemberWallet
	_ = g.Where("member_id = ?", m.ID).First(&w2).Error
	if w2.BalanceCents != rs[0].RefundCents {
		t.Fatalf("wallet balance=%d want=%d", w2.BalanceCents, rs[0].RefundCents)
	}
}
