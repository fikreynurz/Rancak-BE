package database

import (
	"gorm.io/gorm"
)

// MigrateFixNotificationsColumn fixes the column name for user_gtip_id
func MigrateFixNotificationsColumn(db *gorm.DB) error {
	// Check if old column exists and rename it
	var columnExists bool
	err := db.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = 'user_g_t_i_p_i_d'").Scan(&columnExists).Error
	if err != nil {
		return err
	}

	if columnExists {
		// Rename the column to the correct name
		return db.Exec("ALTER TABLE notifications CHANGE COLUMN user_g_t_i_p_i_d user_gtip_id VARCHAR(255) NOT NULL").Error
	}

	// Check if the table needs to be created or if column already has correct name
	var correctColumnExists bool
	err = db.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'notifications' AND COLUMN_NAME = 'user_gtip_id'").Scan(&correctColumnExists).Error
	if err != nil {
		return err
	}

	if !correctColumnExists {
		// Table might not exist yet, let AutoMigrate handle it
		return db.Exec("CREATE TABLE IF NOT EXISTS notifications (id INT PRIMARY KEY AUTO_INCREMENT, user_gtip_id VARCHAR(255) NOT NULL, transaction_id INT, title VARCHAR(255) NOT NULL, message TEXT NOT NULL, type VARCHAR(50) DEFAULT 'info', is_read BOOLEAN DEFAULT FALSE, metadata TEXT, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, deleted_at TIMESTAMP NULL, INDEX idx_user_gtip_id (user_gtip_id), INDEX idx_transaction_id (transaction_id), INDEX idx_is_read (is_read), INDEX idx_deleted_at (deleted_at))").Error
	}

	return nil
}
