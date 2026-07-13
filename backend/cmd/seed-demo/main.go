package main

import (
	"fmt"
	"log"
	"time"

	"vip-system/internal/config"
	"vip-system/internal/db"
	"vip-system/internal/logger"
	"vip-system/internal/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	zlog := logger.New(cfg.AppEnv)
	defer func() { _ = zlog.Sync() }()

	gormDB, err := db.Open(cfg.DBDriver, cfg.MySQLDSN, cfg.SQLitePath, cfg.AllowSQLiteFallback, zlog)
	if err != nil {
		log.Fatal(err)
	}
	if cfg.DBRunMigrations {
		if err := db.RunMigrations(gormDB); err != nil {
			log.Fatal(err)
		}
	} else if cfg.DBAutoMigrate {
		if err := db.AutoMigrateAll(gormDB); err != nil {
			log.Fatal(err)
		}
	}
	if err := seed.InitAdminIfEmpty(gormDB, cfg.InitAdminUsername, cfg.InitAdminPassword, zlog); err != nil {
		log.Fatal(err)
	}

	summary, err := seed.InitDemoData(gormDB, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("demo seed ok: members=%d technicians=%d services=%d orders=%d appointments=%d inventory=%d suppliers=%d purchases=%d styles=%d ledger_entries=%d\n",
		summary.Members,
		summary.Technicians,
		summary.ServiceItems,
		summary.Orders,
		summary.Appointments,
		summary.Inventory,
		summary.Suppliers,
		summary.Purchases,
		summary.Styles,
		summary.LedgerEntries,
	)
}
