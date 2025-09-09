package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BOMHandler handles BOM-related requests for manufacturing companies
type BOMHandler struct {
	erpNextService *services.ERPNextService
}

// NewBOMHandler creates a new BOM handler
func NewBOMHandler(erpNextService *services.ERPNextService) *BOMHandler {
	return &BOMHandler{
		erpNextService: erpNextService,
	}
}

// CreateBOM creates a new BOM in ERPNext
func (h *BOMHandler) CreateBOM(c *gin.Context) {
	var input struct {
		Item      string  `json:"item" binding:"required"`    // Finished product item code
		Company   string  `json:"company" binding:"required"` // Company name
		Quantity  float64 `json:"quantity"`                   // Default: 1
		IsActive  int     `json:"isActive"`                   // Default: 1
		IsDefault int     `json:"isDefault"`                  // Default: 1
		Items     []struct {
			ItemCode string  `json:"itemCode" binding:"required"` // Raw material item code
			Qty      float64 `json:"qty" binding:"required"`      // Quantity needed
			Rate     float64 `json:"rate"`                        // Rate per unit
			UOM      string  `json:"uom"`                         // Unit of measure
		} `json:"items" binding:"required"`
		WithOperations bool `json:"withOperations"` // Whether to include operations
		Operations     []struct {
			Operation     string  `json:"operation"`
			Workstation   string  `json:"workstation"`
			TimeInMins    float64 `json:"timeInMins"`
			OperatingCost float64 `json:"operatingCost"`
		} `json:"operations,omitempty"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Set defaults
	if input.Quantity == 0 {
		input.Quantity = 1
	}
	if input.IsActive == 0 {
		input.IsActive = 1
	}
	if input.IsDefault == 0 {
		input.IsDefault = 1
	}

	// Prepare BOM data for ERPNext
	bomData := map[string]interface{}{
		"doctype":    "BOM",
		"item":       input.Item,
		"company":    input.Company,
		"quantity":   input.Quantity,
		"is_active":  input.IsActive,
		"is_default": input.IsDefault,
	}

	// Add items (raw materials)
	var bomItems []map[string]interface{}
	for _, item := range input.Items {
		bomItem := map[string]interface{}{
			"item_code": item.ItemCode,
			"qty":       item.Qty,
		}
		if item.Rate > 0 {
			bomItem["rate"] = item.Rate
		}
		if item.UOM != "" {
			bomItem["uom"] = item.UOM
		}
		bomItems = append(bomItems, bomItem)
	}
	bomData["items"] = bomItems

	// Add operations if specified
	if input.WithOperations && len(input.Operations) > 0 {
		bomData["with_operations"] = 1
		var operations []map[string]interface{}
		for _, op := range input.Operations {
			operation := map[string]interface{}{
				"operation":    op.Operation,
				"workstation":  op.Workstation,
				"time_in_mins": op.TimeInMins,
			}
			if op.OperatingCost > 0 {
				operation["operating_cost"] = op.OperatingCost
			}
			operations = append(operations, operation)
		}
		bomData["operations"] = operations
	}

	// Create BOM in ERPNext
	bomName, err := h.erpNextService.CreateDocument("BOM", bomData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create BOM",
			err.Error(),
		))
		return
	}

	// Submit the BOM to make it active
	if err := h.erpNextService.SubmitDocument("BOM", bomName); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"BOM created but failed to submit",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"bomName": bomName,
			"item":    input.Item,
			"company": input.Company,
		},
		"BOM created and submitted successfully",
	))
}

// GetBOMsByCompany retrieves BOMs for a specific company
func (h *BOMHandler) GetBOMsByCompany(c *gin.Context) {
	companyName := c.Param("company_name")
	if companyName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid company name",
			"Company name is required",
		))
		return
	}

	// For now, return a placeholder response since we need to implement list functionality
	// In a full implementation, you would need to add GetDocumentList to ERPNextService
	boms := []map[string]interface{}{
		{
			"name":       "BOM-001",
			"item":       "FINISHED-PRODUCT-001",
			"company":    companyName,
			"quantity":   1,
			"total_cost": 0,
			"is_active":  1,
		},
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		boms,
		"BOMs retrieved successfully (placeholder implementation)",
	))
}

// GetBOMByName retrieves a specific BOM by name
func (h *BOMHandler) GetBOMByName(c *gin.Context) {
	bomName := c.Param("bom_name")
	if bomName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM name",
			"BOM name is required",
		))
		return
	}

	// Get BOM details from ERPNext
	bomData, err := h.erpNextService.GetDocument("BOM", bomName)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"BOM not found",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		bomData,
		"BOM retrieved successfully",
	))
}

// GetBOMsByItem retrieves BOMs for a specific item
func (h *BOMHandler) GetBOMsByItem(c *gin.Context) {
	itemCode := c.Param("item_code")
	if itemCode == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid item code",
			"Item code is required",
		))
		return
	}

	// For now, return a placeholder response since we need to implement list functionality
	// In a full implementation, you would need to add GetDocumentList to ERPNextService
	boms := []map[string]interface{}{
		{
			"name":       "BOM-001",
			"item":       itemCode,
			"quantity":   1,
			"total_cost": 0,
			"company":    "Default Company",
			"is_active":  1,
		},
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		boms,
		"BOMs for item retrieved successfully (placeholder implementation)",
	))
}

// UpdateBOMCost updates the cost of a BOM (triggers cost recalculation)
func (h *BOMHandler) UpdateBOMCost(c *gin.Context) {
	bomName := c.Param("bom_name")
	if bomName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM name",
			"BOM name is required",
		))
		return
	}

	// For now, return a success response since CallDocumentMethod is not available
	// In a full implementation, you would need to add CallDocumentMethod to ERPNextService
	// or implement cost update through other means

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"bomName": bomName,
		},
		"BOM cost update requested successfully (placeholder implementation)",
	))
}
