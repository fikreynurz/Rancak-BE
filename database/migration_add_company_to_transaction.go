package database

import (
	"fmt"

	"gorm.io/gorm"
)

// MigrationAddCompanyToTransaction adds company_id field and relation to transactions table
func MigrationAddCompanyToTransaction(db *gorm.DB) error {
	// Check if migration already applied
	var columnCount int64
	if err := db.Raw(`
		SELECT COUNT(*)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE()
		AND TABLE_NAME = 'companies'
		AND COLUMN_NAME = 'gt_ip_id'
	`).Count(&columnCount).Error; err != nil {
		return fmt.Errorf("error checking company migration: %v", err)
	}

	if columnCount > 0 {
		fmt.Println("Company migration already applied, skipping...")
		return nil
	}

	fmt.Println("Starting company migration...")

	return db.Transaction(func(tx *gorm.DB) error {
		// First, let's check and clean up any problematic constraints/indexes
		fmt.Println("Cleaning up existing constraints that might conflict...")

		// Drop existing foreign key constraints if they exist
		var existingFK []string
		tx.Raw(`
			SELECT CONSTRAINT_NAME
			FROM information_schema.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = DATABASE()
			AND TABLE_NAME = 'companies'
			AND REFERENCED_TABLE_NAME = 'users'
		`).Pluck("CONSTRAINT_NAME", &existingFK)

		for _, fk := range existingFK {
			fmt.Printf("Dropping existing foreign key: %s\n", fk)
			if err := tx.Exec(fmt.Sprintf("ALTER TABLE companies DROP FOREIGN KEY %s", fk)).Error; err != nil {
				fmt.Printf("Warning: could not drop foreign key %s: %v\n", fk, err)
			}
		}

		// Drop problematic indexes if they exist
		problemIndexes := []string{"idx_companies_user_id", "idx_companies_gt_ip_id", "idx_companies_name_unique", "idx_companies_erp_next_id_unique"}
		for _, idx := range problemIndexes {
			var indexExists int64
			tx.Raw(`
				SELECT COUNT(*)
				FROM information_schema.STATISTICS
				WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'companies'
				AND INDEX_NAME = ?
			`, idx).Count(&indexExists)

			if indexExists > 0 {
				fmt.Printf("Dropping existing index: %s\n", idx)
				if err := tx.Exec(fmt.Sprintf("DROP INDEX %s ON companies", idx)).Error; err != nil {
					fmt.Printf("Warning: could not drop index %s: %v\n", idx, err)
				}
			}
		}

		// Step 1: Add columns to companies table one by one
		fmt.Println("Adding gt_ip_id column to companies...")
		if err := tx.Exec("ALTER TABLE companies ADD COLUMN gt_ip_id VARCHAR(255)").Error; err != nil {
			// Check if column already exists
			var colExists int64
			tx.Raw(`
				SELECT COUNT(*)
				FROM information_schema.COLUMNS
				WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'companies'
				AND COLUMN_NAME = 'gt_ip_id'
			`).Count(&colExists)

			if colExists == 0 {
				return fmt.Errorf("error adding gt_ip_id to companies: %v", err)
			}
			fmt.Println("gt_ip_id column already exists, continuing...")
		}

		fmt.Println("Adding user_id column to companies...")
		if err := tx.Exec("ALTER TABLE companies ADD COLUMN user_id INTEGER").Error; err != nil {
			// Check if column already exists
			var colExists int64
			tx.Raw(`
				SELECT COUNT(*)
				FROM information_schema.COLUMNS
				WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'companies'
				AND COLUMN_NAME = 'user_id'
			`).Count(&colExists)

			if colExists == 0 {
				return fmt.Errorf("error adding user_id to companies: %v", err)
			}
			fmt.Println("user_id column already exists, continuing...")
		}

		// Step 2: Add indexes one by one
		fmt.Println("Adding index for gt_ip_id...")
		if err := tx.Exec("CREATE INDEX idx_companies_gt_ip_id ON companies(gt_ip_id)").Error; err != nil {
			fmt.Printf("Warning: could not create gt_ip_id index: %v\n", err)
		}

		fmt.Println("Adding unique index for name...")
		if err := tx.Exec("CREATE UNIQUE INDEX idx_companies_name_unique ON companies(name)").Error; err != nil {
			// If this fails, it might be because there are duplicate names, continue anyway
			fmt.Printf("Warning: could not create unique index on name: %v\n", err)
		}

		fmt.Println("Adding unique index for erp_next_id...")
		if err := tx.Exec("CREATE UNIQUE INDEX idx_companies_erp_next_id_unique ON companies(erp_next_id)").Error; err != nil {
			// If this fails, it might be because there are duplicate ERPNext IDs, continue anyway
			fmt.Printf("Warning: could not create unique index on erp_next_id: %v\n", err)
		}

		// Step 3: Add foreign key constraint
		fmt.Println("Adding foreign key constraint for companies...")
		if err := tx.Exec(`
			ALTER TABLE companies 
			ADD CONSTRAINT fk_companies_user 
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		`).Error; err != nil {
			fmt.Printf("Warning: could not add companies foreign key: %v\n", err)
		}

		// Step 4: Add company_id to transactions table (nullable initially)
		fmt.Println("Adding company_id column to transactions...")
		if err := tx.Exec("ALTER TABLE transactions ADD COLUMN company_id INTEGER NULL").Error; err != nil {
			// Check if column already exists
			var colExists int64
			tx.Raw(`
				SELECT COUNT(*)
				FROM information_schema.COLUMNS
				WHERE TABLE_SCHEMA = DATABASE()
				AND TABLE_NAME = 'transactions'
				AND COLUMN_NAME = 'company_id'
			`).Count(&colExists)

			if colExists == 0 {
				return fmt.Errorf("error adding company_id to transactions: %v", err)
			}
			fmt.Println("company_id column already exists, continuing...")
		}

		// Step 4.5: Handle existing transactions without company_id
		fmt.Println("Checking for existing transactions without company_id...")
		var transactionCount int64
		tx.Raw("SELECT COUNT(*) FROM transactions WHERE company_id IS NULL").Count(&transactionCount)

		if transactionCount > 0 {
			fmt.Printf("Found %d transactions without company_id\n", transactionCount)

			// Option 1: Create a default company for each user that has transactions
			fmt.Println("Creating default companies for users with transactions...")

			// Get unique user IDs from transactions without company
			var userIDs []uint
			tx.Raw(`
				SELECT DISTINCT user_id 
				FROM transactions 
				WHERE company_id IS NULL AND user_id IS NOT NULL
			`).Pluck("user_id", &userIDs)

			for _, userID := range userIDs {
				// Check if user already has a company
				var existingCompany int64
				tx.Raw("SELECT COUNT(*) FROM companies WHERE user_id = ?", userID).Count(&existingCompany)

				if existingCompany == 0 {
					// Create a default company for this user
					var user struct {
						ID       uint   `gorm:"column:id"`
						GTIPID   string `gorm:"column:gt_ip_id"`
						FullName string `gorm:"column:full_name"`
					}

					if err := tx.Raw("SELECT id, gt_ip_id, full_name FROM users WHERE id = ?", userID).Scan(&user).Error; err != nil {
						fmt.Printf("Warning: could not find user %d: %v\n", userID, err)
						continue
					}

					defaultCompanyName := fmt.Sprintf("%s_company", user.FullName)
					if defaultCompanyName == "_company" {
						defaultCompanyName = fmt.Sprintf("company_%d", userID)
					}

					// Insert default company
					if err := tx.Exec(`
						INSERT INTO companies (gt_ip_id, user_id, name, erp_next_id, created_at, updated_at)
						VALUES (?, ?, ?, ?, NOW(), NOW())
					`, user.GTIPID, userID, defaultCompanyName, defaultCompanyName).Error; err != nil {
						fmt.Printf("Warning: could not create default company for user %d: %v\n", userID, err)
						continue
					}

					fmt.Printf("Created default company '%s' for user %d\n", defaultCompanyName, userID)
				}

				// Update transactions to use the company
				var companyID uint
				tx.Raw("SELECT id FROM companies WHERE user_id = ? LIMIT 1", userID).Scan(&companyID)

				if companyID > 0 {
					result := tx.Exec("UPDATE transactions SET company_id = ? WHERE user_id = ? AND company_id IS NULL", companyID, userID)
					fmt.Printf("Updated %d transactions for user %d to use company %d\n", result.RowsAffected, userID, companyID)
				}
			}
		}

		// Step 5: Add index for transactions.company_id
		fmt.Println("Adding index for company_id...")
		if err := tx.Exec("CREATE INDEX idx_transactions_company_id ON transactions(company_id)").Error; err != nil {
			fmt.Printf("Warning: could not create company_id index: %v\n", err)
		}

		// Step 6: Add foreign key constraint for transactions (only for rows with company_id)
		fmt.Println("Adding foreign key constraint for transactions...")
		if err := tx.Exec(`
			ALTER TABLE transactions 
			ADD CONSTRAINT fk_transactions_company 
			FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE RESTRICT
		`).Error; err != nil {
			fmt.Printf("Warning: could not add transactions foreign key: %v\n", err)
		}

		fmt.Println("Company migration completed successfully!")
		return nil
	})
}
