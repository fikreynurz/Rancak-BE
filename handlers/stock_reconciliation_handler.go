package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// StockReconciliationHandler handles stock reconciliation HTTP requests
type StockReconciliationHandler struct {
	Service *services.StockReconciliationService
}

// NewStockReconciliationHandler creates a new stock reconciliation handler
func NewStockReconciliationHandler(service *services.StockReconciliationService) *StockReconciliationHandler {
	return &StockReconciliationHandler{
		Service: service,
	}
}

// CreateRequest creates a new stock reconciliation request
// POST /api/stock-reconciliation
func (h *StockReconciliationHandler) CreateRequest(c *gin.Context) {
	// Get user GTIP ID from context
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ValidationErrorResponseDTO{Error: "User not authenticated"})
		return
	}

	var req models.StockReconciliationRequestCreateDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	// Parse posting date
	postingDate, err := time.Parse("2006-01-02", req.PostingDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: "Invalid posting date format. Use YYYY-MM-DD"})
		return
	}

	// Convert DTO items to model items
	items := make([]models.StockReconciliationItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = models.StockReconciliationItem{
			ItemCode: item.ItemCode,
			NewQty:   item.NewQty,
			// Warehouse will be set automatically by service based on company abbreviation
		}
	}

	// Create stock reconciliation request (company will be detected automatically from GTIP ID)
	request := &models.StockReconciliationRequest{
		Name:        req.Name,
		PostingDate: postingDate,
		Items:       items,
	}

	if err := h.Service.CreateRequest(gtipID.(string), request); err != nil {
		if err.Error() == "failed to detect company from token: company not found for GTIP ID" {
			c.JSON(http.StatusForbidden, models.ValidationErrorResponseDTO{Error: "No company found for your account"})
			return
		}
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	// Convert to response DTO
	responseDTO := h.convertToResponseDTO(request)

	c.JSON(http.StatusCreated, models.SuccessResponseDTO{
		Message: "Stock reconciliation request created successfully",
		Data:    responseDTO,
	})
}

// GetUserRequests gets all stock reconciliation requests for the authenticated user
// GET /api/stock-reconciliation/my-requests
func (h *StockReconciliationHandler) GetUserRequests(c *gin.Context) {
	// Get user GTIP ID from context
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ValidationErrorResponseDTO{Error: "User not authenticated"})
		return
	}

	requests, err := h.Service.GetUserRequests(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	responseData := h.convertListToResponseDTO(requests)
	c.JSON(http.StatusOK, models.StockReconciliationListResponseDTO{Data: responseData})
}

// GetAllRequests gets all stock reconciliation requests (admin only)
// GET /api/stock-reconciliation/admin/all
func (h *StockReconciliationHandler) GetAllRequests(c *gin.Context) {
	requests, err := h.Service.GetAllRequests()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	responseData := h.convertListToResponseDTO(requests)
	c.JSON(http.StatusOK, models.StockReconciliationListResponseDTO{Data: responseData})
}

// GetRequest gets a specific stock reconciliation request by ID
// GET /api/stock-reconciliation/:id
func (h *StockReconciliationHandler) GetRequest(c *gin.Context) {
	// Get request ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: "Invalid request ID"})
		return
	}

	// Get user GTIP ID and role from context
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ValidationErrorResponseDTO{Error: "User not authenticated"})
		return
	}

	userRole, roleExists := c.Get("role")
	if !roleExists {
		c.JSON(http.StatusUnauthorized, models.ValidationErrorResponseDTO{Error: "User role not found"})
		return
	}

	request, err := h.Service.GetRequestByID(uint(id))
	if err != nil {
		if err.Error() == "stock reconciliation request not found" {
			c.JSON(http.StatusNotFound, models.ValidationErrorResponseDTO{Error: "Request not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	// Check access permissions
	// Clients can only see their own requests, admins can see all
	if userRole.(string) == "client" && request.GTIPID != gtipID.(string) {
		c.JSON(http.StatusForbidden, models.ValidationErrorResponseDTO{Error: "Access denied to this request"})
		return
	}

	responseData := h.convertToResponseDTO(request)
	c.JSON(http.StatusOK, models.StockReconciliationSingleResponseDTO{Data: responseData})
}

// ApproveRequest approves a stock reconciliation request (admin only)
// POST /api/stock-reconciliation/admin/:id/approve
func (h *StockReconciliationHandler) ApproveRequest(c *gin.Context) {
	// Get request ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: "Invalid request ID"})
		return
	}

	// Get admin info from context
	adminGTIPID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ValidationErrorResponseDTO{Error: "User not authenticated"})
		return
	}

	adminName, nameExists := c.Get("full_name")
	if !nameExists {
		adminName = "Unknown Admin"
	}

	var req models.StockReconciliationAdminActionDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	if err := h.Service.ApproveRequest(uint(id), adminGTIPID.(string), adminName.(string), req.AdminNotes); err != nil {
		if err.Error() == "request already processed" {
			c.JSON(http.StatusConflict, models.ValidationErrorResponseDTO{Error: "Request has already been processed"})
			return
		}
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Message: "Stock reconciliation request approved and submitted to ERPNext successfully",
	})
}

// RejectRequest rejects a stock reconciliation request (admin only)
// POST /api/stock-reconciliation/admin/:id/reject
func (h *StockReconciliationHandler) RejectRequest(c *gin.Context) {
	// Get request ID from URL
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: "Invalid request ID"})
		return
	}

	// Get admin info from context
	adminGTIPID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.ValidationErrorResponseDTO{Error: "User not authenticated"})
		return
	}

	adminName, nameExists := c.Get("full_name")
	if !nameExists {
		adminName = "Unknown Admin"
	}

	var req models.StockReconciliationAdminActionDTO

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	if err := h.Service.RejectRequest(uint(id), adminGTIPID.(string), adminName.(string), req.AdminNotes); err != nil {
		c.JSON(http.StatusBadRequest, models.ValidationErrorResponseDTO{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, models.SuccessResponseDTO{
		Message: "Stock reconciliation request rejected successfully",
	})
}

// convertToResponseDTO converts a stock reconciliation request to response DTO
func (h *StockReconciliationHandler) convertToResponseDTO(request *models.StockReconciliationRequest) models.StockReconciliationRequestResponseDTO {
	// Convert items
	items := make([]models.StockReconciliationItemResponseDTO, len(request.Items))
	for i, item := range request.Items {
		items[i] = models.StockReconciliationItemResponseDTO{
			ID:               item.ID,
			ItemCode:         item.ItemCode,
			ItemName:         item.ItemName,
			Warehouse:        item.Warehouse,
			CurrentQty:       item.CurrentQty,
			NewQty:           item.NewQty,
			DifferenceQty:    item.DifferenceQty,
			ValuationRate:    item.ValuationRate,
			AmountDifference: item.AmountDifference,
		}
	}

	// Convert company
	company := models.CompanyBasicDTO{
		ID:           request.Company.ID,
		Name:         request.Company.Name,
		Abbreviation: request.Company.Abbreviation,
	}

	return models.StockReconciliationRequestResponseDTO{
		ID:             request.ID,
		Name:           request.Name,
		PostingDate:    request.PostingDate,
		Status:         request.Status,
		CompanyID:      request.CompanyID,
		Company:        company,
		Items:          items,
		AdminNotes:     request.AdminNotes,
		ApprovedByName: request.ApprovedByName,
		ApprovedAt:     request.ApprovedAt,
		ERPNextDocName: request.ERPNextDocName,
		ERPNextStatus:  request.ERPNextStatus,
		CreatedAt:      request.CreatedAt,
		UpdatedAt:      request.UpdatedAt,
	}
}

// convertListToResponseDTO converts a list of requests to response DTOs
func (h *StockReconciliationHandler) convertListToResponseDTO(requests []models.StockReconciliationRequest) []models.StockReconciliationRequestResponseDTO {
	result := make([]models.StockReconciliationRequestResponseDTO, len(requests))
	for i, request := range requests {
		result[i] = h.convertToResponseDTO(&request)
	}
	return result
}
