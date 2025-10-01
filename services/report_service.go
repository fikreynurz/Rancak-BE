package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

// ReportService handles report operations
type ReportService struct {
	db             *gorm.DB
	erpNextService *ERPNextService
}

// NewReportService creates a new report service
func NewReportService(db *gorm.DB, erpNextService *ERPNextService) *ReportService {
	return &ReportService{db: db, erpNextService: erpNextService}
}

// GenerateFinancialReport generates a financial report for a user
func (s *ReportService) GenerateFinancialReport(userID uint, reportType string, startDate, endDate time.Time) (*models.Report, error) {
	// Create the report record
	report := &models.Report{
		UserID:      userID,
		ReportType:  reportType,
		StartDate:   startDate,
		EndDate:     endDate,
		GeneratedAt: time.Now(),
	}
	// Get user information for filtering
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	// Format dates for ERPNext
	fromDate := startDate.Format("2006-01-02")
	toDate := endDate.Format("2006-01-02")

	// Get fiscal year (assuming calendar year)
	fiscalYear := startDate.Format("2006")

	var err error

	// Generate the actual report based on type
	switch reportType {
	case "general_ledger":
		// Build filters based on user's tenant
		filters := map[string]interface{}{
			"company": user.TenantName, // Gunakan tenant name sebagai pengganti company
		}

		// Call ERPNext service
		_, err = s.erpNextService.GetGeneralLedger(fromDate, toDate, filters)

	case "balance_sheet":
		_, err = s.erpNextService.GetFinancialStatements("balance_sheet", fromDate, fiscalYear)

	case "profit_loss":
		_, err = s.erpNextService.GetFinancialStatements("profit_loss", fromDate, fiscalYear)

	case "cash_flow":
		_, err = s.erpNextService.GetFinancialStatements("cash_flow", fromDate, fiscalYear)

	default:
		// For other report types, you might implement custom logic here
	}

	if err != nil {
		return nil, err
	}

	// In a real implementation, you would:
	// 1. Format the data into a nice report
	// 2. Save it as a file (PDF, Excel, etc.)
	// 3. Store the file path in the report record

	// For now, we'll just store a placeholder path
	report.FilePath = "/reports/" + reportType + "_" + fromDate + "_" + toDate + ".pdf"

	// Save the report in the database
	if err := s.db.Create(report).Error; err != nil {
		return nil, err
	}

	return report, nil
}

// GetUserReports gets reports for a user
func (s *ReportService) GetUserReports(userID uint, page, pageSize int) ([]models.Report, int64, error) {
	var reports []models.Report
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Report{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated reports
	err := s.db.Where("user_id = ?", userID).
		Order("generated_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&reports).Error

	return reports, total, err
}

// GetReportByID gets a report by ID
func (s *ReportService) GetReportByID(id uint) (*models.Report, error) {
	var report models.Report
	err := s.db.First(&report, id).Error
	return &report, err
}

// GetTransactionStatusSummary gets a summary of transaction statuses
func (s *ReportService) GetTransactionStatusSummary(userID uint) (map[string]int64, error) {
	var results []struct {
		Status string
		Count  int64
	}

	err := s.db.Model(&models.Transaction{}).
		Select("status, count(*) as count").
		Where("user_id = ?", userID).
		Group("status").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	// Convert to map
	summary := make(map[string]int64)
	for _, result := range results {
		summary[result.Status] = result.Count
	}

	return summary, nil
}

// StockItem represents a formatted stock item
type StockItem struct {
	ItemCode      string  `json:"ItemCode"`
	ItemName      string  `json:"ItemName"`
	ItemGroup     string  `json:"ItemGroup"`
	Warehouse     string  `json:"Warehouse"`
	StockUOM      string  `json:"StockUOM"`
	BalanceQty    float64 `json:"BalanceQty"`
	BalanceValue  float64 `json:"BalanceValue"`
	ValuationRate float64 `json:"ValuationRate"`
}

// StockReportResponse represents the structure for stock report response
type StockReportResponse struct {
	Company     string       `json:"company"`
	GeneratedAt time.Time    `json:"generated_at"`
	FromDate    string       `json:"from_date,omitempty"`
	ToDate      string       `json:"to_date,omitempty"`
	Items       []StockItem  `json:"items"`
	Summary     StockSummary `json:"summary"`
	Status      string       `json:"status"` // "success", "no_data", "partial"
	Message     string       `json:"message,omitempty"`
}

// StockSummary provides summary statistics for stock report
type StockSummary struct {
	TotalItems      int     `json:"total_items"`
	TotalValue      float64 `json:"total_value"`
	ItemsWithStock  int     `json:"items_with_stock"`
	ItemsOutOfStock int     `json:"items_out_of_stock"`
}

// GetStockReport generates comprehensive stock report for a company with auto-generation
func (rs *ReportService) GetStockReport(company string, fromDate, toDate *time.Time) (*StockReportResponse, error) {
	// Get stock report from ERPNext using auto-generation method
	rawResponse, err := rs.erpNextService.GetStockReportWithAutoGeneration(company, fromDate, toDate)
	if err != nil {
		return nil, err
	}

	// Parse and format the response
	items, summary, err := rs.parseStockBalanceReport(rawResponse)
	if err != nil {
		return nil, err
	}

	// Determine status and message
	status := "success"
	message := ""

	if len(items) == 0 {
		status = "no_data"
		message = "No stock data found for the specified company and date range. This could mean the company has no items, no stock movements, or no warehouses configured."
	}

	// Format dates for response
	var fromDateStr, toDateStr string
	if fromDate != nil {
		fromDateStr = fromDate.Format("2006-01-02")
	}
	if toDate != nil {
		toDateStr = toDate.Format("2006-01-02")
	}

	response := &StockReportResponse{
		Company:     company,
		GeneratedAt: time.Now(),
		FromDate:    fromDateStr,
		ToDate:      toDateStr,
		Items:       items,
		Summary:     summary,
		Status:      status,
		Message:     message,
	}

	return response, nil
}

// parseStockBalanceReport parses ERPNext Stock Balance Report response
func (rs *ReportService) parseStockBalanceReport(rawResponse map[string]interface{}) ([]StockItem, StockSummary, error) {
	var items []StockItem
	var summary StockSummary

	// Debug: Log the entire response structure
	if responseJSON, err := json.Marshal(rawResponse); err == nil {
		log.Printf("🔍 [DEBUG] ERPNext Raw Response: %s", string(responseJSON))
	}

	// Extract message data from ERPNext response
	messageData, ok := rawResponse["message"].(map[string]interface{})
	if !ok {
		// Try alternative structure - sometimes ERPNext returns data directly
		if dataField, exists := rawResponse["data"]; exists {
			if dataMap, ok := dataField.(map[string]interface{}); ok {
				messageData = dataMap
				log.Printf("🔍 [DEBUG] Using data field as messageData")
			}
		}

		if messageData == nil {
			return nil, summary, fmt.Errorf("invalid response format: missing message field")
		}
	}

	// Check for processing/generating status
	if status, exists := messageData["status"]; exists {
		if statusStr, ok := status.(string); ok {
			if statusStr == "processing" || statusStr == "generating" {
				// Return empty result with appropriate message
				return items, summary, nil
			}
			if statusStr == "error" {
				if info, exists := messageData["info"]; exists {
					return nil, summary, fmt.Errorf("report generation error: %v", info)
				}
				return nil, summary, fmt.Errorf("report generation failed")
			}
		}
	}

	// Log messageData structure for debugging
	if msgJSON, err := json.Marshal(messageData); err == nil {
		log.Printf("🔍 [DEBUG] Message Data: %s", string(msgJSON))
	}

	// Get available fields for debugging
	keys := rs.getMapKeys(messageData)
	log.Printf("🔍 [DEBUG] Available fields in messageData: %v", keys)

	// Extract result array
	result, ok := messageData["result"].([]interface{})
	if !ok {
		// Try alternative field names
		if results, exists := messageData["results"]; exists {
			result, ok = results.([]interface{})
		} else if data, exists := messageData["data"]; exists {
			result, ok = data.([]interface{})
		}

		if !ok {
			// Check if this is a prepared report that needs to be fetched
			if preparedReport, exists := messageData["prepared_report"]; exists && preparedReport == true {
				log.Printf("🔍 [DEBUG] Response indicates prepared report, but no result data available")

				// Check if doc field has report details
				if docField, exists := messageData["doc"]; exists {
					if docMap, ok := docField.(map[string]interface{}); ok {
						if status, exists := docMap["status"]; exists {
							log.Printf("🔍 [DEBUG] Report status: %v", status)
							if status == "Completed" {
								// Report is completed but no result data - might be empty result
								log.Printf("⚠️ Report completed but no result data - returning empty result set")
								return []StockItem{}, StockSummary{}, nil
							}
						}
					}
				}

				return nil, summary, fmt.Errorf("prepared report is not ready or has no results")
			}

			// If no alternative found, return empty result instead of error for better UX
			log.Printf("⚠️ No result data found in response - returning empty result set")
			return []StockItem{}, StockSummary{}, nil
		}
	}

	log.Printf("🔍 [DEBUG] Found %d result rows", len(result))

	for i, row := range result {
		rowData, ok := row.(map[string]interface{})
		if !ok {
			// Skip non-map entries (like total row which is an array)
			log.Printf("🔍 [DEBUG] Skipping row %d (not a map): %T", i, row)
			continue
		}

		// Log first few rows for debugging
		if i < 3 {
			if rowJSON, err := json.Marshal(rowData); err == nil {
				log.Printf("🔍 [DEBUG] Row %d data: %s", i, string(rowJSON))
			}
		}

		// Extract item data
		item := StockItem{
			ItemCode:      rs.getStringValue(rowData, "item_code"),
			ItemName:      rs.getStringValue(rowData, "item_name"),
			ItemGroup:     rs.getStringValue(rowData, "item_group"),
			Warehouse:     rs.getStringValue(rowData, "warehouse"),
			StockUOM:      rs.getStringValue(rowData, "stock_uom"),
			BalanceQty:    rs.getFloatValue(rowData, "bal_qty"),
			BalanceValue:  rs.getFloatValue(rowData, "bal_val"),
			ValuationRate: rs.getFloatValue(rowData, "val_rate"),
		}

		// Only include items with valid item code (skip total rows)
		if item.ItemCode != "" && item.ItemCode != "Total" {
			items = append(items, item)

			// Calculate summary
			summary.TotalItems++
			summary.TotalValue += item.BalanceValue

			if item.BalanceQty > 0 {
				summary.ItemsWithStock++
			} else {
				summary.ItemsOutOfStock++
			}
		}
	}

	log.Printf("✅ [DEBUG] Parsed %d stock items. Summary: %d with stock, %d out of stock, total value: %.2f",
		len(items), summary.ItemsWithStock, summary.ItemsOutOfStock, summary.TotalValue)

	return items, summary, nil
}

// Helper functions to safely extract values from interface{}
func (rs *ReportService) getStringValue(data map[string]interface{}, key string) string {
	if value, ok := data[key]; ok {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

func (rs *ReportService) getFloatValue(data map[string]interface{}, key string) float64 {
	if value, ok := data[key]; ok {
		switch v := value.(type) {
		case float64:
			return v
		case float32:
			return float64(v)
		case int:
			return float64(v)
		case int64:
			return float64(v)
		}
	}
	return 0.0
}

// GetStockLedgerReport gets stock ledger entries for specific item and company
func (rs *ReportService) GetStockLedgerReport(company, itemCode string, fromDate, toDate *time.Time) ([]map[string]interface{}, error) {
	var from, to time.Time

	if fromDate != nil {
		from = *fromDate
	}

	if toDate != nil {
		to = *toDate
	} else {
		to = time.Now()
	}

	return rs.erpNextService.GetStockLedgerEntries(company, itemCode, from, to)
}

// Helper function to get map keys for debugging
func (rs *ReportService) getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// getMapKeys returns slice of keys from a map for debugging
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
