package handlers

import (
	"context"
	"finance-manager/models"
	"finance-manager/services"
	"finance-manager/utils"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// BOMHandler handles BOM-related requests for manufacturing companies
type BOMHandler struct {
	erpNextService     *services.ERPNextService
	transactionService *services.TransactionService
	bomService         *services.BOMService
}

// NewBOMHandler creates a new BOM handler
func NewBOMHandler(erpNextService *services.ERPNextService, transactionService *services.TransactionService, bomService *services.BOMService) *BOMHandler {
	return &BOMHandler{
		erpNextService:     erpNextService,
		transactionService: transactionService,
		bomService:         bomService,
	}
}

// CreateBOM creates a new BOM in ERPNext (supports both legacy and new format)
func (h *BOMHandler) CreateBOM(c *gin.Context) {
	var input struct {
		// Legacy format fields
		Item          string `json:"item"`           // Finished product item code (legacy)
		Company       string `json:"company"`        // Company name (legacy)
		CustomCompany string `json:"custom_company"` // Company name from custom field

		// New format fields
		FinishedGoodItem     string `json:"finishedGoodItem"`     // Finished product item code (new)
		FinishedGoodItemName string `json:"finishedGoodItemName"` // Display name
		CompanyID            uint   `json:"companyId"`            // Company ID (new)

		// Common fields
		Quantity    float64 `json:"quantity"`    // Default: 1
		UOM         string  `json:"uom"`         // Unit of measure
		Description string  `json:"description"` // BOM description
		Notes       string  `json:"notes"`       // Additional notes

		// Boolean fields (supports both int and bool formats)
		IsActive  interface{} `json:"isActive"`  // Can be int or bool
		IsDefault interface{} `json:"isDefault"` // Can be int or bool

		Items []struct {
			ItemCode    string  `json:"itemCode" binding:"required"` // Raw material item code
			ItemName    string  `json:"itemName"`                    // Item display name
			Qty         float64 `json:"qty"`                         // Quantity needed (legacy)
			Quantity    float64 `json:"quantity"`                    // Quantity needed (new)
			Rate        float64 `json:"rate,omitempty"`              // Rate per unit (optional)
			UOM         string  `json:"uom"`                         // Unit of measure
			Description string  `json:"description"`                 // Item description
		} `json:"items" binding:"required"`

		WithOperations bool `json:"withOperations"` // Whether to include operations
		Operations     []struct {
			Operation     string  `json:"operation"`
			Workstation   string  `json:"workstation"`
			TimeInMins    float64 `json:"timeInMins"`
			OperatingCost float64 `json:"operatingCost"`
		} `json:"operations,omitempty"`

		CreatedBy uint `json:"createdBy"` // User who created the BOM
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Normalize input: support both legacy and new formats
	var finalItem, finalCompany string
	var finalCompanyID uint

	// Determine finished good item (legacy 'item' or new 'finishedGoodItem')
	if input.FinishedGoodItem != "" {
		finalItem = input.FinishedGoodItem
	} else if input.Item != "" {
		finalItem = input.Item
	} else {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Missing required field",
			"Either 'item' or 'finishedGoodItem' is required",
		))
		return
	}

	// Determine company information
	var company *models.Company
	var err error

	if input.CustomCompany != "" {
		// Prioritize custom_company field
		company, err = h.transactionService.GetCompanyByName(input.CustomCompany)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Company not found",
				fmt.Sprintf("Company with name '%s' not found", input.CustomCompany),
			))
			return
		}
		finalCompanyID = company.ID
		finalCompany = company.Name
	} else if input.CompanyID != 0 {
		// Fallback to companyId
		finalCompanyID = input.CompanyID
		company, err = h.transactionService.GetCompanyByID(finalCompanyID)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Company not found",
				fmt.Sprintf("Company with ID %d not found", finalCompanyID),
			))
			return
		}
		finalCompany = company.Name
	} else if input.Company != "" {
		// Fallback to legacy company name
		finalCompany = input.Company
		// Attempt to find company by name to get the ID
		company, err = h.transactionService.GetCompanyByName(input.Company)
		if err == nil {
			finalCompanyID = company.ID
		}
	} else {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Missing Company Information",
			"Either 'companyId' or 'custom_company' is required",
		))
		return
	}

	// Convert boolean fields (support both int and bool)
	var isActive, isDefault int

	// Handle IsActive
	switch v := input.IsActive.(type) {
	case int:
		isActive = v
	case float64: // JSON numbers are float64
		isActive = int(v)
	case bool:
		if v {
			isActive = 1
		} else {
			isActive = 0
		}
	default:
		isActive = 1 // Default to active
	}

	// Handle IsDefault
	switch v := input.IsDefault.(type) {
	case int:
		isDefault = v
	case float64: // JSON numbers are float64
		isDefault = int(v)
	case bool:
		if v {
			isDefault = 1
		} else {
			isDefault = 0
		}
	default:
		isDefault = 1 // Default to default
	}

	// Normalize item quantities (support both 'qty' and 'quantity')
	for i := range input.Items {
		if input.Items[i].Quantity > 0 {
			input.Items[i].Qty = input.Items[i].Quantity
		} else if input.Items[i].Qty <= 0 {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid quantity",
				fmt.Sprintf("Item %s must have a positive quantity", input.Items[i].ItemCode),
			))
			return
		}
	}

	// Create compatible input for ensureItemsExist function
	compatibleInput := struct {
		Item      string  `json:"item" binding:"required"`
		Company   string  `json:"company" binding:"required"`
		Quantity  float64 `json:"quantity"`
		IsActive  int     `json:"isActive"`
		IsDefault int     `json:"isDefault"`
		Items     []struct {
			ItemCode string  `json:"itemCode" binding:"required"`
			Qty      float64 `json:"qty" binding:"required"`
			Rate     float64 `json:"rate,omitempty"`
			UOM      string  `json:"uom"`
		} `json:"items" binding:"required"`
		WithOperations bool `json:"withOperations"`
		Operations     []struct {
			Operation     string  `json:"operation"`
			Workstation   string  `json:"workstation"`
			TimeInMins    float64 `json:"timeInMins"`
			OperatingCost float64 `json:"operatingCost"`
		} `json:"operations,omitempty"`
	}{
		Item:           finalItem,
		Company:        finalCompany,
		Quantity:       input.Quantity,
		IsActive:       isActive,
		IsDefault:      isDefault,
		WithOperations: input.WithOperations,
		Operations:     input.Operations,
	}

	// Convert items to compatible format
	compatibleInput.Items = make([]struct {
		ItemCode string  `json:"itemCode" binding:"required"`
		Qty      float64 `json:"qty" binding:"required"`
		Rate     float64 `json:"rate,omitempty"`
		UOM      string  `json:"uom"`
	}, len(input.Items))

	for i, item := range input.Items {
		compatibleInput.Items[i] = struct {
			ItemCode string  `json:"itemCode" binding:"required"`
			Qty      float64 `json:"qty" binding:"required"`
			Rate     float64 `json:"rate,omitempty"`
			UOM      string  `json:"uom"`
		}{
			ItemCode: item.ItemCode,
			Qty:      item.Qty,
			Rate:     item.Rate,
			UOM:      item.UOM,
		}
	}

	// ENHANCEMENT: Auto-create items if they don't exist
	if err := h.ensureItemsExist(compatibleInput); err != nil {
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

	// Generate custom BOM name
	// Format: BOM-$finishedGoodItemName-XXXX
	// Sanitize finishedGoodItemName to be URL-friendly
	sanitizedItemName := strings.ReplaceAll(input.FinishedGoodItemName, " ", "-")
	sanitizedItemName = strings.ReplaceAll(sanitizedItemName, "/", "-")   // Replace forward slashes
	sanitizedItemName = strings.ReplaceAll(sanitizedItemName, "\\", "-")  // Replace backslashes
	sanitizedItemName = strings.ReplaceAll(sanitizedItemName, "&", "and") // Replace ampersand
	randomSuffix := utils.GenerateRandomString(4)
	customBomName := fmt.Sprintf("BOM-%s-%s", sanitizedItemName, randomSuffix)

	// Prepare BOM data for ERPNext
	bomData := map[string]interface{}{
		"doctype":    "BOM",
		"name":       customBomName,
		"item":       finalItem,
		"company":    finalCompany,
		"quantity":   input.Quantity,
		"is_active":  isActive,
		"is_default": isDefault,
	}

	// Add description if provided
	if input.Description != "" {
		bomData["description"] = input.Description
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
			"bomName":          bomName,
			"item":             finalItem,
			"finishedGoodItem": finalItem,
			"company":          finalCompany,
			"companyId":        finalCompanyID,
			"description":      input.Description,
			"notes":            input.Notes,
			"isActive":         isActive,
			"isDefault":        isDefault,
			"quantity":         input.Quantity,
			"uom":              input.UOM,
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

	// Log input data for debugging
	log.Printf("📥 QuickCreateBOM input received:")
	log.Printf("   - Item: %s (%s)", input.Item, input.ItemName)
	log.Printf("   - Company: %s", input.Company)
	log.Printf("   - BaseOnPurchaseItems: %t", input.BaseOnPurchaseItems)
	log.Printf("   - TargetProductionQty: %.2f", input.TargetProductionQty)
	log.Printf("   - PurchaseItems count: %d", len(input.PurchaseItems))
	for i, item := range input.PurchaseItems {
		log.Printf("     %d. %s (%s): Purchase=%.2f, BOM=%.4f, Rate=%.2f, UOM='%s'",
			i+1, item.ItemCode, item.Name, item.PurchaseQty, item.BOMQtyPerUnit, item.EstimatedRate, item.UOM)
		if item.UOM == "" {
			log.Printf("     ⚠️ WARNING: Item %s has empty UOM!", item.ItemCode)
		}
		if item.EstimatedRate == 0 {
			log.Printf("     ⚠️ WARNING: Item %s has zero EstimatedRate!", item.ItemCode)
		}
	}

	// Set defaults
	if input.Quantity == 0 {
		input.Quantity = 1
	}

	// Validate and clean up PurchaseItems
	log.Printf("🔍 Validating and cleaning up %d purchase items...", len(input.PurchaseItems))
	validItemCount := 0
	for i, item := range input.PurchaseItems {
		if item.ItemCode == "" {
			log.Printf("❌ Item %d has empty ItemCode, skipping", i+1)
			continue
		}
		if item.PurchaseQty <= 0 {
			log.Printf("❌ Item %s has invalid PurchaseQty: %.2f, skipping", item.ItemCode, item.PurchaseQty)
			continue
		}

		// Fix UOM if empty
		if item.UOM == "" {
			log.Printf("🔧 Item %s has empty UOM, will use default 'Nos'", item.ItemCode)
		}

		validItemCount++
		log.Printf("✅ Item %d (%s) is valid", i+1, item.ItemCode)
	}

	if validItemCount == 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"No valid purchase items",
			"All purchase items have invalid data (empty ItemCode or invalid quantity)",
		))
		return
	}

	log.Printf("✅ Found %d valid items out of %d total items", validItemCount, len(input.PurchaseItems))

	// Auto-calculate BOM quantities if requested
	if input.BaseOnPurchaseItems && input.TargetProductionQty > 0 {
		log.Printf("🧮 Auto-calculating BOM quantities for target production: %.2f", input.TargetProductionQty)
		for i := range input.PurchaseItems {
			if input.PurchaseItems[i].BOMQtyPerUnit == 0 {
				// Auto-calculate: Purchase Qty / Target Production = Qty per unit
				calculated := input.PurchaseItems[i].PurchaseQty / input.TargetProductionQty
				input.PurchaseItems[i].BOMQtyPerUnit = calculated
				log.Printf("📦 Item %s: Purchase Qty %.2f / Target %.2f = BOM Qty %.4f %s",
					input.PurchaseItems[i].ItemCode,
					input.PurchaseItems[i].PurchaseQty,
					input.TargetProductionQty,
					calculated,
					input.PurchaseItems[i].UOM)
			}
		}
	} else {
		// If not auto-calculating, use PurchaseQty directly as BOM quantity
		log.Printf("📦 Using direct quantities (no auto-calculation)")
		for i := range input.PurchaseItems {
			if input.PurchaseItems[i].BOMQtyPerUnit == 0 {
				input.PurchaseItems[i].BOMQtyPerUnit = input.PurchaseItems[i].PurchaseQty
				log.Printf("📦 Item %s: Using direct qty %.2f %s",
					input.PurchaseItems[i].ItemCode,
					input.PurchaseItems[i].BOMQtyPerUnit,
					input.PurchaseItems[i].UOM)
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
		// Use BOMQtyPerUnit if calculated, otherwise use PurchaseQty directly
		qty := item.BOMQtyPerUnit
		if qty == 0 {
			qty = item.PurchaseQty
		}

		bomItem := map[string]interface{}{
			"item_code": item.ItemCode,
			"qty":       qty,
		}

		// Set rate if provided
		if item.EstimatedRate > 0 {
			bomItem["rate"] = item.EstimatedRate
			bomItem["base_rate"] = item.EstimatedRate
		} else {
			log.Printf("⚠️ Item %s has zero rate, using default 0", item.ItemCode)
			bomItem["rate"] = 0
			bomItem["base_rate"] = 0
		}

		// Set UOM - use the one from input, fallback to "Nos"
		finalUOM := "Nos" // Default fallback
		if item.UOM != "" {
			finalUOM = item.UOM
		} else {
			log.Printf("⚠️ Item %s has empty UOM, using fallback: %s", item.ItemCode, finalUOM)
		}

		bomItem["uom"] = finalUOM
		bomItem["stock_uom"] = finalUOM

		log.Printf("🔧 Item %s: Final UOM='%s', Rate=%.2f", item.ItemCode, finalUOM, item.EstimatedRate)

		// Add description if name is provided
		if item.Name != "" {
			bomItem["description"] = item.Name
		}

		bomItems = append(bomItems, bomItem)
	}
	bomData["items"] = bomItems

	// Log the final BOM data being sent to ERPNext
	log.Printf("🏭 Final BOM data being sent to ERPNext:")
	log.Printf("   - Item: %s", input.Item)
	log.Printf("   - Company: %s", input.Company)
	log.Printf("   - Quantity: %.2f", input.Quantity)
	log.Printf("   - Items count: %d", len(bomItems))
	for i, item := range bomItems {
		log.Printf("   - Item %d: %s | Qty: %v | UOM: %v | Rate: %v",
			i+1, item["item_code"], item["qty"], item["uom"], item["rate"])
	}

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

	log.Printf("✅ BOM created and submitted: %s", bomName)

	// Trigger automatic manufacturing workflow if company supports manufacturing
	// and target production quantity is specified
	if input.TargetProductionQty > 0 && h.transactionService != nil {
		log.Printf("🏭 Triggering automatic manufacturing workflow for BOM: %s", bomName)

		// Trigger the manufacturing workflow in a goroutine
		go func() {
			log.Printf("🔄 Starting manufacturing workflow for BOM: %s", bomName)
			log.Printf("🔄 Production target: %.2f units of %s", input.TargetProductionQty, input.Item)

			// TODO: Implement actual manufacturing workflow integration
			// This would involve:
			// 1. Creating Work Order from BOM
			// 2. Creating Material Transfer entries
			// 3. Creating Manufacturing entries
			// 4. Updating stock levels

			log.Printf("⚠️ Manufacturing workflow integration - to be implemented")
		}()
	}

	// Calculate total estimated cost
	var totalCost float64
	for _, item := range input.PurchaseItems {
		itemCost := item.BOMQtyPerUnit * item.EstimatedRate
		totalCost += itemCost
		log.Printf("💰 Item %s: %.4f × %.2f = %.2f",
			item.ItemCode, item.BOMQtyPerUnit, item.EstimatedRate, itemCost)
	}
	log.Printf("💰 Total estimated cost: %.2f", totalCost)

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
			"bomDataSent": map[string]interface{}{
				"itemsDetail": bomItems,
				"quantity":    input.Quantity,
			},
		},
		"Quick BOM created successfully and ready for manufacturing",
	))
}

// CreateBOMWithDatabase creates BOM in local database and syncs to ERPNext
func (h *BOMHandler) CreateBOMWithDatabase(c *gin.Context) {
	var request services.BOMCreateRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Get user ID from context (assuming it's set by auth middleware)
	userID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"User ID not found in context",
		))
		return
	}

	// Set created by user
	request.CreatedBy = userID.(uint)

	// Create BOM using BOM service
	bomResponse, err := h.bomService.CreateBOM(context.Background(), &request)
	if err != nil {
		log.Printf("Error creating BOM: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create BOM",
			err.Error(),
		))
		return
	}

	// If BOM was created successfully and synced to ERPNext, trigger manufacturing workflow
	if bomResponse.BOM.ERPNextSynced {
		if err := h.triggerManufacturingWorkflow(bomResponse.BOM); err != nil {
			log.Printf("Manufacturing workflow trigger failed for BOM %s: %v", bomResponse.BOM.BOMRef, err)
			// Don't fail the request, just log the error
		}
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse(bomResponse, "BOM created successfully"))
}

// GetBOM retrieves BOM directly from ERPNext by document name (e.g., BOM-ITEM-PP-0632-001)
func (h *BOMHandler) GetBOM(c *gin.Context) {
	bomDocName := c.Param("id") // Using "id" param but it's actually document name now

	// Validate document name format
	if bomDocName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM document name",
			"BOM document name is required",
		))
		return
	}

	// Get BOM directly from ERPNext using document name
	bomData, err := h.erpNextService.GetDocument("BOM", bomDocName)
	if err != nil {
		if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"BOM not found",
				fmt.Sprintf("BOM with document name '%s' does not exist in ERPNext", bomDocName),
			))
			return
		}
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get BOM from ERPNext",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(bomData, "BOM retrieved successfully from ERPNext"))
}

// GetBOMsByCompany retrieves all BOMs for a company (handles both legacy and new routes)
func (h *BOMHandler) GetBOMsByCompany(c *gin.Context) {
	// Try to get companyId first (new route: /company/id/:companyId)
	companyIDStr := c.Param("companyId")
	var companyID uint

	if companyIDStr != "" {
		// New database route - companyId parameter
		companyIDParsed, parseErr := strconv.ParseUint(companyIDStr, 10, 32)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid company ID",
				"Company ID must be a number",
			))
			return
		}
		companyID = uint(companyIDParsed)

		// Check for activeOnly query parameter
		activeOnly := c.Query("activeOnly") == "true"

		boms, err := h.bomService.GetBOMsByCompany(context.Background(), companyID, activeOnly)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
				http.StatusInternalServerError,
				"Failed to get BOMs",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusOK, models.NewSuccessResponse(boms, "BOMs retrieved successfully"))
		return
	}

	// Legacy route - companyName parameter (/company/:companyName)
	companyName := c.Param("companyName")
	if companyName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Missing parameters",
			"Either companyId or companyName parameter is required",
		))
		return
	}

	// Get BOMs from ERPNext by company name
	boms, err := h.erpNextService.GetBOMsByCompanyName(companyName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get BOMs from ERPNext",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(boms, fmt.Sprintf("BOMs retrieved successfully for company: %s", companyName)))
}

// GetBOMByFinishedGood retrieves BOM for a specific finished good item
func (h *BOMHandler) GetBOMByFinishedGood(c *gin.Context) {
	finishedGoodItem := c.Query("item")
	companyIDStr := c.Query("companyId")

	if finishedGoodItem == "" || companyIDStr == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Missing parameters",
			"Both 'item' and 'companyId' query parameters are required",
		))
		return
	}

	companyID, err := strconv.ParseUint(companyIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid company ID",
			"Company ID must be a number",
		))
		return
	}

	bomResponse, err := h.bomService.GetBOMByFinishedGood(context.Background(), finishedGoodItem, uint(companyID))
	if err != nil {
		if err.Error() == "BOM not found for finished good item" {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"BOM not found",
				"No BOM found for the specified finished good item",
			))
			return
		}
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get BOM",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(bomResponse, "BOM retrieved successfully"))
}

// UpdateBOM updates an existing BOM
func (h *BOMHandler) UpdateBOM(c *gin.Context) {
	bomIDStr := c.Param("id")
	bomID, err := strconv.ParseUint(bomIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM ID",
			"BOM ID must be a number",
		))
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Get user ID from context
	userID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"User ID not found in context",
		))
		return
	}

	bomResponse, err := h.bomService.UpdateBOM(context.Background(), uint(bomID), updates, userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to update BOM",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(bomResponse, "BOM updated successfully"))
}

// DeleteBOM deletes a BOM by ERPNext document name (e.g., BOM-ITEM-RDS-2685-004)
func (h *BOMHandler) DeleteBOM(c *gin.Context) {
	bomDocName := c.Param("id") // Using "id" param but it's actually document name now

	// Validate document name format (should start with "BOM-")
	if bomDocName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM document name",
			"BOM document name is required",
		))
		return
	}

	// Get user ID from context
	userID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"User ID not found in context",
		))
		return
	}

	// Convert userID to uint - check actual type first
	var userIDUint uint
	switch v := userID.(type) {
	case uint:
		userIDUint = v
	case string:
		userIDParsed, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid user ID",
				fmt.Sprintf("User ID must be a valid number. Got string: '%s', error: %v", v, err),
			))
			return
		}
		userIDUint = uint(userIDParsed)
	default:
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid user ID type",
			fmt.Sprintf("User ID has unexpected type: %T, value: %v", v, v),
		))
		return
	}

	err := h.bomService.DeleteBOMByDocName(context.Background(), bomDocName, userIDUint)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete BOM",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]string{
			"message":   "BOM deleted successfully",
			"docName":   bomDocName,
			"deletedBy": fmt.Sprintf("UserID: %v", userID),
		},
		"BOM deleted successfully",
	))
}

// ValidateBOMForManufacturing validates if BOM is ready for manufacturing
func (h *BOMHandler) ValidateBOMForManufacturing(c *gin.Context) {
	bomIDStr := c.Param("id")
	bomID, err := strconv.ParseUint(bomIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid BOM ID",
			"BOM ID must be a number",
		))
		return
	}

	err = h.bomService.ValidateBOMForManufacturing(context.Background(), uint(bomID))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"BOM validation failed",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(map[string]string{"status": "valid"}, "BOM is valid for manufacturing"))
}

// triggerManufacturingWorkflow triggers the manufacturing workflow for a BOM
func (h *BOMHandler) triggerManufacturingWorkflow(bom *models.BOM) error {
	if h.transactionService == nil {
		return fmt.Errorf("transaction service not available")
	}

	// Create a mock transaction for workflow trigger
	// In a real scenario, this would be associated with an actual sales order or production request
	mockTransaction := &models.Transaction{
		CompanyID: &bom.CompanyID,
		Type:      "Manufacturing",
	}

	// For now, we'll just log that the workflow should be triggered
	// The actual implementation would depend on the existing manufacturing workflow
	log.Printf("Manufacturing workflow triggered for BOM %s (Item: %s, Quantity: %f)",
		bom.BOMRef, bom.FinishedGoodItem, bom.Quantity)

	// TODO: Integrate with existing manufacturing workflow
	// This would call something like:
	// return h.transactionService.processManufacturingWorkflow(context.Background(), mockTransaction, bomData)

	_ = mockTransaction // Prevent unused variable error
	return nil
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
		Rate     float64 `json:"rate,omitempty"`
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
		log.Printf("✅ Finished good item does not exist, creating: %s (Item Group: Finished Goods)", input.Item)
		finishedItemData := map[string]interface{}{
			"item_code":                     input.Item,
			"item_name":                     input.Item,
			"item_group":                    "Finished Goods", // ← Using the Finished Goods item group created in ERPNext
			"stock_uom":                     "Nos",
			"is_stock_item":                 1,
			"include_item_in_manufacturing": 1,
			"default_material_request_type": "Manufacture",
		}

		if err := h.erpNextService.CreateItem(finishedItemData); err != nil {
			return fmt.Errorf("failed to create finished item %s: %w", input.Item, err)
		}
		log.Printf("✅ Created finished good item: %s (Item Group: Finished Goods)", input.Item)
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

// GetAllBOMs retrieves all BOMs from ERPNext
func (h *BOMHandler) GetAllBOMs(c *gin.Context) {
	// Get all BOMs from ERPNext
	boms, err := h.erpNextService.GetAllBOMs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get BOMs from ERPNext",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(boms, "All BOMs retrieved successfully"))
}
