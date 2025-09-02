package database

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

func MigrateAddCompanyAbbreviation(db *gorm.DB) error {
	log.Println("🔧 Running migration: Add abbreviation cache columns to companies table")

	// Check if abbreviation column already exists
	var abbreviationExists int64
	db.Raw(`
		SELECT COUNT(*) 
		FROM information_schema.COLUMNS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'companies' 
		AND COLUMN_NAME = 'abbreviation'
	`).Count(&abbreviationExists)

	if abbreviationExists == 0 {
		// Add abbreviation column
		if err := db.Exec(`ALTER TABLE companies ADD COLUMN abbreviation VARCHAR(10)`).Error; err != nil {
			return fmt.Errorf("failed to add abbreviation column: %w", err)
		}
		log.Println("✅ Added abbreviation column")
	} else {
		log.Println("⚠️ Abbreviation column already exists, skipping")
	}

	// Check if abbreviation_cached_at column already exists
	var cachedAtExists int64
	db.Raw(`
		SELECT COUNT(*) 
		FROM information_schema.COLUMNS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'companies' 
		AND COLUMN_NAME = 'abbreviation_cached_at'
	`).Count(&cachedAtExists)

	if cachedAtExists == 0 {
		// Add abbreviation_cached_at column
		if err := db.Exec(`ALTER TABLE companies ADD COLUMN abbreviation_cached_at TIMESTAMP NULL`).Error; err != nil {
			return fmt.Errorf("failed to add abbreviation_cached_at column: %w", err)
		}
		log.Println("✅ Added abbreviation_cached_at column")
	} else {
		log.Println("⚠️ Abbreviation_cached_at column already exists, skipping")
	}

	// Create index on abbreviation for faster lookups
	var indexExists int64
	db.Raw(`
		SELECT COUNT(*) 
		FROM information_schema.STATISTICS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'companies' 
		AND INDEX_NAME = 'idx_companies_abbreviation'
	`).Count(&indexExists)

	if indexExists == 0 {
		if err := db.Exec(`
			CREATE INDEX idx_companies_abbreviation 
			ON companies(abbreviation) 
		`).Error; err != nil {
			log.Printf("⚠️ Warning: Failed to create index on abbreviation column: %v", err)
			// Don't fail the migration for index creation
		} else {
			log.Println("✅ Created index on abbreviation column")
		}
	} else {
		log.Println("⚠️ Abbreviation index already exists, skipping")
	}

	log.Println("✅ Migration completed: Add abbreviation cache columns to companies table")
	return nil
}
