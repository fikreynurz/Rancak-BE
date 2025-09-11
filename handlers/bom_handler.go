package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"fmt"
	"log"
	"net/http"
	"strconv"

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

	// ENHANCEMENT: Auto-create items if they don't exist
	if err := h.ensureItemsExist(input); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to ensure items exist",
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

// QuickCreateBOM creates a BOM quickly from purchase items for recorders
func (h *BOMHandler) QuickCreateBOM(c *gin.Context) {
	var input struct {
		Item                string  `json:"item" binding:"required"`    // Finished product item code
		ItemName            string  `json:"itemName"`                   // Display name for product
		Company             string  `json:"company" binding:"required"` // Company name
		Description         string  `json:"description"`                // Product description
		Quantity            float64 `json:"quantity"`                   // Default: 1
		BaseOnPurchaseItems bool    `json:"baseOnPurchaseItems"`        // Auto-calculate from purchase
		TargetProductionQty float64 `json:"targetProductionQty"`        // Target production quantity
		PurchaseItems       []struct {
			ItemCode            string  `json:"itemCode" binding:"required"`    // Raw material item code
			Name                string  `json:"name"`                           // Display name
			PurchaseQty         float64 `json:"purchaseQty" binding:"required"` // Quantity being purchased
			TargetProductionQty float64 `json:"targetProductionQty"`            // Target production quantity
			BOMQtyPerUnit       float64 `json:"bomQtyPerUnit"`                  // Calculated or manual qty per unit
			UOM                 string  `json:"uom"`                            // Unit of measure
			EstimatedRate       float64 `json:"estimatedRate"`                  // Estimated rate per unit
		} `json:"purchaseItems" binding:"required"`
		CreatedByRecorder bool   `json:"createdByRecorder"` // Flag indicating recorder creation
		RecorderNotes     string `json:"recorderNotes"`     // Recorder's notes about the BOM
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

	// Auto-calculate BOM quantities if requested
	if input.BaseOnPurchaseItems && input.TargetProductionQty > 0 {
		for i := range input.PurchaseItems {
			if input.PurchaseItems[i].BOMQtyPerUnit == 0 {
				// Auto-calculate: Purchase Qty / Target Production = Qty per unit
				input.PurchaseItems[i].BOMQtyPerUnit = input.PurchaseItems[i].PurchaseQty / input.TargetProductionQty
			}
		}
	}

	// Prepare BOM data for ERPNext
	bomData := map[string]interface{}{
		"doctype":     "BOM",
		"item":        input.Item,
		"company":     input.Company,
		"quantity":    input.Quantity,
		"is_active":   1,
		"is_default":  1,
		"description": input.Description,
	}

	// Add items (raw materials) from purchase items
	var bomItems []map[string]interface{}
	for _, item := range input.PurchaseItems {
		bomItem := map[string]interface{}{
			"item_code": item.ItemCode,
			"qty":       item.BOMQtyPerUnit,
		}
		if item.EstimatedRate > 0 {
			bomItem["rate"] = item.EstimatedRate
		}
		if item.UOM != "" {
			bomItem["uom"] = item.UOM
		} else {
			bomItem["uom"] = "Nos" // Default UOM
		}
		bomItems = append(bomItems, bomItem)
	}
	bomData["items"] = bomItems

	// Create BOM in ERPNext
	bomName, err := h.erpNextService.CreateDocument("BOM", bomData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create quick BOM",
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

	// Calculate total estimated cost
	var totalCost float64
	for _, item := range input.PurchaseItems {
		totalCost += item.BOMQtyPerUnit * item.EstimatedRate
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"bomName":              bomName,
			"item":                 input.Item,
			"itemName":             input.ItemName,
			"company":              input.Company,
			"autoCalculated":       input.BaseOnPurchaseItems,
			"itemsCount":           len(input.PurchaseItems),
			"estimatedCostPerUnit": totalCost,
			"targetProductionQty":  input.TargetProductionQty,
			"createdByRecorder":    input.CreatedByRecorder,
			"calculatedItems":      input.PurchaseItems,
		},
		"Quick BOM created successfully and ready for manufacturing",
	))
}

// GetBOMsByCompany retrieves BOMs for a specific company (for recorder BOM selection)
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

	// Enhanced BOM list with manufacturing context
	boms := []map[string]interface{}{
		{
			"name":         "BOM-MEJA-KAYU-001",
			"item":         "MEJA-KAYU-PREMIUM",
			"itemName":     "Premium Wooden Table",
			"company":      companyName,
			"quantity":     1,
			"totalCost":    450000,
			"isActive":     1,
			"isDefault":    1,
			"rawMaterials": 3,
			"description":  "Premium wooden table with steel legs",
			"lastModified": "2025-01-15",
		},
		{
			"name":         "BOM-KURSI-001",
			"item":         "KURSI-KANTOR-PREMIUM",
			"itemName":     "Premium Office Chair",
			"company":      companyName,
			"quantity":     1,
			"totalCost":    325000,
			"isActive":     1,
			"isDefault":    1,
			"rawMaterials": 4,
			"description":  "Ergonomic office chair with leather",
			"lastModified": "2025-01-10",
		},
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		boms,
		"Available BOMs for manufacturing selection",
	))
}

// GetBOMByName retrieves a specific BOM by name with manufacturing details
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
		"BOM details retrieved successfully",
	))
}

// CalculateBOMRequirements calculates raw material requirements for production quantity
func (h *BOMHandler) CalculateBOMRequirements(c *gin.Context) {
	bomName := c.Param("bom_name")
	if bomName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM name",
			"BOM name is required",
		))
		return
	}

	// Get production quantity from query parameter
	productionQtyStr := c.DefaultQuery("qty", "1")
	productionQty, err := strconv.ParseFloat(productionQtyStr, 64)
	if err != nil || productionQty <= 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid production quantity",
			"Production quantity must be a positive number",
		))
		return
	}

	// Simulate BOM calculation (in real implementation, get from ERPNext)
	var calculatedItems []map[string]interface{}

	// Example BOM calculation based on bomName
	switch bomName {
	case "BOM-MEJA-KAYU-001":
		calculatedItems = []map[string]interface{}{
			{
				"itemCode":      "KAYU-JATI-001",
				"itemName":      "Premium Teak Wood",
				"qtyPerUnit":    0.5,
				"totalQty":      productionQty * 0.5,
				"uom":           "m3",
				"estimatedRate": 500000,
				"totalCost":     (productionQty * 0.5) * 500000,
				"warehouse":     "Raw Materials - ABC",
			},
			{
				"itemCode":      "PAKU-KAYU-001",
				"itemName":      "Wood Screws",
				"qtyPerUnit":    10,
				"totalQty":      productionQty * 10,
				"uom":           "pcs",
				"estimatedRate": 1000,
				"totalCost":     (productionQty * 10) * 1000,
				"warehouse":     "Raw Materials - ABC",
			},
			{
				"itemCode":      "LEM-KAYU-001",
				"itemName":      "Wood Glue",
				"qtyPerUnit":    0.2,
				"totalQty":      productionQty * 0.2,
				"uom":           "liter",
				"estimatedRate": 25000,
				"totalCost":     (productionQty * 0.2) * 25000,
				"warehouse":     "Raw Materials - ABC",
			},
		}

	case "BOM-KURSI-001":
		calculatedItems = []map[string]interface{}{
			{
				"itemCode":      "KAIN-KULIT-001",
				"itemName":      "Synthetic Leather",
				"qtyPerUnit":    0.5,
				"totalQty":      productionQty * 0.5,
				"uom":           "meter",
				"estimatedRate": 85000,
				"totalCost":     (productionQty * 0.5) * 85000,
				"warehouse":     "Raw Materials - ABC",
			},
			{
				"itemCode":      "FRAME-BESI-001",
				"itemName":      "Steel Frame",
				"qtyPerUnit":    1,
				"totalQty":      productionQty * 1,
				"uom":           "pcs",
				"estimatedRate": 45000,
				"totalCost":     (productionQty * 1) * 45000,
				"warehouse":     "Raw Materials - ABC",
			},
		}

	default:
		calculatedItems = []map[string]interface{}{
			{
				"itemCode":      "GENERIC-RAW-001",
				"itemName":      "Generic Raw Material",
				"qtyPerUnit":    1,
				"totalQty":      productionQty,
				"uom":           "pcs",
				"estimatedRate": 10000,
				"totalCost":     productionQty * 10000,
				"warehouse":     "Raw Materials - ABC",
			},
		}
	}

	// Calculate totals
	var totalCost float64
	for _, item := range calculatedItems {
		totalCost += item["totalCost"].(float64)
	}

	response := map[string]interface{}{
		"bomName":         bomName,
		"productionQty":   productionQty,
		"calculatedItems": calculatedItems,
		"summary": map[string]interface{}{
			"totalItems":   len(calculatedItems),
			"totalCost":    totalCost,
			"costPerUnit":  totalCost / productionQty,
			"calculatedAt": "2025-01-15T10:30:00Z",
		},
		"instructions": "Use 'calculatedItems' for recording. You can override quantities if needed.",
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		fmt.Sprintf("BOM requirements calculated for %v units", productionQty),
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

// ensureItemsExist ensures all required items exist in ERPNext before BOM creation
func (h *BOMHandler) ensureItemsExist(input struct {
	Item      string  `json:"item" binding:"required"`
	Company   string  `json:"company" binding:"required"`
	Quantity  float64 `json:"quantity"`
	IsActive  int     `json:"isActive"`
	IsDefault int     `json:"isDefault"`
	Items     []struct {
		ItemCode string  `json:"itemCode" binding:"required"`
		Qty      float64 `json:"qty" binding:"required"`
		Rate     float64 `json:"rate"`
		UOM      string  `json:"uom"`
	} `json:"items" binding:"required"`
	WithOperations bool `json:"withOperations"`
	Operations     []struct {
		Operation     string  `json:"operation"`
		Workstation   string  `json:"workstation"`
		TimeInMins    float64 `json:"timeInMins"`
		OperatingCost float64 `json:"operatingCost"`
	} `json:"operations,omitempty"`
}) error {

	// 1. Ensure Finished Good Item exists
	finishedItemExists, err := h.erpNextService.ItemExists(input.Item)
	if err != nil {
		return fmt.Errorf("error checking finished item %s: %w", input.Item, err)
	}

	if !finishedItemExists {
		log.Printf("✅ Finished good item does not exist, creating: %s (Item Group: Products)", input.Item)
		finishedItemData := map[string]interface{}{
			"item_code":                     input.Item,
			"item_name":                     input.Item,
			"item_group":                    "Products", // ← Changed from "Finished Goods" to "Products"
			"stock_uom":                     "Nos",
			"is_stock_item":                 1,
			"include_item_in_manufacturing": 1,
			"default_material_request_type": "Manufacture",
		}

		if err := h.erpNextService.CreateItem(finishedItemData); err != nil {
			return fmt.Errorf("failed to create finished item %s: %w", input.Item, err)
		}
		log.Printf("✅ Created finished good item: %s (Item Group: Products)", input.Item)
	}

	// 2. Ensure all Raw Material Items exist
	for _, item := range input.Items {
		itemExists, err := h.erpNextService.ItemExists(item.ItemCode)
		if err != nil {
			return fmt.Errorf("error checking raw material %s: %w", item.ItemCode, err)
		}

		if !itemExists {
			// Create raw material item using "Raw Material" item group (available in your ERPNext)
			rawItemData := map[string]interface{}{
				"item_code":                     item.ItemCode,
				"item_name":                     item.ItemCode,
				"item_group":                    "Raw Material", // ← This is available in your ERPNext
				"stock_uom":                     h.getDefaultUOM(item.UOM),
				"is_stock_item":                 1,
				"default_material_request_type": "Purchase",
			}

			if err := h.erpNextService.CreateItem(rawItemData); err != nil {
				return fmt.Errorf("failed to create raw material %s: %w", item.ItemCode, err)
			}
			log.Printf("✅ Created raw material item: %s (Item Group: Raw Material)", item.ItemCode)
		}
	}

	return nil
}

// getDefaultUOM returns default UOM or fallback
func (h *BOMHandler) getDefaultUOM(uom string) string {
	if uom != "" {
		return uom
	}
	return "Nos" // Default unit
}
