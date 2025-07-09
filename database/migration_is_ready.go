package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrateIsReadyColumn adds the is_ready column to transactions table
func MigrateIsReadyColumn(db *gorm.DB) error {
	// Check if the column already exists
	hasColumn := db.Migrator().HasColumn(&models.Transaction{}, "is_ready")
	if !hasColumn {
		// Add the is_ready column with default value false
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN is_ready BOOLEAN DEFAULT FALSE").Error; err != nil {
			return err
		}
	}

	return nil
}
