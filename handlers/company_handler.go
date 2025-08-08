package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"finance-manager/models"
)

type CompanyHandler struct {
	DB *gorm.DB
}

// CreateCompanyRequest represents the request body for creating a company
type CreateCompanyRequest struct {
	Name        string `json:"name" binding:"required"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phoneNumber"`
}

// UpdateCompanyRequest represents the request body for updating a company
type UpdateCompanyRequest struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phoneNumber"`
}

// CreateCompany creates a new company for the authenticated user
func (h *CompanyHandler) CreateCompany(c *gin.Context) {
	var req CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user info from context (set by auth middleware)
	gtipID, exists := c.Get("gtip_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found"})
		return
	}

	// Clean the company name (remove spaces, special characters) for ERPNext ID
	erpNextID := strings.ReplaceAll(strings.ToLower(req.Name), " ", "_")
	erpNextID = strings.ReplaceAll(erpNextID, "-", "_")

	// Check if company with the same name or ERPNext ID already exists
	var existingCompany models.Company
	if err := h.DB.Where("name = ? OR erp_next_id = ?", req.Name, erpNextID).First(&existingCompany).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Company with this name already exists"})
		return
	}

	// Create new company
	company := models.Company{
		GTIPID:      gtipID.(string),
		UserID:      userID.(uint),
		Name:        req.Name,
		Address:     req.Address,
		PhoneNumber: req.PhoneNumber,
		ERPNextID:   erpNextID, // Same as name but formatted for ERPNext
	}

	if err := h.DB.Create(&company).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create company"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Company created successfully",
		"company": company,
	})
}

// GetUserCompanies gets all companies owned by the authenticated user
func (h *CompanyHandler) GetUserCompanies(c *gin.Context) {
	gtipID, exists := c.Get("gtip_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var companies []models.Company
	if err := h.DB.Where("gt_ip_id = ?", gtipID).Find(&companies).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch companies"})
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

	gtipID, exists := c.Get("gtip_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var company models.Company
	if err := h.DB.Where("id = ? AND gt_ip_id = ?", companyID, gtipID).First(&company).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch company"})
		}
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

	gtipID, exists := c.Get("gtip_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Find the company
	var company models.Company
	if err := h.DB.Where("id = ? AND gt_ip_id = ?", companyID, gtipID).First(&company).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch company"})
		}
		return
	}

	// Update fields if provided
	if req.Name != "" {
		// Check if new name conflicts with existing companies
		var existingCompany models.Company
		if err := h.DB.Where("name = ? AND id != ?", req.Name, companyID).First(&existingCompany).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Company with this name already exists"})
			return
		}

		company.Name = req.Name
		// Update ERPNext ID to match new name
		company.ERPNextID = strings.ReplaceAll(strings.ToLower(req.Name), " ", "_")
		company.ERPNextID = strings.ReplaceAll(company.ERPNextID, "-", "_")
	}
	if req.Address != "" {
		company.Address = req.Address
	}
	if req.PhoneNumber != "" {
		company.PhoneNumber = req.PhoneNumber
	}

	// Save updates
	if err := h.DB.Save(&company).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update company"})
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

	gtipID, exists := c.Get("gtip_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Find the company
	var company models.Company
	if err := h.DB.Where("id = ? AND gt_ip_id = ?", companyID, gtipID).First(&company).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Company not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch company"})
		}
		return
	}

	// Check if company has any transactions
	var transactionCount int64
	if err := h.DB.Model(&models.Transaction{}).Where("company_id = ?", companyID).Count(&transactionCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check transactions"})
		return
	}

	if transactionCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":            "Cannot delete company with existing transactions",
			"transactionCount": transactionCount,
		})
		return
	}

	// Delete the company
	if err := h.DB.Delete(&company).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete company"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Company deleted successfully",
	})
}

// ValidateUserCompany checks if user owns the specified company
func (h *CompanyHandler) ValidateUserCompany(gtipID string, companyID uint) (*models.Company, error) {
	var company models.Company
	err := h.DB.Where("id = ? AND gt_ip_id = ?", companyID, gtipID).First(&company).Error
	if err != nil {
		return nil, err
	}
	return &company, nil
}
