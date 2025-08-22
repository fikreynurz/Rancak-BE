package database

import (
	"gorm.io/gorm"
)

// Migration: Add asset-related fields to transaction_items table
func MigrationAddAssetFieldsToTransactionItems(db *gorm.DB) error {
	// Check if the columns already exist before adding them
	var exists int64

	// Check if is_asset column exists
	if err := db.Raw(`
		SELECT COUNT(*) 
		FROM information_schema.COLUMNS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'transaction_items' 
		AND COLUMN_NAME = 'is_asset'
	`).Scan(&exists).Error; err != nil {
		return err
	}

	// Only add columns if they don't exist
	if exists == 0 {
		// Add is_asset column
		if err := db.Exec(`
			ALTER TABLE transaction_items 
			ADD COLUMN is_asset BOOLEAN NOT NULL DEFAULT FALSE
		`).Error; err != nil {
			return err
		}

		// Add asset_name column
		if err := db.Exec(`
			ALTER TABLE transaction_items 
			ADD COLUMN asset_name VARCHAR(255) NULL
		`).Error; err != nil {
			return err
		}

		// Add asset_category column
		if err := db.Exec(`
			ALTER TABLE transaction_items 
			ADD COLUMN asset_category VARCHAR(255) NULL
		`).Error; err != nil {
			return err
		}

		// Add useful_life_months column
		if err := db.Exec(`
			ALTER TABLE transaction_items 
			ADD COLUMN useful_life_months INT NULL
		`).Error; err != nil {
			return err
		}

		// Add depreciation_method column
		if err := db.Exec(`
			ALTER TABLE transaction_items 
			ADD COLUMN depreciation_method VARCHAR(100) NULL
		`).Error; err != nil {
			return err
		}
	}

	return nil
}
