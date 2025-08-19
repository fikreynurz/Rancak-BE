package database

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// MigrateFCMTokens creates the fcm_tokens table
func MigrateFCMTokens(db *gorm.DB) error {
	return db.AutoMigrate(&models.FCMToken{})
}
