package database

import (
	"fmt"

	"gorm.io/gorm"
)

// MigrationPreHook runs before GORM auto-migration to handle conflicts
func MigrationPreHook(db *gorm.DB) error {
	fmt.Println("Running pre-migration cleanup...")

	return db.Transaction(func(tx *gorm.DB) error {
		// Check if companies table exists
		var tableExists int64
		if err := tx.Raw(`
			SELECT COUNT(*)
			FROM information_schema.tables
			WHERE table_schema = DATABASE()
			AND table_name = 'companies'
		`).Count(&tableExists).Error; err != nil {
			return fmt.Errorf("error checking companies table: %v", err)
		}

		if tableExists == 0 {
			fmt.Println("Companies table doesn't exist yet, skipping pre-hook...")
			return nil
		}

		fmt.Println("Found companies table, cleaning up potential conflicts...")

		// Step 1: Find and drop all foreign key constraints on companies table
		var allFK []struct {
			ConstraintName string `gorm:"column:CONSTRAINT_NAME"`
		}

		if err := tx.Raw(`
			SELECT CONSTRAINT_NAME
			FROM information_schema.TABLE_CONSTRAINTS
			WHERE TABLE_SCHEMA = DATABASE()
			AND TABLE_NAME = 'companies'
			AND CONSTRAINT_TYPE = 'FOREIGN KEY'
		`).Scan(&allFK).Error; err != nil {
			fmt.Printf("Warning: could not query foreign keys: %v\n", err)
		}

		for _, fk := range allFK {
			fmt.Printf("Dropping foreign key constraint: %s\n", fk.ConstraintName)
			if err := tx.Exec(fmt.Sprintf("ALTER TABLE companies DROP FOREIGN KEY %s", fk.ConstraintName)).Error; err != nil {
				fmt.Printf("Warning: could not drop foreign key %s: %v\n", fk.ConstraintName, err)
			}
		}

		// Step 2: Drop problematic indexes that might conflict with GORM auto-migration
		problemIndexes := []string{
			"idx_companies_user_id",
			"fk_users_companies", // GORM might create this
			"idx_companies_gt_ip_id",
		}

		for _, idx := range problemIndexes {
			var indexExists int64
			if err := tx.Raw(`
				SELECT COUNT(*)
				FROM information_schema.STATISTICS
				WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'companies'
				AND INDEX_NAME = ?
			`, idx).Count(&indexExists).Error; err != nil {
				fmt.Printf("Warning: could not check index %s: %v\n", idx, err)
				continue
			}

			if indexExists > 0 {
				fmt.Printf("Dropping problematic index: %s\n", idx)
				if err := tx.Exec(fmt.Sprintf("DROP INDEX %s ON companies", idx)).Error; err != nil {
					fmt.Printf("Warning: could not drop index %s: %v\n", idx, err)
				}
			}
		}

		fmt.Println("Pre-migration cleanup completed!")
		return nil
	})
}
