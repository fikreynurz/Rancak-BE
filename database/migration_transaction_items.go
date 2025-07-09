package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrateTransactionItemsTable creates the transaction_items table
func MigrateTransactionItemsTable(db *gorm.DB) error {
	// Check if the table already exists
	if !db.Migrator().HasTable(&models.TransactionItem{}) {
		// Create the transaction_items table
		if err := db.AutoMigrate(&models.TransactionItem{}); err != nil {
			return err
		}
	}

	return nil
}
