package database

import (
	"fmt"

	"gorm.io/gorm"
)

// MigrationAddAssetFieldsToClientTransactionItems adds asset-related fields to client_transaction_items table
func MigrationAddAssetFieldsToClientTransactionItems(db *gorm.DB) error {
	fmt.Println("Migrating: Adding asset fields to client_transaction_items table")

	// Check if the columns already exist
	var columnCount int64

	// Check for is_asset column
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		AND TABLE_NAME = 'client_transaction_items'
		AND COLUMN_NAME = 'is_asset'
	`).Count(&columnCount).Error; err != nil {
		return fmt.Errorf("error checking is_asset column: %v", err)
	}

	if columnCount > 0 {
		fmt.Println("Asset fields migration already applied to client_transaction_items, skipping...")
		return nil
	}

	// Add asset-related columns to client_transaction_items table
	return db.Transaction(func(tx *gorm.DB) error {
		// Add is_asset column
		if err := tx.Exec("ALTER TABLE client_transaction_items ADD COLUMN is_asset BOOLEAN DEFAULT FALSE").Error; err != nil {
			return fmt.Errorf("failed to add is_asset column: %v", err)
		}

		// Add asset_name column
		if err := tx.Exec("ALTER TABLE client_transaction_items ADD COLUMN asset_name VARCHAR(255) NULL").Error; err != nil {
			return fmt.Errorf("failed to add asset_name column: %v", err)
		}

		// Add asset_category column
		if err := tx.Exec("ALTER TABLE client_transaction_items ADD COLUMN asset_category VARCHAR(255) NULL").Error; err != nil {
			return fmt.Errorf("failed to add asset_category column: %v", err)
		}

		// Add useful_life_months column
		if err := tx.Exec("ALTER TABLE client_transaction_items ADD COLUMN useful_life_months INT NULL").Error; err != nil {
			return fmt.Errorf("failed to add useful_life_months column: %v", err)
		}

		// Add depreciation_method column
		if err := tx.Exec("ALTER TABLE client_transaction_items ADD COLUMN depreciation_method VARCHAR(100) NULL").Error; err != nil {
			return fmt.Errorf("failed to add depreciation_method column: %v", err)
		}

		fmt.Println("✅ Successfully added asset fields to client_transaction_items table")
		return nil
	})
}
