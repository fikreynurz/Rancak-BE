package database

import (
	"log"

	"gorm.io/gorm"
)

func AddClarificationNotesColumn(db *gorm.DB) error {
	log.Println("Adding clarification_notes column to transactions table...")

	// Check if column already exists
	var count int64
	err := db.Raw(`
		SELECT COUNT(*) 
		FROM INFORMATION_SCHEMA.COLUMNS 
		WHERE TABLE_NAME = 'transactions' 
		AND COLUMN_NAME = 'clarification_notes' 
		AND TABLE_SCHEMA = DATABASE()
	`).Scan(&count).Error

	if err != nil {
		return err
	}

	if count > 0 {
		log.Println("Clarification notes column already exists, skipping migration...")
		return nil
	}

	// Add the new column
	err = db.Exec(`
		ALTER TABLE transactions 
		ADD COLUMN clarification_notes TEXT NULL 
		COMMENT 'Notes from recorder when requesting clarification from client'
	`).Error

	if err != nil {
		log.Printf("Failed to add clarification_notes column: %v", err)
		return err
	}

	log.Println("Successfully added clarification_notes column to transactions table")
	return nil
}
