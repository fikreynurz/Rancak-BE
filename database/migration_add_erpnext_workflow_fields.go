package database

import (
	"gorm.io/gorm"
)

func migration_add_erpnext_workflow_fields(db *gorm.DB) error {
	// Add ERPNext workflow fields to transactions table
	err := db.Exec(`
		ALTER TABLE transactions 
		ADD COLUMN IF NOT EXISTS erp_next_stage VARCHAR(50) DEFAULT 'pending',
		ADD COLUMN IF NOT EXISTS purchase_order_name VARCHAR(255),
		ADD COLUMN IF NOT EXISTS purchase_receipt_name VARCHAR(255),
		ADD COLUMN IF NOT EXISTS sales_order_name VARCHAR(255),
		ADD COLUMN IF NOT EXISTS delivery_note_name VARCHAR(255),
		ADD COLUMN IF NOT EXISTS payment_entry_name VARCHAR(255)
	`).Error

	if err != nil {
		return err
	}

	// Add indexes for better performance
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_transactions_erp_next_stage ON transactions(erp_next_stage)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_transactions_purchase_order_name ON transactions(purchase_order_name)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_transactions_sales_order_name ON transactions(sales_order_name)`)

	return nil
}
