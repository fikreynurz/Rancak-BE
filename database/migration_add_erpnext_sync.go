package database

import (
	"fmt"

	"gorm.io/gorm"
)

// MigrationAddERPNextSyncToCompany adds erp_next_synced, erp_next_sync_error, and erp_next_sync_attempts fields to companies table
func MigrationAddERPNextSyncToCompany(db *gorm.DB) error {
	// Check if migration already applied by checking if erp_next_synced column exists
	var exists bool
	if err := db.Raw("SELECT COUNT(*) > 0 FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME = 'companies' AND COLUMN_NAME = 'erp_next_synced'").Scan(&exists).Error; err != nil {
		return fmt.Errorf("error checking ERPNext sync migration: %v", err)
	}

	if exists {
		fmt.Println("ERPNext sync migration already applied, skipping...")
		return nil
	}

	fmt.Println("Starting ERPNext sync migration...")

	// Start a transaction for the migration
	return db.Transaction(func(tx *gorm.DB) error {
		// Add erp_next_synced column (boolean, default false)
		if err := tx.Exec("ALTER TABLE companies ADD COLUMN erp_next_synced BOOLEAN DEFAULT FALSE").Error; err != nil {
			return fmt.Errorf("failed to add erp_next_synced column: %v", err)
		}

		// Add erp_next_sync_error column (text)
		if err := tx.Exec("ALTER TABLE companies ADD COLUMN erp_next_sync_error TEXT").Error; err != nil {
			return fmt.Errorf("failed to add erp_next_sync_error column: %v", err)
		}

		// Add erp_next_sync_attempts column (int, default 0)
		if err := tx.Exec("ALTER TABLE companies ADD COLUMN erp_next_sync_attempts INT DEFAULT 0").Error; err != nil {
			return fmt.Errorf("failed to add erp_next_sync_attempts column: %v", err)
		}

		fmt.Println("ERPNext sync migration completed successfully!")
		return nil
	})
}
