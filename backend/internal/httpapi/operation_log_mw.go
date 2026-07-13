package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// OperationLogMiddleware 自动记录关键操作日志：
// - 仅记录非 GET/HEAD 的请求
// - 仅在鉴权后（claims 存在）记录 user_id / role_code
// - multipart 上传等大请求体会跳过 body 采集
func OperationLogMiddleware(db *gorm.DB, log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := strings.ToUpper(c.Request.Method)

		// 跳过静态与健康检查
		if strings.HasPrefix(path, "/uploads") || path == "/healthz" {
			c.Next()
			return
		}
		// 只记录“有副作用”的请求
		if method == "GET" || method == "HEAD" || method == "OPTIONS" {
			c.Next()
			return
		}

		var bodySnap string
		var note string

		ct := strings.ToLower(c.GetHeader("Content-Type"))
		if strings.Contains(ct, "multipart/form-data") {
			note = "multipart body skipped"
		} else {
			b, _ := io.ReadAll(c.Request.Body)
			_ = c.Request.Body.Close()
			// 恢复 body 供后续 Handler 读取
			c.Request.Body = io.NopCloser(bytes.NewBuffer(b))

			// 截断保存
			const max = 2000
			b = []byte(redactRequestBody(b))
			if len(b) > max {
				bodySnap = string(b[:max]) + "...(truncated)"
			} else {
				bodySnap = string(b)
			}
		}

		c.Next()

		claimsAny, ok := c.Get("claims")
		if !ok {
			return
		}
		claims, ok := claimsAny.(jwt.MapClaims)
		if !ok {
			return
		}
		uidF, _ := claims["uid"].(float64)
		roleCode, _ := claims["role_code"].(string)

		// 仅记录成功/业务失败也可记录，这里统一记录
		row := models.OperationLog{
			UserID:      uint64(uidF),
			RoleCode:    roleCode,
			Method:      method,
			Path:        path,
			StatusCode:  int32(c.Writer.Status()),
			RequestBody: bodySnap,
			Note:        note,
			OccurredAt:  time.Now(),
		}
		if err := db.Create(&row).Error; err != nil && log != nil {
			log.Warn("write operation log failed", zap.Error(err))
		}
	}
}

func redactRequestBody(b []byte) string {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return redactPlainText(string(b))
	}
	redactValue(v)
	out, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(out)
}

func redactValue(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			lk := strings.ToLower(k)
			switch {
			case strings.Contains(lk, "password"),
				strings.Contains(lk, "token"),
				strings.Contains(lk, "secret"),
				strings.Contains(lk, "authorization"),
				strings.Contains(lk, "code"):
				x[k] = "***"
			case strings.Contains(lk, "phone"), strings.Contains(lk, "mobile"):
				if s, ok := val.(string); ok {
					x[k] = maskPhone(s)
				} else {
					x[k] = "***"
				}
			default:
				redactValue(val)
			}
		}
	case []any:
		for _, it := range x {
			redactValue(it)
		}
	}
}

func redactPlainText(s string) string {
	if len(s) > 2000 {
		return s[:2000]
	}
	return s
}

func maskPhone(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 7 {
		return "***"
	}
	return s[:3] + "****" + s[len(s)-4:]
}
