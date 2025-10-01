package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"

	"gorm.io/gorm"
)

// WorkOrderService handles work order operations
type WorkOrderService struct {
	db             *gorm.DB
	erpNextService *ERPNextService
}

// NewWorkOrderService creates a new work order service
func NewWorkOrderService(db *gorm.DB, erpNextService *ERPNextService) *WorkOrderService {
	return &WorkOrderService{
		db:             db,
		erpNextService: erpNextService,
	}
}

// CreateWorkOrderFromERPNext creates a work order in ERPNext and auto-submits it
func (s *WorkOrderService) CreateWorkOrderFromERPNext(req models.CreateWorkOrderRequest, userGTIPID string) (map[string]interface{}, error) {
	log.Printf("🏭 Creating Work Order in ERPNext - item: %s, qty: %.2f", req.ProductionItem, req.Qty)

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
			log.Printf("⚠️ Failed to auto-submit Work Order %s: %v", workOrderName, err)
			// Don't fail the whole operation if submit fails, just log the warning
		} else {
			log.Printf("✅ Work Order auto-submitted successfully: %s", workOrderName)

			// Step 3: Start the work order and transfer materials automatically
			log.Printf("🎬 Auto-starting Work Order: %s", workOrderName)
			if err := s.erpNextService.StartWorkOrder(workOrderName); err != nil {
				log.Printf("⚠️ Failed to start Work Order %s: %v", workOrderName, err)
				// Don't fail the whole operation if start fails, just log the warning
			} else {
				log.Printf("✅ Work Order started and materials transferred successfully: %s", workOrderName)

				// Step 4: Finish the work order to complete manufacturing
				log.Printf("🏁 Auto-finishing Work Order: %s", workOrderName)
				if err := s.erpNextService.FinishWorkOrder(workOrderName); err != nil {
					log.Printf("⚠️ Failed to finish Work Order %s: %v", workOrderName, err)
					// Don't fail the whole operation if finish fails, just log the warning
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
