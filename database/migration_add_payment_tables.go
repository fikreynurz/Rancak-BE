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
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_payment_transactions_user_pk ON payment_transactions(user_pk);
		CREATE INDEX IF NOT EXISTS idx_payment_transactions_tenant_pk ON payment_transactions(tenant_pk);
		CREATE INDEX IF NOT EXISTS idx_payment_transactions_status ON payment_transactions(status);
		CREATE INDEX IF NOT EXISTS idx_payment_transactions_expires_at ON payment_transactions(expires_at);
		CREATE INDEX IF NOT EXISTS idx_payment_transaction_items_payment_transaction_id ON payment_transaction_items(payment_transaction_id);
		CREATE INDEX IF NOT EXISTS idx_payment_transaction_fees_payment_transaction_id ON payment_transaction_fees(payment_transaction_id);
		CREATE INDEX IF NOT EXISTS idx_payment_transaction_fees_type ON payment_transaction_fees(type);
	`).Error; err != nil {
		return err
	}

	return nil
}
