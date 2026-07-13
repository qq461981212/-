package db

import "go.uber.org/zap"

// zapWriter 用于适配 gorm logger.Writer（仅需要 Printf）
type zapWriter struct {
	log *zap.Logger
}

func (w *zapWriter) Printf(format string, args ...any) {
	// gorm 传入的是 format + args，这里简单拼成结构化日志
	w.log.Info("gorm", zap.String("format", format), zap.Any("args", args))
}
