package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrateNotifications creates the notifications table
func MigrateNotifications(db *gorm.DB) error {
	return db.AutoMigrate(&models.Notification{})
}
