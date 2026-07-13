package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New 创建 zap logger
func New(appEnv string) *zap.Logger {
	cfg := zap.NewProductionConfig()
	if appEnv == "dev" {
		cfg = zap.NewDevelopmentConfig()
	}

	// 中文项目里建议保持时间格式统一、便于排查
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	l, err := cfg.Build()
	if err != nil {
		// 这里不返回错误是为了避免 logger 初始化阻塞服务启动
		return zap.NewNop()
	}
	return l
}

// 便捷别名，减少引用 zap 包的散落
var (
	String = zap.String
	Int64  = zap.Int64
	Error  = zap.Error
)
