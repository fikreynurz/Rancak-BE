package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrationAddCustomizableQuotaFields adds customizable fields to quota_package_templates table
func MigrationAddCustomizableQuotaFields(db *gorm.DB) error {
	// Check if table exists
	if !db.Migrator().HasTable(&models.QuotaPackageTemplate{}) {
		// Table doesn't exist, skip this migration - AutoMigrate will handle it
		return nil
	}

	// Add is_customizable column if it doesn't exist
	if !db.Migrator().HasColumn(&models.QuotaPackageTemplate{}, "is_customizable") {
		if err := db.Migrator().AddColumn(&models.QuotaPackageTemplate{}, "is_customizable"); err != nil {
			return err
		}
	}

	// Add min_quantity column if it doesn't exist
	if !db.Migrator().HasColumn(&models.QuotaPackageTemplate{}, "min_quantity") {
		if err := db.Migrator().AddColumn(&models.QuotaPackageTemplate{}, "min_quantity"); err != nil {
			return err
		}
	}

	// Add max_quantity column if it doesn't exist
	if !db.Migrator().HasColumn(&models.QuotaPackageTemplate{}, "max_quantity") {
		if err := db.Migrator().AddColumn(&models.QuotaPackageTemplate{}, "max_quantity"); err != nil {
			return err
		}
	}

	return nil
}
