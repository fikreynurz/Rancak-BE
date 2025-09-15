package database

import (
	"log"

	"gorm.io/gorm"
)

// AddItemNameColumn adds item_name column to transaction_items and client_transaction_items tables
func AddItemNameColumn(db *gorm.DB) error {
	log.Println("🔄 Running migration: Add item_name column to transaction items tables...")

	// Check and add item_name column to transaction_items table
	var exists int
	err := db.Raw(`
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		AND TABLE_NAME = 'transaction_items'
		AND COLUMN_NAME = 'item_name'
	`).Scan(&exists).Error
	if err != nil {
		return err
	}

	if exists == 0 {
		err = db.Exec(`
			ALTER TABLE transaction_items 
			ADD COLUMN item_name VARCHAR(255) AFTER name
		`).Error
		if err != nil {
			log.Printf("❌ Failed to add item_name column to transaction_items: %v", err)
			return err
		}
		log.Println("✅ Added item_name column to transaction_items")
	} else {
		log.Println("⚠️ item_name column already exists in transaction_items, skipping...")
	}

	// Check and add item_name column to client_transaction_items table
	err = db.Raw(`
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		AND TABLE_NAME = 'client_transaction_items'
		AND COLUMN_NAME = 'item_name'
	`).Scan(&exists).Error
	if err != nil {
		return err
	}

	if exists == 0 {
		err = db.Exec(`
			ALTER TABLE client_transaction_items 
			ADD COLUMN item_name VARCHAR(255) AFTER name
		`).Error
		if err != nil {
			log.Printf("❌ Failed to add item_name column to client_transaction_items: %v", err)
			return err
		}
		log.Println("✅ Added item_name column to client_transaction_items")
	} else {
		log.Println("⚠️ item_name column already exists in client_transaction_items, skipping...")
	}

	log.Println("✅ Successfully completed item_name column migration")
	return nil
}
