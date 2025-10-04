package database

import (
	"fmt"

	"gorm.io/gorm"
)

// RunAllMigrations runs all migrations in the correct order
func RunAllMigrations(db *gorm.DB) error {
	// First run the pre-migration hook to clean up conflicts
	if err := MigrationPreHook(db); err != nil {
		return err
	}

	// First run the GTIP migration
	if err := MigrateToGTIPOnly(db); err != nil {
		return err
	}

	// Remove the is_ready column since we're now assuming clients are committed when they upload transactions
	if err := MigrateDropIsReadyColumn(db); err != nil {
		return err
	}

	// Create the transaction_items table
	if err := MigrateTransactionItemsTable(db); err != nil {
		return err
	}

	// Add quota limit column
	if err := MigrateAddQuotaLimit(db); err != nil {
		return err
	}

	// Add required_by column to transaction_items
	if err := migrationAddRequiredByToTransactionItems(db); err != nil {
		return err
	}

	// Add transaction_revisions table
	if err := MigrateTransactionRevisionsTable(db); err != nil {
		return err
	}

	if err := MigrateCreateClientTransactionItemsTable(db); err != nil {
		return err
	}

	// Add clarification_notes column to transactions table
	if err := AddClarificationNotesColumn(db); err != nil {
		return err
	}

	// Add company relationship to transactions
	if err := MigrationAddCompanyToTransaction(db); err != nil {
		return err
	}

	// Add ERPNext sync fields to companies
	if err := MigrationAddERPNextSyncToCompany(db); err != nil {
		return err
	}

	// Add stock and manufacturing fields
	if err := AddStockAndManufacturingFields_20250812(db); err != nil {
		return err
	}

	// Add notifications table
	if err := MigrateNotifications(db); err != nil {
		return err
	}

	// Fix notifications column name
	if err := MigrateFixNotificationsColumn(db); err != nil {
		return err
	}

	// Fix notification data by copying gt_ip_id to user_gtip_id
	if err := MigrateFixNotificationData(db); err != nil {
		return err
	}

	// Unify notification user id column to gt_ip_id and backfill from legacy columns
	if err := MigrateFixNotificationUnify(db); err != nil {
		return err
	}

	// Add FCM tokens table for push notifications
	if err := MigrateFCMTokens(db); err != nil {
		return err
	}

	// Add payment tables
	if err := MigrationAddPaymentTables(db); err != nil {
		return err
	}

	// Fix skey column size to support long JWT tokens
	if err := MigrationFixSkeyColumnSize(db); err != nil {
		return err
	}

	// Add asset-related fields to transaction_items table
	if err := MigrationAddAssetFieldsToTransactionItems(db); err != nil {
		return err
	}

	// Add asset-related fields to client_transaction_items table
	if err := MigrationAddAssetFieldsToClientTransactionItems(db); err != nil {
		return err
	}

	// Add abbreviation cache to companies table for performance
	if err := MigrateAddCompanyAbbreviation(db); err != nil {
		return err
	}

	// Add customizable fields to quota_package_templates table
	if err := MigrationAddCustomizableQuotaFields(db); err != nil {
		return err
	}

	// Add item_name column to transaction_items and client_transaction_items tables
	if err := AddItemNameColumn(db); err != nil {
		return err
	}

	// Add BOM tables for manufacturing support
	if err := MigrationAddBOMTables(db); err != nil {
		return err
	}

	// Add stock reconciliation tables
	if err := MigrateStockReconciliation(db); err != nil {
		return err
	}

	return nil
}

// MigrateToGTIPOnly updates the database schema to support GTIP IDs
func MigrateToGTIPOnly(db *gorm.DB) error {
	// Check if the GTIP ID column already exists using a count-based approach
	var columnCount int64
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		AND TABLE_NAME = 'transactions'
		AND COLUMN_NAME = 'gt_ip_id'
	`).Count(&columnCount).Error; err != nil {
		return fmt.Errorf("error checking gt_ip_id column: %v", err)
	}

	// If the column already exists, skip migration
	if columnCount > 0 {
		fmt.Println("GTIP migration already applied, skipping...")
		return nil
	}

	// Start a transaction for the migration
	return db.Transaction(func(tx *gorm.DB) error {
		fmt.Println("Starting GTIP migration...")
		// 1. Add new columns
		fmt.Println("Adding GTIP columns...")
		// Execute each ALTER TABLE statement separately
		alterStatements := []string{
			"ALTER TABLE transactions ADD COLUMN gt_ip_id VARCHAR(255)",
			"ALTER TABLE transactions ADD COLUMN recorder_gt_ip_id VARCHAR(255)",
			"ALTER TABLE transactions ADD COLUMN reviewer_gt_ip_id VARCHAR(255)",
			"ALTER TABLE document_files ADD COLUMN uploaded_by_gt_ip_id VARCHAR(255)",
			"ALTER TABLE quota ADD COLUMN gt_ip_id VARCHAR(255)",
		}

		for _, stmt := range alterStatements {
			fmt.Println("Executing:", stmt)
			if err := tx.Exec(stmt).Error; err != nil {
				return fmt.Errorf("error executing %s: %v", stmt, err)
			}
		}

		// 2. Find and drop foreign key constraints first
		fmt.Println("Dropping foreign key constraints...")

		// For transactions
		var transactionsFKs []string
		if err := tx.Raw(`
			SELECT CONSTRAINT_NAME
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_NAME = 'transactions'
			AND REFERENCED_TABLE_NAME = 'users'
			AND TABLE_SCHEMA = DATABASE()
		`).Pluck("CONSTRAINT_NAME", &transactionsFKs).Error; err != nil {
			return fmt.Errorf("error finding transactions foreign keys: %v", err)
		}

		for _, fkName := range transactionsFKs {
			if err := tx.Exec(fmt.Sprintf("ALTER TABLE transactions DROP FOREIGN KEY %s", fkName)).Error; err != nil {
				return fmt.Errorf("error dropping transaction foreign key %s: %v", fkName, err)
			}
			fmt.Println("Dropped foreign key", fkName, "from transactions table")
		}

		// For document_files
		var documentFilesFKs []string
		if err := tx.Raw(`
			SELECT CONSTRAINT_NAME
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_NAME = 'document_files'
			AND REFERENCED_TABLE_NAME = 'users'
			AND TABLE_SCHEMA = DATABASE()
		`).Pluck("CONSTRAINT_NAME", &documentFilesFKs).Error; err != nil {
			return fmt.Errorf("error finding document_files foreign keys: %v", err)
		}

		for _, fkName := range documentFilesFKs {
			if err := tx.Exec(fmt.Sprintf("ALTER TABLE document_files DROP FOREIGN KEY %s", fkName)).Error; err != nil {
				return fmt.Errorf("error dropping document_files foreign key %s: %v", fkName, err)
			}
			fmt.Println("Dropped foreign key", fkName, "from document_files table")
		}
		// For quota
		var quotaFKs []string
		if err := tx.Raw(`
			SELECT CONSTRAINT_NAME
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_NAME = 'quota'
			AND REFERENCED_TABLE_NAME = 'users'
			AND TABLE_SCHEMA = DATABASE()
		`).Pluck("CONSTRAINT_NAME", &quotaFKs).Error; err != nil {
			return fmt.Errorf("error finding quota foreign keys: %v", err)
		}

		for _, fkName := range quotaFKs {
			if err := tx.Exec(fmt.Sprintf("ALTER TABLE quota DROP FOREIGN KEY %s", fkName)).Error; err != nil {
				return fmt.Errorf("error dropping quota foreign key %s: %v", fkName, err)
			}
			fmt.Println("Dropped foreign key", fkName, "from quota table")
		}

		// 3. Now drop any related indexes if they still exist
		fmt.Println("Checking and dropping related indexes...")
		// Check if the index exists before trying to drop it
		var indexCount int64
		err := tx.Raw(`
			SELECT COUNT(*)
			FROM information_schema.STATISTICS 
			WHERE TABLE_NAME = 'quota' 
			AND INDEX_NAME = 'idx_quota_user_id'
			AND TABLE_SCHEMA = DATABASE()
		`).Count(&indexCount).Error

		if err != nil {
			return fmt.Errorf("error checking index: %v", err)
		}

		if indexCount > 0 {
			if err := tx.Exec("ALTER TABLE quota DROP INDEX idx_quota_user_id").Error; err != nil {
				return fmt.Errorf("error dropping index idx_quota_user_id: %v", err)
			}
			fmt.Println("Dropped index idx_quota_user_id")
		}
		// 4. Update fields to be nullable
		fmt.Println("Updating fields to be nullable...")
		// Execute each MODIFY statement separately
		modifyStatements := []string{
			"ALTER TABLE transactions MODIFY user_id bigint UNSIGNED NULL",
			"ALTER TABLE transactions MODIFY recorder_id bigint UNSIGNED NULL",
			"ALTER TABLE transactions MODIFY reviewer_id bigint UNSIGNED NULL",
			"ALTER TABLE document_files MODIFY uploaded_by bigint UNSIGNED NULL",
			"ALTER TABLE quota MODIFY user_id bigint UNSIGNED NULL",
		}

		for _, stmt := range modifyStatements {
			fmt.Println("Executing:", stmt)
			if err := tx.Exec(stmt).Error; err != nil {
				return fmt.Errorf("error executing %s: %v", stmt, err)
			}
		}

		fmt.Println("GTIP migration completed successfully!")
		return nil
	})
}
