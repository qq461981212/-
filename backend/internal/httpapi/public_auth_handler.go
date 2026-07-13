package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"vip-system/internal/models"
)

const (
	publicAuthPurpose  = "customer"
	publicAuthCodeTTL  = 5 * time.Minute
	publicAuthTokenTTL = 6 * time.Hour
)

type PublicAuthHandler struct {
	deps Dependencies
}

func NewPublicAuthHandler(deps Dependencies) *PublicAuthHandler {
	return &PublicAuthHandler{deps: deps}
}

type publicAuthCodeReq struct {
	Phone string `json:"phone"`
}

type publicAuthVerifyReq struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

// SendCode 发送顾客端手机号验证码。
func (h *PublicAuthHandler) SendCode(c *gin.Context) {
	var req publicAuthCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	phone := normalizePhone(req.Phone)
	if phone == "" {
		Fail(c, CodeBadRequest, "手机号不能为空")
		return
	}

	code := randomDigits(6)
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		Fail(c, CodeInternal, "生成验证码失败")
		return
	}
	row := models.PublicAuthCode{
		Phone:     phone,
		Purpose:   publicAuthPurpose,
		CodeHash:  string(hash),
		ExpiresAt: time.Now().Add(publicAuthCodeTTL),
	}
	if err := h.deps.DB.Create(&row).Error; err != nil {
		Fail(c, CodeInternal, "写入验证码失败")
		return
	}

	var ch models.NotificationChannel
	var sendEnabled bool
	if readyChannel, err := firstReadyNotificationChannel(h.deps.DB); err == nil {
		ch = readyChannel
		sendEnabled = true
	}
	if !sendEnabled && !h.deps.PublicAuthDebug {
		Fail(c, CodeBadRequest, "未配置验证码发送通道")
		return
	}
	if sendEnabled {
		payload := gin.H{"kind": "customer_auth_code", "target": phone, "code": code, "expires_minutes": int(publicAuthCodeTTL.Minutes())}
		out := models.NotificationOutbox{
			ChannelID:   ch.ID,
			Kind:        "customer_auth_code",
			Target:      phone,
			Title:       "顾客验证码",
			PayloadJSON: mustJSON(payload),
			Status:      models.NotificationStatusPending,
		}
		_ = h.deps.DB.Create(&out).Error
		statusCode, _, sendErr := sendToChannel(c.Request.Context(), ch, payload)
		if sendErr != nil || statusCode < 200 || statusCode >= 300 {
			msg := "发送失败"
			if sendErr != nil {
				msg = sendErr.Error()
			}
			_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
				"status":     models.NotificationStatusFailed,
				"last_error": msg,
			}).Error
			Fail(c, CodeInternal, "验证码发送失败")
			return
		}
		now := time.Now()
		_ = h.deps.DB.Model(&models.NotificationOutbox{}).Where("id = ?", out.ID).Updates(map[string]any{
			"status":  models.NotificationStatusSent,
			"sent_at": &now,
		}).Error
	}

	resp := gin.H{"ok": true, "expires_seconds": int(publicAuthCodeTTL.Seconds()), "phone": maskPhone(phone)}
	if h.deps.PublicAuthDebug {
		resp["debug_code"] = code
	}
	OK(c, resp)
}

// VerifyCode 校验验证码并签发短期顾客访问 token。
func (h *PublicAuthHandler) VerifyCode(c *gin.Context) {
	var req publicAuthVerifyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, CodeBadRequest, "参数错误")
		return
	}
	phone := normalizePhone(req.Phone)
	code := strings.TrimSpace(req.Code)
	if phone == "" || code == "" {
		Fail(c, CodeBadRequest, "手机号和验证码不能为空")
		return
	}

	var row models.PublicAuthCode
	err := h.deps.DB.Where("phone = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?",
		phone, publicAuthPurpose, time.Now()).
		Order("id DESC").First(&row).Error
	if err != nil {
		Fail(c, CodeBadRequest, "验证码无效或已过期")
		return
	}
	if row.AttemptCount >= 5 {
		Fail(c, CodeBadRequest, "验证码尝试次数过多")
		return
	}
	_ = h.deps.DB.Model(&models.PublicAuthCode{}).Where("id = ?", row.ID).
		Update("attempt_count", row.AttemptCount+1).Error

	if err := bcrypt.CompareHashAndPassword([]byte(row.CodeHash), []byte(code)); err != nil {
		Fail(c, CodeBadRequest, "验证码错误")
		return
	}
	now := time.Now()
	_ = h.deps.DB.Model(&models.PublicAuthCode{}).Where("id = ?", row.ID).Updates(map[string]any{"used_at": &now}).Error

	claims := jwt.MapClaims{
		"typ":     "public_auth",
		"phone":   phone,
		"purpose": publicAuthPurpose,
		"exp":     now.Add(publicAuthTokenTTL).Unix(),
		"iat":     now.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(h.deps.JWTSecret)
	if err != nil {
		Fail(c, CodeInternal, "生成 token 失败")
		return
	}
	OK(c, gin.H{"token": tokenStr, "expires_seconds": int(publicAuthTokenTTL.Seconds())})
}

func requirePublicPhoneToken(c *gin.Context, secret []byte, phone string) bool {
	phone = normalizePhone(phone)
	tokenStr := strings.TrimSpace(c.GetHeader("X-Customer-Token"))
	if tokenStr == "" {
		auth := c.GetHeader("Authorization")
		if strings.HasPrefix(auth, "Bearer ") {
			tokenStr = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}
	}
	if tokenStr == "" {
		tokenStr = strings.TrimSpace(c.Query("auth_token"))
	}
	if tokenStr == "" {
		Fail(c, CodeUnauthorized, "请先完成手机号验证")
		return false
	}

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		Fail(c, CodeUnauthorized, "手机号验证已失效")
		return false
	}
	if claims["typ"] != "public_auth" || claims["purpose"] != publicAuthPurpose || claims["phone"] != phone {
		Fail(c, CodeForbidden, "手机号验证不匹配")
		return false
	}
	return true
}

func normalizePhone(phone string) string {
	return strings.TrimSpace(phone)
}

func randomDigits(n int) string {
	if n <= 0 {
		n = 6
	}
	max := big.NewInt(10)
	var b strings.Builder
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			b.WriteByte('0')
			continue
		}
		b.WriteString(v.String())
	}
	return b.String()
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
