package database

import (
	"gorm.io/gorm"
)

// MigrateFixNotificationData fixes existing notification data by copying gt_ip_id to user_gtip_id
func MigrateFixNotificationData(db *gorm.DB) error {
	// First, check if gt_ip_id column exists in notifications table
	var columnExists bool
	err := db.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = 'gt_ip_id'").Scan(&columnExists).Error
	if err != nil {
		return err
	}

	// Only perform migration if gt_ip_id column exists
	if columnExists {
		// Update existing notifications where user_gtip_id is empty but gt_ip_id has data
		return db.Exec(`
			UPDATE notifications 
			SET user_gtip_id = gt_ip_id 
			WHERE (user_gtip_id = '' OR user_gtip_id IS NULL) 
			AND gt_ip_id IS NOT NULL 
			AND gt_ip_id != ''
		`).Error
	}

	// If gt_ip_id column doesn't exist, skip this migration
	return nil
}
