package initializers

import (
	"fmt"

	"github.com/charmbracelet/log"
	"github.com/fminister/co2monitor.api/db"
	"github.com/fminister/co2monitor.api/models"
	"gorm.io/gorm"
)

func SyncDatabase() {
	db := db.GetDB()
	db.AutoMigrate(
		&models.Co2Data{},
		&models.Location{},
	)

	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(&models.Co2Data{}); err != nil {
		log.Errorf("Failed to parse Co2Data schema for index creation: %s", err)
		return
	}

	createIndexSQL := fmt.Sprintf(
		"CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_co2_data_location_created_at ON %s (location_id, created_at) WHERE deleted_at IS NULL;",
		stmt.Schema.Table,
	)
	if err := db.Exec(createIndexSQL).Error; err != nil {
		log.Errorf("Failed to create index idx_co2_data_location_created_at: %s", err)
	}
}
