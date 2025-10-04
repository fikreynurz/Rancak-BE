package database

import (
	"finance-manager/models"
	"log"

	"gorm.io/gorm"
)

// MigrateStockReconciliation creates the stock reconciliation tables
func MigrateStockReconciliation(db *gorm.DB) error {
	log.Println("🔄 Running migration: Create stock reconciliation tables...")

	// Create stock_reconciliation_requests table
	if err := db.AutoMigrate(&models.StockReconciliationRequest{}); err != nil {
		log.Printf("❌ Failed to create stock_reconciliation_requests table: %v", err)
		return err
	}

	// Create stock_reconciliation_items table
	if err := db.AutoMigrate(&models.StockReconciliationItem{}); err != nil {
		log.Printf("❌ Failed to create stock_reconciliation_items table: %v", err)
		return err
	}

	// Add indexes for better query performance
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_stock_reconciliation_requests_status 
		ON stock_reconciliation_requests(status);
	`).Error; err != nil {
		log.Printf("⚠️  Warning: Failed to create status index: %v", err)
		// Don't return error for index creation failure
	}

	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_stock_reconciliation_requests_company_status 
		ON stock_reconciliation_requests(company_id, status);
	`).Error; err != nil {
		log.Printf("⚠️  Warning: Failed to create company_status index: %v", err)
		// Don't return error for index creation failure
	}

	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_stock_reconciliation_items_request_item 
		ON stock_reconciliation_items(request_id, item_code);
	`).Error; err != nil {
		log.Printf("⚠️  Warning: Failed to create request_item index: %v", err)
		// Don't return error for index creation failure
	}

	log.Println("✅ Stock reconciliation tables migration completed successfully")
	return nil
}
