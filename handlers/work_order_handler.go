package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// WorkOrderHandler handles work order operations with ERPNext only
type WorkOrderHandler struct {
	workOrderService *services.WorkOrderService
}

// NewWorkOrderHandler creates a new work order handler
func NewWorkOrderHandler(workOrderService *services.WorkOrderService) *WorkOrderHandler {
	return &WorkOrderHandler{
		workOrderService: workOrderService,
	}
}

// CreateWorkOrder godoc
// @Summary Create a new work order
// @Description Creates a work order in ERPNext system
// @Tags Work Order
// @Accept json
// @Produce json
// @Param request body models.CreateWorkOrderRequest true "Work Order creation request"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/work-orders [post]
func (h *WorkOrderHandler) CreateWorkOrder(c *gin.Context) {
	// Get user info from context
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "GTIP ID not found in context"})
		return
	}

	// Get auth token from header
	authHeader := c.GetHeader("Authorization")
	var authToken string
	if strings.HasPrefix(authHeader, "Bearer ") {
		authToken = strings.TrimPrefix(authHeader, "Bearer ")
	}

	var req models.CreateWorkOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Create work order in ERPNext
	workOrder, err := h.workOrderService.CreateWorkOrderFromERPNext(req, gtipID.(string), authToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create work order",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Work order created successfully in ERPNext",
		"data":    workOrder,
	})
}

// GetAllWorkOrders godoc
// @Summary Get all work orders from ERPNext
// @Description Retrieves all work orders from ERPNext system
// @Tags Work Order
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/work-orders [get]
func (h *WorkOrderHandler) GetAllWorkOrders(c *gin.Context) {
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "GTIP ID not found in context"})
		return
	}

	// Get work orders from ERPNext
	workOrders, err := h.workOrderService.GetAllWorkOrdersFromERPNext(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to retrieve work orders from ERPNext",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": workOrders,
	})
}

// GetWorkOrdersByCompany godoc
// @Summary Get work orders by company from ERPNext
// @Description Retrieves work orders filtered by company from ERPNext system using filters=[["Work Order","company","=","company_name"]]
// @Tags Work Order
// @Accept json
// @Produce json
// @Param company path string true "Company name"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/work-orders/company/{company} [get]
func (h *WorkOrderHandler) GetWorkOrdersByCompany(c *gin.Context) {
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "GTIP ID not found in context"})
		return
	}

	company := c.Param("company")
	if company == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Company parameter is required"})
		return
	}

	// Get work orders from ERPNext filtered by company
	workOrders, err := h.workOrderService.GetWorkOrdersByCompany(company, gtipID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to retrieve work orders from ERPNext for company",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":    workOrders,
		"company": company,
		"count":   len(workOrders),
	})
}
