package app

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"

	"vip-system/internal/config"
	"vip-system/internal/db"
	"vip-system/internal/httpapi"
	"vip-system/internal/logger"
	"vip-system/internal/seed"
)

// Run 启动应用
func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.AppEnv)
	defer func() { _ = log.Sync() }()

	gin.SetMode(cfg.GinMode)

	// 初始化数据库
	gormDB, err := db.Open(cfg.DBDriver, cfg.MySQLDSN, cfg.SQLitePath, cfg.AllowSQLiteFallback, log)
	if err != nil {
		return err
	}

	if cfg.DBRunMigrations {
		if err := db.RunMigrations(gormDB); err != nil {
			return err
		}
	} else if cfg.DBAutoMigrate {
		if err := db.AutoMigrateAll(gormDB); err != nil {
			return err
		}
	}

	// 初始化默认数据（仅在空库时）
	if err := seed.InitAdminIfEmpty(gormDB, cfg.InitAdminUsername, cfg.InitAdminPassword, log); err != nil {
		return err
	}

	// 路由
	r := gin.New()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return err
	}
	r.MaxMultipartMemory = cfg.UploadMaxBytes
	r.Use(gin.Recovery())
	r.Use(httpapi.RequestIDMiddleware())
	r.Use(httpapi.GinZapLogger(log))
	r.Use(httpapi.OperationLogMiddleware(gormDB, log))

	// 上传目录准备 + 静态资源
	if cfg.UploadDir != "" {
		_ = os.MkdirAll(cfg.UploadDir, 0755)
		r.Static("/uploads", filepath.Clean(cfg.UploadDir))
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	httpapi.RegisterRoutes(r, httpapi.Dependencies{
		DB:                  gormDB,
		JWTSecret:           []byte(cfg.JWTSecret),
		Logger:              log,
		InventoryAutoDeduct: cfg.InventoryAutoDeduct,
		UploadDir:           cfg.UploadDir,
		UploadMaxBytes:      cfg.UploadMaxBytes,
		PublicAuthDebug:     cfg.PublicAuthDebug,
	})

	addr := cfg.HTTPAddr
	if envAddr := os.Getenv("PORT"); envAddr != "" {
		// 兼容某些平台以 PORT 指定端口的习惯
		addr = fmt.Sprintf(":%s", envAddr)
	}

	log.Info("http server starting", logger.String("addr", addr))
	return r.Run(addr)
}
