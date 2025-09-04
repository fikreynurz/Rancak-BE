package services

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"finance-manager/models"

	"gorm.io/gorm"
)

type CompanyService struct {
	DB             *gorm.DB
	ERPNextService *ERPNextService
}

// NewCompanyService creates a new company service
func NewCompanyService(db *gorm.DB, erpNextService *ERPNextService) *CompanyService {
	return &CompanyService{
		DB:             db,
		ERPNextService: erpNextService,
	}
}

// CreateCompany creates a new company for a user
func (s *CompanyService) CreateCompany(gtipID string, userID uint, name, address, phoneNumber string, maintainStock bool, businessType string) (*models.Company, error) {
	// Check if user already has a company (one company per user restriction)
	var existingUserCompany models.Company
	if err := s.DB.Where("gt_ip_id = ?", gtipID).First(&existingUserCompany).Error; err == nil {
		return nil, errors.New("user already has a company. Only one company per user is allowed")
	}

	// Validate business type
	validBusinessTypes := []string{"service", "trading", "manufacturing", "mixed"}
	isValidBusinessType := false
	for _, validType := range validBusinessTypes {
		if businessType == validType {
			isValidBusinessType = true
			break
		}
	}
	if !isValidBusinessType {
		return nil, fmt.Errorf("invalid business type: %s. Allowed values: %v", businessType, validBusinessTypes)
	}

	// Manufacturing companies must maintain stock
	enableManufacturing := false
	if businessType == "manufacturing" {
		if !maintainStock {
			return nil, errors.New("manufacturing companies must maintain stock")
		}
		enableManufacturing = true
	}

	// Generate ERPNext ID from company name
	erpNextID := s.generateERPNextID(name)

	// Check for existing company with same name or ERPNext ID
	var existingCompany models.Company
	if err := s.DB.Where("name = ? OR erp_next_id = ?", name, erpNextID).First(&existingCompany).Error; err == nil {
		return nil, errors.New("company with this name already exists")
	}

	// Set default warehouses for stock-enabled companies
	var defaultWarehouse, defaultManufacturingWarehouse string
	if maintainStock {
		abbr := s.generateAbbr(name)
		defaultWarehouse = fmt.Sprintf("Stores - %s", abbr)
		if enableManufacturing {
			defaultManufacturingWarehouse = fmt.Sprintf("Work In Progress - %s", abbr)
		}
	}

	// Create company
	company := models.Company{
		GTIPID:                        gtipID,
		UserID:                        userID,
		Name:                          name,
		Address:                       address,
		PhoneNumber:                   phoneNumber,
		ERPNextID:                     erpNextID,
		ERPNextSynced:                 false,
		ERPNextSyncAttempts:           0,
		MaintainStock:                 maintainStock,
		BusinessType:                  businessType,
		EnableManufacturing:           enableManufacturing,
		DefaultWarehouse:              defaultWarehouse,
		DefaultManufacturingWarehouse: defaultManufacturingWarehouse,
	}

	if err := s.DB.Create(&company).Error; err != nil {
		return nil, err
	}

	// Get user data to register the company in ERPNext
	var user models.User
	if err := s.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		// Log error but continue - ERPNext registration is non-critical
		log.Printf("Error fetching user data for ERPNext company registration: %v", err)
		company.ERPNextSyncError = "Failed to fetch user data: " + err.Error()
		s.DB.Save(&company)
	} else {
		// Register company in ERPNext
		if err := s.ERPNextService.CreateCompanyIfNotExists(gtipID, user.FullName, name); err != nil {
			// Log error but continue - ERPNext registration failure shouldn't block company creation
			log.Printf("Error registering company in ERPNext: %v", err)
			company.ERPNextSyncError = err.Error()
			company.ERPNextSyncAttempts++
			s.DB.Save(&company)
		} else {
			log.Printf("Company %s successfully registered in ERPNext", name)
			company.ERPNextSynced = true
			company.ERPNextSyncAttempts++
			company.ERPNextSyncError = ""
			s.DB.Save(&company)
		}
	}

	return &company, nil
}

// GetUserCompanies gets all companies owned by a user
func (s *CompanyService) GetUserCompanies(gtipID string) ([]models.Company, error) {
	var companies []models.Company
	if err := s.DB.Preload("User.Quota").Where("gt_ip_id = ?", gtipID).Find(&companies).Error; err != nil {
		return nil, err
	}
	return companies, nil
}

// GetCompanyByID gets a company by ID and validates ownership
func (s *CompanyService) GetCompanyByID(gtipID string, companyID uint) (*models.Company, error) {
	var company models.Company
	if err := s.DB.Preload("User.Quota").Where("id = ? AND gt_ip_id = ?", companyID, gtipID).First(&company).Error; err != nil {
		return nil, err
	}
	return &company, nil
}

// UpdateCompany updates a company and syncs changes to ERPNext
func (s *CompanyService) UpdateCompany(gtipID string, companyID uint, name, address, phoneNumber string) (*models.Company, error) {
	// Get existing company
	company, err := s.GetCompanyByID(gtipID, companyID)
	if err != nil {
		return nil, err
	}

	// Track original values for ERPNext sync
	originalName := company.Name
	nameChanged := false

	// Update fields if provided
	if name != "" && name != company.Name {
		erpNextID := s.generateERPNextID(name)

		// Check for conflicts
		var existingCompany models.Company
		if err := s.DB.Where("(name = ? OR erp_next_id = ?) AND id != ?", name, erpNextID, companyID).First(&existingCompany).Error; err == nil {
			return nil, errors.New("company with this name already exists")
		}

		company.Name = name
		company.ERPNextID = erpNextID
		nameChanged = true
	}

	if address != "" {
		company.Address = address
	}

	if phoneNumber != "" {
		company.PhoneNumber = phoneNumber
	}

	// Save changes to local database first
	if err := s.DB.Save(company).Error; err != nil {
		return nil, err
	}

	// Auto-sync to ERPNext if company name changed
	if nameChanged && company.ERPNextSynced {
		log.Printf("Company name changed from '%s' to '%s', syncing to ERPNext...", originalName, company.Name)

		// Get user data for ERPNext sync
		var user models.User
		if err := s.DB.Where("id = ?", company.UserID).First(&user).Error; err != nil {
			log.Printf("Warning: Failed to fetch user data for ERPNext sync: %v", err)
			company.ERPNextSyncError = "Failed to fetch user data: " + err.Error()
			company.ERPNextSynced = false
			s.DB.Save(company)
		} else {
			// Try to update company name in ERPNext
			if err := s.ERPNextService.UpdateCompanyName(user.GTIPID, originalName, company.Name); err != nil {
				log.Printf("Warning: Failed to sync company name change to ERPNext: %v", err)
				company.ERPNextSyncError = fmt.Sprintf("Failed to sync name change: %v", err)
				company.ERPNextSynced = false
				company.ERPNextSyncAttempts++
				s.DB.Save(company)

				// Don't return error - local update succeeded, ERPNext sync can be retried later
				log.Printf("Local company update successful, but ERPNext sync failed. Use manual sync to retry.")
			} else {
				log.Printf("Successfully synced company name change to ERPNext: %s", company.Name)
				company.ERPNextSyncError = ""
				company.ERPNextSynced = true
				company.ERPNextSyncAttempts++
				s.DB.Save(company)
			}
		}
	}

	// If company wasn't previously synced but now we have changes, mark as needing sync
	if !company.ERPNextSynced && (nameChanged || address != "" || phoneNumber != "") {
		log.Printf("Company has changes but not synced to ERPNext, marking for sync")
		company.ERPNextSynced = false
		s.DB.Save(company)
	}

	return company, nil
}

// DeleteCompany deletes a company if it has no transactions
func (s *CompanyService) DeleteCompany(gtipID string, companyID uint) error {
	// Get company
	company, err := s.GetCompanyByID(gtipID, companyID)
	if err != nil {
		return err
	}

	// Check for transactions
	var transactionCount int64
	if err := s.DB.Model(&models.Transaction{}).Where("company_id = ?", companyID).Count(&transactionCount).Error; err != nil {
		return err
	}

	if transactionCount > 0 {
		return errors.New("cannot delete company with existing transactions")
	}

	// Delete company
	return s.DB.Delete(company).Error
}

// ValidateUserCompanyAccess validates that a user has access to a company
func (s *CompanyService) ValidateUserCompanyAccess(gtipID string, companyID uint) (*models.Company, error) {
	return s.GetCompanyByID(gtipID, companyID)
}

// CheckUserHasCompany checks if a user has at least one company
func (s *CompanyService) CheckUserHasCompany(gtipID string) (bool, error) {
	var count int64
	if err := s.DB.Model(&models.Company{}).Where("gt_ip_id = ?", gtipID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetDefaultCompanyForUser gets the first company for a user (can be used as default)
func (s *CompanyService) GetDefaultCompanyForUser(gtipID string) (*models.Company, error) {
	var company models.Company
	if err := s.DB.Preload("User.Quota").Where("gt_ip_id = ?", gtipID).First(&company).Error; err != nil {
		return nil, err
	}
	return &company, nil
}

// SyncCompanyWithERPNext forces synchronization of company with ERPNext
func (s *CompanyService) SyncCompanyWithERPNext(gtipID string, companyID uint) (*models.Company, error) {
	// Get company
	company, err := s.GetCompanyByID(gtipID, companyID)
	if err != nil {
		return nil, err
	}

	// Get user data
	var user models.User
	if err := s.DB.Where("id = ?", company.UserID).First(&user).Error; err != nil {
		company.ERPNextSyncError = "Failed to fetch user data: " + err.Error()
		company.ERPNextSyncAttempts++
		s.DB.Save(company)
		return company, fmt.Errorf("failed to fetch user data: %v", err)
	}

	// Try to register in ERPNext
	if err := s.ERPNextService.CreateCompanyIfNotExists(gtipID, user.FullName, company.Name); err != nil {
		company.ERPNextSyncError = err.Error()
		company.ERPNextSyncAttempts++
		s.DB.Save(company)
		return company, fmt.Errorf("failed to sync with ERPNext: %v", err)
	}

	// Update sync status
	company.ERPNextSynced = true
	company.ERPNextSyncAttempts++
	company.ERPNextSyncError = ""
	if err := s.DB.Save(company).Error; err != nil {
		return company, fmt.Errorf("company synced but failed to update status: %v", err)
	}

	return company, nil
}

// GetCompaniesToSync retrieves companies that need to be synchronized with ERPNext
func (s *CompanyService) GetCompaniesToSync(limit int) ([]models.Company, error) {
	var companies []models.Company
	if err := s.DB.Preload("User").Where("erp_next_synced = ? AND erp_next_sync_attempts < ?", false, 5).Limit(limit).Find(&companies).Error; err != nil {
		return nil, err
	}
	return companies, nil
}

// generateERPNextID generates an ERPNext-compatible ID from company name
func (s *CompanyService) generateERPNextID(name string) string {
	// Convert to lowercase and replace spaces/special chars with underscores
	erpNextID := strings.ToLower(name)
	erpNextID = strings.ReplaceAll(erpNextID, " ", "_")
	erpNextID = strings.ReplaceAll(erpNextID, "-", "_")
	erpNextID = strings.ReplaceAll(erpNextID, ".", "_")
	erpNextID = strings.ReplaceAll(erpNextID, ",", "_")
	erpNextID = strings.ReplaceAll(erpNextID, "'", "")
	erpNextID = strings.ReplaceAll(erpNextID, "\"", "")

	// Remove any multiple underscores
	for strings.Contains(erpNextID, "__") {
		erpNextID = strings.ReplaceAll(erpNextID, "__", "_")
	}

	// Trim underscores from start and end
	erpNextID = strings.Trim(erpNextID, "_")

	return erpNextID
}

// generateAbbr generates a company abbreviation for warehouses
func (s *CompanyService) generateAbbr(name string) string {
	// Take first 3 characters of company name and uppercase
	if len(name) >= 3 {
		return strings.ToUpper(name[:3])
	}
	return strings.ToUpper(name)
}

// AdminSyncAllCompanies syncs all companies that haven't been synced with ERPNext
func (s *CompanyService) AdminSyncAllCompanies() (map[string]interface{}, error) {
	// Get all unsynced companies (limited to 50 to avoid too many API calls)
	var companies []models.Company
	if err := s.DB.Preload("User").Where("erp_next_synced = ? OR erp_next_sync_error != ''", false).Limit(50).Find(&companies).Error; err != nil {
		return nil, err
	}

	results := map[string]interface{}{
		"total_companies":     len(companies),
		"successful_syncs":    0,
		"failed_syncs":        0,
		"success_details":     []map[string]interface{}{},
		"error_details":       []map[string]interface{}{},
		"companies_processed": len(companies),
	}

	successDetails := []map[string]interface{}{}
	errorDetails := []map[string]interface{}{}
	successCount := 0
	failedCount := 0

	// Process each company
	for _, company := range companies {
		// Skip companies that have too many failed attempts
		if company.ERPNextSyncAttempts >= 5 {
			errorDetails = append(errorDetails, map[string]interface{}{
				"company_id":   company.ID,
				"company_name": company.Name,
				"user_id":      company.UserID,
				"gtip_id":      company.GTIPID,
				"error":        "Too many sync attempts (5+), skipping",
				"attempts":     company.ERPNextSyncAttempts,
			})
			failedCount++
			continue
		}

		// Try to sync
		syncedCompany, err := s.SyncCompanyWithERPNext(company.GTIPID, company.ID)
		if err != nil {
			errorDetails = append(errorDetails, map[string]interface{}{
				"company_id":   company.ID,
				"company_name": company.Name,
				"user_id":      company.UserID,
				"gtip_id":      company.GTIPID,
				"error":        err.Error(),
				"attempts":     company.ERPNextSyncAttempts,
			})
			failedCount++
		} else {
			successDetails = append(successDetails, map[string]interface{}{
				"company_id":   syncedCompany.ID,
				"company_name": syncedCompany.Name,
				"user_id":      syncedCompany.UserID,
				"gtip_id":      syncedCompany.GTIPID,
				"attempts":     syncedCompany.ERPNextSyncAttempts,
			})
			successCount++
		}
	}

	results["successful_syncs"] = successCount
	results["failed_syncs"] = failedCount
	results["success_details"] = successDetails
	results["error_details"] = errorDetails

	return results, nil
}

// AdminSyncCompanyByID allows admin to sync a specific company by ID
func (s *CompanyService) AdminSyncCompanyByID(companyID uint) (*models.Company, error) {
	// Get company by ID (admin doesn't need to be the owner)
	var company models.Company
	if err := s.DB.Preload("User").Where("id = ?", companyID).First(&company).Error; err != nil {
		return nil, err
	}

	// Try to sync with ERPNext
	return s.SyncCompanyWithERPNext(company.GTIPID, company.ID)
}

// AdminGetAllCompanies gets all companies with sync status information
func (s *CompanyService) AdminGetAllCompanies(limit, offset int) ([]models.Company, int64, error) {
	var companies []models.Company
	var total int64

	// Get total count
	if err := s.DB.Model(&models.Company{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get companies with pagination
	if err := s.DB.Preload("User").Limit(limit).Offset(offset).Find(&companies).Error; err != nil {
		return nil, 0, err
	}

	return companies, total, nil
}

// AdminGetUnsyncedCompanies gets all companies that haven't been synced with ERPNext
func (s *CompanyService) AdminGetUnsyncedCompanies(limit, offset int) ([]models.Company, int64, error) {
	var companies []models.Company
	var total int64

	// Get total count of unsynced companies
	if err := s.DB.Model(&models.Company{}).Where("erp_next_synced = ? OR erp_next_sync_error != ''", false).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get unsynced companies with pagination
	if err := s.DB.Preload("User").Where("erp_next_synced = ? OR erp_next_sync_error != ''", false).Limit(limit).Offset(offset).Find(&companies).Error; err != nil {
		return nil, 0, err
	}

	return companies, total, nil
}

// AdminSyncCompanyByUserGTIPID syncs all companies owned by a specific user (by GTIP ID)
func (s *CompanyService) AdminSyncCompanyByUserGTIPID(gtipID string) (map[string]interface{}, error) {
	// Find all companies belonging to the user with the specified GTIP ID
	var companies []models.Company
	if err := s.DB.Where("user_gtip_id = ?", gtipID).Find(&companies).Error; err != nil {
		return nil, err
	}

	if len(companies) == 0 {
		return map[string]interface{}{
			"success": false,
			"message": "No companies found for the specified user",
		}, nil
	}

	// Stats for syncing results
	stats := map[string]interface{}{
		"total":      len(companies),
		"successful": 0,
		"failed":     0,
		"errors":     make([]string, 0),
	}

	// Sync each company with ERPNext
	for _, company := range companies {
		_, err := s.SyncCompanyWithERPNext(company.GTIPID, company.ID)
		if err != nil {
			stats["failed"] = stats["failed"].(int) + 1
			stats["errors"] = append(stats["errors"].([]string), "Company ID "+strconv.Itoa(int(company.ID))+": "+err.Error())
		} else {
			stats["successful"] = stats["successful"].(int) + 1
			// Update company data in stats if needed
		}

		// Update is handled by SyncCompanyWithERPNext, no need to update again
		// The function already updates the sync status in the database
	}

	return stats, nil
}
