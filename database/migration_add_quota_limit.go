package database

import (
	"finance-manager/models"
	"fmt"

	"gorm.io/gorm"
)

// MigrateAddQuotaLimit adds the limit column to the quota table
func MigrateAddQuotaLimit(db *gorm.DB) error {
	// First ensure the quota table exists
	var tableCount int64
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_NAME = 'quota' AND TABLE_SCHEMA = DATABASE()").Count(&tableCount)

	// If table doesn't exist, create it with the auto-migration
	if tableCount == 0 {
		fmt.Println("Creating quota table via auto-migration...")
		if err := db.AutoMigrate(&models.Quota{}); err != nil {
			return fmt.Errorf("failed to create quota table: %v", err)
		}
	}

	// Now check if the column exists
	var columnCount int64
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME = 'quota' AND COLUMN_NAME = 'limit' AND TABLE_SCHEMA = DATABASE()").Count(&columnCount)

	// Only add the column if it doesn't exist
	if columnCount == 0 {
		fmt.Println("Adding 'limit' column to quota table...")
		return db.Exec("ALTER TABLE quota ADD COLUMN `limit` INTEGER NOT NULL DEFAULT 0;").Error
	}

	fmt.Println("Quota limit column already exists, skipping migration...")
	return nil
}
