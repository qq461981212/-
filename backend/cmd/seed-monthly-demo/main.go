package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"vip-system/internal/config"
	"vip-system/internal/db"
	"vip-system/internal/logger"
	"vip-system/internal/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		exitErr(err)
	}
	log := logger.New(cfg.AppEnv)
	defer func() { _ = log.Sync() }()

	gormDB, err := db.Open(cfg.DBDriver, cfg.MySQLDSN, cfg.SQLitePath, cfg.AllowSQLiteFallback, log)
	if err != nil {
		exitErr(err)
	}
	if cfg.DBRunMigrations {
		if err := db.RunMigrations(gormDB); err != nil {
			exitErr(err)
		}
	} else if cfg.DBAutoMigrate {
		if err := db.AutoMigrateAll(gormDB); err != nil {
			exitErr(err)
		}
	}
	if err := seed.InitAdminIfEmpty(gormDB, cfg.InitAdminUsername, cfg.InitAdminPassword, log); err != nil {
		exitErr(err)
	}

	start := time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local)
	summary, err := seed.InitMonthlyDemoData(gormDB, start, time.Now())
	if err != nil {
		exitErr(err)
	}
	b, _ := json.MarshalIndent(summary, "", "  ")
	fmt.Println(string(b))
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
