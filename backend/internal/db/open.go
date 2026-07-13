package db

import (
	"errors"
	"strings"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Open 根据配置打开数据库连接
//
// driver:
// - mysql：使用 MySQLDSN
// - sqlite：使用 sqlitePath
//
// 约定：
// - allowSQLiteFallback=true 时，driver=mysql 但 MySQL 连接失败会 fallback 到 sqlite（仅建议本地演示）
func Open(driver, mysqlDSN, sqlitePath string, allowSQLiteFallback bool, log *zap.Logger) (*gorm.DB, error) {
	drv := strings.ToLower(strings.TrimSpace(driver))
	switch drv {
	case "", "mysql":
		if strings.TrimSpace(mysqlDSN) != "" {
			db, err := OpenMySQL(mysqlDSN, log)
			if err == nil {
				return db, nil
			}
			if !allowSQLiteFallback {
				return nil, err
			}
			// 本地演示可兜底到 sqlite，避免“必须先装数据库才能启动”
			log.Warn("mysql connect failed, fallback to sqlite", zap.Error(err))
		}
		if strings.TrimSpace(sqlitePath) == "" {
			return nil, errors.New("mysql dsn empty and sqlite path empty")
		}
		return OpenSQLite(sqlitePath, log)
	case "sqlite":
		if strings.TrimSpace(sqlitePath) == "" {
			return nil, errors.New("sqlite path is empty")
		}
		return OpenSQLite(sqlitePath, log)
	default:
		return nil, errors.New("unsupported db driver: " + drv)
	}
}
