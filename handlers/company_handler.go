package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"finance-manager/models"
	"finance-manager/services"
)

type CompanyHandler struct {
	DB                 *gorm.DB
	CompanyService     *services.CompanyService
	TransactionService *services.TransactionService
}

// NewCompanyHandler creates a new CompanyHandler
func NewCompanyHandler(db *gorm.DB, companyService *services.CompanyService, transactionService *services.TransactionService) *CompanyHandler {
	return &CompanyHandler{
		DB:                 db,
		CompanyService:     companyService,
		TransactionService: transactionService,
	}
}

// CreateCompanyRequest represents the request body for creating a company
type CreateCompanyRequest struct {
	Name                string `json:"name" binding:"required"`
	Address             string `json:"address"`
	PhoneNumber         string `json:"phoneNumber"`
	MaintainStock       bool   `json:"maintainStock"`                                                             // Stock tracking setting
	BusinessType        string `json:"businessType" binding:"required,oneof=service trading manufacturing mixed"` // Business type
	EnableManufacturing bool   `json:"enableManufacturing"`                                                       // Manufacturing capability (auto-set for manufacturing type)
}

// UpdateCompanyRequest represents the request body for updating a company
type UpdateCompanyRequest struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phoneNumber"`
	// Note: MaintainStock, BusinessType, and EnableManufacturing are NOT included - they're immutable
}

// CreateCompany creates a new company for the authenticated user
func (h *CompanyHandler) CreateCompany(c *gin.Context) {
	var req CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user info from context (set by auth middleware)
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userPK, exists := c.Get(models.GtipUserPkKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}

	// Validation for manufacturing business type
	if req.BusinessType == "manufacturing" {
		if !req.MaintainStock {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Manufacturing companies must maintain stock",
			})
			return
		}
		req.EnableManufacturing = true
	}

	// Create company using CompanyService (which also registers in ERPNext)
	company, err := h.CompanyService.CreateCompany(
		gtipID.(string),
		userPK.(uint),
		req.Name,
		req.Address,
		req.PhoneNumber,
		req.MaintainStock,
		req.BusinessType,
	)

	if err != nil {
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "already has a company") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create company: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Company created successfully",
		"company": company,
	})
}

// GetUserCompanies gets all companies owned by the authenticated user
func (h *CompanyHandler) GetUserCompanies(c *gin.Context) {
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	companies, err := h.CompanyService.GetUserCompanies(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch companies: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"companies": companies,
	})
}

// GetCompanyByID gets a specific company by ID (only if owned by user)
func (h *CompanyHandler) GetCompanyByID(c *gin.Context) {
	companyID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid company ID"})
		return
	}

	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	company, err := h.CompanyService.GetCompanyByID(gtipID.(string), uint(companyID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"company": company,
	})
}

// UpdateCompany updates a company (only if owned by user)
func (h *CompanyHandler) UpdateCompany(c *gin.Context) {
	companyID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid company ID"})
		return
	}

	var req UpdateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	company, err := h.CompanyService.UpdateCompany(
		gtipID.(string),
		uint(companyID),
		req.Name,
		req.Address,
		req.PhoneNumber,
	)

	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		} else if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update company: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Company updated successfully",
		"company": company,
	})
}

// DeleteCompany deletes a company (only if owned by user and no transactions exist)
func (h *CompanyHandler) DeleteCompany(c *gin.Context) {
	companyID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid company ID"})
		return
	}

	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	err = h.CompanyService.DeleteCompany(gtipID.(string), uint(companyID))
	if err != nil {
		if strings.Contains(err.Error(), "cannot delete company with existing transactions") {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		} else if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete company: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Company deleted successfully",
	})
}

// ValidateUserCompany checks if user owns the specified company
func (h *CompanyHandler) ValidateUserCompany(gtipID string, companyID uint) (*models.Company, error) {
	return h.CompanyService.ValidateUserCompanyAccess(gtipID, companyID)
}

// SyncCompanyWithERPNext forces synchronization with ERPNext
func (h *CompanyHandler) SyncCompanyWithERPNext(c *gin.Context) {
	companyID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid company ID"})
		return
	}

	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	company, err := h.CompanyService.SyncCompanyWithERPNext(gtipID.(string), uint(companyID))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "Failed to sync with ERPNext: " + err.Error(),
				"company": company,
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Company successfully synchronized with ERPNext",
		"company": company,
	})
}

// GetCurrentUserCompany gets the primary company for the authenticated user
func (h *CompanyHandler) GetCurrentUserCompany(c *gin.Context) {
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	companies, err := h.CompanyService.GetUserCompanies(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch companies: " + err.Error()})
		return
	}

	if len(companies) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No company found for user"})
		return
	}

	// Return the first company as the primary company
	// You can add logic here to determine which company is "primary" based on your business rules
	primaryCompany := companies[0]

	c.JSON(http.StatusOK, gin.H{
		"company": primaryCompany,
		"message": "Primary company retrieved successfully",
	})
}

// GetCompanyForERPNext gets company information formatted for ERPNext queries
// This endpoint uses TransactionService to get company data based on user authentication token
func (h *CompanyHandler) GetCompanyForERPNext(c *gin.Context) {
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userGTIPID := gtipID.(string)

	// Use TransactionService to get company information for the authenticated user
	company, err := h.TransactionService.GetCompanyByUserID(userGTIPID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Company not found for user: " + err.Error()})
		return
	}

	// Try to get ERPNext company information for enhanced data
	erpNextCompany, erpErr := h.TransactionService.GetERPNextCompanyByUser(userGTIPID)

	// Format response for ERPNext compatibility
	response := gin.H{
		"company_id":           company.ID,
		"name":                 company.Name,
		"company_name":         company.Name,
		"abbr":                 "", // Will be filled from ERPNext if available
		"erp_next_id":          company.ERPNextID,
		"erp_next_synced":      company.ERPNextSynced,
		"business_type":        company.BusinessType,
		"maintain_stock":       company.MaintainStock,
		"enable_manufacturing": company.EnableManufacturing,
		"gtip_id":              company.GTIPID,
		"user_id":              company.UserID,
		"source":               "database",
	}

	// Enhance with ERPNext data if available
	if erpErr == nil {
		response["erp_next_data"] = erpNextCompany
		if abbr, ok := erpNextCompany["abbr"].(string); ok && abbr != "" {
			response["abbr"] = abbr
		}
		if currency, ok := erpNextCompany["default_currency"].(string); ok {
			response["default_currency"] = currency
		}
		if country, ok := erpNextCompany["country"].(string); ok {
			response["country"] = country
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"company":      response,
		"user_gtip_id": userGTIPID,
		"message":      "Company information retrieved successfully for authenticated user",
	})
}

// GetUserCompaniesERPNext gets all companies for authenticated user with ERPNext data
func (h *CompanyHandler) GetUserCompaniesERPNext(c *gin.Context) {
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userGTIPID := gtipID.(string)

	// Get companies from database using TransactionService
	companies, err := h.TransactionService.GetUserCompanies(userGTIPID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user companies: " + err.Error()})
		return
	}

	if len(companies) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"companies": []interface{}{},
			"count":     0,
			"message":   "No companies found for user",
		})
		return
	}

	// Format companies for response
	var responseCompanies []gin.H
	for _, company := range companies {
		companyData := gin.H{
			"company_id":           company.ID,
			"name":                 company.Name,
			"company_name":         company.Name,
			"abbr":                 "", // Will be filled from ERPNext if available
			"erp_next_id":          company.ERPNextID,
			"erp_next_synced":      company.ERPNextSynced,
			"business_type":        company.BusinessType,
			"maintain_stock":       company.MaintainStock,
			"enable_manufacturing": company.EnableManufacturing,
			"gtip_id":              company.GTIPID,
			"user_id":              company.UserID,
			"created_at":           company.CreatedAt,
			"updated_at":           company.UpdatedAt,
		}
		responseCompanies = append(responseCompanies, companyData)
	}

	c.JSON(http.StatusOK, gin.H{
		"companies":    responseCompanies,
		"count":        len(responseCompanies),
		"user_gtip_id": userGTIPID,
		"message":      "User companies retrieved successfully",
	})
}

// AdminSyncAllCompanies syncs all companies that haven't been synced with ERPNext
func (h *CompanyHandler) AdminSyncAllCompanies(c *gin.Context) {
	// Check if user is admin
	userRole := c.GetString(models.GtipUserRoleKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Log the actual role for debugging
	log.Printf("DEBUG - AdminSyncAllCompanies - User role: '%s'", userRole)
	log.Printf("DEBUG - AdminSyncAllCompanies - User GTIP ID: '%s'", c.GetString(models.GtipUserIDKey))
	log.Printf("DEBUG - AdminSyncAllCompanies - User roles array: %v", userRoles)

	// Check if the user has admin role in either the single role or roles array
	isAdmin := (userRole == "CEK2_ADMI" || userRole == "CEK2_SUPE")

	// Also check in the roles slice if needed
	if !isAdmin {
		for _, role := range userRoles {
			if role == "CEK2_ADMI" || role == "CEK2_SUPE" {
				isAdmin = true
				break
			}
		}
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Only admin can perform bulk sync",
			"Admin role required",
		))
		return
	}

	// Call service to sync all companies
	results, err := h.CompanyService.AdminSyncAllCompanies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to sync companies",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		results,
		"Company synchronization processed",
	))
}

// AdminSyncCompanyByID syncs a specific company by ID
func (h *CompanyHandler) AdminSyncCompanyByID(c *gin.Context) {
	// Check if user is admin
	userRole := c.GetString(models.GtipUserRoleKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Log the actual role for debugging
	log.Printf("DEBUG - AdminSyncCompanyByID - User role: '%s'", userRole)
	log.Printf("DEBUG - AdminSyncCompanyByID - User roles array: %v", userRoles)

	// Check if the user has admin role in either the single role or roles array
	isAdmin := (userRole == "CEK2_ADMI" || userRole == "CEK2_SUPE")

	// Also check in the roles slice if needed
	if !isAdmin {
		for _, role := range userRoles {
			if role == "CEK2_ADMI" || role == "CEK2_SUPE" {
				isAdmin = true
				break
			}
		}
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Only admin can perform company sync",
			"Admin role required",
		))
		return
	}

	// Get company ID from URL
	companyID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid company ID",
			err.Error(),
		))
		return
	}

	// Call service to sync company
	company, err := h.CompanyService.AdminSyncCompanyByID(uint(companyID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to sync company",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		company,
		"Company synchronized successfully",
	))
}

// AdminSyncCompanyByUserGTIPID syncs all companies belonging to a specific user (by GTIP ID)
func (h *CompanyHandler) AdminSyncCompanyByUserGTIPID(c *gin.Context) {
	// Check if user is admin
	userRole := c.GetString(models.GtipUserRoleKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Log the actual role for debugging
	log.Printf("DEBUG - AdminSyncCompanyByUserGTIPID - User role: '%s'", userRole)
	log.Printf("DEBUG - AdminSyncCompanyByUserGTIPID - User roles array: %v", userRoles)

	// Check if the user has admin role in either the single role or roles array
	isAdmin := (userRole == "CEK2_ADMI" || userRole == "CEK2_SUPE")

	// Also check in the roles slice if needed
	if !isAdmin {
		for _, role := range userRoles {
			if role == "CEK2_ADMI" || role == "CEK2_SUPE" {
				isAdmin = true
				break
			}
		}
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Only admin can perform company sync by user",
			"Admin role required",
		))
		return
	}

	// Get the GTIP ID from the URL parameters
	gtipID := c.Param("gtipID")
	if gtipID == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"User GTIP ID is required",
			"Missing gtipID parameter",
		))
		return
	}

	// Call the service to sync all companies belonging to the user
	results, err := h.CompanyService.AdminSyncCompanyByUserGTIPID(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to sync companies",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		results,
		"Company synchronization by user GTIP ID completed",
	))
}

// AdminGetAllCompanies gets all companies with pagination
func (h *CompanyHandler) AdminGetAllCompanies(c *gin.Context) {
	// Check if user is admin
	userRole := c.GetString(models.GtipUserRoleKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Check if the user has admin role in either the single role or roles array
	isAdmin := (userRole == "CEK2_ADMI" || userRole == "CEK2_SUPE")

	// Also check in the roles slice if needed
	if !isAdmin {
		for _, role := range userRoles {
			if role == "CEK2_ADMI" || role == "CEK2_SUPE" {
				isAdmin = true
				break
			}
		}
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Only admin can view all companies",
			"Admin role required",
		))
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// Call service to get companies
	companies, total, err := h.CompanyService.AdminGetAllCompanies(pageSize, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get companies",
			err.Error(),
		))
		return
	}

	// Calculate pagination info
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		gin.H{
			"companies":   companies,
			"total":       total,
			"page":        page,
			"pageSize":    pageSize,
			"totalPages":  totalPages,
			"hasNextPage": page < totalPages,
			"hasPrevPage": page > 1,
		},
		"Companies retrieved successfully",
	))
}

// AdminGetUnsyncedCompanies gets all companies that haven't been synced with ERPNext
func (h *CompanyHandler) AdminGetUnsyncedCompanies(c *gin.Context) {
	// Check if user is admin
	userRole := c.GetString(models.GtipUserRoleKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Check if the user has admin role in either the single role or roles array
	isAdmin := (userRole == "CEK2_ADMI" || userRole == "CEK2_SUPE")

	// Also check in the roles slice if needed
	if !isAdmin {
		for _, role := range userRoles {
			if role == "CEK2_ADMI" || role == "CEK2_SUPE" {
				isAdmin = true
				break
			}
		}
	}

	if !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Only admin can view unsynced companies",
			"Admin role required",
		))
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// Call service to get unsynced companies
	companies, total, err := h.CompanyService.AdminGetUnsyncedCompanies(pageSize, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get unsynced companies",
			err.Error(),
		))
		return
	}

	// Calculate pagination info
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		gin.H{
			"companies":   companies,
			"total":       total,
			"page":        page,
			"pageSize":    pageSize,
			"totalPages":  totalPages,
			"hasNextPage": page < totalPages,
			"hasPrevPage": page > 1,
		},
		"Unsynced companies retrieved successfully",
	))
}

// AdminUpdateWarehousesFromERPNext updates all company warehouses based on actual abbr from ERPNext
func (h *CompanyHandler) AdminUpdateWarehousesFromERPNext(c *gin.Context) {
	log.Printf("[INFO] AdminUpdateWarehousesFromERPNext: Starting warehouse update process")

	// Call service to update warehouses
	result, err := h.CompanyService.UpdateAllCompanyWarehousesFromERPNext()
	if err != nil {
		log.Printf("[ERROR] AdminUpdateWarehousesFromERPNext: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to update company warehouses",
			err.Error(),
		))
		return
	}

	log.Printf("[SUCCESS] AdminUpdateWarehousesFromERPNext: Process completed successfully")
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		result,
		"Company warehouses updated successfully based on ERPNext abbreviations",
	))
}

// AdminDebugCompanyNames shows comparison between local and ERPNext company names
func (h *CompanyHandler) AdminDebugCompanyNames(c *gin.Context) {
	log.Printf("[INFO] AdminDebugCompanyNames: Starting company names debugging")

	// Call service to debug company names
	result, err := h.CompanyService.DebugCompanyNamesInERPNext()
	if err != nil {
		log.Printf("[ERROR] AdminDebugCompanyNames: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to debug company names",
			err.Error(),
		))
		return
	}

	log.Printf("[SUCCESS] AdminDebugCompanyNames: Debug completed successfully")
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		result,
		"Company names comparison completed successfully",
	))
}
