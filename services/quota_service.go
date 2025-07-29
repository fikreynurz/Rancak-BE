package services

import (
	"finance-manager/models"
	"time"

	"gorm.io/gorm"
)

// QuotaService handles quota operations
type QuotaService struct {
	db *gorm.DB
}

// NewQuotaService creates a new quota service
func NewQuotaService(db *gorm.DB) *QuotaService {
	return &QuotaService{db: db}
}

// GetUserQuota retrieves a user's quota
func (s *QuotaService) GetUserQuota(userID uint) (*models.Quota, error) {
	var quota models.Quota
	err := s.db.Where("user_id = ?", userID).First(&quota).Error

	// If quota not found, create a default one with 50 units
	if err == gorm.ErrRecordNotFound {
		quota = models.Quota{
			UserID: userID,
			Total:  50, // Default 50 quota units for each client
			Used:   0,
			Limit:  0, // Default limit is 0 (unlimited)
		}
		err = s.db.Create(&quota).Error
	}

	// Calculate remaining
	quota.Remaining = quota.Total - quota.Used

	return &quota, err
}

// AddQuota adds quota to a user
func (s *QuotaService) AddQuota(userID uint, quantity int) error {
	// Start a transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Get current quota
	var quota models.Quota
	if err := tx.Where("user_id = ?", userID).First(&quota).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create a new quota
			quota = models.Quota{
				UserID: userID,
				Total:  quantity,
				Used:   0,
			}
			if err := tx.Create(&quota).Error; err != nil {
				tx.Rollback()
				return err
			}
		} else {
			tx.Rollback()
			return err
		}
	} else {
		// Update existing quota
		if err := tx.Model(&quota).Update("total", quota.Total+quantity).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Create a quota package record
	quotaPackage := models.QuotaPackage{
		QuotaID:     quota.ID,
		Quantity:    quantity,
		PurchasedAt: time.Now(),
	}

	if err := tx.Create(&quotaPackage).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// UseQuota uses quota for a transaction
func (s *QuotaService) UseQuota(userID uint, amount int) (bool, error) {
	// Start a transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return false, tx.Error
	}

	// Get current quota
	var quota models.Quota
	if err := tx.Where("user_id = ?", userID).First(&quota).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	// Check if sufficient quota
	remaining := quota.Total - quota.Used
	if remaining < amount {
		tx.Rollback()
		return false, nil // Not enough quota
	}

	// Update used quota
	if err := tx.Model(&quota).Update("used", quota.Used+amount).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	return true, tx.Commit().Error
}

// GetQuotaHistory retrieves a user's quota history
func (s *QuotaService) GetQuotaHistory(userID uint) ([]models.QuotaPackage, error) {
	var quota models.Quota
	if err := s.db.Where("user_id = ?", userID).First(&quota).Error; err != nil {
		return nil, err
	}

	var packages []models.QuotaPackage
	err := s.db.Where("quota_id = ?", quota.ID).
		Order("purchased_at desc").
		Find(&packages).Error

	return packages, err
}

// GetUserQuotaByGTIPID retrieves a user's quota by GTIP ID
func (s *QuotaService) GetUserQuotaByGTIPID(gtipID string) (*models.Quota, error) {
	var quota models.Quota
	err := s.db.Where("gt_ip_id = ?", gtipID).First(&quota).Error

	if err == gorm.ErrRecordNotFound {
		// Cari user dengan GTIP ID
		var user models.User
		if errUser := s.db.Where("gt_ip_id = ?", gtipID).First(&user).Error; errUser != nil {
			return nil, errUser
		}
		quota = models.Quota{
			GTIPID: gtipID,
			UserID: user.ID, // <-- pastikan user_id diisi benar!
			Total:  50,
			Used:   0,
			Limit:  0,
		}
		err = s.db.Create(&quota).Error
	}

	quota.Remaining = quota.Total - quota.Used
	return &quota, err
}

// AddQuotaByGTIPID adds quota to a user identified by GTIP ID
func (s *QuotaService) AddQuotaByGTIPID(gtipID string, quantity int) error {
	// Start a transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Get current quota
	var quota models.Quota
	if err := tx.Where("gt_ip_id = ?", gtipID).First(&quota).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create a new quota
			quota = models.Quota{
				GTIPID: gtipID,
				Total:  quantity,
				Used:   0,
			}
			if err := tx.Create(&quota).Error; err != nil {
				tx.Rollback()
				return err
			}
		} else {
			tx.Rollback()
			return err
		}
	} else {
		// Update existing quota
		if err := tx.Model(&quota).Update("total", quota.Total+quantity).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Create a quota package record
	quotaPackage := models.QuotaPackage{
		QuotaID:     quota.ID,
		Quantity:    quantity,
		PurchasedAt: time.Now(),
	}

	if err := tx.Create(&quotaPackage).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// UseQuotaByGTIPID uses quota for a transaction using GTIP ID
func (s *QuotaService) UseQuotaByGTIPID(gtipID string, amount int) (bool, error) {
	// Start a transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return false, tx.Error
	}

	// Get current quota
	var quota models.Quota
	if err := tx.Where("gt_ip_id = ?", gtipID).First(&quota).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	// Check if sufficient quota
	remaining := quota.Total - quota.Used
	if remaining < amount {
		tx.Rollback()
		return false, nil // Not enough quota
	}

	// Update used quota
	if err := tx.Model(&quota).Update("used", quota.Used+amount).Error; err != nil {
		tx.Rollback()
		return false, err
	}

	return true, tx.Commit().Error
}

// GetQuotaHistoryByGTIPID retrieves a user's quota history using GTIP ID
func (s *QuotaService) GetQuotaHistoryByGTIPID(gtipID string) ([]models.QuotaPackage, error) {
	var quota models.Quota
	if err := s.db.Where("gt_ip_id = ?", gtipID).First(&quota).Error; err != nil {
		return nil, err
	}

	var packages []models.QuotaPackage
	err := s.db.Where("quota_id = ?", quota.ID).
		Order("purchased_at desc").
		Find(&packages).Error

	return packages, err
}

// SetQuotaLimit sets the quota limit for a user by GTIP ID
func (s *QuotaService) SetQuotaLimit(gtipID string, limit int) error {
	// Start a transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Get current quota
	var quota models.Quota
	if err := tx.Where("gt_ip_id = ?", gtipID).First(&quota).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create a new quota with the specified limit
			quota = models.Quota{
				GTIPID: gtipID,
				Total:  50, // Default 50 quota units for each client
				Used:   0,
				Limit:  limit,
			}
			if err := tx.Create(&quota).Error; err != nil {
				tx.Rollback()
				return err
			}
		} else {
			tx.Rollback()
			return err
		}
	} else {
		// Update existing quota limit
		if err := tx.Model(&quota).Update("limit", limit).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit().Error
}

// CheckQuotaLimitByGTIPID checks if adding the given amount would exceed the user's quota limit
// or if the user has already used up their quota limit
// Returns:
// - true if the operation is allowed (either no limit set or not exceeding the limit)
// - false if the operation would exceed the limit or if used quota has reached the limit
// - error if there was a database error
func (s *QuotaService) CheckQuotaLimitByGTIPID(gtipID string, amountToAdd int) (bool, error) {
	var quota models.Quota
	if err := s.db.Where("gt_ip_id = ?", gtipID).First(&quota).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// If quota doesn't exist yet, create it with default values
			quota = models.Quota{
				GTIPID: gtipID,
				Total:  50, // Default 50 quota units for each client
				Used:   0,
				Limit:  0, // Default limit is 0 (unlimited)
			}
			if err := s.db.Create(&quota).Error; err != nil {
				return false, err
			}
		} else {
			return false, err
		}
	}

	// If limit is 0, there's no limit set
	if quota.Limit == 0 {
		return true, nil
	}

	// Check if user has already reached or exceeded their quota limit
	if quota.Used >= quota.Limit {
		return false, nil
	}

	// Check if adding the amount would exceed the limit
	// This is for when admin is adding more quota, to ensure they don't exceed the limit
	if quota.Total+amountToAdd > quota.Limit {
		return false, nil
	}

	return true, nil
}
