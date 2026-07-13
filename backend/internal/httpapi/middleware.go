package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"

	"vip-system/internal/logger"
)

const RequestIDKey = "request_id"

// RequestIDMiddleware 为每个请求补齐 request id，便于日志与排障串联。
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if rid == "" {
			rid = newRequestID()
		}
		c.Set(RequestIDKey, rid)
		c.Writer.Header().Set("X-Request-ID", rid)
		c.Next()
	}
}

// GinZapLogger 简单的请求日志中间件
func GinZapLogger(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		cost := time.Since(start)
		log.Info("http",
			logger.String("method", c.Request.Method),
			logger.String("path", c.Request.URL.Path),
			logger.String("request_id", requestID(c)),
			logger.Int64("status", int64(c.Writer.Status())),
			logger.Int64("cost_ms", cost.Milliseconds()),
		)
	}
}

func requestID(c *gin.Context) string {
	if v, ok := c.Get(RequestIDKey); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func newRequestID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b)
}

// AuthMiddleware JWT 鉴权中间件
func AuthMiddleware(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			Fail(c, CodeUnauthorized, "未登录")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			return secret, nil
		})
		if err != nil || !token.Valid {
			Fail(c, CodeUnauthorized, "登录已失效")
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if ok {
			c.Set("claims", claims)
		}
		c.Next()
	}
}

// RequireRoleCodes 简单 RBAC：要求 token 中的 role_code 在允许列表内
func RequireRoleCodes(allowed ...string) gin.HandlerFunc {
	allowedSet := map[string]struct{}{}
	for _, a := range allowed {
		allowedSet[a] = struct{}{}
	}

	return func(c *gin.Context) {
		claimsAny, ok := c.Get("claims")
		if !ok {
			Fail(c, CodeUnauthorized, "未登录")
			c.Abort()
			return
		}
		claims, ok := claimsAny.(jwt.MapClaims)
		if !ok {
			Fail(c, CodeUnauthorized, "未登录")
			c.Abort()
			return
		}
		roleCode, _ := claims["role_code"].(string)
		if roleCode == "" {
			Fail(c, CodeForbidden, "无权限")
			c.Abort()
			return
		}
		if _, hit := allowedSet[roleCode]; !hit {
			Fail(c, CodeForbidden, "无权限")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequirePermissions 要求 token 中 perms 包含所需权限点（任意一个命中即放行）
func RequirePermissions(required ...string) gin.HandlerFunc {
	reqSet := map[string]struct{}{}
	for _, r := range required {
		reqSet[r] = struct{}{}
	}
	return func(c *gin.Context) {
		claimsAny, ok := c.Get("claims")
		if !ok {
			Fail(c, CodeUnauthorized, "未登录")
			c.Abort()
			return
		}
		claims, ok := claimsAny.(jwt.MapClaims)
		if !ok {
			Fail(c, CodeUnauthorized, "未登录")
			c.Abort()
			return
		}

		permsAny, ok := claims["perms"]
		if !ok {
			Fail(c, CodeForbidden, "无权限")
			c.Abort()
			return
		}

		// JWT 解析后，数组可能是 []any
		switch v := permsAny.(type) {
		case []string:
			for _, p := range v {
				if _, hit := reqSet[p]; hit {
					c.Next()
					return
				}
			}
		case []any:
			for _, it := range v {
				if s, ok := it.(string); ok {
					if _, hit := reqSet[s]; hit {
						c.Next()
						return
					}
				}
			}
		default:
			// ignore
		}

		Fail(c, CodeForbidden, "无权限")
		c.Abort()
	}
}
