package services

import (
	"finance-manager/models"
	"fmt"

	"gorm.io/gorm"
)

// QuotaDefaultInitializer sets up default quota values for all users
type QuotaDefaultInitializer struct {
	db *gorm.DB
}

// NewQuotaDefaultInitializer creates a new initializer
func NewQuotaDefaultInitializer(db *gorm.DB) *QuotaDefaultInitializer {
	return &QuotaDefaultInitializer{db: db}
}

// InitializeDefaultQuotas sets default quota of 50 for all users
func (i *QuotaDefaultInitializer) InitializeDefaultQuotas() error {
	fmt.Println("Initializing default quotas for all users...")

	// Start a transaction
	tx := i.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Find all users without quota
	var usersWithoutQuota []models.User
	if err := tx.Where("id NOT IN (SELECT user_id FROM quota WHERE user_id IS NOT NULL)").Find(&usersWithoutQuota).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to find users without quota: %v", err)
	}

	fmt.Printf("Found %d users without quota\n", len(usersWithoutQuota))

	// Create default quotas for users without them
	for _, user := range usersWithoutQuota {
		quota := models.Quota{
			UserID: user.ID,
			GTIPID: user.GTIPID,
			Total:  50, // Default 50 quota units
			Used:   0,
			Limit:  0, // No limit by default
		}

		if err := tx.Create(&quota).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to create default quota for user %s: %v", user.GTIPID, err)
		}
	}
	// Update existing quotas with zero total to have 50 units
	if err := tx.Model(&models.Quota{}).Where("total = 0").Update("total", 50).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update existing quotas: %v", err)
	}
	// Commit the transaction and return any error
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	fmt.Println("Successfully initialized default quotas")
	return nil
}
