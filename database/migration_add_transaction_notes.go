package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrateTransactionNotesTable creates the transaction_notes table
func MigrateTransactionNotesTable(db *gorm.DB) error {
	// Create the transaction_notes table
	if err := db.AutoMigrate(&models.TransactionNote{}); err != nil {
		return err
	}

	// Check if indexes exist before creating them (MySQL compatibility)
	var count int64

	// Check if transaction_id index exists
	db.Raw("SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'transaction_notes' AND index_name = 'idx_transaction_notes_transaction_id'").Scan(&count)
	if count == 0 {
		if err := db.Exec("CREATE INDEX idx_transaction_notes_transaction_id ON transaction_notes(transaction_id)").Error; err != nil {
			return err
		}
	}

	// Check if user_gt_ip_id index exists
	db.Raw("SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = 'transaction_notes' AND index_name = 'idx_transaction_notes_user_gt_ip_id'").Scan(&count)
	if count == 0 {
		if err := db.Exec("CREATE INDEX idx_transaction_notes_user_gt_ip_id ON transaction_notes(user_gt_ip_id)").Error; err != nil {
			return err
		}
	}

	return nil
}
