package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrateDropIsReadyColumn removes the is_ready column from transactions table
func MigrateDropIsReadyColumn(db *gorm.DB) error {
	// Check if the column exists
	hasColumn := db.Migrator().HasColumn(&models.Transaction{}, "is_ready")
	if hasColumn {
		// Remove the is_ready column
		if err := db.Exec("ALTER TABLE transactions DROP COLUMN is_ready").Error; err != nil {
			return err
		}
	}

	return nil
}
