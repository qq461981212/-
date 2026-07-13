package httpapi

import (
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Dependencies 统一注入依赖，便于测试与后续拆分
type Dependencies struct {
	DB        *gorm.DB
	JWTSecret []byte
	Logger    *zap.Logger

	InventoryAutoDeduct bool

	UploadDir       string
	UploadMaxBytes  int64
	PublicAuthDebug bool
}
