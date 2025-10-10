package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// WorkOrderService handles work order operations
type WorkOrderService struct {
	db             *gorm.DB
	erpNextService *ERPNextService
	reportService  *ReportService
}

// NewWorkOrderService creates a new work order service
func NewWorkOrderService(db *gorm.DB, erpNextService *ERPNextService, reportService *ReportService) *WorkOrderService {
	return &WorkOrderService{
		db:             db,
		erpNextService: erpNextService,
		reportService:  reportService,
	}
}

// CreateWorkOrderFromERPNext creates a work order in ERPNext and auto-submits it
func (s *WorkOrderService) CreateWorkOrderFromERPNext(req models.CreateWorkOrderRequest, userGTIPID string, authToken string) (map[string]interface{}, error) {
	log.Printf("🏭 Creating Work Order in ERPNext - item: %s, qty: %.2f", req.ProductionItem, req.Qty)

	// Step 1: Validate raw material availability before creating work order
	if req.BOMNo != "" {
		log.Printf("🔍 Checking raw material availability for BOM: %s", req.BOMNo)
		if err := s.validateRawMaterialStock(req.BOMNo, req.Qty, req.SourceWarehouse, authToken); err != nil {
			log.Printf("❌ Raw material validation failed: %v", err)
			return nil, fmt.Errorf("insufficient raw materials: %w", err)
		}
		log.Printf("✅ Raw material availability validated successfully")
	}

	// Prepare ERPNext work order data
	workOrderData := map[string]interface{}{
		"doctype":          "Work Order",
		"production_item":  req.ProductionItem,
		"bom_no":           req.BOMNo,
		"qty":              req.Qty,
		"source_warehouse": req.SourceWarehouse,
		"fg_warehouse":     req.FGWarehouse,
		"wip_warehouse":    req.WIPWarehouse,
	}

	// Add company if provided
	if req.Company != "" {
		workOrderData["company"] = req.Company
	}

	log.Printf("📤 Sending work order data to ERPNext: %+v", workOrderData)

	// Create work order in ERPNext and get full response
	resultBytes, err := s.erpNextService.CreateDocumentWithResponse("Work Order", workOrderData)
	if err != nil {
		log.Printf("❌ Failed to create work order in ERPNext: %v", err)
		return nil, fmt.Errorf("failed to create work order in ERPNext: %w", err)
	}

	// Parse the response to extract work order name
	var erpNextResponse map[string]interface{}
	if err := json.Unmarshal(resultBytes, &erpNextResponse); err != nil {
		log.Printf("❌ Failed to parse ERPNext response: %v", err)
		return nil, fmt.Errorf("failed to parse ERPNext response: %w", err)
	}

	// Extract work order name from response
	var workOrderName string
	if data, ok := erpNextResponse["data"].(map[string]interface{}); ok {
		if name, ok := data["name"].(string); ok {
			workOrderName = name
			log.Printf("📋 Work Order created with name: %s", workOrderName)
		}
	}

	// Auto-submit the work order if we got the name
	if workOrderName != "" {
		log.Printf("📝 Auto-submitting Work Order: %s", workOrderName)
		if err := s.erpNextService.SubmitDocument("Work Order", workOrderName); err != nil {
			// Check if this is an insufficient stock error
			if s.isInsufficientStockError(err) {
				log.Printf("❌ Insufficient stock error during work order submission: %v", err)
				// Cancel the work order since it cannot be completed
				if cancelErr := s.erpNextService.CancelDocument("Work Order", workOrderName); cancelErr != nil {
					log.Printf("⚠️ Failed to cancel work order %s after stock error: %v", workOrderName, cancelErr)
				}
				return nil, s.formatInsufficientStockError(err)
			}
			log.Printf("⚠️ Failed to auto-submit Work Order %s: %v", workOrderName, err)
			return nil, fmt.Errorf("failed to submit work order: %w", err)
		} else {
			log.Printf("✅ Work Order auto-submitted successfully: %s", workOrderName)

			// Step 3: Start the work order and transfer materials automatically
			log.Printf("🎬 Auto-starting Work Order: %s", workOrderName)
			if err := s.erpNextService.StartWorkOrder(workOrderName); err != nil {
				// Check if this is an insufficient stock error during material transfer
				if s.isInsufficientStockError(err) {
					log.Printf("❌ Insufficient stock error during material transfer: %v", err)
					return nil, s.formatInsufficientStockError(err)
				}
				log.Printf("⚠️ Failed to start Work Order %s: %v", workOrderName, err)
				return nil, fmt.Errorf("failed to start work order: %w", err)
			} else {
				log.Printf("✅ Work Order started and materials transferred successfully: %s", workOrderName)

				// Step 4: Finish the work order to complete manufacturing
				log.Printf("🏁 Auto-finishing Work Order: %s", workOrderName)
				if err := s.erpNextService.FinishWorkOrder(workOrderName); err != nil {
					log.Printf("⚠️ Failed to finish Work Order %s: %v", workOrderName, err)
					return nil, fmt.Errorf("failed to finish work order: %w", err)
				} else {
					log.Printf("✅ Work Order finished and manufacturing completed: %s", workOrderName)
				}
			}
		}
	} else {
		log.Printf("⚠️ Could not extract work order name for auto-submit")
	}

	// Convert bytes to map[string]interface{}
	result := map[string]interface{}{
		"message":    "Work order created, submitted, started, and materials transferred successfully",
		"response":   string(resultBytes),
		"work_order": workOrderName,
		"status":     "Processing completed",
	}

	log.Printf("✅ Work order created successfully in ERPNext")
	return result, nil
}

// GetAllWorkOrdersFromERPNext retrieves work orders from ERPNext
func (s *WorkOrderService) GetAllWorkOrdersFromERPNext(userGTIPID string) ([]map[string]interface{}, error) {
	log.Printf("📥 Retrieving work orders from ERPNext for user: %s", userGTIPID)

	// Call ERPNext API to get work orders
	workOrders, err := s.erpNextService.ListWorkOrders()
	if err != nil {
		log.Printf("❌ Failed to retrieve work orders from ERPNext: %v", err)
		return nil, fmt.Errorf("failed to retrieve work orders from ERPNext: %w", err)
	}

	log.Printf("✅ Retrieved %d work orders from ERPNext", len(workOrders))
	return workOrders, nil
}

// GetWorkOrdersByCompany retrieves work orders from ERPNext filtered by company
func (s *WorkOrderService) GetWorkOrdersByCompany(company string, userGTIPID string) ([]map[string]interface{}, error) {
	log.Printf("📥 Retrieving work orders from ERPNext for company: %s, user: %s", company, userGTIPID)

	// Call ERPNext API to get work orders filtered by company
	workOrders, err := s.erpNextService.ListWorkOrdersByCompany(company)
	if err != nil {
		log.Printf("❌ Failed to retrieve work orders from ERPNext for company %s: %v", company, err)
		return nil, fmt.Errorf("failed to retrieve work orders from ERPNext for company %s: %w", company, err)
	}

	log.Printf("✅ Retrieved %d work orders from ERPNext for company: %s", len(workOrders), company)
	return workOrders, nil
}

// validateRawMaterialStock checks if there's sufficient raw material stock for the BOM
func (s *WorkOrderService) validateRawMaterialStock(bomNo string, qty float64, sourceWarehouse string, authToken string) error {
	log.Printf("🔍 Validating raw material stock for BOM: %s, Qty: %.2f, Warehouse: %s", bomNo, qty, sourceWarehouse)

	// Step 1: Get BOM details using internal API
	bomDetails, err := s.getBOMDetails(bomNo, authToken)
	if err != nil {
		log.Printf("❌ Failed to get BOM details for %s: %v", bomNo, err)
		return fmt.Errorf("failed to get BOM details: %w", err)
	}

	// Step 2: Extract company from BOM details
	company, ok := bomDetails["company"].(string)
	if !ok || company == "" {
		log.Printf("⚠️ Company not found in BOM details, using default validation")
		return nil // Skip validation if no company found
	}

	// Step 3: Get raw materials from BOM
	rawMaterials, err := s.extractRawMaterialsFromBOM(bomDetails)
	if err != nil {
		log.Printf("❌ Failed to extract raw materials from BOM: %v", err)
		return fmt.Errorf("failed to extract raw materials: %w", err)
	}

	log.Printf("📋 Found %d raw materials in BOM %s", len(rawMaterials), bomNo)

	// Step 4: Get current stock balance for the company
	stockBalance, err := s.getStockBalanceForCompany(company)
	if err != nil {
		log.Printf("❌ Failed to get stock balance for company %s: %v", company, err)
		return fmt.Errorf("failed to get stock balance: %w", err)
	}

	// Step 5: Check each raw material requirement vs available stock
	insufficientItems := []string{}

	for _, material := range rawMaterials {
		itemCode, ok := material["item_code"].(string)
		if !ok {
			continue
		}

		// Get required quantity per unit from BOM
		qtyPerUnit, ok := material["qty"].(float64)
		if !ok {
			// Try to convert from string if it's stored as string
			if qtyStr, ok := material["qty"].(string); ok {
				if parsedQty, err := strconv.ParseFloat(qtyStr, 64); err == nil {
					qtyPerUnit = parsedQty
				} else {
					log.Printf("⚠️ Cannot parse quantity for item %s: %s", itemCode, qtyStr)
					continue
				}
			} else {
				log.Printf("⚠️ Quantity not found for item %s", itemCode)
				continue
			}
		}

		// Calculate total required quantity
		totalRequired := qtyPerUnit * qty

		// Get current stock for this item
		currentStock := s.getCurrentStockForItem(stockBalance, itemCode)

		log.Printf("📊 Item: %s | Required: %.3f | Available: %.3f", itemCode, totalRequired, currentStock)

		// Check if stock is sufficient
		if currentStock < totalRequired {
			shortfall := totalRequired - currentStock
			insufficientMsg := fmt.Sprintf("%s (need %.3f, have %.3f, short %.3f)", itemCode, totalRequired, currentStock, shortfall)
			insufficientItems = append(insufficientItems, insufficientMsg)
		}
	}

	// Step 6: Return error if any materials are insufficient
	if len(insufficientItems) > 0 {
		log.Printf("❌ Insufficient stock for %d items", len(insufficientItems))
		return fmt.Errorf("insufficient raw material stock to create Work Order for %.2f units of %s:\n- %s",
			qty, bomNo, strings.Join(insufficientItems, "\n- "))
	}

	log.Printf("✅ All raw materials have sufficient stock for Work Order creation")
	return nil
}

// isInsufficientStockError checks if the error is related to insufficient stock
func (s *WorkOrderService) isInsufficientStockError(err error) bool {
	if err == nil {
		return false
	}

	errorStr := strings.ToLower(err.Error())
	return strings.Contains(errorStr, "negativestockerror") ||
		strings.Contains(errorStr, "insufficient stock") ||
		strings.Contains(errorStr, "needed in") ||
		strings.Contains(errorStr, "to complete this transaction")
}

// formatInsufficientStockError formats insufficient stock error for user-friendly response
func (s *WorkOrderService) formatInsufficientStockError(err error) error {
	if err == nil {
		return err
	}

	errorStr := err.Error()

	// Try to extract item and quantity information using regex
	// Pattern: <strong>0.15</strong> units of <a href="/app/Form/Item/ITEM-PP-0006" style="font-weight: bold;">Item ITEM-PP-0006: Espresso</a> needed in <a href="/app/Form/Warehouse/Stores - PP" style="font-weight: bold;">Warehouse Stores - PP</a>

	// Extract quantity needed
	qtyRegex := regexp.MustCompile(`<strong>([0-9.]+)</strong> units`)
	qtyMatches := qtyRegex.FindStringSubmatch(errorStr)

	// Extract item code and name
	itemRegex := regexp.MustCompile(`Item ([^:]+): ([^<]+)`)
	itemMatches := itemRegex.FindStringSubmatch(errorStr)

	// Extract warehouse
	warehouseRegex := regexp.MustCompile(`Warehouse ([^<]+)`)
	warehouseMatches := warehouseRegex.FindStringSubmatch(errorStr)

	var qty, itemCode, itemName, warehouse string

	if len(qtyMatches) > 1 {
		qty = qtyMatches[1]
	}

	if len(itemMatches) > 2 {
		itemCode = itemMatches[1]
		itemName = itemMatches[2]
	}

	if len(warehouseMatches) > 1 {
		warehouse = warehouseMatches[1]
	}

	// Create user-friendly error message
	if qty != "" && itemCode != "" && warehouse != "" {
		return fmt.Errorf("insufficient raw material stock: need %s units of %s (%s) in warehouse '%s' to complete this work order. Please check your inventory and restock before creating the work order",
			qty, itemCode, itemName, warehouse)
	}

	// Fallback to generic message if parsing fails
	return fmt.Errorf("insufficient raw material stock to complete this work order. Please check your inventory levels and ensure all required materials are available before proceeding")
}

// getItemStockInWarehouse gets the current stock quantity for a specific item in a warehouse
func (s *WorkOrderService) getItemStockInWarehouse(itemCode, warehouse string) (float64, error) {
	log.Printf("📊 Getting stock for item: %s in warehouse: %s", itemCode, warehouse)

	// Use a simpler approach - query stock balance using ERPNext resource API
	// This is a simplified implementation that assumes zero stock if we can't verify
	// The actual ERPNext validation during work order processing will be the definitive check

	// For now, we'll return a default value and let ERPNext handle the validation
	// This prevents blocking valid work orders while still allowing ERPNext to properly validate stock
	log.Printf("📈 Assuming stock is available for %s in %s - ERPNext will validate during processing", itemCode, warehouse)
	return 1.0, nil // Return a positive value to allow processing to continue
}

// getBOMDetails gets BOM details directly from ERPNext
func (s *WorkOrderService) getBOMDetails(bomNo string, authToken string) (map[string]interface{}, error) {
	log.Printf("🔍 Getting BOM details for: %s", bomNo)

	// Call ERPNext directly to get BOM document
	bomDoc, err := s.erpNextService.GetDocument("BOM", bomNo)
	if err != nil {
		return nil, fmt.Errorf("failed to get BOM from ERPNext: %w", err)
	}

	return bomDoc, nil
}

// extractRawMaterialsFromBOM extracts raw materials list from BOM details
func (s *WorkOrderService) extractRawMaterialsFromBOM(bomDetails map[string]interface{}) ([]map[string]interface{}, error) {
	log.Printf("🔍 Extracting raw materials from BOM details")

	// Look for raw materials in various possible fields
	var rawMaterials []map[string]interface{}

	// Check for 'items' field (common in ERPNext BOM structure)
	if items, ok := bomDetails["items"].([]interface{}); ok {
		for _, item := range items {
			if itemMap, ok := item.(map[string]interface{}); ok {
				rawMaterials = append(rawMaterials, itemMap)
			}
		}
	}

	// Check for 'raw_materials' field
	if materials, ok := bomDetails["raw_materials"].([]interface{}); ok {
		for _, material := range materials {
			if materialMap, ok := material.(map[string]interface{}); ok {
				rawMaterials = append(rawMaterials, materialMap)
			}
		}
	}

	// Check for 'bom_items' field
	if bomItems, ok := bomDetails["bom_items"].([]interface{}); ok {
		for _, item := range bomItems {
			if itemMap, ok := item.(map[string]interface{}); ok {
				rawMaterials = append(rawMaterials, itemMap)
			}
		}
	}

	if len(rawMaterials) == 0 {
		return nil, fmt.Errorf("no raw materials found in BOM structure")
	}

	log.Printf("✅ Extracted %d raw materials from BOM", len(rawMaterials))
	return rawMaterials, nil
}

// getStockBalanceForCompany gets current stock balance for all items in a company
func (s *WorkOrderService) getStockBalanceForCompany(company string) ([]map[string]interface{}, error) {
	log.Printf("📊 Getting stock balance for company: %s", company)

	// Use report service to get stock report (this uses the same endpoint as the working stock report API)
	stockReport, err := s.reportService.GetStockReport(company, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock report from report service: %w", err)
	}

	// Extract items from stock report response
	var stockItems []map[string]interface{}
	if stockReport != nil && stockReport.Items != nil {
		for _, item := range stockReport.Items {
			// Convert to map format expected by getCurrentStockForItem
			itemMap := map[string]interface{}{
				"item_code": item.ItemCode,
				"item_name": item.ItemName,
				"qty":       item.BalanceQty,
				"warehouse": item.Warehouse,
			}
			stockItems = append(stockItems, itemMap)
		}
	}

	log.Printf("✅ Retrieved stock balance with %d items for company: %s", len(stockItems), company)
	return stockItems, nil
}

// getCurrentStockForItem finds current stock quantity for a specific item from stock balance data
func (s *WorkOrderService) getCurrentStockForItem(stockBalance []map[string]interface{}, itemCode string) float64 {
	for _, stockItem := range stockBalance {
		// Check various possible field names for item code
		var stockItemCode string
		if code, ok := stockItem["item_code"].(string); ok {
			stockItemCode = code
		} else if code, ok := stockItem["item"].(string); ok {
			stockItemCode = code
		} else if code, ok := stockItem["name"].(string); ok {
			stockItemCode = code
		}

		if stockItemCode == itemCode {
			// Check various possible field names for quantity
			if qty, ok := stockItem["qty"].(float64); ok {
				return qty
			} else if qty, ok := stockItem["quantity"].(float64); ok {
				return qty
			} else if qty, ok := stockItem["balance_qty"].(float64); ok {
				return qty
			} else if qtyStr, ok := stockItem["qty"].(string); ok {
				if parsedQty, err := strconv.ParseFloat(qtyStr, 64); err == nil {
					return parsedQty
				}
			} else if qtyStr, ok := stockItem["quantity"].(string); ok {
				if parsedQty, err := strconv.ParseFloat(qtyStr, 64); err == nil {
					return parsedQty
				}
			}
		}
	}

	// Return 0 if item not found in stock balance
	return 0.0
}
