package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	AppEnv  string // dev/prod
	GinMode string

	// DBDriver 数据库驱动：mysql/sqlite
	// - 生产/门店环境推荐 mysql
	// - 纯本地/演示环境可用 sqlite（零依赖）
	DBDriver string

	MySQLDSN   string
	SQLitePath string
	HTTPAddr   string
	JWTSecret  string

	DBAutoMigrate       bool
	DBRunMigrations     bool
	AllowSQLiteFallback bool
	TrustedProxies      []string
	UploadMaxBytes      int64
	PublicAuthDebug     bool

	InitAdminUsername string
	InitAdminPassword string

	// 是否在开单后按“服务项目耗材配置”自动扣减库存
	InventoryAutoDeduct bool

	// 上传文件存储目录（本地），会暴露为静态路径 /uploads/...
	UploadDir string
}

// Load 从 .env / 环境变量加载配置
func Load() (*Config, error) {
	v := viper.New()

	// 读取 .env（若不存在也不报错，便于容器/CI 使用环境变量）
	v.SetConfigFile(".env")
	_ = v.ReadInConfig()

	// 支持环境变量覆盖（如 MYSQL_DSN）
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("APP_ENV", "dev")
	v.SetDefault("GIN_MODE", "debug")
	v.SetDefault("DB_DRIVER", "mysql")
	v.SetDefault("HTTP_ADDR", ":8080")
	v.SetDefault("JWT_SECRET", "please-change-me")
	v.SetDefault("INIT_ADMIN_USERNAME", "admin")
	v.SetDefault("INIT_ADMIN_PASSWORD", "admin123")
	v.SetDefault("INVENTORY_AUTO_DEDUCT", false)
	v.SetDefault("UPLOAD_DIR", "./uploads")
	v.SetDefault("SQLITE_PATH", "./data/vip_system.db")
	v.SetDefault("UPLOAD_MAX_MB", 5)

	appEnv := strings.ToLower(strings.TrimSpace(v.GetString("APP_ENV")))
	if appEnv == "" {
		appEnv = "dev"
	}
	if !v.IsSet("DB_AUTO_MIGRATE") {
		v.Set("DB_AUTO_MIGRATE", appEnv != "prod" && appEnv != "production")
	}
	v.SetDefault("DB_RUN_MIGRATIONS", false)
	if !v.IsSet("ALLOW_SQLITE_FALLBACK") {
		v.Set("ALLOW_SQLITE_FALLBACK", appEnv != "prod" && appEnv != "production")
	}
	if !v.IsSet("PUBLIC_AUTH_DEBUG") {
		v.Set("PUBLIC_AUTH_DEBUG", appEnv != "prod" && appEnv != "production")
	}

	uploadMaxMB := v.GetInt64("UPLOAD_MAX_MB")
	if uploadMaxMB <= 0 {
		uploadMaxMB = 5
	}

	cfg := &Config{
		AppEnv:              appEnv,
		GinMode:             v.GetString("GIN_MODE"),
		DBDriver:            v.GetString("DB_DRIVER"),
		MySQLDSN:            v.GetString("MYSQL_DSN"),
		SQLitePath:          v.GetString("SQLITE_PATH"),
		HTTPAddr:            v.GetString("HTTP_ADDR"),
		JWTSecret:           v.GetString("JWT_SECRET"),
		DBAutoMigrate:       v.GetBool("DB_AUTO_MIGRATE"),
		DBRunMigrations:     v.GetBool("DB_RUN_MIGRATIONS"),
		AllowSQLiteFallback: v.GetBool("ALLOW_SQLITE_FALLBACK"),
		TrustedProxies:      splitCSV(v.GetString("TRUSTED_PROXIES")),
		UploadMaxBytes:      uploadMaxMB * 1024 * 1024,
		PublicAuthDebug:     v.GetBool("PUBLIC_AUTH_DEBUG"),
		InitAdminUsername:   v.GetString("INIT_ADMIN_USERNAME"),
		InitAdminPassword:   v.GetString("INIT_ADMIN_PASSWORD"),
		InventoryAutoDeduct: v.GetBool("INVENTORY_AUTO_DEDUCT"),
		UploadDir:           v.GetString("UPLOAD_DIR"),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func splitCSV(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.JWTSecret) == "" {
		return errors.New("JWT_SECRET 不能为空")
	}
	isProd := c.AppEnv == "prod" || c.AppEnv == "production"
	if !isProd {
		return nil
	}
	if c.JWTSecret == "please-change-me" || len(c.JWTSecret) < 32 {
		return errors.New("生产环境必须配置至少 32 字符的 JWT_SECRET，且不能使用默认值")
	}
	if c.InitAdminPassword == "admin123" || len(c.InitAdminPassword) < 12 {
		return errors.New("生产环境必须配置至少 12 字符的 INIT_ADMIN_PASSWORD，且不能使用默认值")
	}
	if c.PublicAuthDebug {
		return errors.New("生产环境必须关闭 PUBLIC_AUTH_DEBUG")
	}
	if c.DBDriver == "mysql" && strings.TrimSpace(c.MySQLDSN) == "" {
		return errors.New("生产环境使用 MySQL 时 MYSQL_DSN 不能为空")
	}
	if c.UploadMaxBytes <= 0 {
		return fmt.Errorf("UPLOAD_MAX_MB 无效：%s", strconv.FormatInt(c.UploadMaxBytes, 10))
	}
	return nil
}
