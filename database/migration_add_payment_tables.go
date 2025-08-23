package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrationAddPaymentTables adds payment-related tables
func MigrationAddPaymentTables(db *gorm.DB) error {
	// Create payment_transactions table
	if err := db.AutoMigrate(&models.PaymentTransaction{}); err != nil {
		return err
	}

	// Create payment_transaction_items table
	if err := db.AutoMigrate(&models.PaymentTransactionItem{}); err != nil {
		return err
	}

	// Create payment_transaction_fees table
	if err := db.AutoMigrate(&models.PaymentTransactionFee{}); err != nil {
		return err
	}

	// Add indexes for better performance
	if err := createIndexIfNotExists(db, "idx_payment_transactions_user_pk", "payment_transactions", "user_pk"); err != nil {
		return err
	}

	if err := createIndexIfNotExists(db, "idx_payment_transactions_tenant_pk", "payment_transactions", "tenant_pk"); err != nil {
		return err
	}

	if err := createIndexIfNotExists(db, "idx_payment_transactions_status", "payment_transactions", "status"); err != nil {
		return err
	}

	if err := createIndexIfNotExists(db, "idx_payment_transactions_expires_at", "payment_transactions", "expires_at"); err != nil {
		return err
	}

	if err := createIndexIfNotExists(db, "idx_payment_transaction_items_payment_transaction_id", "payment_transaction_items", "payment_transaction_id"); err != nil {
		return err
	}

	if err := createIndexIfNotExists(db, "idx_payment_transaction_fees_payment_transaction_id", "payment_transaction_fees", "payment_transaction_id"); err != nil {
		return err
	}

	if err := createIndexIfNotExists(db, "idx_payment_transaction_fees_type", "payment_transaction_fees", "type(10)"); err != nil {
		return err
	}

	return nil
}

// Helper function to create index if it doesn't exist
func createIndexIfNotExists(db *gorm.DB, indexName, tableName, columnName string) error {
	var exists int64

	// Check if the index already exists
	if err := db.Raw(`
		SELECT COUNT(*) 
		FROM information_schema.STATISTICS 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = ? 
		AND INDEX_NAME = ?
	`, tableName, indexName).Scan(&exists).Error; err != nil {
		return err
	}

	// Create index if it doesn't exist
	if exists == 0 {
		sql := "CREATE INDEX " + indexName + " ON " + tableName + "(" + columnName + ")"
		if err := db.Exec(sql).Error; err != nil {
			return err
		}
	}

	return nil
}
