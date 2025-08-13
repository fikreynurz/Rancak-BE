package database

import (
	"gorm.io/gorm"
)

// MigrateFixNotificationData fixes existing notification data by copying user_gt_ip_id to user_gtip_id
func MigrateFixNotificationData(db *gorm.DB) error {
	// Update existing notifications where user_gtip_id is empty but user_gt_ip_id has data
	return db.Exec(`
		UPDATE notifications 
		SET user_gtip_id = user_gt_ip_id 
		WHERE (user_gtip_id = '' OR user_gtip_id IS NULL) 
		AND user_gt_ip_id IS NOT NULL 
		AND user_gt_ip_id != ''
	`).Error
}
