package database

import (
	"fmt"

	"github.com/Lucas-Eduardo-Goncalves/arkyn-store/internal/infra/database/models"
	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&models.TrafficSourceModel{},
		&models.WebhookModel{},
		&models.OutgoingHostModel{},
		&models.OutgoingPathModel{},
	)

	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	return nil
}
