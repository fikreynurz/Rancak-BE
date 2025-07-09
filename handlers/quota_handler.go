package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"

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
