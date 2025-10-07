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
	ReportService       *ReportService // Add report service for consistent data access
}

// ItemData represents item information from ERPNext
type ItemData struct {
	ItemName string `json:"item_name"`
	ItemCode string `json:"name"`
}

// NewStockReconciliationService creates a new stock reconciliation service
func NewStockReconciliationService(db *gorm.DB, erpNextService *ERPNextService, erpNextProxyService *ERPNextProxyService, reportService *ReportService) *StockReconciliationService {
	return &StockReconciliationService{
		DB:                  db,
		ERPNextService:      erpNextService,
		ERPNextProxyService: erpNextProxyService,
		ReportService:       reportService,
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

		// Get current stock quantity and valuation rate using report service (same as stock report)
		stockInfo, err := s.getStockInfoFromReport(item.ItemCode, item.Warehouse, company.Name)
		if err != nil {
			return fmt.Errorf("failed to get stock information for %s in %s: %w", item.ItemCode, item.Warehouse, err)
		}

		item.CurrentQty = stockInfo.CurrentQty
		item.ValuationRate = stockInfo.ValuationRate

		// Validate valuation rate
		if item.ValuationRate <= 0 {
			return fmt.Errorf("invalid or missing valuation rate (%.2f) for item %s in warehouse %s. Please ensure the item has transactions or standard rate set", item.ValuationRate, item.ItemCode, item.Warehouse)
		}

		// Calculate difference
		item.DifferenceQty = item.NewQty - item.CurrentQty

		// Log stock information for transparency
		log.Printf("� Stock info for %s: Current=%.2f, New=%.2f, Diff=%.2f, Rate=%.2f",
			item.ItemCode, item.CurrentQty, item.NewQty, item.DifferenceQty, item.ValuationRate)

		// Calculate amount difference
		item.AmountDifference = item.DifferenceQty * item.ValuationRate
	}

	// Set default values
	request.GTIPID = gtipID
	request.Status = models.StockReconciliationStatusPending

	// Save to database first
	if err := s.DB.Create(request).Error; err != nil {
		return fmt.Errorf("failed to create stock reconciliation request: %w", err)
	}

	// Reload the request with company information
	if err := s.DB.Where("id = ?", request.ID).Preload("Company").First(request).Error; err != nil {
		return fmt.Errorf("failed to reload request with company info: %w", err)
	}

	// Langsung submit ke ERPNext tanpa perlu approval admin
	docName, err := s.createERPNextStockReconciliation(request, abbr)
	if err != nil {
		// Update status to failed if ERPNext submission fails
		s.DB.Model(request).Updates(map[string]interface{}{
			"status":                  models.StockReconciliationStatusRejected,
			"admin_notes":             fmt.Sprintf("Failed to submit to ERPNext: %v", err),
			"erp_next_submission_log": fmt.Sprintf("Auto-submission failed at %s: %v", time.Now().Format(time.RFC3339), err),
		})
		return fmt.Errorf("failed to submit to ERPNext: %w", err)
	}

	// Submit the document in ERPNext
	if err := s.ERPNextService.SubmitDocument("Stock Reconciliation", docName); err != nil {
		// Update status to failed if submission fails
		s.DB.Model(request).Updates(map[string]interface{}{
			"status":                  models.StockReconciliationStatusRejected,
			"admin_notes":             fmt.Sprintf("Failed to submit ERPNext document: %v", err),
			"erp_next_doc_name":       docName,
			"erp_next_status":         "Draft",
			"erp_next_submission_log": fmt.Sprintf("Document created but submission failed at %s: %v", time.Now().Format(time.RFC3339), err),
		})
		return fmt.Errorf("failed to submit ERPNext document: %w", err)
	}

	// Update status to approved/submitted since it was processed successfully
	now := time.Now()
	if err := s.DB.Model(request).Updates(map[string]interface{}{
		"status":                  models.StockReconciliationStatusApproved,
		"admin_notes":             "Auto-approved and submitted to ERPNext",
		"approved_by_gt_ip_id":    "system",
		"approved_by_name":        "System Auto-Approval",
		"approved_at":             &now,
		"erp_next_doc_name":       docName,
		"erp_next_status":         "Submitted",
		"erp_next_submission_log": fmt.Sprintf("Document created and submitted successfully at %s", now.Format(time.RFC3339)),
	}).Error; err != nil {
		log.Printf("Warning: Failed to update status after successful ERPNext submission: %v", err)
	}

	log.Printf("✅ Stock reconciliation request auto-submitted to ERPNext as %s", docName)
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

// getValuationRate gets the current valuation rate for an item (preserves existing rate)
func (s *StockReconciliationService) getValuationRate(itemCode, warehouse string) (float64, error) {
	// Priority 1: Get from Stock Ledger Entry (most recent/accurate rate)
	sleRate, err := s.getLatestStockLedgerValuationRate(itemCode, warehouse)
	if err == nil && sleRate > 0 {
		log.Printf("📊 Using Stock Ledger valuation rate for %s: %.2f", itemCode, sleRate)
		return sleRate, nil
	}

	// Priority 2: Get from Bin records (current warehouse valuation)
	binRate, err := s.getBinValuationRate(itemCode, warehouse)
	if err == nil && binRate > 0 {
		log.Printf("📊 Using Bin valuation rate for %s: %.2f", itemCode, binRate)
		return binRate, nil
	}

	// Priority 3: Get from Item master (standard rate)
	itemRate, err := s.getItemValuationRate(itemCode)
	if err == nil && itemRate > 0 {
		log.Printf("📊 Using Item master valuation rate for %s: %.2f", itemCode, itemRate)
		return itemRate, nil
	}

	// Priority 4: Get last purchase rate
	purchaseRate, err := s.getLastPurchaseRate(itemCode)
	if err == nil && purchaseRate > 0 {
		log.Printf("📊 Using last purchase rate for %s: %.2f", itemCode, purchaseRate)
		return purchaseRate, nil
	}

	// Critical: No valuation rate found - this should not happen for existing items
	return 0, fmt.Errorf("no valuation rate found for item %s in warehouse %s. Please set standard_rate in Item master or ensure item has purchase/stock records", itemCode, warehouse)
}

// getItemValuationRate gets the standard rate from Item master
func (s *StockReconciliationService) getItemValuationRate(itemCode string) (float64, error) {
	endpoint := fmt.Sprintf("%s/resource/Item/%s?fields=[\"standard_rate\",\"valuation_rate\"]",
		s.ERPNextService.BaseURL, itemCode)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.ERPNextService.APIKey, s.ERPNextService.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.ERPNextService.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to get item data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data struct {
			StandardRate  float64 `json:"standard_rate"`
			ValuationRate float64 `json:"valuation_rate"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse item data response: %w", err)
	}

	// Prefer valuation_rate, fallback to standard_rate
	if result.Data.ValuationRate > 0 {
		return result.Data.ValuationRate, nil
	}
	if result.Data.StandardRate > 0 {
		return result.Data.StandardRate, nil
	}

	return 0, nil // No rate available from Item master
}

// getLastPurchaseRate gets the last purchase rate from Purchase Receipt Item
func (s *StockReconciliationService) getLastPurchaseRate(itemCode string) (float64, error) {
	// Get the latest purchase receipt item for this item
	endpoint := fmt.Sprintf("%s/resource/Purchase Receipt Item?filters=[[\"item_code\",\"=\",\"%s\"],[\"docstatus\",\"=\",1]]&fields=[\"rate\"]&order_by=creation desc&limit=1",
		s.ERPNextService.BaseURL, itemCode)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.ERPNextService.APIKey, s.ERPNextService.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.ERPNextService.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to get purchase rate: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data []struct {
			Rate float64 `json:"rate"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse purchase rate response: %w", err)
	}

	if len(result.Data) > 0 && result.Data[0].Rate > 0 {
		return result.Data[0].Rate, nil
	}

	return 0, nil // No purchase rate available
}

// getLatestStockLedgerValuationRate gets the most recent valuation rate from Stock Ledger Entry
func (s *StockReconciliationService) getLatestStockLedgerValuationRate(itemCode, warehouse string) (float64, error) {
	endpoint := fmt.Sprintf("%s/resource/Stock Ledger Entry?filters=[[\"item_code\",\"=\",\"%s\"],[\"warehouse\",\"=\",\"%s\"]]&fields=[\"valuation_rate\"]&order_by=posting_date desc,posting_time desc&limit=1",
		s.ERPNextService.BaseURL, itemCode, warehouse)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.ERPNextService.APIKey, s.ERPNextService.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.ERPNextService.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to get stock ledger valuation rate: %w", err)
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
		return 0, fmt.Errorf("failed to parse stock ledger response: %w", err)
	}

	if len(result.Data) > 0 {
		return result.Data[0].ValuationRate, nil
	}

	return 0, fmt.Errorf("no stock ledger entries found")
}

// getBinValuationRate gets valuation rate from Bin doctype
func (s *StockReconciliationService) getBinValuationRate(itemCode, warehouse string) (float64, error) {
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
		return 0, fmt.Errorf("failed to get bin valuation rate: %w", err)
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
		return 0, fmt.Errorf("failed to parse bin valuation rate response: %w", err)
	}

	if len(result.Data) > 0 {
		return result.Data[0].ValuationRate, nil
	}

	return 0, fmt.Errorf("no bin record found")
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

// StockInfo represents stock information for an item in a warehouse
type StockInfo struct {
	CurrentQty    float64
	ValuationRate float64
}

// getStockInfoFromReport gets current stock quantity and valuation rate using the same method as stock reports
func (s *StockReconciliationService) getStockInfoFromReport(itemCode, warehouse, companyName string) (*StockInfo, error) {
	// Create a temporary report service call to get current stock data
	// Use the same method as the stock report endpoint to ensure consistency

	log.Printf("🔍 Getting stock info for item %s in warehouse %s (company: %s)", itemCode, warehouse, companyName)

	// Get stock report for the specific company
	fromDate := time.Now().AddDate(0, 0, -30) // 30 days ago
	toDate := time.Now()                      // today

	stockReport, err := s.ReportService.GetStockReport(companyName, &fromDate, &toDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock report: %w", err)
	}

	// Find the specific item in the specific warehouse
	for _, item := range stockReport.Items {
		if item.ItemCode == itemCode && item.Warehouse == warehouse {
			log.Printf("✅ Found stock info for %s: Qty=%.2f, Rate=%.2f", itemCode, item.BalanceQty, item.ValuationRate)
			return &StockInfo{
				CurrentQty:    item.BalanceQty,
				ValuationRate: item.ValuationRate,
			}, nil
		}
	}

	// If item not found in stock report, it means no stock record exists
	// Check if item exists in Item master with standard rate
	_, err = s.getItemData(itemCode)
	if err != nil {
		return nil, fmt.Errorf("item %s not found in ERPNext", itemCode)
	}

	// Try to get standard rate from Item master
	standardRate, err := s.getItemStandardRate(itemCode)
	if err != nil || standardRate <= 0 {
		return nil, fmt.Errorf("no valuation rate found for item %s in warehouse %s. Please set standard_rate in Item master or ensure item has purchase/stock records", itemCode, warehouse)
	}

	log.Printf("📋 Using standard rate for %s (no stock records): Rate=%.2f", itemCode, standardRate)
	return &StockInfo{
		CurrentQty:    0, // No existing stock
		ValuationRate: standardRate,
	}, nil
}

// getItemStandardRate gets the standard rate from Item master
func (s *StockReconciliationService) getItemStandardRate(itemCode string) (float64, error) {
	// Get item details from ERPNext including standard_rate
	endpoint := fmt.Sprintf("%s/resource/Item/%s?fields=[\"standard_rate\"]",
		s.ERPNextService.BaseURL, itemCode)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.ERPNextService.APIKey, s.ERPNextService.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.ERPNextService.Client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to get item standard rate: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("ERPNext API error (%d) while getting item %s", resp.StatusCode, itemCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data struct {
			StandardRate float64 `json:"standard_rate"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse item standard rate response: %w", err)
	}

	return result.Data.StandardRate, nil
}
