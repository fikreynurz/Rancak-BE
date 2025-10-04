package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
)

// StockReconciliationService handles stock reconciliation operations
type StockReconciliationService struct {
	DB                  *gorm.DB
	ERPNextService      *ERPNextService
	ERPNextProxyService *ERPNextProxyService
}

// ItemData represents item information from ERPNext
type ItemData struct {
	ItemName string `json:"item_name"`
	ItemCode string `json:"name"`
}

// NewStockReconciliationService creates a new stock reconciliation service
func NewStockReconciliationService(db *gorm.DB, erpNextService *ERPNextService, erpNextProxyService *ERPNextProxyService) *StockReconciliationService {
	return &StockReconciliationService{
		DB:                  db,
		ERPNextService:      erpNextService,
		ERPNextProxyService: erpNextProxyService,
	}
}

// getCompanyFromGTIPID gets the company associated with the given GTIP ID
func (s *StockReconciliationService) getCompanyFromGTIPID(gtipID string) (*models.Company, error) {
	var company models.Company
	if err := s.DB.Where("gt_ip_id = ?", gtipID).First(&company).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("company not found for GTIP ID: %s", gtipID)
		}
		return nil, fmt.Errorf("failed to get company: %w", err)
	}
	return &company, nil
}

// CreateRequest creates a new stock reconciliation request
func (s *StockReconciliationService) CreateRequest(gtipID string, request *models.StockReconciliationRequest) error {
	// Get company from GTIP ID automatically
	company, err := s.getCompanyFromGTIPID(gtipID)
	if err != nil {
		return fmt.Errorf("failed to detect company from token: %w", err)
	}

	// Set the company ID in the request
	request.CompanyID = company.ID

	// Get company abbreviation for warehouse and account validation
	abbr, err := s.ERPNextService.GetCompanyAbbr(company.Name)
	if err != nil {
		return fmt.Errorf("failed to get company abbreviation: %w", err)
	}

	// Set default warehouse for this company
	defaultWarehouse := fmt.Sprintf("Stores - %s", abbr)

	// Validate items and populate additional data
	for i := range request.Items {
		item := &request.Items[i]

		// Set warehouse automatically based on company abbreviation
		item.Warehouse = defaultWarehouse

		// Validate item exists in ERPNext
		if err := s.validateItemCode(item.ItemCode, company.Name); err != nil {
			return fmt.Errorf("item validation failed for %s: %w", item.ItemCode, err)
		}

		// Get item name from ERPNext
		itemData, err := s.getItemData(item.ItemCode)
		if err != nil {
			return fmt.Errorf("failed to get item data for %s: %w", item.ItemCode, err)
		}
		item.ItemName = itemData.ItemName

		// Note: No need to validate warehouse since we set it automatically

		// Get current stock quantity from ERPNext
		currentQty, err := s.getCurrentStockQty(item.ItemCode, item.Warehouse)
		if err != nil {
			log.Printf("Warning: failed to get current stock for %s in %s: %v", item.ItemCode, item.Warehouse, err)
			// Continue with 0 as current quantity
			item.CurrentQty = 0
		} else {
			item.CurrentQty = currentQty
		}

		// Calculate difference
		item.DifferenceQty = item.NewQty - item.CurrentQty

		// Get valuation rate from ERPNext
		valuationRate, err := s.getValuationRate(item.ItemCode, item.Warehouse)
		if err != nil {
			log.Printf("Warning: failed to get valuation rate for %s: %v", item.ItemCode, err)
			// Continue with 0 as valuation rate
			item.ValuationRate = 0
		} else {
			item.ValuationRate = valuationRate
		}

		// Calculate amount difference
		item.AmountDifference = item.DifferenceQty * item.ValuationRate
	}

	// Set default values
	request.GTIPID = gtipID
	request.Status = models.StockReconciliationStatusPending

	// Save to database
	if err := s.DB.Create(request).Error; err != nil {
		return fmt.Errorf("failed to create stock reconciliation request: %w", err)
	}

	return nil
}

// GetUserRequests gets all stock reconciliation requests for a user
func (s *StockReconciliationService) GetUserRequests(gtipID string) ([]models.StockReconciliationRequest, error) {
	var requests []models.StockReconciliationRequest

	if err := s.DB.Where("gt_ip_id = ?", gtipID).
		Preload("Company").
		Preload("Items").
		Order("created_at DESC").
		Find(&requests).Error; err != nil {
		return nil, fmt.Errorf("failed to get user stock reconciliation requests: %w", err)
	}

	return requests, nil
}

// GetAllRequests gets all stock reconciliation requests (admin only)
func (s *StockReconciliationService) GetAllRequests() ([]models.StockReconciliationRequest, error) {
	var requests []models.StockReconciliationRequest

	if err := s.DB.Preload("Company").
		Preload("Items").
		Order("created_at DESC").
		Find(&requests).Error; err != nil {
		return nil, fmt.Errorf("failed to get all stock reconciliation requests: %w", err)
	}

	return requests, nil
}

// GetRequestByID gets a stock reconciliation request by ID
func (s *StockReconciliationService) GetRequestByID(id uint) (*models.StockReconciliationRequest, error) {
	var request models.StockReconciliationRequest

	if err := s.DB.Where("id = ?", id).
		Preload("Company").
		Preload("Items").
		First(&request).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("stock reconciliation request not found")
		}
		return nil, fmt.Errorf("failed to get stock reconciliation request: %w", err)
	}

	return &request, nil
}

// ApproveRequest approves a stock reconciliation request and creates ERPNext document
func (s *StockReconciliationService) ApproveRequest(requestID uint, adminGTIPID, adminName, adminNotes string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		// Get the request
		var request models.StockReconciliationRequest
		if err := tx.Where("id = ?", requestID).
			Preload("Company").
			Preload("Items").
			First(&request).Error; err != nil {
			return fmt.Errorf("failed to get stock reconciliation request: %w", err)
		}

		// Check if already processed
		if request.Status != models.StockReconciliationStatusPending {
			return fmt.Errorf("request already processed")
		}

		// Get company abbreviation
		abbr, err := s.ERPNextService.GetCompanyAbbr(request.Company.Name)
		if err != nil {
			return fmt.Errorf("failed to get company abbreviation: %w", err)
		}

		// Create ERPNext Stock Reconciliation document
		docName, err := s.createERPNextStockReconciliation(&request, abbr)
		if err != nil {
			return fmt.Errorf("failed to create ERPNext document: %w", err)
		}

		// Submit the document in ERPNext
		if err := s.ERPNextService.SubmitDocument("Stock Reconciliation", docName); err != nil {
			return fmt.Errorf("failed to submit ERPNext document: %w", err)
		}

		// Update request status
		now := time.Now()
		updates := map[string]interface{}{
			"status":                  models.StockReconciliationStatusApproved,
			"admin_notes":             adminNotes,
			"approved_by_gt_ip_id":    adminGTIPID,
			"approved_by_name":        adminName,
			"approved_at":             &now,
			"erp_next_doc_name":       docName,
			"erp_next_status":         "Submitted",
			"erp_next_submission_log": fmt.Sprintf("Document created and submitted successfully at %s", now.Format(time.RFC3339)),
		}

		if err := tx.Model(&request).Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to update request status: %w", err)
		}

		log.Printf("✅ Stock reconciliation request %d approved and submitted to ERPNext as %s", requestID, docName)
		return nil
	})
}

// RejectRequest rejects a stock reconciliation request
func (s *StockReconciliationService) RejectRequest(requestID uint, adminGTIPID, adminName, adminNotes string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"status":               models.StockReconciliationStatusRejected,
		"admin_notes":          adminNotes,
		"approved_by_gt_ip_id": adminGTIPID,
		"approved_by_name":     adminName,
		"approved_at":          &now,
	}

	if err := s.DB.Model(&models.StockReconciliationRequest{}).
		Where("id = ? AND status = ?", requestID, models.StockReconciliationStatusPending).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to reject request: %w", err)
	}

	log.Printf("❌ Stock reconciliation request %d rejected by %s", requestID, adminName)
	return nil
}

// validateItemCode validates that an item code exists in ERPNext
func (s *StockReconciliationService) validateItemCode(itemCode, company string) error {
	// Try to get item from ERPNext
	resp, err := s.ERPNextProxyService.GetItemByCode(itemCode)
	if err != nil {
		return fmt.Errorf("failed to check item %s in ERPNext: %w", itemCode, err)
	}

	var result struct {
		Data ItemData `json:"data"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return fmt.Errorf("item %s not found in ERPNext", itemCode)
	}

	if result.Data.ItemCode == "" {
		return fmt.Errorf("item %s not found in ERPNext", itemCode)
	}

	return nil
}

// getItemData gets item information from ERPNext
func (s *StockReconciliationService) getItemData(itemCode string) (*ItemData, error) {
	resp, err := s.ERPNextProxyService.GetItemByCode(itemCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get item data for %s: %w", itemCode, err)
	}

	var result struct {
		Data ItemData `json:"data"`
	}

	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to parse item data for %s: %w", itemCode, err)
	}

	if result.Data.ItemCode == "" {
		return nil, fmt.Errorf("item %s not found in ERPNext", itemCode)
	}

	return &result.Data, nil
}

// getCurrentStockQty gets current stock quantity for an item in a warehouse
func (s *StockReconciliationService) getCurrentStockQty(itemCode, warehouse string) (float64, error) {
	// Use ERPNext API to get current stock balance from Bin doctype
	endpoint := fmt.Sprintf("%s/resource/Bin?filters=[[\"item_code\",\"=\",\"%s\"],[\"warehouse\",\"=\",\"%s\"]]&fields=[\"actual_qty\"]",
		s.ERPNextService.BaseURL, itemCode, warehouse)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.ERPNextService.APIKey, s.ERPNextService.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.ERPNextService.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to get stock quantity: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data []struct {
			ActualQty float64 `json:"actual_qty"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse stock quantity response: %w", err)
	}

	if len(result.Data) == 0 {
		return 0, nil // No stock record means 0 quantity
	}

	return result.Data[0].ActualQty, nil
}

// getValuationRate gets the valuation rate for an item
func (s *StockReconciliationService) getValuationRate(itemCode, warehouse string) (float64, error) {
	// Use ERPNext API to get valuation rate from Bin doctype
	endpoint := fmt.Sprintf("%s/resource/Bin?filters=[[\"item_code\",\"=\",\"%s\"],[\"warehouse\",\"=\",\"%s\"]]&fields=[\"valuation_rate\"]",
		s.ERPNextService.BaseURL, itemCode, warehouse)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.ERPNextService.APIKey, s.ERPNextService.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.ERPNextService.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to get valuation rate: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data []struct {
			ValuationRate float64 `json:"valuation_rate"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse valuation rate response: %w", err)
	}

	if len(result.Data) == 0 {
		return 0, nil // No valuation rate available
	}

	return result.Data[0].ValuationRate, nil
}

// createERPNextStockReconciliation creates a Stock Reconciliation document in ERPNext
func (s *StockReconciliationService) createERPNextStockReconciliation(request *models.StockReconciliationRequest, companyAbbr string) (string, error) {
	// Prepare items for ERPNext
	items := make([]map[string]interface{}, len(request.Items))
	for i, item := range request.Items {
		items[i] = map[string]interface{}{
			"item_code":      item.ItemCode,
			"warehouse":      item.Warehouse,
			"qty":            item.NewQty,
			"valuation_rate": item.ValuationRate,
		}
	}

	// Prepare document data
	docData := map[string]interface{}{
		"doctype":            "Stock Reconciliation",
		"company":            request.Company.Name,
		"posting_date":       request.PostingDate.Format("2006-01-02"),
		"posting_time":       time.Now().Format("15:04:05"),
		"purpose":            "Stock Reconciliation",
		"expense_account":    fmt.Sprintf("Stock Adjustment - %s", companyAbbr),
		"cost_center":        fmt.Sprintf("Main - %s", companyAbbr),
		"difference_account": fmt.Sprintf("Stock Adjustment - %s", companyAbbr),
		"items":              items,
	}

	// Create document in ERPNext using CreateDocumentWithResponse for full response
	respBytes, err := s.ERPNextService.CreateDocumentWithResponse("Stock Reconciliation", docData)
	if err != nil {
		return "", fmt.Errorf("failed to create Stock Reconciliation document: %w", err)
	}

	// Extract document name from response
	var result struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}

	if err := json.Unmarshal(respBytes, &result); err != nil {
		return "", fmt.Errorf("failed to parse create response: %w", err)
	}

	if result.Data.Name == "" {
		return "", fmt.Errorf("failed to get document name from response")
	}

	log.Printf("📦 Stock Reconciliation document created: %s", result.Data.Name)
	return result.Data.Name, nil
}
