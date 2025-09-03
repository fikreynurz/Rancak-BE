package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// QuotaHandler handles quota-related requests
type QuotaHandler struct {
	quotaService *services.QuotaService
}

// NewQuotaHandler creates a new quota handler
func NewQuotaHandler(quotaService *services.QuotaService) *QuotaHandler {
	return &QuotaHandler{quotaService: quotaService}
}

// GetUserQuota gets the quota of the authenticated user
func (h *QuotaHandler) GetUserQuota(c *gin.Context) {
	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Get quota by GTIP ID
	quota, err := h.quotaService.GetUserQuotaByGTIPID(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve quota",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		quota,
		"Quota retrieved successfully",
	))
}

// AddQuota adds quota to a user (admin only)
func (h *QuotaHandler) AddQuota(c *gin.Context) {
	var input struct {
		GTIPID   string `json:"gtipId" binding:"required"`
		Quantity int    `json:"quantity" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Add quota by GTIP ID
	if err := h.quotaService.AddQuotaByGTIPID(input.GTIPID, input.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not add quota",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Quota added successfully",
	))
}

// GetQuotaHistory gets the quota history of the authenticated user
func (h *QuotaHandler) GetQuotaHistory(c *gin.Context) {
	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Get quota history by GTIP ID
	packages, err := h.quotaService.GetQuotaHistoryByGTIPID(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve quota history",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		packages,
		"Quota history retrieved successfully",
	))
}

// GetUserQuotaByID gets the quota of a specific user (admin only)
func (h *QuotaHandler) GetUserQuotaByID(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid ID",
			"ID must be a number",
		))
		return
	}

	// Get quota
	quota, err := h.quotaService.GetUserQuota(uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve quota",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		quota,
		"Quota retrieved successfully",
	))
}

// SetQuotaLimit sets the quota limit for a user (admin only)
func (h *QuotaHandler) SetQuotaLimit(c *gin.Context) {
	var input struct {
		GTIPID string `json:"gtipId" binding:"required"`
		Limit  int    `json:"limit" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Set the quota limit
	if err := h.quotaService.SetQuotaLimit(input.GTIPID, input.Limit); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not set quota limit",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Quota limit set successfully",
	))
}

// CheckQuotaLimit checks if adding quota would exceed the limit (admin only)
func (h *QuotaHandler) CheckQuotaLimit(c *gin.Context) {
	var input struct {
		GTIPID string `json:"gtipId" binding:"required"`
		Amount int    `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Check if adding quota would exceed the limit
	allowed, err := h.quotaService.CheckQuotaLimitByGTIPID(input.GTIPID, input.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not check quota limit",
			err.Error(),
		))
		return
	}

	if !allowed {
		c.JSON(http.StatusOK, models.NewSuccessResponse(
			map[string]interface{}{
				"allowed": false,
				"message": "Adding this quota would exceed the user's quota limit",
			},
			"Quota limit check completed",
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"allowed": true,
			"message": "Adding this quota is allowed",
		},
		"Quota limit check completed",
	))
}

// GetUserOwnQuota allows users to check their own quota
func (h *QuotaHandler) GetUserOwnQuota(c *gin.Context) {
	// Get GTIP ID from context
	gtipUserID := c.GetString(models.GtipUserIDKey)

	// Get quota data
	quota, err := h.quotaService.GetUserQuotaByGTIPID(gtipUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve quota information",
			err.Error(),
		))
		return
	}

	// Calculate remaining quota
	quota.Remaining = quota.Total - quota.Used

	// Prepare response with additional contextual information
	type QuotaResponse struct {
		*models.Quota
		UsagePercentage float64 `json:"usagePercentage"`
		LimitReached    bool    `json:"limitReached"`
	}

	// Calculate usage percentage safely to avoid division by zero
	var usagePercentage float64
	if quota.Total > 0 {
		usagePercentage = float64(quota.Used) / float64(quota.Total) * 100
	}

	response := QuotaResponse{
		Quota:           quota,
		UsagePercentage: usagePercentage,
		LimitReached:    quota.Limit > 0 && quota.Used >= quota.Limit,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		"Quota information retrieved successfully",
	))
}

// CreateQuotaPackage menambah paket quota baru (admin only) - DEPRECATED
// This method is kept for backward compatibility but should not be used for new purchases
func (h *QuotaHandler) CreateQuotaPackage(c *gin.Context) {
	var input struct {
		QuotaID     uint    `json:"quotaId" binding:"required"`
		PackageName string  `json:"packageName" binding:"required"`
		Price       float64 `json:"price" binding:"required"`
		Quantity    int     `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid input", err.Error(),
		))
		return
	}
	pkg := &models.QuotaPackage{
		QuotaID:       input.QuotaID,
		PackageName:   input.PackageName,
		BasePrice:     input.Price,
		FinalPrice:    input.Price,
		Quantity:      input.Quantity,
		PurchasedAt:   time.Now(),
		PaymentStatus: "paid",
		QuotaApplied:  true,
	}
	if err := h.quotaService.CreateQuotaPackage(pkg); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not create quota package", err.Error(),
		))
		return
	}
	c.JSON(http.StatusOK, models.NewSuccessResponse(pkg, "Quota package created successfully"))
}

// ListAllQuotaPackages mengembalikan semua paket quota (admin only)
func (h *QuotaHandler) ListAllQuotaPackages(c *gin.Context) {
	pkgs, err := h.quotaService.ListAllQuotaPackages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not retrieve quota packages", err.Error(),
		))
		return
	}
	c.JSON(http.StatusOK, models.NewSuccessResponse(pkgs, "Quota packages retrieved successfully"))
}

// GetAvailablePackages returns available quota package templates for purchase
func (h *QuotaHandler) GetAvailablePackages(c *gin.Context) {
	templates, err := h.quotaService.GetAvailablePackageTemplates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not retrieve package templates", err.Error(),
		))
		return
	}
	c.JSON(http.StatusOK, models.NewSuccessResponse(templates, "Available packages retrieved successfully"))
}

// PurchasePackage handles quota package purchase
func (h *QuotaHandler) PurchasePackage(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)

	var input struct {
		PackageTemplateID uint   `json:"packageTemplateId" binding:"required"`
		PaymentReference  string `json:"paymentReference"` // Optional payment gateway reference
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid input", err.Error(),
		))
		return
	}

	// Purchase the package
	purchase, err := h.quotaService.PurchaseQuotaPackage(gtipID, input.PackageTemplateID, input.PaymentReference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not purchase quota package", err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(purchase, "Quota package purchased successfully"))
}

// GetUserPurchaseHistory returns user's quota package purchase history
func (h *QuotaHandler) GetUserPurchaseHistory(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)

	purchases, err := h.quotaService.GetUserPurchaseHistory(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not retrieve purchase history", err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(purchases, "Purchase history retrieved successfully"))
}

// CreateQuotaPackageTemplate creates a new quota package template (admin only)
func (h *QuotaHandler) CreateQuotaPackageTemplate(c *gin.Context) {
	var input struct {
		Name           string  `json:"name" binding:"required"`
		Description    string  `json:"description"`
		BasePrice      float64 `json:"basePrice" binding:"required,min=0"`
		Discount       float64 `json:"discount" binding:"min=0"`
		Quantity       int     `json:"quantity" binding:"required,min=1"`
		IsActive       *bool   `json:"isActive"`
		IsCustomizable *bool   `json:"isCustomizable"`
		MinQuantity    *int    `json:"minQuantity"`
		MaxQuantity    *int    `json:"maxQuantity"`
		SortOrder      int     `json:"sortOrder"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid input", err.Error(),
		))
		return
	}

	// Calculate final price
	finalPrice := input.BasePrice - input.Discount
	if finalPrice < 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid pricing", "Discount cannot be greater than base price",
		))
		return
	}

	// Set default values
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	isCustomizable := false
	if input.IsCustomizable != nil {
		isCustomizable = *input.IsCustomizable
	}

	minQuantity := 1
	if input.MinQuantity != nil {
		minQuantity = *input.MinQuantity
	}

	maxQuantity := 10000
	if input.MaxQuantity != nil {
		maxQuantity = *input.MaxQuantity
	}

	// Validate customizable package settings
	if isCustomizable && minQuantity > maxQuantity {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid quantity range", "minQuantity cannot be greater than maxQuantity",
		))
		return
	}

	template := &models.QuotaPackageTemplate{
		Name:           input.Name,
		Description:    input.Description,
		BasePrice:      input.BasePrice,
		Discount:       input.Discount,
		FinalPrice:     finalPrice,
		Quantity:       input.Quantity,
		IsActive:       isActive,
		IsCustomizable: isCustomizable,
		MinQuantity:    minQuantity,
		MaxQuantity:    maxQuantity,
		SortOrder:      input.SortOrder,
	}

	if err := h.quotaService.CreateQuotaPackageTemplate(template); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not create quota package template", err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(template, "Quota package template created successfully"))
}

// PurchaseCustomQuota allows users to purchase custom amount of quota at Rp 100/quota
func (h *QuotaHandler) PurchaseCustomQuota(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)

	var input struct {
		Quantity         int    `json:"quantity" binding:"required,min=1,max=10000"`
		PaymentReference string `json:"paymentReference"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid input", err.Error(),
		))
		return
	}

	// Calculate total price for display
	pricePerQuota := 20.0
	totalPrice := pricePerQuota * float64(input.Quantity)

	// Purchase the custom quota
	purchase, err := h.quotaService.PurchaseCustomQuota(gtipID, input.Quantity, input.PaymentReference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not purchase custom quota", err.Error(),
		))
		return
	}

	// Add pricing info to response
	response := map[string]interface{}{
		"purchase":      purchase,
		"pricePerQuota": pricePerQuota,
		"totalPrice":    totalPrice,
		"quotaAdded":    input.Quantity,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Custom quota purchased successfully"))
}

// UpdateQuotaPackageTemplate updates an existing quota package template (admin only)
func (h *QuotaHandler) UpdateQuotaPackageTemplate(c *gin.Context) {
	templateID := c.Param("id")
	id, err := strconv.ParseUint(templateID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid template ID", "Template ID must be a number",
		))
		return
	}

	var input struct {
		Name        *string  `json:"name"`
		Description *string  `json:"description"`
		BasePrice   *float64 `json:"basePrice"`
		Discount    *float64 `json:"discount"`
		Quantity    *int     `json:"quantity"`
		IsActive    *bool    `json:"isActive"`
		SortOrder   *int     `json:"sortOrder"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid input", err.Error(),
		))
		return
	}

	// Build updates map
	updates := make(map[string]interface{})

	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.BasePrice != nil {
		updates["base_price"] = *input.BasePrice
		// Recalculate final price if base price is updated
		if input.Discount != nil {
			updates["discount"] = *input.Discount
			updates["final_price"] = *input.BasePrice - *input.Discount
		}
	}
	if input.Discount != nil && input.BasePrice == nil {
		updates["discount"] = *input.Discount
		// Note: In real scenario, you'd want to get current base_price to recalculate final_price
	}
	if input.Quantity != nil {
		updates["quantity"] = *input.Quantity
	}
	if input.IsActive != nil {
		updates["is_active"] = *input.IsActive
	}
	if input.SortOrder != nil {
		updates["sort_order"] = *input.SortOrder
	}

	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "No updates provided", "At least one field must be provided for update",
		))
		return
	}

	if err := h.quotaService.UpdateQuotaPackageTemplate(uint(id), updates); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not update quota package template", err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(nil, "Quota package template updated successfully"))
}

// DeactivateQuotaPackageTemplate deactivates a quota package template (admin only)
func (h *QuotaHandler) DeactivateQuotaPackageTemplate(c *gin.Context) {
	templateID := c.Param("id")
	id, err := strconv.ParseUint(templateID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid template ID", "Template ID must be a number",
		))
		return
	}

	if err := h.quotaService.DeactivateQuotaPackageTemplate(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not deactivate quota package template", err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(nil, "Quota package template deactivated successfully"))
}

// GetAllPackageTemplates returns all package templates including inactive ones (admin only)
func (h *QuotaHandler) GetAllPackageTemplates(c *gin.Context) {
	templates, err := h.quotaService.GetAllPackageTemplates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not retrieve package templates", err.Error(),
		))
		return
	}

	// Add summary statistics
	totalTemplates := len(templates)
	activeTemplates := 0
	inactiveTemplates := 0

	for _, template := range templates {
		if template.IsActive {
			activeTemplates++
		} else {
			inactiveTemplates++
		}
	}

	response := map[string]interface{}{
		"templates": templates,
		"summary": map[string]interface{}{
			"total":    totalTemplates,
			"active":   activeTemplates,
			"inactive": inactiveTemplates,
		},
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response, "All package templates retrieved successfully"))
}

// PurchaseCustomizablePackage handles custom quantity purchase for customizable packages
func (h *QuotaHandler) PurchaseCustomizablePackage(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)

	var input struct {
		PackageTemplateID uint   `json:"packageTemplateId" binding:"required"`
		Quantity          int    `json:"quantity" binding:"required,min=1"`
		PaymentReference  string `json:"paymentReference"` // Optional payment gateway reference
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest, "Invalid input", err.Error(),
		))
		return
	}

	purchase, err := h.quotaService.PurchaseCustomizablePackage(gtipID, input.PackageTemplateID, input.Quantity, input.PaymentReference)
	if err != nil {
		// Check for specific errors
		if err.Error() == "record not found" || err.Error() == "template not found" {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound, "Package template not found or not customizable", err.Error(),
			))
			return
		}
		if err.Error() == "quantity exceeds limits" {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest, "Quantity exceeds template limits", err.Error(),
			))
			return
		}

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError, "Could not purchase customizable package", err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(purchase, "Customizable package purchased successfully"))
}
