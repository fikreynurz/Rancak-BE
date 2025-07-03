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
