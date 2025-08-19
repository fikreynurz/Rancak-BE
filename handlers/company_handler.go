package handlers

import (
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
