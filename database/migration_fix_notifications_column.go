package database

import (
	"gorm.io/gorm"
)

// MigrateFixNotificationsColumn fixes the column name for user_gtip_id
func MigrateFixNotificationsColumn(db *gorm.DB) error {
	// Check if table exists first
	var tableExists bool
	err := db.Raw("SELECT COUNT(*) > 0 FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications'").Scan(&tableExists).Error
	if err != nil {
		return err
	}

	if !tableExists {
		// Table doesn't exist, skip this migration - let AutoMigrate handle it
		return nil
	}

	// Check if old column exists and rename it
	var columnExists bool
	err = db.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = 'user_g_t_i_p_i_d'").Scan(&columnExists).Error
	if err != nil {
		return err
	}

	if columnExists {
		// Rename the column to the correct name
		return db.Exec("ALTER TABLE notifications CHANGE COLUMN user_g_t_i_p_i_d user_gtip_id VARCHAR(255) NOT NULL").Error
	}

	// Check if the correct column already exists
	var correctColumnExists bool
	err = db.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = 'user_gtip_id'").Scan(&correctColumnExists).Error
	if err != nil {
		return err
	}

	if !correctColumnExists {
		// Add the user_gtip_id column if it doesn't exist
		return db.Exec("ALTER TABLE notifications ADD COLUMN user_gtip_id VARCHAR(255) NOT NULL DEFAULT ''").Error
	}

	return nil
}
