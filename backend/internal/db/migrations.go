package db

import (
	"time"

	"gorm.io/gorm"

	"vip-system/internal/models"
)

type SchemaMigration struct {
	Version   string    `gorm:"column:version;type:varchar(64);primaryKey" json:"version"`
	Name      string    `gorm:"column:name;type:varchar(128);not null" json:"name"`
	AppliedAt time.Time `gorm:"column:applied_at;not null" json:"applied_at"`
}

func (SchemaMigration) TableName() string { return "schema_migrations" }

type migration struct {
	version string
	name    string
	run     func(*gorm.DB) error
}

// RunMigrations 执行受版本表约束的迁移。
func RunMigrations(db *gorm.DB) error {
	if err := db.AutoMigrate(&SchemaMigration{}); err != nil {
		return err
	}
	migrations := []migration{
		{
			version: "202605260001",
			name:    "initial_gorm_schema",
			run:     AutoMigrateAll,
		},
		{
			version: "202607070001",
			name:    "service_records_and_member_crm_stats",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&models.Member{},
					&models.ServiceRecord{},
					&models.ServiceRecordItem{},
					&models.ServiceRecordImage{},
				)
			},
		},
		{
			version: "202607070002",
			name:    "marketing_campaigns",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(
					&models.MarketingCampaign{},
					&models.CampaignCustomer{},
				)
			},
		},
		{
			version: "202607070003",
			name:    "member_segment_crm_filters",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(&models.MemberSegment{})
			},
		},
		{
			version: "202607080001",
			name:    "campaign_customer_crm_snapshot",
			run: func(db *gorm.DB) error {
				return db.AutoMigrate(&models.CampaignCustomer{})
			},
		},
	}
	for _, m := range migrations {
		var cnt int64
		if err := db.Model(&SchemaMigration{}).Where("version = ?", m.version).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt > 0 {
			continue
		}
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := m.run(tx); err != nil {
				return err
			}
			return tx.Create(&SchemaMigration{Version: m.version, Name: m.name, AppliedAt: time.Now()}).Error
		}); err != nil {
			return err
		}
	}
	return nil
}
