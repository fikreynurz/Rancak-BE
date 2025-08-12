package database

import (
	"log"

	"gorm.io/gorm"
)

// CleanupAllTransactionData_20250812 cleans up all transaction-related data
// WARNING: This will delete ALL data from the specified tables!
func CleanupAllTransactionData_20250812(db *gorm.DB) error {
	log.Println("🚨 WARNING: Starting cleanup of ALL transaction-related data...")
	log.Println("This will delete data from: transactions, transaction_revisions, transaction_items, client_transaction_items, document_files, companies")

	// Disable foreign key checks temporarily (for MySQL/PostgreSQL compatibility)
	if err := db.Exec("SET foreign_key_checks = 0").Error; err != nil {
		log.Printf("Warning: Could not disable foreign key checks: %v", err)
	}

	// Delete in order to respect foreign key constraints
	tables := []string{
		"transaction_revisions",    // Child table first
		"transaction_items",        // Child table
		"client_transaction_items", // Child table
		"document_files",           // Child table
		"transactions",             // Parent table
		"companies",                // Independent table
	}

	for _, table := range tables {
		log.Printf("🗑️  Deleting all data from table: %s", table)

		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			log.Printf("❌ Error deleting from %s: %v", table, err)
			return err
		}

		// Reset auto-increment counter
		if err := db.Exec("ALTER TABLE " + table + " AUTO_INCREMENT = 1").Error; err != nil {
			log.Printf("⚠️  Warning: Could not reset auto-increment for %s: %v", table, err)
			// Don't return error for this as it's not critical
		}

		log.Printf("✅ Successfully cleaned table: %s", table)
	}

	// Re-enable foreign key checks
	if err := db.Exec("SET foreign_key_checks = 1").Error; err != nil {
		log.Printf("Warning: Could not re-enable foreign key checks: %v", err)
	}

	log.Println("🎉 Successfully completed cleanup of all transaction-related data!")
	log.Println("📊 All specified tables are now empty and ready for fresh data.")

	return nil
}

// CleanupSafeTransactionData_20250812 cleans up transaction data but preserves companies
// This is a safer option that keeps company configurations
func CleanupSafeTransactionData_20250812(db *gorm.DB) error {
	log.Println("🧹 Starting safe cleanup of transaction data (preserving companies)...")

	// Disable foreign key checks temporarily
	if err := db.Exec("SET foreign_key_checks = 0").Error; err != nil {
		log.Printf("Warning: Could not disable foreign key checks: %v", err)
	}

	// Delete only transaction-related data, keep companies
	tables := []string{
		"transaction_revisions",    // Child table first
		"transaction_items",        // Child table
		"client_transaction_items", // Child table
		"document_files",           // Child table
		"transactions",             // Parent table
		// Note: companies table is NOT included
	}

	for _, table := range tables {
		log.Printf("🗑️  Deleting all data from table: %s", table)

		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			log.Printf("❌ Error deleting from %s: %v", table, err)
			return err
		}

		// Reset auto-increment counter
		if err := db.Exec("ALTER TABLE " + table + " AUTO_INCREMENT = 1").Error; err != nil {
			log.Printf("⚠️  Warning: Could not reset auto-increment for %s: %v", table, err)
		}

		log.Printf("✅ Successfully cleaned table: %s", table)
	}

	// Re-enable foreign key checks
	if err := db.Exec("SET foreign_key_checks = 1").Error; err != nil {
		log.Printf("Warning: Could not re-enable foreign key checks: %v", err)
	}

	log.Println("🎉 Successfully completed safe cleanup!")
	log.Println("📊 Transaction data cleared, companies preserved.")

	return nil
}
