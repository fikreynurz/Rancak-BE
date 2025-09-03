package services

import (
	"errors"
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

// CreateQuotaPackage menambah paket quota baru
func (s *QuotaService) CreateQuotaPackage(pkg *models.QuotaPackage) error {
	return s.db.Create(pkg).Error
}

// ListAllQuotaPackages mengembalikan semua paket quota
func (s *QuotaService) ListAllQuotaPackages() ([]models.QuotaPackage, error) {
	var pkgs []models.QuotaPackage
	err := s.db.Preload("PackageTemplate").Order("purchased_at desc").Find(&pkgs).Error
	return pkgs, err
}

// InitializeDefaultQuotaPackageTemplates creates default quota package templates
func (s *QuotaService) InitializeDefaultQuotaPackageTemplates() error {
	// Check if templates already exist
	var count int64
	s.db.Model(&models.QuotaPackageTemplate{}).Count(&count)
	if count > 0 {
		return nil // Templates already exist
	}

	// Create default package templates
	templates := []models.QuotaPackageTemplate{
		{
			Name:           "Paket Basic",
			Description:    "Paket quota dasar untuk kebutuhan bisnis kecil",
			BasePrice:      50000,
			Discount:       0,
			FinalPrice:     50000,
			Quantity:       500,
			IsActive:       true,
			IsCustomizable: false,
			SortOrder:      1,
		},
		{
			Name:           "Paket Standard",
			Description:    "Paket quota standar untuk kebutuhan bisnis menengah",
			BasePrice:      100000,
			Discount:       0,
			FinalPrice:     100000,
			Quantity:       1000,
			IsActive:       true,
			IsCustomizable: false,
			SortOrder:      2,
		},
		{
			Name:           "Paket Premium",
			Description:    "Paket quota premium dengan diskon menarik",
			BasePrice:      200000,
			Discount:       20000,
			FinalPrice:     180000,
			Quantity:       2000,
			IsActive:       true,
			IsCustomizable: false,
			SortOrder:      3,
		},
		{
			Name:           "Paket Business",
			Description:    "Paket quota untuk kebutuhan bisnis besar",
			BasePrice:      500000,
			Discount:       100000,
			FinalPrice:     400000,
			Quantity:       5000,
			IsActive:       true,
			IsCustomizable: false,
			SortOrder:      4,
		},
		{
			Name:           "Custom Quota",
			Description:    "Beli quota dengan jumlah sesuai kebutuhan Anda",
			BasePrice:      100, // Harga per quota
			Discount:       0,
			FinalPrice:     100,
			Quantity:       1, // Base unit
			IsActive:       true,
			IsCustomizable: true,
			MinQuantity:    1,
			MaxQuantity:    10000,
			SortOrder:      99, // Tampilkan di akhir
		},
	}

	return s.db.Create(&templates).Error
}

// GetAvailablePackageTemplates returns all active package templates
func (s *QuotaService) GetAvailablePackageTemplates() ([]models.QuotaPackageTemplate, error) {
	var templates []models.QuotaPackageTemplate
	err := s.db.Where("is_active = ?", true).Order("sort_order ASC").Find(&templates).Error
	return templates, err
}

// GetAllPackageTemplates returns all package templates (active and inactive) for admin
func (s *QuotaService) GetAllPackageTemplates() ([]models.QuotaPackageTemplate, error) {
	var templates []models.QuotaPackageTemplate
	err := s.db.Order("sort_order ASC, created_at DESC").Find(&templates).Error
	return templates, err
}

// PurchaseQuotaPackage handles the purchase of a quota package
func (s *QuotaService) PurchaseQuotaPackage(gtipID string, templateID uint, paymentReference string) (*models.QuotaPackage, error) {
	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get package template
	var template models.QuotaPackageTemplate
	if err := tx.Where("id = ? AND is_active = ?", templateID, true).First(&template).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Get or create user quota
	var quota models.Quota
	err := tx.Where("gt_ip_id = ?", gtipID).First(&quota).Error
	if err == gorm.ErrRecordNotFound {
		quota = models.Quota{
			GTIPID: gtipID,
			Total:  50, // Default quota
			Used:   0,
			Limit:  0,
		}
		if err := tx.Create(&quota).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	} else if err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create quota package purchase record
	purchase := &models.QuotaPackage{
		QuotaID:           quota.ID,
		PackageTemplateID: template.ID,
		PackageName:       template.Name,
		BasePrice:         template.BasePrice,
		Discount:          template.Discount,
		FinalPrice:        template.FinalPrice,
		Quantity:          template.Quantity,
		PurchasedAt:       time.Now(),
		PaymentStatus:     "paid", // Assuming payment is successful
		PaymentReference:  paymentReference,
		QuotaApplied:      false,
	}

	if err := tx.Create(purchase).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Apply quota to user account
	if err := s.applyQuotaFromPackage(tx, &quota, purchase); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load the template for response
	s.db.Preload("PackageTemplate").First(purchase, purchase.ID)

	return purchase, nil
}

// applyQuotaFromPackage adds quota from purchased package to user's account
func (s *QuotaService) applyQuotaFromPackage(tx *gorm.DB, quota *models.Quota, purchase *models.QuotaPackage) error {
	// Add quota to user's total
	quota.Total += purchase.Quantity

	if err := tx.Save(quota).Error; err != nil {
		return err
	}

	// Mark package as applied
	purchase.QuotaApplied = true
	return tx.Save(purchase).Error
}

// GetUserPurchaseHistory returns purchase history for a user
func (s *QuotaService) GetUserPurchaseHistory(gtipID string) ([]models.QuotaPackage, error) {
	var quota models.Quota
	if err := s.db.Where("gt_ip_id = ?", gtipID).First(&quota).Error; err != nil {
		return []models.QuotaPackage{}, nil // Return empty if no quota found
	}

	var purchases []models.QuotaPackage
	err := s.db.Preload("PackageTemplate").Where("quota_id = ?", quota.ID).Order("purchased_at DESC").Find(&purchases).Error
	return purchases, err
}

// CreateQuotaPackageTemplate creates a new quota package template (admin only)
func (s *QuotaService) CreateQuotaPackageTemplate(template *models.QuotaPackageTemplate) error {
	return s.db.Create(template).Error
}

// UpdateQuotaPackageTemplate updates an existing quota package template (admin only)
func (s *QuotaService) UpdateQuotaPackageTemplate(id uint, updates map[string]interface{}) error {
	return s.db.Model(&models.QuotaPackageTemplate{}).Where("id = ?", id).Updates(updates).Error
}

// DeactivateQuotaPackageTemplate deactivates a quota package template (admin only)
func (s *QuotaService) DeactivateQuotaPackageTemplate(id uint) error {
	return s.db.Model(&models.QuotaPackageTemplate{}).Where("id = ?", id).Update("is_active", false).Error
}

// PurchaseCustomQuota allows users to purchase custom amount of quota at Rp 100/quota
func (s *QuotaService) PurchaseCustomQuota(gtipID string, quantity int, paymentReference string) (*models.QuotaPackage, error) {
	// Validate minimum purchase
	if quantity < 1 {
		return nil, gorm.ErrInvalidData
	}

	// Calculate price at Rp 100 per quota
	pricePerQuota := float64(100)
	totalPrice := pricePerQuota * float64(quantity)

	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get or create user quota
	var quota models.Quota
	err := tx.Where("gt_ip_id = ?", gtipID).First(&quota).Error
	if err == gorm.ErrRecordNotFound {
		quota = models.Quota{
			GTIPID: gtipID,
			Total:  50, // Default quota
			Used:   0,
			Limit:  0,
		}
		if err := tx.Create(&quota).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	} else if err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create quota package purchase record for custom purchase
	purchase := &models.QuotaPackage{
		QuotaID:           quota.ID,
		PackageTemplateID: 0, // 0 indicates custom purchase
		PackageName:       "Custom Quota Purchase",
		BasePrice:         totalPrice,
		Discount:          0,
		FinalPrice:        totalPrice,
		Quantity:          quantity,
		PurchasedAt:       time.Now(),
		PaymentStatus:     "paid", // Assuming payment is successful
		PaymentReference:  paymentReference,
		QuotaApplied:      false,
	}

	if err := tx.Create(purchase).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Apply quota to user account
	if err := s.applyQuotaFromPackage(tx, &quota, purchase); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return purchase, nil
}

// PurchaseCustomizablePackage handles purchase of customizable packages with custom quantity
func (s *QuotaService) PurchaseCustomizablePackage(gtipID string, templateID uint, customQuantity int, paymentReference string) (*models.QuotaPackage, error) {
	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Get package template and validate it's customizable
	var template models.QuotaPackageTemplate
	if err := tx.Where("id = ? AND is_active = ? AND is_customizable = ?", templateID, true, true).First(&template).Error; err != nil {
		tx.Rollback()
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("template not found")
		}
		return nil, err
	}

	// Validate custom quantity within limits
	if customQuantity < template.MinQuantity || customQuantity > template.MaxQuantity {
		tx.Rollback()
		return nil, errors.New("quantity exceeds limits")
	}

	// Calculate price based on custom quantity
	// For customizable packages, basePrice is price per unit
	finalPrice := template.FinalPrice * float64(customQuantity)

	// Get or create user quota
	var quota models.Quota
	err := tx.Where("gt_ip_id = ?", gtipID).First(&quota).Error
	if err == gorm.ErrRecordNotFound {
		quota = models.Quota{
			GTIPID: gtipID,
			Total:  50, // Default quota
			Used:   0,
			Limit:  0,
		}
		if err := tx.Create(&quota).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	} else if err != nil {
		tx.Rollback()
		return nil, err
	}

	// Create quota package purchase record
	purchase := &models.QuotaPackage{
		QuotaID:           quota.ID,
		PackageTemplateID: template.ID,
		PackageName:       template.Name,
		BasePrice:         template.FinalPrice * float64(customQuantity), // Total price
		Discount:          0,
		FinalPrice:        finalPrice,
		Quantity:          customQuantity,
		PurchasedAt:       time.Now(),
		PaymentStatus:     "paid",
		PaymentReference:  paymentReference,
		QuotaApplied:      false,
	}

	if err := tx.Create(purchase).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Apply quota to user account
	if err := s.applyQuotaFromPackage(tx, &quota, purchase); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load the template for response
	s.db.Preload("PackageTemplate").First(purchase, purchase.ID)

	return purchase, nil
}
