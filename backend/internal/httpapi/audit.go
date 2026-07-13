package httpapi

import (
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"vip-system/internal/models"
)

// WriteAuditLog 写入业务级审计日志（不阻断主流程；写入失败只记录 warning）
func WriteAuditLog(db *gorm.DB, log *zap.Logger, c *gin.Context, action, entity string, entityID uint64, before any, after any, reason string) {
	if db == nil || c == nil {
		return
	}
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

	bb, _ := json.Marshal(before)
	aa, _ := json.Marshal(after)

	row := models.AuditLog{
		UserID:     uint64(uidF),
		RoleCode:   roleCode,
		Action:     action,
		Entity:     entity,
		EntityID:   entityID,
		Reason:     reason,
		BeforeJSON: string(bb),
		AfterJSON:  string(aa),
		OccurredAt: time.Now(),
	}
	if err := db.Create(&row).Error; err != nil && log != nil {
		log.Warn("write audit log failed", zap.Error(err))
	}
}
