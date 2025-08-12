package database

import (
	"log"

	"gorm.io/gorm"
)

// AddStockAndManufacturingFields_20250812 adds stock and manufacturing fields to companies and transactions tables
func AddStockAndManufacturingFields_20250812(db *gorm.DB) error {
	log.Println("Running migration: AddStockAndManufacturingFields_20250812")

	// Helper function to check if column exists
	columnExists := func(tableName, columnName string) bool {
		var count int64
		db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND COLUMN_NAME = ?", tableName, columnName).Scan(&count)
		return count > 0
	}

	// Add stock and manufacturing fields to companies table
	log.Println("Adding fields to companies table...")

	if !columnExists("companies", "maintain_stock") {
		if err := db.Exec("ALTER TABLE companies ADD COLUMN maintain_stock BOOLEAN NOT NULL DEFAULT FALSE").Error; err != nil {
			log.Printf("Error adding maintain_stock column: %v", err)
			return err
		}
		log.Println("✅ Added maintain_stock column")
	}

	if !columnExists("companies", "business_type") {
		if err := db.Exec("ALTER TABLE companies ADD COLUMN business_type VARCHAR(20) NOT NULL DEFAULT 'service'").Error; err != nil {
			log.Printf("Error adding business_type column: %v", err)
			return err
		}
		log.Println("✅ Added business_type column")
	}

	if !columnExists("companies", "enable_manufacturing") {
		if err := db.Exec("ALTER TABLE companies ADD COLUMN enable_manufacturing BOOLEAN NOT NULL DEFAULT FALSE").Error; err != nil {
			log.Printf("Error adding enable_manufacturing column: %v", err)
			return err
		}
		log.Println("✅ Added enable_manufacturing column")
	}

	if !columnExists("companies", "default_warehouse") {
		if err := db.Exec("ALTER TABLE companies ADD COLUMN default_warehouse VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding default_warehouse column: %v", err)
			return err
		}
		log.Println("✅ Added default_warehouse column")
	}

	if !columnExists("companies", "default_manufacturing_warehouse") {
		if err := db.Exec("ALTER TABLE companies ADD COLUMN default_manufacturing_warehouse VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding default_manufacturing_warehouse column: %v", err)
			return err
		}
		log.Println("✅ Added default_manufacturing_warehouse column")
	}

	// Add manufacturing fields to transactions table
	log.Println("Adding manufacturing fields to transactions table...")

	if !columnExists("transactions", "work_order_ref") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN work_order_ref VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding work_order_ref column: %v", err)
			return err
		}
		log.Println("✅ Added work_order_ref column")
	}

	if !columnExists("transactions", "bom_ref") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN bom_ref VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding bom_ref column: %v", err)
			return err
		}
		log.Println("✅ Added bom_ref column")
	}

	if !columnExists("transactions", "finished_good_item") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN finished_good_item VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding finished_good_item column: %v", err)
			return err
		}
		log.Println("✅ Added finished_good_item column")
	}

	if !columnExists("transactions", "production_qty") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN production_qty DECIMAL(10,2) DEFAULT 0").Error; err != nil {
			log.Printf("Error adding production_qty column: %v", err)
			return err
		}
		log.Println("✅ Added production_qty column")
	}

	if !columnExists("transactions", "source_warehouse") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN source_warehouse VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding source_warehouse column: %v", err)
			return err
		}
		log.Println("✅ Added source_warehouse column")
	}

	if !columnExists("transactions", "target_warehouse") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN target_warehouse VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding target_warehouse column: %v", err)
			return err
		}
		log.Println("✅ Added target_warehouse column")
	}

	if !columnExists("transactions", "wip_warehouse") {
		if err := db.Exec("ALTER TABLE transactions ADD COLUMN wip_warehouse VARCHAR(255) DEFAULT ''").Error; err != nil {
			log.Printf("Error adding wip_warehouse column: %v", err)
			return err
		}
		log.Println("✅ Added wip_warehouse column")
	}

	// Add check constraint for business_type (only if not exists)
	var constraintCount int64
	db.Raw("SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLE_CONSTRAINTS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'companies' AND CONSTRAINT_NAME = 'chk_business_type'").Scan(&constraintCount)

	if constraintCount == 0 {
		if err := db.Exec("ALTER TABLE companies ADD CONSTRAINT chk_business_type CHECK (business_type IN ('service', 'trading', 'manufacturing', 'mixed'))").Error; err != nil {
			log.Printf("Warning: Could not add business_type constraint: %v", err)
			// Don't return error for constraint as some databases might handle this differently
		} else {
			log.Println("✅ Added business_type constraint")
		}
	}

	log.Println("Successfully completed migration: AddStockAndManufacturingFields_20250812")
	return nil
}
