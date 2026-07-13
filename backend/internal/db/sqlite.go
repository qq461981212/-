package db

import (
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OpenSQLite 打开 SQLite 连接（本地文件）
//
// 说明：
// - 用于“零依赖”运行模式（不需要 MySQL/Docker）
// - path 支持相对路径，建议放在 ./data 目录下
func OpenSQLite(path string, log *zap.Logger) (*gorm.DB, error) {
	gormLogger := logger.New(
		&zapWriter{log: log},
		logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	// 确保目录存在（上层 app 会 mkdir，这里再做一次兜底）
	_ = ensureDir(filepath.Dir(path))

	gormDB, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, err
	}
	return gormDB, nil
}

func ensureDir(dir string) error {
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0755)
}
