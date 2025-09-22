package database

import (
	"log"

	"gorm.io/gorm"
)

// MigrationAddBOMTables adds BOM-related tables to support Bill of Materials functionality
func MigrationAddBOMTables(db *gorm.DB) error {
	log.Println("🏗️ Running migration: Add BOM Tables")

	// BOM main table
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS boms (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			bom_ref VARCHAR(100) UNIQUE NOT NULL,
			finished_good_item VARCHAR(100) NOT NULL,
			finished_good_name VARCHAR(255),
			company_id BIGINT,
			quantity DECIMAL(10,4) DEFAULT 1,
			description TEXT,
			is_active BOOLEAN DEFAULT true,
			is_default BOOLEAN DEFAULT true,
			total_cost DECIMAL(15,2) DEFAULT 0,
			cost_per_unit DECIMAL(15,2) DEFAULT 0,
			
			-- ERPNext sync fields
			erpnext_bom_name VARCHAR(100),
			erpnext_synced BOOLEAN DEFAULT false,
			erpnext_sync_at TIMESTAMP NULL,
			
			-- Audit fields
			created_by BIGINT,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW() ON UPDATE NOW(),
			
			-- Indexes for performance
			INDEX idx_boms_finished_good (finished_good_item),
			INDEX idx_boms_company (company_id),
			INDEX idx_boms_active (is_active),
			CONSTRAINT unique_active_bom_per_item_company UNIQUE (finished_good_item, company_id, is_active),
			
			-- Foreign key constraints
			CONSTRAINT fk_boms_company FOREIGN KEY (company_id) REFERENCES companies(id),
			CONSTRAINT fk_boms_created_by FOREIGN KEY (created_by) REFERENCES users(id)
		);
	`).Error; err != nil {
		return err
	}

	// BOM items table (raw materials)
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS bom_items (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			bom_id BIGINT NOT NULL,
			raw_material_item VARCHAR(100) NOT NULL,
			raw_material_name VARCHAR(255),
			qty_per_unit DECIMAL(10,4) NOT NULL,
			uom VARCHAR(50) NOT NULL,
			rate DECIMAL(15,2) DEFAULT 0,
			total_cost DECIMAL(15,2) DEFAULT 0,
			
			-- Source transaction reference (traceability)
			source_transaction_id BIGINT,
			source_transaction_item_id BIGINT,
			
			created_at TIMESTAMP DEFAULT NOW(),
			
			-- Indexes
			INDEX idx_bom_items_bom (bom_id),
			INDEX idx_bom_items_raw_material (raw_material_item),
			INDEX idx_bom_items_source_transaction (source_transaction_id),
			CONSTRAINT unique_raw_material_per_bom UNIQUE (bom_id, raw_material_item),
			
			-- Foreign key constraints
			CONSTRAINT fk_bom_items_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE,
			CONSTRAINT fk_bom_items_source_transaction FOREIGN KEY (source_transaction_id) REFERENCES transactions(id),
			CONSTRAINT fk_bom_items_source_transaction_item FOREIGN KEY (source_transaction_item_id) REFERENCES transaction_items(id)
		);
	`).Error; err != nil {
		return err
	}

	// Add BOM reference to transaction_items (skip if columns already exist)
	if err := db.Exec(`
		ALTER TABLE transaction_items 
		ADD COLUMN bom_id BIGINT,
		ADD COLUMN is_bom_source BOOLEAN DEFAULT false,
		ADD CONSTRAINT fk_transaction_items_bom FOREIGN KEY (bom_id) REFERENCES boms(id);
	`).Error; err != nil {
		// Ignore error if columns already exist
		log.Printf("Note: BOM columns in transaction_items might already exist: %v", err)
	}

	// BOM revisions table (for tracking changes)
	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS bom_revisions (
			id BIGINT AUTO_INCREMENT PRIMARY KEY,
			bom_id BIGINT NOT NULL,
			revision_number INT NOT NULL,
			change_description TEXT,
			previous_total_cost DECIMAL(15,2),
			new_total_cost DECIMAL(15,2),
			changed_by BIGINT,
			changed_at TIMESTAMP DEFAULT NOW(),
			
			INDEX idx_bom_revisions_bom (bom_id),
			INDEX idx_bom_revisions_changed_at (changed_at),
			
			-- Foreign key constraints
			CONSTRAINT fk_bom_revisions_bom FOREIGN KEY (bom_id) REFERENCES boms(id) ON DELETE CASCADE,
			CONSTRAINT fk_bom_revisions_changed_by FOREIGN KEY (changed_by) REFERENCES users(id)
		);
	`).Error; err != nil {
		return err
	}

	log.Println("✅ BOM tables created successfully")
	return nil
}
