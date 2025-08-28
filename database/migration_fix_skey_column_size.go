package database

import "gorm.io/gorm"

// MigrationFixSkeyColumnSize fixes skey column size from VARCHAR(255) to TEXT
// to accommodate longer JWT tokens in payment URLs
func MigrationFixSkeyColumnSize(db *gorm.DB) error {
	// Check if table exists
	if !db.Migrator().HasTable("payment_transactions") {
		// Table doesn't exist, skip this migration
		return nil
	}

	// Check if skey column exists
	if !db.Migrator().HasColumn("payment_transactions", "skey") {
		// Column doesn't exist, skip this migration
		return nil
	}

	// Modify skey column to TEXT type
	return db.Exec("ALTER TABLE payment_transactions MODIFY COLUMN skey TEXT COMMENT 'Unique skey for payment URL generation (supports long JWT tokens)'").Error
}
