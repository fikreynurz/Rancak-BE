package services

import (
	"bytes"
	"context"
	"encoding/json"
	"finance-manager/config"
	"finance-manager/utils"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ERPNextService handles communication with ERPNext
type ERPNextService struct {
	BaseURL                  string
	APIKey                   string
	Secret                   string
	Client                   *http.Client
	CircuitBreaker           *CircuitBreaker
	CompanyAbbreviationCache *CompanyAbbreviationCache
	lastERPNextHealthCheck   time.Time
	erpNextHealthy           bool
}

// NewERPNextService creates a new ERPNext service with optimized HTTP client
func NewERPNextService(cfg *config.Config) *ERPNextService {
	// Create HTTP transport with reasonable timeouts for ERPNext calls
	tr := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second, // Connection timeout - increased from 200ms
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,  // Increased from 300ms
		ResponseHeaderTimeout: 30 * time.Second, // Increased from 400ms
		ExpectContinueTimeout: 5 * time.Second,  // Increased from 100ms
		MaxIdleConns:          10,
		IdleConnTimeout:       90 * time.Second,
		DisableCompression:    true, // Reduce CPU overhead
	}

	// Create HTTP client with sufficient timeout for complex operations
	client := &http.Client{
		Transport: tr,
		Timeout:   60 * time.Second, // Total request timeout - increased from 500ms
	}

	// Initialize circuit breaker (3 failures, 500ms timeout, 1 minute reset)
	circuitBreaker := NewCircuitBreaker(3, 500*time.Millisecond, 1*time.Minute)

	// Initialize abbreviation cache (5 minute TTL)
	abbreviationCache := NewCompanyAbbreviationCache(5 * time.Minute)

	return &ERPNextService{
		BaseURL:                  cfg.ERPNextBaseURL,
		APIKey:                   cfg.ERPNextAPIKey,
		Secret:                   cfg.ERPNextSecret,
		Client:                   client,
		CircuitBreaker:           circuitBreaker,
		CompanyAbbreviationCache: abbreviationCache,
		erpNextHealthy:           true, // Assume healthy initially
	}
}

// Helper function to create user-friendly ERPNext error messages
func (s *ERPNextService) formatERPNextError(errorMsg string, context string) error {
	if strings.Contains(errorMsg, "Unknown column") && strings.Contains(errorMsg, "fieldname") {
		return fmt.Errorf("ERPNext database schema error: Missing column 'fieldname' in database. This appears to be an ERPNext infrastructure issue. Please contact ERPNext administrator to fix database schema or consider upgrading ERPNext. Context: %s. Original error: %s", context, errorMsg)
	}

	if strings.Contains(errorMsg, "database") || strings.Contains(errorMsg, "mysql") || strings.Contains(errorMsg, "sql") {
		return fmt.Errorf("ERPNext database error occurred during %s. This may be an infrastructure issue. Please check ERPNext system status, database connectivity, or contact system administrator. Original error: %s", context, errorMsg)
	}

	if strings.Contains(errorMsg, "ValidationError") {
		return fmt.Errorf("ERPNext validation error during %s: %s", context, errorMsg)
	}

	if strings.Contains(errorMsg, "PermissionError") {
		return fmt.Errorf("ERPNext permission error during %s: Insufficient permissions to perform this operation. Please check user permissions in ERPNext. Original error: %s", context, errorMsg)
	}

	if strings.Contains(errorMsg, "DuplicateEntryError") {
		return fmt.Errorf("ERPNext duplicate entry error during %s: This record already exists. Original error: %s", context, errorMsg)
	}

	if strings.Contains(errorMsg, "LinkValidationError") {
		return fmt.Errorf("ERPNext link validation error during %s: Referenced document may not exist or be accessible. Original error: %s", context, errorMsg)
	}

	if strings.Contains(errorMsg, "MandatoryError") {
		return fmt.Errorf("ERPNext mandatory field error during %s: Required fields are missing. Original error: %s", context, errorMsg)
	}

	// General error with context
	return fmt.Errorf("ERPNext error during %s: %s", context, errorMsg)
}

// CheckERPNextHealth checks if ERPNext system is responding properly
func (s *ERPNextService) CheckERPNextHealth() error {
	endpoint := fmt.Sprintf("%s/method/ping", s.BaseURL)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("ERPNext health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("ERPNext health check failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// RetryWithFallback attempts an operation with retry and provides fallback options
func (s *ERPNextService) RetryWithFallback(operation func() error, maxRetries int, context string) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			log.Printf("Retrying %s (attempt %d/%d)", context, i+1, maxRetries)
			time.Sleep(time.Duration(i) * 2 * time.Second) // Exponential backoff
		}

		lastErr = operation()
		if lastErr == nil {
			return nil
		}

		// Check if it's a database error that shouldn't be retried
		if strings.Contains(lastErr.Error(), "Unknown column") && strings.Contains(lastErr.Error(), "fieldname") {
			log.Printf("Database schema error detected, not retrying: %v", lastErr)
			return lastErr
		}

		// Check if it's a validation error that shouldn't be retried
		if strings.Contains(lastErr.Error(), "ValidationError") || strings.Contains(lastErr.Error(), "PermissionError") {
			log.Printf("Validation/Permission error detected, not retrying: %v", lastErr)
			return lastErr
		}

		log.Printf("Operation failed (attempt %d/%d): %v", i+1, maxRetries, lastErr)
	}

	return fmt.Errorf("operation failed after %d retries. Last error: %v", maxRetries, lastErr)
}

// ERPNextResponse represents a response from ERPNext
type ERPNextResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error string      `json:"_error,omitempty"`
}

// CreateJournalEntry creates a journal entry in ERPNext
func (s *ERPNextService) CreateJournalEntry(entry map[string]interface{}) (string, error) {
	docType := "Journal Entry"
	return s.createDocument(docType, entry)
}

// CreateSalesInvoice creates a sales invoice in ERPNext
func (s *ERPNextService) CreateSalesInvoice(invoice map[string]interface{}) (string, error) {
	docType := "Sales Invoice"
	return s.createDocument(docType, invoice)
}

// CreatePurchaseInvoice creates a purchase invoice in ERPNext
func (s *ERPNextService) CreatePurchaseInvoice(invoice map[string]interface{}) (string, error) {
	docType := "Purchase Invoice"
	return s.createDocument(docType, invoice)
}

// CreatePaymentEntry creates a payment entry in ERPNext
func (s *ERPNextService) CreatePaymentEntry(payment map[string]interface{}) (string, error) {
	docType := "Payment Entry"
	return s.createDocument(docType, payment)
}

// GetGeneralLedger retrieves general ledger entries from ERPNext
func (s *ERPNextService) GetGeneralLedger(from, to string, filters map[string]interface{}) ([]interface{}, error) {
	endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)

	// Prepare report parameters
	reportParams := map[string]interface{}{
		"report_name": "General Ledger",
		"filters": map[string]interface{}{
			"from_date": from,
			"to_date":   to,
			"company":   "PT. GTI",
		},
	}

	// Add additional filters
	for k, v := range filters {
		reportParams["filters"].(map[string]interface{})[k] = v
	}

	// Convert to JSON
	jsonData, err := json.Marshal(reportParams)
	if err != nil {
		return nil, err
	}

	// Create request
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Send request
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Parse response
	var response struct {
		Message struct {
			Result map[string]interface{} `json:"result"`
		} `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	// Extract result
	result, ok := response.Message.Result["result"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response format")
	}

	return result, nil
}

// GetFinancialStatements retrieves financial statements from ERPNext
func (s *ERPNextService) GetFinancialStatements(reportType, period, fiscalYear string) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)

	// Determine report name based on type
	reportName := ""
	switch reportType {
	case "balance_sheet":
		reportName = "Balance Sheet"
	case "profit_loss":
		reportName = "Profit and Loss Statement"
	case "cash_flow":
		reportName = "Cash Flow"
	default:
		return nil, fmt.Errorf("invalid report type: %s", reportType)
	}

	// Prepare report parameters
	reportParams := map[string]interface{}{
		"report_name": reportName,
		"filters": map[string]interface{}{
			"company":           "PT. GTI",
			"period_start_date": period,
			"fiscal_year":       fiscalYear,
		},
	}

	// Convert to JSON
	jsonData, err := json.Marshal(reportParams)
	if err != nil {
		return nil, err
	}

	// Create request
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Send request
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Parse response
	var response struct {
		Message struct {
			Result map[string]interface{} `json:"result"`
		} `json:"message"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return response.Message.Result, nil
}

// ProfitAndLossData me-map hasil P&L Statement dari ERPNext
type ProfitAndLossData struct {
	Result        []map[string]interface{} `json:"result"`
	Columns       []map[string]interface{} `json:"columns"`
	Chart         map[string]interface{}   `json:"chart"`
	ReportSummary []map[string]interface{} `json:"report_summary"`
	ExecutionTime float64                  `json:"execution_time"`
}

// Helper function to determine periodicity and filter type based on date range
func determinePeriodicity(startDate, endDate string) (string, string) {
	start, err1 := time.Parse("2006-01-02", startDate)
	end, err2 := time.Parse("2006-01-02", endDate)

	if err1 != nil || err2 != nil {
		// Default to yearly if parsing fails
		return "Yearly", "Fiscal Year"
	}

	// Calculate the difference in days
	diff := end.Sub(start).Hours() / 24

	// If range is more than 365 days, use yearly
	if diff > 365 {
		return "Yearly", "Fiscal Year"
	}

	// If range is exactly one month or less, use monthly
	if diff <= 31 {
		return "Monthly", "Date Range"
	}

	// If range is more than a month but less than a year, use quarterly
	if diff <= 120 {
		return "Quarterly", "Date Range"
	}

	// Default to yearly for ranges between 4 months and 1 year
	return "Yearly", "Date Range"
}

// getProfitAndLossWithFiscalYear is a fallback method that uses Fiscal Year filter
// instead of Date Range when the primary method fails due to fiscal year issues
func (s *ERPNextService) getProfitAndLossWithFiscalYear(company, periodStart, periodEnd string) (*ProfitAndLossData, error) {
	log.Printf("🔄 Fallback: Fetching P&L with Fiscal Year filter for company: %s, period: %s to %s", company, periodStart, periodEnd)

	// Extract year from periodStart
	year := strings.Split(periodStart, "-")[0]

	// Use Fiscal Year filter instead of Date Range
	filters := map[string]interface{}{
		"company":                      company,
		"filter_based_on":              "Fiscal Year",
		"from_fiscal_year":             year,
		"to_fiscal_year":               year,
		"periodicity":                  "Yearly",
		"cost_center":                  []string{},
		"project":                      []string{},
		"selected_view":                "Report",
		"accumulated_values":           1,
		"include_default_book_entries": 1,
	}

	// Convert filters to JSON string
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("marshal P&L fiscal year filters: %w", err)
	}

	// Create URL with query parameters
	baseURL := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)
	params := url.Values{}
	params.Set("report_name", "Profit and Loss Statement")
	params.Set("filters", string(filtersJSON))
	params.Set("ignore_prepared_report", "false")
	params.Set("is_tree", "true")
	params.Set("parent_field", "parent_account")
	params.Set("are_default_filters", "false")
	params.Set("_", fmt.Sprintf("%d", time.Now().UnixMilli())) // Cache buster

	fullURL := baseURL + "?" + params.Encode()

	log.Printf("🔄 Fallback P&L Request URL: %s", fullURL)
	log.Printf("🔄 Fallback P&L Request filters: %s", string(filtersJSON))

	// Create GET request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create fallback P&L request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exec fallback P&L request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("🔄 Fallback P&L Response status: %d", resp.StatusCode)

	// Read response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read fallback P&L response body: %w", err)
	}

	// Check for error status codes
	if resp.StatusCode >= 400 {
		log.Printf("❌ Fallback P&L also failed (status %d): %s", resp.StatusCode, string(respBody))

		// If even fiscal year approach fails, return empty result instead of error
		log.Printf("🚨 Both Date Range and Fiscal Year approaches failed, returning empty P&L data")
		return &ProfitAndLossData{
			Result:  []map[string]interface{}{},
			Columns: []map[string]interface{}{},
		}, nil
	}

	log.Printf("✅ Fallback P&L Request successful!")

	// Process the response using the same logic as the main function
	// First, let's see what the raw structure looks like
	var rawResponse map[string]interface{}
	if err := json.Unmarshal(respBody, &rawResponse); err == nil {
		if message, ok := rawResponse["message"]; ok {
			if msgMap, isMap := message.(map[string]interface{}); isMap {
				// Create a ProfitAndLossData from the message content
				plData := &ProfitAndLossData{}

				if result, hasResult := msgMap["result"]; hasResult {
					if resultSlice, ok := result.([]interface{}); ok {
						plData.Result = make([]map[string]interface{}, len(resultSlice))
						for i, item := range resultSlice {
							if itemMap, ok := item.(map[string]interface{}); ok {
								plData.Result[i] = itemMap
							}
						}
					}
				}

				if columns, hasColumns := msgMap["columns"]; hasColumns {
					if columnsSlice, ok := columns.([]interface{}); ok {
						plData.Columns = make([]map[string]interface{}, len(columnsSlice))
						for i, col := range columnsSlice {
							if colMap, ok := col.(map[string]interface{}); ok {
								plData.Columns[i] = colMap
							}
						}
					}
				}

				log.Printf("✅ Fallback P&L Statement retrieved successfully. Result count: %d, Columns count: %d", len(plData.Result), len(plData.Columns))
				return plData, nil
			}
		}
	}

	// If parsing fails, return empty result
	return &ProfitAndLossData{
		Result:  []map[string]interface{}{},
		Columns: []map[string]interface{}{},
	}, nil
}

// GetProfitAndLossStatement mengambil Profit and Loss Statement dari ERPNext
// - company: nama atau ID Company di ERPNext
// - periodStart, periodEnd: format "YYYY-MM-DD"
func (s *ERPNextService) GetProfitAndLossStatement(
	company, periodStart, periodEnd string,
) (*ProfitAndLossData, error) {
	log.Printf("🔍 Fetching P&L Statement for company: %s, period: %s to %s", company, periodStart, periodEnd)

	// Validate inputs
	if company == "" {
		return nil, fmt.Errorf("company name cannot be empty")
	}
	if periodStart == "" || periodEnd == "" {
		return nil, fmt.Errorf("period dates cannot be empty")
	}

	// Use GET request with URL parameters based on working example
	// The working format: http://192.168.102.140:8080/api/method/frappe.desk.query_report.run?report_name=...&filters=...

	// Determine periodicity and filter type based on actual date range
	periodicity, filterBasedOn := determinePeriodicity(periodStart, periodEnd)

	// Extract year from periodStart for fiscal year calculations
	year := strings.Split(periodStart, "-")[0]

	// Create filters object with dynamic periodicity and actual date range
	filters := map[string]interface{}{
		"company":                      company,
		"filter_based_on":              filterBasedOn,
		"period_start_date":            periodStart, // Use actual start date
		"period_end_date":              periodEnd,   // Use actual end date
		"from_fiscal_year":             year,
		"to_fiscal_year":               year,
		"periodicity":                  periodicity,
		"cost_center":                  []string{},
		"project":                      []string{},
		"selected_view":                "Report",
		"accumulated_values":           1,
		"include_default_book_entries": 1,
	}

	// Convert filters to JSON string
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("marshal P&L filters: %w", err)
	}

	// Create URL with query parameters
	baseURL := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)
	params := url.Values{}
	params.Set("report_name", "Profit and Loss Statement")
	params.Set("filters", string(filtersJSON))
	params.Set("ignore_prepared_report", "false")
	params.Set("is_tree", "true")
	params.Set("parent_field", "parent_account")
	params.Set("are_default_filters", "false")
	params.Set("_", fmt.Sprintf("%d", time.Now().UnixMilli())) // Cache buster

	fullURL := baseURL + "?" + params.Encode()

	log.Printf("� P&L Request URL: %s", fullURL)
	log.Printf("📤 P&L Request filters: %s", string(filtersJSON))

	// Create GET request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create P&L request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Accept", "application/json")

	log.Printf("📡 P&L GET Request to: %s", fullURL)

	// Execute request
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exec P&L request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("📡 P&L Response status: %d", resp.StatusCode)

	// Read response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read P&L response body: %w", err)
	}

	// Check for error status codes
	if resp.StatusCode >= 400 {
		log.Printf("❌ ERPNext P&L API error (status %d): %s", resp.StatusCode, string(respBody))

		// Check if it's a FiscalYearError
		if strings.Contains(string(respBody), "FiscalYearError") || strings.Contains(string(respBody), "is not in any active Fiscal Year") {
			log.Printf("🔄 Fiscal year not found, trying with available fiscal year range")

			// Try to get available fiscal years and retry with the current year
			currentYear := time.Now().Year()

			// For future years that don't exist, fallback to current year
			if periodStart > fmt.Sprintf("%d-12-31", currentYear) {
				log.Printf("🔄 Requested year is in the future, using current year %d as fallback", currentYear)
				fallbackStart := fmt.Sprintf("%d-01-01", currentYear)
				fallbackEnd := fmt.Sprintf("%d-12-31", currentYear)
				return s.GetProfitAndLossStatement(company, fallbackStart, fallbackEnd)
			}

			// For past years, try with Fiscal Year filter instead of Date Range
			log.Printf("🔄 Retrying with Fiscal Year filter instead of Date Range")
			return s.getProfitAndLossWithFiscalYear(company, periodStart, periodEnd)
		}

		return nil, fmt.Errorf("ERPNext P&L API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	log.Printf("✅ P&L Request successful!")

	log.Printf("📥 P&L Raw response (first 1000 chars): %s", func() string {
		if len(respBody) > 1000 {
			return string(respBody[:1000]) + "..."
		}
		return string(respBody)
	}())

	// 3. Decode response - try different response structures
	var wrapper struct {
		Message ProfitAndLossData `json:"message"`
	}

	// First, let's see what the raw structure looks like
	var rawResponse map[string]interface{}
	if err := json.Unmarshal(respBody, &rawResponse); err == nil {
		log.Printf("📊 RAW P&L Response structure keys: %v", func() []string {
			keys := make([]string, 0, len(rawResponse))
			for k := range rawResponse {
				keys = append(keys, k)
			}
			return keys
		}())

		// Check different possible locations for the data
		if message, ok := rawResponse["message"]; ok {
			log.Printf("📊 Found 'message' field, type: %T", message)
			if msgMap, isMap := message.(map[string]interface{}); isMap {
				log.Printf("📊 Message field keys: %v", func() []string {
					keys := make([]string, 0, len(msgMap))
					for k := range msgMap {
						keys = append(keys, k)
					}
					return keys
				}())

				// Check for result field in message
				if result, hasResult := msgMap["result"]; hasResult {
					log.Printf("📊 Found 'result' in message, type: %T, length: %d", result, func() int {
						if resultSlice, ok := result.([]interface{}); ok {
							return len(resultSlice)
						}
						return 0
					}())
				}
			}
		}

		// Check if result is at top level
		if result, ok := rawResponse["result"]; ok {
			log.Printf("📊 Found top-level 'result' field, type: %T", result)
		}
	}

	if err := json.Unmarshal(respBody, &wrapper); err != nil {
		log.Printf("❌ Failed to unmarshal as wrapper, trying direct format: %v", err)

		// Try direct format
		var direct ProfitAndLossData
		if err2 := json.Unmarshal(respBody, &direct); err2 != nil {
			log.Printf("❌ Failed to unmarshal as direct format: %v", err2)

			// Try to extract data manually from the raw response
			if rawResponse != nil {
				if message, ok := rawResponse["message"]; ok {
					if msgMap, isMap := message.(map[string]interface{}); isMap {
						// Create a ProfitAndLossData from the message content
						plData := &ProfitAndLossData{}

						if result, hasResult := msgMap["result"]; hasResult {
							if resultSlice, ok := result.([]interface{}); ok {
								plData.Result = make([]map[string]interface{}, len(resultSlice))
								for i, item := range resultSlice {
									if itemMap, ok := item.(map[string]interface{}); ok {
										plData.Result[i] = itemMap
									}
								}
							}
						}

						if columns, hasColumns := msgMap["columns"]; hasColumns {
							if columnsSlice, ok := columns.([]interface{}); ok {
								plData.Columns = make([]map[string]interface{}, len(columnsSlice))
								for i, col := range columnsSlice {
									if colMap, ok := col.(map[string]interface{}); ok {
										plData.Columns[i] = colMap
									}
								}
							}
						}

						if chart, hasChart := msgMap["chart"]; hasChart {
							if chartMap, ok := chart.(map[string]interface{}); ok {
								plData.Chart = chartMap
							}
						}

						if summary, hasSummary := msgMap["report_summary"]; hasSummary {
							if summarySlice, ok := summary.([]interface{}); ok {
								plData.ReportSummary = make([]map[string]interface{}, len(summarySlice))
								for i, sum := range summarySlice {
									if sumMap, ok := sum.(map[string]interface{}); ok {
										plData.ReportSummary[i] = sumMap
									}
								}
							}
						}

						log.Printf("✅ P&L Statement manually parsed. Result count: %d, Columns count: %d",
							len(plData.Result), len(plData.Columns))
						return plData, nil
					}
				}
			}

			return nil, fmt.Errorf("decode P&L response failed: %w", err)
		}

		log.Printf("✅ P&L Statement retrieved using direct format. Result count: %d, Columns count: %d",
			len(direct.Result), len(direct.Columns))
		return &direct, nil
	}

	log.Printf("✅ P&L Statement retrieved successfully. Result count: %d, Columns count: %d",
		len(wrapper.Message.Result), len(wrapper.Message.Columns))

	return &wrapper.Message, nil
}

// StockLedgerData represents Stock Ledger report data from ERPNext
type StockLedgerData struct {
	Result        []map[string]interface{} `json:"result"`
	Columns       []map[string]interface{} `json:"columns"`
	Chart         map[string]interface{}   `json:"chart"`
	ReportSummary []map[string]interface{} `json:"report_summary"`
	ExecutionTime float64                  `json:"execution_time"`
	Message       interface{}              `json:"message"`
	Status        interface{}              `json:"status"`
}

// GetStockLedger fetches Stock Ledger report from ERPNext
// - company: company name in ERPNext
// - fromDate, toDate: date range in format "YYYY-MM-DD"
// - itemCode: optional item code filter
// - warehouse: optional warehouse filter
func (s *ERPNextService) GetStockLedger(company, fromDate, toDate string, itemCode, warehouse string) (*StockLedgerData, error) {
	log.Printf("🔍 Fetching Stock Ledger for company: %s, period: %s to %s", company, fromDate, toDate)

	// Validate inputs
	if company == "" {
		return nil, fmt.Errorf("company name cannot be empty")
	}
	if fromDate == "" || toDate == "" {
		return nil, fmt.Errorf("from_date and to_date cannot be empty")
	}

	// Build filters
	filters := map[string]interface{}{
		"company":   company,
		"from_date": fromDate,
		"to_date":   toDate,
	}

	// Add optional filters
	if itemCode != "" {
		filters["item_code"] = itemCode
	}
	if warehouse != "" {
		filters["warehouse"] = warehouse
	}

	// Build query parameters
	params := url.Values{}
	params.Set("report_name", "Stock Ledger")

	// Convert filters to JSON string
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("marshal filters: %w", err)
	}
	params.Set("filters", string(filtersJSON))

	// Build URL
	fullURL := fmt.Sprintf("%s/method/frappe.desk.query_report.run?%s",
		s.BaseURL, params.Encode())

	log.Printf("📡 Stock Ledger GET Request URL: %s", fullURL)

	// Create GET request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create Stock Ledger request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Accept", "application/json")

	// Execute request
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute Stock Ledger request: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("📡 Stock Ledger Response status: %d", resp.StatusCode)

	// Read response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read Stock Ledger response body: %w", err)
	}

	// Check for error status codes
	if resp.StatusCode >= 400 {
		log.Printf("❌ ERPNext Stock Ledger API error (status %d): %s", resp.StatusCode, string(respBody))
		return nil, fmt.Errorf("ERPNext Stock Ledger API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	log.Printf("✅ Stock Ledger Request successful!")

	// Log raw response (truncated for debugging)
	log.Printf("📥 Stock Ledger Raw response (first 500 chars): %s", func() string {
		if len(respBody) > 500 {
			return string(respBody[:500]) + "..."
		}
		return string(respBody)
	}())

	// Decode response
	var wrapper struct {
		Message StockLedgerData `json:"message"`
	}

	// First, try to see the raw structure
	var rawResponse map[string]interface{}
	if err := json.Unmarshal(respBody, &rawResponse); err == nil {
		log.Printf("📊 Stock Ledger Response structure keys: %v", func() []string {
			keys := make([]string, 0, len(rawResponse))
			for k := range rawResponse {
				keys = append(keys, k)
			}
			return keys
		}())

		// Check if message exists and its structure
		if message, ok := rawResponse["message"]; ok {
			if msgMap, isMap := message.(map[string]interface{}); isMap {
				log.Printf("📊 Message structure keys: %v", func() []string {
					keys := make([]string, 0, len(msgMap))
					for k := range msgMap {
						keys = append(keys, k)
					}
					return keys
				}())
			}
		}
	}

	if err := json.Unmarshal(respBody, &wrapper); err != nil {
		log.Printf("❌ Failed to unmarshal as wrapper, trying direct format: %v", err)

		// Try direct format
		var direct StockLedgerData
		if err2 := json.Unmarshal(respBody, &direct); err2 != nil {
			log.Printf("❌ Failed to unmarshal as direct format: %v", err2)

			// Try to extract data manually from the raw response
			if rawResponse != nil {
				if message, ok := rawResponse["message"]; ok {
					if msgMap, isMap := message.(map[string]interface{}); isMap {
						// Create a StockLedgerData from the message content
						slData := &StockLedgerData{}

						if result, hasResult := msgMap["result"]; hasResult {
							if resultSlice, ok := result.([]interface{}); ok {
								slData.Result = make([]map[string]interface{}, len(resultSlice))
								for i, item := range resultSlice {
									if itemMap, ok := item.(map[string]interface{}); ok {
										slData.Result[i] = itemMap
									}
								}
							}
						}

						if columns, hasColumns := msgMap["columns"]; hasColumns {
							if columnsSlice, ok := columns.([]interface{}); ok {
								slData.Columns = make([]map[string]interface{}, len(columnsSlice))
								for i, col := range columnsSlice {
									if colMap, ok := col.(map[string]interface{}); ok {
										slData.Columns[i] = colMap
									}
								}
							}
						}

						if chart, hasChart := msgMap["chart"]; hasChart {
							if chartMap, ok := chart.(map[string]interface{}); ok {
								slData.Chart = chartMap
							}
						}

						if summary, hasSummary := msgMap["report_summary"]; hasSummary {
							if summarySlice, ok := summary.([]interface{}); ok {
								slData.ReportSummary = make([]map[string]interface{}, len(summarySlice))
								for i, sum := range summarySlice {
									if sumMap, ok := sum.(map[string]interface{}); ok {
										slData.ReportSummary[i] = sumMap
									}
								}
							}
						}

						// Copy other fields
						if executionTime, hasTime := msgMap["execution_time"]; hasTime {
							if timeFloat, ok := executionTime.(float64); ok {
								slData.ExecutionTime = timeFloat
							}
						}

						if msg, hasMsg := msgMap["message"]; hasMsg {
							slData.Message = msg
						}

						if status, hasStatus := msgMap["status"]; hasStatus {
							slData.Status = status
						}

						log.Printf("✅ Stock Ledger manually parsed. Result count: %d, Columns count: %d",
							len(slData.Result), len(slData.Columns))
						return slData, nil
					}
				}
			}

			return nil, fmt.Errorf("decode Stock Ledger response failed: %w", err)
		}

		log.Printf("✅ Stock Ledger retrieved using direct format. Result count: %d, Columns count: %d",
			len(direct.Result), len(direct.Columns))
		return &direct, nil
	}

	log.Printf("✅ Stock Ledger retrieved successfully. Result count: %d, Columns count: %d",
		len(wrapper.Message.Result), len(wrapper.Message.Columns))

	return &wrapper.Message, nil
}

type BalanceSheetData struct {
	Result        []map[string]interface{} `json:"result"`
	Columns       []map[string]interface{} `json:"columns"`
	Chart         map[string]interface{}   `json:"chart"`
	ReportSummary []map[string]interface{} `json:"report_summary"`
	ExecutionTime float64                  `json:"execution_time"`
}

// GetBalanceSheet mengambil Balance Sheet dari ERPNext
// - company: nama atau ID Company di ERPNext
// - asOfDate: format "YYYY-MM-DD"
func (s *ERPNextService) GetBalanceSheet(
	company, asOfDate string,
) (*BalanceSheetData, error) {
	log.Printf("🔍 Fetching Balance Sheet for company: %s, as of: %s", company, asOfDate)

	if company == "" || asOfDate == "" {
		return nil, fmt.Errorf("company and asOfDate cannot be empty")
	}

	year := strings.Split(asOfDate, "-")[0]
	yearStart := year + "-01-01"

	// Determine periodicity and filter type based on date range
	// For Balance Sheet, we typically use year start to asOfDate
	periodicity, filterBasedOn := determinePeriodicity(yearStart, asOfDate)

	// PERBAIKAN: Gunakan filter yang tepat berdasarkan periode
	filters := map[string]interface{}{
		"company":                      company,
		"period_start_date":            yearStart, // Start of fiscal year
		"period_end_date":              asOfDate,  // Actual as of date
		"periodicity":                  periodicity,
		"accumulated_values":           1,
		"include_default_book_entries": 1,
		"from_fiscal_year":             year,
		"to_fiscal_year":               year,
		"selected_view":                "Report",
		"cost_center":                  []string{},
		"project":                      []string{},
		"filter_based_on":              filterBasedOn,
	}

	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("marshal Balance Sheet filters: %w", err)
	}

	params := url.Values{}
	params.Set("report_name", "Balance Sheet")
	params.Set("filters", string(filtersJSON))
	params.Set("is_tree", "true")
	params.Set("parent_field", "parent_account")

	fullURL := fmt.Sprintf("%s/method/frappe.desk.query_report.run?%s", s.BaseURL, params.Encode())
	log.Printf("📊 Balance Sheet Request URL: %s", fullURL)
	log.Printf("📤 Balance Sheet Request filters: %s", string(filtersJSON))

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create Balance Sheet request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Accept", "application/json")

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exec Balance Sheet request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read Balance Sheet response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ ERPNext Balance Sheet API error (status %d): %s", resp.StatusCode, string(respBody))

		// Check if it's a FiscalYearError
		if strings.Contains(string(respBody), "FiscalYearError") || strings.Contains(string(respBody), "is not in any active Fiscal Year") {
			log.Printf("🔄 Fiscal year not found for Balance Sheet, trying fallback")

			// Try to get available fiscal years and retry with the current year
			currentYear := time.Now().Year()

			// For future years that don't exist, fallback to current year
			if asOfDate > fmt.Sprintf("%d-12-31", currentYear) {
				log.Printf("🔄 Requested year is in the future, using current year %d as fallback", currentYear)
				fallbackDate := fmt.Sprintf("%d-12-31", currentYear)
				return s.GetBalanceSheet(company, fallbackDate)
			}

			// For past years, try with Fiscal Year filter instead of Date Range
			log.Printf("🔄 Retrying Balance Sheet with Fiscal Year filter instead of Date Range")
			return s.getBalanceSheetWithFiscalYear(company, asOfDate)
		}

		return nil, fmt.Errorf("ERPNext Balance Sheet API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var wrapper struct {
		Message BalanceSheetData `json:"message"`
	}
	if err := json.Unmarshal(respBody, &wrapper); err != nil {
		log.Printf("❌ Failed to unmarshal Balance Sheet response: %v", err)
		return nil, fmt.Errorf("decode Balance Sheet response failed: %w", err)
	}

	log.Printf("✅ Balance Sheet retrieved successfully. Result count: %d, Columns count: %d",
		len(wrapper.Message.Result), len(wrapper.Message.Columns))

	return &wrapper.Message, nil
}

// getBalanceSheetWithFiscalYear is a fallback method that uses Fiscal Year filter
// instead of Date Range when the primary method fails due to fiscal year issues
func (s *ERPNextService) getBalanceSheetWithFiscalYear(company, asOfDate string) (*BalanceSheetData, error) {
	log.Printf("🔄 Fallback: Fetching Balance Sheet with Fiscal Year filter for company: %s, as of: %s", company, asOfDate)

	year := strings.Split(asOfDate, "-")[0]

	// Use Fiscal Year filter instead of Date Range
	filters := map[string]interface{}{
		"company":                      company,
		"filter_based_on":              "Fiscal Year",
		"from_fiscal_year":             year,
		"to_fiscal_year":               year,
		"periodicity":                  "Yearly",
		"accumulated_values":           1,
		"include_default_book_entries": 1,
		"selected_view":                "Report",
		"cost_center":                  []string{},
		"project":                      []string{},
	}

	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("marshal Balance Sheet fiscal year filters: %w", err)
	}

	params := url.Values{}
	params.Set("report_name", "Balance Sheet")
	params.Set("filters", string(filtersJSON))
	params.Set("is_tree", "true")
	params.Set("parent_field", "parent_account")

	fullURL := fmt.Sprintf("%s/method/frappe.desk.query_report.run?%s", s.BaseURL, params.Encode())
	log.Printf("🔄 Fallback Balance Sheet Request URL: %s", fullURL)
	log.Printf("🔄 Fallback Balance Sheet Request filters: %s", string(filtersJSON))

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create fallback Balance Sheet request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Accept", "application/json")

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exec fallback Balance Sheet request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read fallback Balance Sheet response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ Fallback Balance Sheet also failed (status %d): %s", resp.StatusCode, string(respBody))

		// If even fiscal year approach fails, return empty result instead of error
		log.Printf("🚨 Both Date Range and Fiscal Year approaches failed, returning empty Balance Sheet data")
		return &BalanceSheetData{
			Result:  []map[string]interface{}{},
			Columns: []map[string]interface{}{},
		}, nil
	}

	log.Printf("✅ Fallback Balance Sheet Request successful!")

	var wrapper struct {
		Message BalanceSheetData `json:"message"`
	}
	if err := json.Unmarshal(respBody, &wrapper); err != nil {
		log.Printf("❌ Failed to unmarshal fallback Balance Sheet response: %v", err)

		// If parsing fails, return empty result instead of error
		return &BalanceSheetData{
			Result:  []map[string]interface{}{},
			Columns: []map[string]interface{}{},
		}, nil
	}

	log.Printf("✅ Fallback Balance Sheet retrieved successfully. Result count: %d, Columns count: %d",
		len(wrapper.Message.Result), len(wrapper.Message.Columns))

	return &wrapper.Message, nil
}

// GetCompanyByUser retrieves company information based on user ID/GTIP ID
// Note: This function assumes you have a custom field in ERPNext Company doctype to link to GTIP user ID
func (s *ERPNextService) GetCompanyByUser(userID string) (map[string]interface{}, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	log.Printf("🔍 Fetching company for user from ERPNext: %s", userID)

	// Query companies where the user is associated
	// This assumes there's a custom field "gtip_user_id" or similar in Company doctype
	endpoint := fmt.Sprintf("%s/method/frappe.client.get_list", s.BaseURL)

	// Prepare filters to find company associated with the user
	filters := map[string]interface{}{
		"doctype": "Company",
		"filters": map[string]interface{}{
			// Assuming you have a custom field "gtip_user_id" in ERPNext Company doctype
			// that stores the GTIP user ID. Adjust this field name based on your ERPNext setup
			"gtip_user_id": userID,
		},
		"fields": []string{"name", "company_name", "abbr", "default_currency", "country", "gtip_user_id"},
		"limit":  1,
	}

	jsonData, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		log.Printf("ERPNext API error when fetching company for user %s: %s", userID, string(body))
		return nil, fmt.Errorf("failed to fetch company for user: %s", string(body))
	}

	var response struct {
		Message []map[string]interface{} `json:"message"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Message) == 0 {
		log.Printf("No company found in ERPNext for user: %s", userID)
		return nil, fmt.Errorf("no company found for user: %s", userID)
	}

	company := response.Message[0]
	log.Printf("✅ Found company in ERPNext for user %s: %s", userID, company["company_name"])
	return company, nil
}

// GetUserCompanies retrieves all companies associated with a user ID from ERPNext
func (s *ERPNextService) GetUserCompanies(userID string) ([]map[string]interface{}, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	log.Printf("🔍 Fetching all companies for user from ERPNext: %s", userID)

	endpoint := fmt.Sprintf("%s/method/frappe.client.get_list", s.BaseURL)

	// Prepare filters to find all companies associated with the user
	filters := map[string]interface{}{
		"doctype": "Company",
		"filters": map[string]interface{}{
			"gtip_user_id": userID,
		},
		"fields":   []string{"name", "company_name", "abbr", "default_currency", "country", "creation", "modified", "gtip_user_id"},
		"order_by": "creation desc",
	}

	jsonData, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		log.Printf("ERPNext API error when fetching companies for user %s: %s", userID, string(body))
		return nil, fmt.Errorf("failed to fetch companies for user: %s", string(body))
	}

	var response struct {
		Message []map[string]interface{} `json:"message"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	log.Printf("✅ Found %d companies in ERPNext for user %s", len(response.Message), userID)
	return response.Message, nil
}

// TestProfitAndLossConnection tests P&L report access with simpler payload
func (s *ERPNextService) TestProfitAndLossConnection(company string) (map[string]interface{}, error) {
	log.Printf("🧪 Testing P&L connection for company: %s", company)

	// Try different payload formats - fiscal year approach like in the screenshot
	payloads := []map[string]interface{}{
		// First try: Exactly match the screenshot settings
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":                      company,
				"fiscal_year":                  "2025",
				"periodicity":                  "Yearly",
				"accumulated_values":           1,
				"include_default_book_entries": 1,
			},
		},
		// Second try: Use from/to dates covering full 2025
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":                      company,
				"from_date":                    "2025-01-01",
				"to_date":                      "2025-12-31",
				"periodicity":                  "Yearly",
				"accumulated_values":           1,
				"include_default_book_entries": 1,
			},
		},
		// Third try: Use current date range (since GL entries exist in 2025)
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":                      company,
				"from_date":                    "2025-01-01",
				"to_date":                      "2025-08-15", // Current date
				"periodicity":                  "Yearly",
				"accumulated_values":           1,
				"include_default_book_entries": 1,
			},
		},
		// Fourth try: Add presentation_currency
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":                      company,
				"fiscal_year":                  "2025",
				"periodicity":                  "Yearly",
				"accumulated_values":           1,
				"include_default_book_entries": 1,
				"presentation_currency":        "IDR",
			},
		},
		// Fifth try: Minimal approach
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company": company,
			},
		},
	}

	for i, payload := range payloads {
		log.Printf("🧪 Trying P&L payload format %d: %+v", i+1, payload)

		body, _ := json.Marshal(payload)
		endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)

		req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

		resp, err := s.Client.Do(req)
		if err != nil {
			log.Printf("❌ P&L test attempt %d failed: %v", i+1, err)
			continue
		}
		defer resp.Body.Close()

		respBody, _ := ioutil.ReadAll(resp.Body)
		log.Printf("🧪 Test P&L Response attempt %d: %s", i+1, string(respBody))

		var result map[string]interface{}
		json.Unmarshal(respBody, &result)

		// Check if this attempt has data
		if msg, ok := result["message"]; ok {
			if msgMap, isMap := msg.(map[string]interface{}); isMap {
				if doc, hasDoc := msgMap["doc"]; hasDoc && doc != nil {
					log.Printf("✅ Found data with payload format %d!", i+1)
					return result, nil
				}
				if resultData, hasResult := msgMap["result"]; hasResult {
					if resultSlice, ok := resultData.([]interface{}); ok && len(resultSlice) > 0 {
						log.Printf("✅ Found result data with payload format %d!", i+1)
						return result, nil
					}
				}
			}
		}

		log.Printf("⚠️ Payload format %d returned no data, trying next...", i+1)
	}

	// If we get here, return the last result
	var finalResult map[string]interface{}
	if len(payloads) > 0 {
		body, _ := json.Marshal(payloads[0])
		endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)
		req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
		resp, _ := s.Client.Do(req)
		if resp != nil {
			defer resp.Body.Close()
			respBody, _ := ioutil.ReadAll(resp.Body)
			json.Unmarshal(respBody, &finalResult)
		}
	}

	return finalResult, nil
}

// TestConnection tests the connection to ERPNext
func (s *ERPNextService) TestConnection() (bool, error) {
	log.Printf("Testing ERPNext connection to %s", s.BaseURL)

	// First validate credentials
	valid, result, err := s.ValidateCredentials()
	if err != nil {
		log.Printf("Credentials validation failed: %v", err)
	} else if valid {
		log.Printf("Credentials valid! User: %v", result)
		return true, nil
	}

	// Fallback to simple ping if credential validation fails
	log.Printf("Falling back to simple ping test")
	endpoint := fmt.Sprintf("%s/method/ping", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		log.Printf("Failed to create ping request: %v", err)
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Set a timeout for the request
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	// Send request
	log.Printf("Sending ping request to %s", endpoint)
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// Parse response to ensure it's valid
	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return false, fmt.Errorf("failed to parse response: %w", err)
	}

	return true, nil
}

// ValidateCredentials checks if the ERPNext credentials are valid
func (s *ERPNextService) ValidateCredentials() (bool, map[string]interface{}, error) {
	// Try to fetch user info as a simple validation
	endpoint := fmt.Sprintf("%s/method/frappe.auth.get_logged_user", s.BaseURL)
	log.Printf("Validating ERPNext credentials with endpoint: %s", endpoint)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		log.Printf("Error creating validation request: %v", err)
		return false, nil, err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Send request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Validation request failed: %v", err)
		return false, nil, err
	}
	defer resp.Body.Close()

	// Parse response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("Failed to parse validation response: %v", err)
		return false, nil, err
	}

	// Check if the response contains a message indicating successful authentication
	log.Printf("Validation response: %v", result)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, result, nil
	}

	return false, result, fmt.Errorf("invalid credentials (status: %d)", resp.StatusCode)
}

// Helper to create a document in ERPNext
func (s *ERPNextService) createDocument(docType string, data map[string]interface{}) (string, error) {
	endpoint := fmt.Sprintf("%s/resource/%s", s.BaseURL, docType)

	log.Printf("Creating ERPNext document of type '%s' at endpoint: %s", docType, endpoint)

	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("Error marshaling document data: %v", err)
		return "", err
	}

	// Implement retry mechanism
	maxRetries := 3
	var lastErr error
	var resp *http.Response

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
		if err != nil {
			log.Printf("Error creating HTTP request: %v", err)
			return "", err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

		log.Printf("Attempt %d of %d to create document in ERPNext", attempt, maxRetries)
		resp, err = s.Client.Do(req)

		// If successful, break out of retry loop
		if err == nil {
			break
		}

		lastErr = err
		log.Printf("Error on attempt %d: %v", attempt, err)

		// If not the last attempt, wait before retrying
		if attempt < maxRetries {
			// Exponential backoff: 2s, 4s, 8s, etc.
			waitTime := time.Duration(1<<uint(attempt)) * time.Second
			log.Printf("Waiting %v before retry...", waitTime)
			time.Sleep(waitTime)
		}
	}

	// If all attempts failed, return the last error
	if resp == nil {
		log.Printf("All %d attempts to create document failed: %v", maxRetries, lastErr)
		return "", fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
	}

	defer resp.Body.Close()

	// Read the response body for logging
	respBody, _ := ioutil.ReadAll(resp.Body)
	log.Printf("ERPNext create document response (status %d): %s", resp.StatusCode, string(respBody))

	// Need to restore the response body for further processing
	resp.Body = ioutil.NopCloser(bytes.NewBuffer(respBody))

	if resp.StatusCode >= 400 {
		log.Printf("ERPNext API error (%d): %s", resp.StatusCode, string(respBody))
		return "", fmt.Errorf("ERPNext API error (%d): %s", resp.StatusCode, string(respBody))
	}

	var response struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
		Message struct {
			Name string `json:"name"`
		} `json:"message,omitempty"`
		Error string `json:"_error,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		log.Printf("Error decoding response: %v", err)
		return "", fmt.Errorf("error decoding response: %w", err)
	}

	if response.Error != "" {
		log.Printf("ERPNext returned error: %s", response.Error)
		return "", fmt.Errorf("ERPNext error: %s", response.Error)
	}

	// Try to get name from either data or message
	docName := response.Data.Name
	if docName == "" && response.Message.Name != "" {
		docName = response.Message.Name
	}

	if docName == "" {
		log.Printf("WARNING: Document created but name is empty. Response: %s", string(respBody))
		// Try to extract name from the response as a last resort
		re := regexp.MustCompile(`"name":\s*"([^"]+)"`)
		matches := re.FindStringSubmatch(string(respBody))
		if len(matches) > 1 {
			docName = matches[1]
			log.Printf("Extracted document name from response: %s", docName)
		} else {
			return "", fmt.Errorf("document created but name is empty in response")
		}
	}

	return response.Data.Name, nil
}

// CreateDocument creates a document in ERPNext (public wrapper for createDocument)
func (s *ERPNextService) CreateDocument(docType string, data map[string]interface{}) (string, error) {
	return s.createDocument(docType, data)
}

// CreateDocumentWithResponse creates a document in ERPNext and returns the full response
func (s *ERPNextService) CreateDocumentWithResponse(docType string, data map[string]interface{}) ([]byte, error) {
	endpoint := fmt.Sprintf("%s/resource/%s", s.BaseURL, docType)

	log.Printf("Creating ERPNext document of type '%s' at endpoint: %s", docType, endpoint)

	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("Error marshaling document data: %v", err)
		return nil, err
	}

	// Implement retry mechanism
	maxRetries := 3
	var lastErr error
	var resp *http.Response

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
		if err != nil {
			log.Printf("Error creating HTTP request: %v", err)
			return nil, err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

		log.Printf("Attempt %d of %d to create document in ERPNext", attempt, maxRetries)
		resp, err = s.Client.Do(req)

		// If successful, break out of retry loop
		if err == nil {
			break
		}

		lastErr = err
		log.Printf("Error on attempt %d: %v", attempt, err)

		// If not the last attempt, wait before retrying
		if attempt < maxRetries {
			// Exponential backoff: 2s, 4s, 8s, etc.
			waitTime := time.Duration(1<<uint(attempt)) * time.Second
			log.Printf("Waiting %v before retry...", waitTime)
			time.Sleep(waitTime)
		}
	}

	// If all attempts failed, return the last error
	if resp == nil {
		log.Printf("All %d attempts to create document failed: %v", maxRetries, lastErr)
		return nil, fmt.Errorf("failed after %d attempts: %w", maxRetries, lastErr)
	}

	defer resp.Body.Close()

	// Read the response body
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	log.Printf("ERPNext create document response (status %d): %s", resp.StatusCode, string(respBody))

	if resp.StatusCode >= 400 {
		log.Printf("ERPNext API error (%d): %s", resp.StatusCode, string(respBody))
		return nil, fmt.Errorf("ERPNext API error (%d): %s", resp.StatusCode, string(respBody))
	}

	// Check for error in response
	var errorCheck struct {
		Error string `json:"_error,omitempty"`
	}
	if err := json.Unmarshal(respBody, &errorCheck); err == nil && errorCheck.Error != "" {
		log.Printf("ERPNext returned error: %s", errorCheck.Error)
		return nil, fmt.Errorf("ERPNext error: %s", errorCheck.Error)
	}

	return respBody, nil
}

func (s *ERPNextService) CreateStockEntry(item map[string]interface{}, qty float64, warehouse, company string) error {
	itemCode, _ := item["item_code"].(string)
	itemName, _ := item["item_name"]
	description, _ := item["description"].(string)
	uom, _ := item["uom"].(string)
	stockUOM, _ := item["stock_uom"].(string)

	log.Printf("🧾 Preparing stock entry for item: %s, company: %s", itemCode, company)

	// Ambil abbr dari company untuk buat akun-akun
	abbr, err := s.GetCompanyAbbr(company)
	if err != nil {
		return fmt.Errorf("failed to get company abbreviation: %w", err)
	}

	itemEntry := map[string]interface{}{
		"item_code":                 itemCode,
		"item_name":                 itemName,
		"description":               description,
		"qty":                       qty,
		"t_warehouse":               warehouse,
		"uom":                       uom,
		"stock_uom":                 stockUOM,
		"conversion_factor":         1,
		"expense_account":           fmt.Sprintf("Cost of Goods Sold - %s", abbr),
		"cost_center":               fmt.Sprintf("Main - %s", abbr),
		"allow_zero_valuation_rate": 1,
	}

	doc := map[string]interface{}{
		"doctype":          "Stock Entry",
		"stock_entry_type": "Material Receipt",
		"company":          company,
		"posting_date":     time.Now().Format("2006-01-02"),
		"items":            []map[string]interface{}{itemEntry},
	}

	log.Printf("📦 Creating Stock Entry document for company: %s", company)
	docName, err := s.CreateDocument("Stock Entry", doc)
	if err != nil {
		return fmt.Errorf("failed to create stock entry: %w", err)
	}

	log.Printf("✅ Stock entry created for item %s (qty: %.2f) in %s", itemCode, qty, warehouse)

	if err := s.SubmitDocument("Stock Entry", docName); err != nil {
		return fmt.Errorf("failed to submit stock entry: %w", err)
	}

	log.Printf("🚚 Stock entry submitted successfully: %s", docName)
	return nil
}

func (s *ERPNextService) ItemExists(itemCode string) (bool, error) {
	endpoint := fmt.Sprintf("%s/resource/Item/%s", s.BaseURL, itemCode)
	req, _ := http.NewRequest("GET", endpoint, nil)
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		return true, nil
	}
	if resp.StatusCode == 404 {
		return false, nil
	}

	body, _ := ioutil.ReadAll(resp.Body)
	return false, fmt.Errorf("error checking item: %s", string(body))
}

func (s *ERPNextService) CreateItem(item map[string]interface{}) error {
	// Check if the incoming item code already has "DEF" in it - this might indicate a problem
	if existingCode, ok := item["item_code"].(string); ok && existingCode != "" {
		if strings.Contains(existingCode, "-DEF-") {
			log.Printf("⚠️ WARNING: Incoming item code '%s' contains default placeholder. Will regenerate.", existingCode)
			// Force regeneration by setting to empty
			item["item_code"] = ""
		}
	}

	// Auto-generate item_code if not provided
	itemCode, _ := item["item_code"].(string)
	if itemCode == "" {
		itemName, _ := item["item_name"].(string)

		// Extract company abbreviation from warehouse if available
		companyAbbr := ""
		if wh, ok := item["warehouse"].(string); ok && wh != "" {
			// Extract from warehouse format: "Stores - ABR"
			parts := strings.Split(wh, " - ")
			if len(parts) == 2 {
				companyAbbr = parts[1]
			}
		}

		// If company is provided directly, get its abbreviation
		if companyName, ok := item["company"].(string); ok && companyName != "" && companyAbbr == "" {
			var err error
			companyAbbr, err = s.GetCompanyAbbr(companyName)
			if err != nil {
				log.Printf("❌ Failed to get abbreviation for company '%s': %v", companyName, err)
				return fmt.Errorf("company abbreviation is required but could not be obtained: %w", err)
			}
		}

		// Company abbreviation is required
		if companyAbbr == "" {
			return fmt.Errorf("company abbreviation is required for item code generation")
		}

		if itemName != "" {
			// Generate item code based on item name and company
			itemCode = utils.GenerateItemCodeFromName(itemName, companyAbbr)
		} else {
			// Generate generic item code with company abbreviation
			itemCode = utils.GenerateItemCodeWithCompany(companyAbbr)
		}
		log.Printf("🔄 Auto-generated item_code: %s with company abbreviation: %s", itemCode, companyAbbr)

		// Set the item_code in the original item map for logging purposes
		item["item_code"] = itemCode
		// Also ensure company_abbr is set for debugging
		item["company_abbr"] = companyAbbr
	}

	itemData := map[string]interface{}{
		"doctype":            "Item",
		"item_code":          itemCode,
		"item_name":          item["item_name"],
		"stock_uom":          item["uom"],
		"uom":                item["uom"],
		"is_stock_item":      item["is_stock_item"],
		"description":        item["description"],
		"item_group":         "Products",
		"default_warehouse":  item["warehouse"],
		"is_fixed_asset":     item["is_fixed_asset"],
		"asset_category":     item["asset_category"],
		"asset_name":         item["asset_name"],
		"asset_quantity":     item["asset_quantity"], // Add asset_quantity field
		"useful_life_months": item["useful_life_months"],
		"company":            item["company"], // Ensure company is passed to the item
	}

	// Tambahkan expense_account jika warehouse dan company abbr tersedia
	if wh, ok := item["warehouse"].(string); ok && wh != "" {
		// Coba tebak nama company dari warehouse, format: "Stores - ABR"
		parts := strings.Split(wh, " - ")
		abbr := ""
		if len(parts) == 2 {
			abbr = parts[1]
		}

		// Use the explicitly determined company abbreviation if available
		if companyAbbr, ok := item["company_abbr"].(string); ok && companyAbbr != "" {
			abbr = companyAbbr
		}

		if abbr != "" {
			itemData["expense_account"] = fmt.Sprintf("Cost of Goods Sold - %s", abbr)
		}
	}

	log.Printf("📋 Creating item with final data: item_code=%s, company=%v, company_abbr=%v",
		itemData["item_code"], itemData["company"], item["company_abbr"])

	_, err := s.CreateDocument("Item", itemData)
	if err != nil {
		return fmt.Errorf("failed to create item %v: %w", item["item_code"], err)
	}
	log.Printf("✅ Created missing item: %v", item["item_code"])
	return nil
}

// CreateUOM creates a new Unit of Measure in ERPNext
func (s *ERPNextService) CreateUOM(uomName string) (string, error) {
	uomData := map[string]interface{}{
		"doctype":              "UOM",
		"uom_name":             uomName,
		"must_be_whole_number": 0,
		"is_default":           0,
	}

	uomDocName, err := s.CreateDocument("UOM", uomData)
	if err != nil {
		return "", fmt.Errorf("failed to create UOM %s: %w", uomName, err)
	}

	log.Printf("✅ Created UOM: %s", uomName)
	return uomDocName, nil
}

// createStockEntryForItems creates a Material Receipt for missing stock
func (s *ERPNextService) createStockEntryForItems(items []map[string]interface{}, warehouse string) error {
	entry := map[string]interface{}{
		"doctype":          "Stock Entry",
		"stock_entry_type": "Material Receipt",
		"posting_date":     time.Now().Format("2006-01-02"),
		"items":            []map[string]interface{}{},
	}

	for _, item := range items {
		qty, _ := item["qty"].(float64)
		itemCode, _ := item["item_code"].(string)
		uom, _ := item["uom"].(string)

		entry["items"] = append(entry["items"].([]map[string]interface{}), map[string]interface{}{
			"item_code":   itemCode,
			"qty":         qty,
			"uom":         uom,
			"stock_uom":   uom,
			"t_warehouse": warehouse,
		})
	}

	name, err := s.CreateDocument("Stock Entry", entry)
	if err != nil {
		return fmt.Errorf("failed to create Stock Entry: %w", err)
	}

	if err := s.SubmitDocument("Stock Entry", name); err != nil {
		return fmt.Errorf("failed to submit Stock Entry: %w", err)
	}

	log.Printf("✅ Stock Entry created and submitted: %s", name)
	return nil
}

func (s *ERPNextService) CreateCompanyIfNotExists(userID, fullName string, companyName string) error {
	if userID == "" || fullName == "" {
		return fmt.Errorf("userID and fullName cannot be empty")
	}

	// Jika nama perusahaan tidak disediakan, gunakan format default
	if companyName == "" {
		// Format: 8-char prefix of userID + full name
		shortID := userID
		if len(userID) >= 8 {
			shortID = userID[:8]
		}
		companyName = fmt.Sprintf("%s - %s", shortID, fullName)
	}

	// Check if company exists
	endpoint := fmt.Sprintf("%s/resource/Company/%s", s.BaseURL, companyName)
	req, _ := http.NewRequest("GET", endpoint, nil)
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err == nil && resp.StatusCode == 200 {
		// Company exists, no need to create
		resp.Body.Close()
		log.Printf("✅ Company already exists: %s", companyName)
		return nil
	}
	if resp != nil {
		resp.Body.Close()
	}

	// Company does not exist, create it
	payload := map[string]interface{}{
		"doctype":          "Company",
		"company_name":     companyName,
		"default_currency": "IDR",
		"country":          "Indonesia", // Default to Indonesia, adjust as needed
	}

	log.Printf("Creating new company in ERPNext: %s", companyName)
	_, err = s.CreateDocument("Company", payload)
	if err != nil {
		return fmt.Errorf("failed to create company: %w", err)
	}

	log.Printf("✅ Company created successfully: %s", companyName)
	return nil
}

func (s *ERPNextService) GetCompanyAbbr(companyName string) (string, error) {
	if companyName == "" {
		return "", fmt.Errorf("company name cannot be empty")
	}

	// Check memory cache first
	if cached, found := s.CompanyAbbreviationCache.Get(companyName); found {
		log.Printf("📋 Using cached abbreviation for '%s': %s", companyName, cached)
		return cached, nil
	}

	// Check if circuit breaker is open
	if s.CircuitBreaker.IsOpen() {
		log.Printf("⚠️ Circuit breaker is open, using fallback for '%s'", companyName)
		fallback := s.generateFallbackAbbreviation(companyName)
		s.CompanyAbbreviationCache.Set(companyName, fallback, true)
		return fallback, nil
	}

	endpoint := fmt.Sprintf("%s/resource/Company/%s", s.BaseURL, url.PathEscape(companyName))
	log.Printf("🔎 Fetching abbreviation for company: %s", companyName)

	var abbreviation string
	err := s.CircuitBreaker.Call(context.Background(), func() error {
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

		resp, err := s.Client.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 400 {
			body, _ := ioutil.ReadAll(resp.Body)
			return fmt.Errorf("failed to fetch company data: %s", string(body))
		}

		var response struct {
			Data struct {
				Abbr string `json:"abbr"`
			} `json:"data"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}

		if response.Data.Abbr == "" {
			return fmt.Errorf("company abbreviation not found in response")
		}

		abbreviation = response.Data.Abbr
		return nil
	})

	if err != nil {
		log.Printf("⚠️ Failed to fetch company abbreviation for '%s': %v", companyName, err)
		// Use fallback and cache it
		fallback := s.generateFallbackAbbreviation(companyName)
		s.CompanyAbbreviationCache.Set(companyName, fallback, true)
		log.Printf("🔄 Using fallback abbreviation: %s", fallback)
		return fallback, nil
	}

	// Cache successful result
	s.CompanyAbbreviationCache.Set(companyName, abbreviation, false)
	log.Printf("✅ Company abbreviation for %s is: %s", companyName, abbreviation)
	return abbreviation, nil
}

// generateFallbackAbbreviation generates abbreviation from company name as fallback
func (s *ERPNextService) generateFallbackAbbreviation(companyName string) string {
	// Remove common prefixes and suffixes
	name := companyName
	name = strings.ReplaceAll(name, "PT ", "")
	name = strings.ReplaceAll(name, "CV ", "")
	name = strings.ReplaceAll(name, "Ltd", "")
	name = strings.ReplaceAll(name, "Inc", "")

	// Split by space and take first letters
	words := strings.Fields(strings.ToUpper(name))
	var abbr strings.Builder

	for i, word := range words {
		if i >= 3 { // Limit to 3 characters max
			break
		}
		if len(word) > 0 {
			abbr.WriteByte(word[0])
		}
	}

	result := abbr.String()
	if result == "" {
		result = "UNK" // Unknown fallback
	}

	return result
}

func (s *ERPNextService) UpdateDocument(docType, docName string, data map[string]interface{}) error {
	endpoint := fmt.Sprintf("%s/resource/%s/%s", s.BaseURL, docType, docName)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal update data: %w", err)
	}

	req, err := http.NewRequest("PUT", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create update request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("update request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("✅ Successfully updated %s %s", docType, docName)
		return nil
	}

	return fmt.Errorf("update failed: %s", string(body))
}

// UpdateCompanyName updates a company name in ERPNext
func (s *ERPNextService) UpdateCompanyName(gtipID, oldName, newName string) error {
	if gtipID == "" || oldName == "" || newName == "" {
		return fmt.Errorf("gtipID, oldName and newName cannot be empty")
	}

	// Check if old company exists
	oldCompanyEndpoint := fmt.Sprintf("%s/resource/Company/%s", s.BaseURL, url.PathEscape(oldName))
	req, _ := http.NewRequest("GET", oldCompanyEndpoint, nil)
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to check old company existence: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		// Old company doesn't exist, create new one with default settings
		log.Printf("Old company '%s' not found in ERPNext, creating new company '%s'", oldName, newName)
		payload := map[string]interface{}{
			"doctype":          "Company",
			"company_name":     newName,
			"default_currency": "IDR",
			"country":          "Indonesia",
		}

		_, err := s.CreateDocument("Company", payload)
		if err != nil {
			return fmt.Errorf("failed to create new company: %w", err)
		}

		log.Printf("✅ New company created successfully: %s", newName)
		return nil
	}

	// Check if new company name already exists
	newCompanyEndpoint := fmt.Sprintf("%s/resource/Company/%s", s.BaseURL, url.PathEscape(newName))
	req, _ = http.NewRequest("GET", newCompanyEndpoint, nil)
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err = s.Client.Do(req)
	if err == nil && resp.StatusCode == 200 {
		resp.Body.Close()
		return fmt.Errorf("company with name '%s' already exists in ERPNext", newName)
	}
	if resp != nil {
		resp.Body.Close()
	}

	// Update the company name using ERPNext's rename functionality
	renameEndpoint := fmt.Sprintf("%s/method/frappe.model.rename_doc.rename_doc", s.BaseURL)
	renameData := map[string]interface{}{
		"doctype": "Company",
		"old":     oldName,
		"new":     newName,
	}

	jsonData, err := json.Marshal(renameData)
	if err != nil {
		return fmt.Errorf("failed to marshal rename data: %w", err)
	}

	req, err = http.NewRequest("POST", renameEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create rename request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err = s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("rename request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("✅ Successfully updated company name from '%s' to '%s' in ERPNext", oldName, newName)
		return nil
	}

	// If rename fails, try updating the company_name field directly
	log.Printf("⚠️ Rename failed, trying direct update: %s", string(body))
	updateData := map[string]interface{}{
		"company_name": newName,
	}

	if err := s.UpdateDocument("Company", oldName, updateData); err != nil {
		return fmt.Errorf("failed to update company name in ERPNext: %w", err)
	}

	log.Printf("✅ Successfully updated company name from '%s' to '%s' in ERPNext using direct update", oldName, newName)
	return nil
}

func (s *ERPNextService) UpdateExpenseAccountToCOGS(docType, docName, abbr string) error {
	log.Printf("📝 Updating expense accounts to COGS for %s - %s", docType, docName)

	doc, err := s.GetDocument(docType, docName)
	if err != nil {
		return fmt.Errorf("failed to fetch document: %w", err)
	}

	itemsRaw, ok := doc["items"].([]interface{})
	if !ok {
		return fmt.Errorf("items field missing or invalid")
	}

	updated := false
	for _, raw := range itemsRaw {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		// Selalu ubah expense_account ke COGS, tidak peduli nilai awalnya
		newExpense := fmt.Sprintf("Cost of Goods Sold - %s", abbr)
		expense, _ := item["expense_account"].(string)
		if expense != newExpense {
			item["expense_account"] = newExpense
			updated = true
			log.Printf("Changing expense account from '%s' to '%s'", expense, newExpense)
		}
	}

	if updated {
		updatePayload := map[string]interface{}{
			"items": itemsRaw,
		}
		if err := s.UpdateDocument(docType, docName, updatePayload); err != nil {
			return fmt.Errorf("failed to update expense_account: %w", err)
		}
		log.Printf("✅ expense_account updated to Cost of Goods Sold - %s", abbr)
	} else {
		log.Printf("ℹ️ No items needed expense_account update")
	}
	return nil
}

// SubmitDocument submits a document by fetching full doc first
func (s *ERPNextService) SubmitDocument(docType, docName string) error {
	if docType == "" || docName == "" {
		return fmt.Errorf("docType and docName must not be empty")
	}

	log.Printf("📝 Submitting document: %s - %s", docType, docName)

	// Step 1: Fetch full document
	fetchedDoc, fetchErr := s.GetDocument(docType, docName)
	if fetchErr != nil {
		return fmt.Errorf("failed to fetch document: %w", fetchErr)
	}

	// Step 2: Submit with 'doc'
	payload := map[string]interface{}{
		"doc": fetchedDoc,
	}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	endpoint := fmt.Sprintf("%s/method/frappe.client.submit", s.BaseURL)
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("submit request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("✅ Document submitted successfully: %s - %s", docType, docName)
		return nil
	}

	// Enhanced error handling using helper function
	errorMsg := string(body)
	log.Printf("[ERPNext][SubmitDocument] ❌ Failed to submit %s %s: %s", docType, docName, errorMsg)

	return s.formatERPNextError(errorMsg, fmt.Sprintf("document submission of %s %s", docType, docName))
}

// SubmitDocumentWithRetry submits a document with retry mechanism for handling temporary ERPNext issues
func (s *ERPNextService) SubmitDocumentWithRetry(docType, docName string, maxRetries int) error {
	return s.RetryWithFallback(func() error {
		return s.SubmitDocument(docType, docName)
	}, maxRetries, fmt.Sprintf("document submission of %s %s", docType, docName))
}

// GetDocument fetches full document by doctype and name
func (s *ERPNextService) GetDocument(docType, docName string) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("%s/resource/%s/%s", s.BaseURL, docType, docName)
	req, _ := http.NewRequest("GET", endpoint, nil)
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch doc failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("fetch doc failed: %s", string(body))
	}

	var res struct {
		Data map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, fmt.Errorf("decode doc failed: %w", err)
	}
	return res.Data, nil
}

// UpdateItemsExpenseAccountToCOGS updates all expense_account fields in a document's items to COGS
// Fungsi ini akan menggantikan fungsi yang lama dengan implementasi yang lebih kuat
func (s *ERPNextService) UpdateItemsExpenseAccountToCOGS(docType, docName, company string) error {
	log.Printf("📝 Updating expense accounts to COGS for %s - %s", docType, docName)

	// Dapatkan abbreviation perusahaan
	abbr, err := s.GetCompanyAbbr(company)
	if err != nil {
		return fmt.Errorf("failed to get company abbreviation: %w", err)
	}

	// Ambil dokumen penuh dari ERPNext
	doc, err := s.GetDocument(docType, docName)
	if err != nil {
		return fmt.Errorf("failed to get document: %w", err)
	}

	itemsRaw, ok := doc["items"].([]interface{})
	if !ok {
		return fmt.Errorf("items field missing or invalid")
	}

	// Jika dokumen sudah disubmit, kita perlu menggunakan pendekatan yang berbeda
	docstatus, _ := doc["docstatus"].(float64)
	if docstatus > 0 {
		log.Printf("⚠️ Document is already submitted (docstatus=%v), using Journal Entry approach", docstatus)

		// Hitung total amount dari semua items untuk Journal Entry
		var totalAmount float64 = 0
		for _, raw := range itemsRaw {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}

			amount, ok := item["amount"].(float64)
			if !ok {
				// Coba parse sebagai string atau integer jika bukan float64
				if amountStr, ok := item["amount"].(string); ok {
					if parsedAmount, err := strconv.ParseFloat(amountStr, 64); err == nil {
						amount = parsedAmount
					}
				} else if amountInt, ok := item["amount"].(int); ok {
					amount = float64(amountInt)
				}
			}

			// Cek apakah expense account adalah "Stock Received But Not Billed"
			expense, _ := item["expense_account"].(string)
			if strings.Contains(expense, "Stock Received But Not Billed") {
				totalAmount += amount
			}
		}

		if totalAmount > 0 {
			// Buat Journal Entry untuk koreksi
			jeID, err := s.CreateCOGSAdjustmentJournalEntry(docType, docName, company, totalAmount)
			if err != nil {
				log.Printf("❌ Failed to create COGS adjustment: %v", err)
				return fmt.Errorf("failed to create COGS adjustment: %w", err)
			}
			log.Printf("✅ Created COGS adjustment Journal Entry: %s for amount: %v", jeID, totalAmount)
		} else {
			log.Printf("ℹ️ No adjustment needed, no items with Stock Received But Not Billed")
		}

		return nil
	}

	// Untuk dokumen draft, kita bisa langsung update
	updated := false
	for _, raw := range itemsRaw {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		// Selalu ubah expense_account ke COGS, tidak peduli nilai awalnya
		newExpense := fmt.Sprintf("Cost of Goods Sold - %s", abbr)
		expense, _ := item["expense_account"].(string)
		if expense != newExpense {
			oldValue := expense
			item["expense_account"] = newExpense
			updated = true
			log.Printf("Changing expense account from '%s' to '%s'", oldValue, newExpense)
		}
	}

	// Update di ERPNext jika ada perubahan
	if updated {
		updatePayload := map[string]interface{}{
			"items": itemsRaw,
		}

		// Tambahkan flag untuk menghindari auto-update dari ERPNext
		// Note: "update_stock" adalah flag penting yang mempengaruhi expense account
		updatePayload["update_stock"] = 0

		if err := s.UpdateDocument(docType, docName, updatePayload); err != nil {
			return fmt.Errorf("failed to update expense_account: %w", err)
		}
		log.Printf("✅ expense_account updated to Cost of Goods Sold - %s", abbr)
	} else {
		log.Printf("ℹ️ No items needed expense_account update")
	}

	return nil
}

func logFailedJSON(prefix string, payload, responseBody []byte, err error) {
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("debug_%s_%s.json", prefix, timestamp)
	data := map[string]interface{}{
		"time":    timestamp,
		"error":   fmt.Sprintf("%v", err),
		"payload": json.RawMessage(payload),
		"response": func() json.RawMessage {
			if responseBody != nil {
				return json.RawMessage(responseBody)
			}
			return nil
		}(),
	}
	fileContent, _ := json.MarshalIndent(data, "", "  ")
	_ = os.WriteFile(filename, fileContent, 0644)
	log.Printf("📦 Saved debug file: %s", filename)
}

func (s *ERPNextService) UpdateDocumentExpenseAccount(docType, docName string) (string, error) {
	log.Printf("🔄 Starting expense account update workflow for %s: %s", docType, docName)

	// Step 0: Get original document & check status
	originalDoc, err := s.GetDocument(docType, docName)
	if err != nil {
		return "", fmt.Errorf("failed to fetch document: %w", err)
	}
	docStatus, _ := originalDoc["docstatus"].(float64)
	if docStatus != 1 {
		return "", fmt.Errorf("document must be submitted (docstatus=1); current: %.0f", docStatus)
	}
	company, _ := originalDoc["company"].(string)
	log.Printf("ℹ️ Document company: %s", company)

	// Step 1: Cancel original
	log.Printf("📝 Step 1: Canceling %s: %s", docType, docName)
	if err := s.CancelDocument(docType, docName); err != nil {
		return "", fmt.Errorf("failed to cancel: %w", err)
	}
	log.Printf("✅ Document canceled successfully")

	// Step 2: Clone document manually
	log.Printf("📝 Step 2: Cloning document manually")
	amendedDoc := cleanForClone(originalDoc, docName)

	// POST new document
	insertEndpoint := fmt.Sprintf("%s/resource/%s", s.BaseURL, url.PathEscape(docType))
	payload, _ := json.Marshal(amendedDoc)
	req, _ := http.NewRequest("POST", insertEndpoint, bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	var newDocName string

	if err != nil || resp.StatusCode >= 400 {
		var body []byte
		if resp != nil {
			body, _ = ioutil.ReadAll(resp.Body)
			resp.Body.Close()
		}
		// Auto-log JSON error lengkap
		logFailedJSON("manual_clone", payload, body, err)
		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
		}
		return "", fmt.Errorf("manual clone failed: HTTP %d %v - %s",
			statusCode, err, string(body))
	}

	body, _ := ioutil.ReadAll(resp.Body)
	resp.Body.Close()

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err == nil {
		if data, ok := result["data"].(map[string]interface{}); ok {
			if name, ok := data["name"].(string); ok && name != "" {
				newDocName = name
				log.Printf("✅ Amendment created via manual clone: %s", newDocName)
			}
		}
	}
	if newDocName == "" {
		// Extra log jika parsing JSON gagal
		logFailedJSON("manual_clone_no_name", payload, body, nil)
		return "", fmt.Errorf("failed to get new document name from clone response")
	}

	// Step 3: Update expense_account to COGS
	log.Printf("📝 Step 3: Updating expense_account to COGS")
	if err := s.UpdateItemsExpenseAccountToCOGS(docType, newDocName, company); err != nil {
		return "", fmt.Errorf("failed to update expense_account: %w", err)
	}

	// Step 4: Submit new document
	log.Printf("📝 Step 4: Submitting %s", newDocName)
	if err := s.SubmitDocument(docType, newDocName); err != nil {
		return "", fmt.Errorf("failed to submit new document: %w", err)
	}

	log.Printf("✅ Completed: original %s canceled; new doc %s created & submitted", docName, newDocName)
	return newDocName, nil
}

func cleanForClone(original map[string]interface{}, amendedFrom string) map[string]interface{} {
	clone := make(map[string]interface{})
	for k, v := range original {
		if k != "name" && k != "creation" && k != "modified" &&
			k != "modified_by" && k != "owner" && k != "docstatus" &&
			k != "idx" && k != "amended_from" && !strings.HasPrefix(k, "workflow_") {
			clone[k] = v
		}
	}
	clone["doctype"] = original["doctype"]
	clone["docstatus"] = 0
	clone["amended_from"] = amendedFrom
	return clone
}

func (s *ERPNextService) CancelDocument(docType, docName string) error {
	endpoint := fmt.Sprintf("%s/method/frappe.client.cancel", s.BaseURL)
	payload := map[string]interface{}{"doctype": docType, "name": docName}
	return s.postWithoutResponse(endpoint, payload)
}

// BulkCancelDocuments cancels multiple documents using ERPNext bulk update API
func (s *ERPNextService) BulkCancelDocuments(docType string, docNames []string) error {
	endpoint := fmt.Sprintf("%s/method/frappe.desk.doctype.bulk_update.bulk_update.submit_cancel_or_update_docs", s.BaseURL)

	// Generate task ID (can be any string identifier)
	taskID := fmt.Sprintf("cancel_%d", time.Now().Unix())

	// Prepare form data
	form := url.Values{}
	form.Add("doctype", docType)
	form.Add("action", "cancel")
	form.Add("task_id", taskID)

	// Convert docNames to JSON array string
	docNamesJSON, err := json.Marshal(docNames)
	if err != nil {
		return fmt.Errorf("failed to marshal docnames: %w", err)
	}
	form.Add("docnames", string(docNamesJSON))

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to cancel documents: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("ERPNext bulk cancel error (%d): %s", resp.StatusCode, string(body))
	}

	log.Printf("✅ Successfully cancelled %d documents of type %s", len(docNames), docType)
	return nil
}

// BulkDeleteDocuments deletes multiple documents using ERPNext bulk delete API
func (s *ERPNextService) BulkDeleteDocuments(docType string, docNames []string) error {
	endpoint := fmt.Sprintf("%s/method/frappe.desk.reportview.delete_items", s.BaseURL)

	// Prepare form data
	form := url.Values{}
	form.Add("doctype", docType)

	// Convert docNames to JSON array string
	docNamesJSON, err := json.Marshal(docNames)
	if err != nil {
		return fmt.Errorf("failed to marshal items: %w", err)
	}
	form.Add("items", string(docNamesJSON))

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete documents: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("ERPNext bulk delete error (%d): %s", resp.StatusCode, string(body))
	}

	log.Printf("🗑️ Successfully deleted %d documents of type %s", len(docNames), docType)
	return nil
}

// CancelAndDeleteDocument cancels and then deletes a single document (combined operation)
func (s *ERPNextService) CancelAndDeleteDocument(docType, docName string) error {
	// Step 1: Cancel the document
	if err := s.BulkCancelDocuments(docType, []string{docName}); err != nil {
		return fmt.Errorf("failed to cancel document %s: %w", docName, err)
	}

	// Step 2: Delete the document
	if err := s.BulkDeleteDocuments(docType, []string{docName}); err != nil {
		return fmt.Errorf("failed to delete document %s: %w", docName, err)
	}

	log.Printf("🗑️ Successfully cancelled and deleted document %s (%s)", docName, docType)
	return nil
}

func (s *ERPNextService) InsertDocument(docType string, data map[string]interface{}) (string, error) {
	endpoint := fmt.Sprintf("%s/api/resource/%s", s.BaseURL, url.PathEscape(docType))

	payload, _ := json.Marshal(data)
	req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to insert: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		// 🔥 Auto-fallback: save to logs folder
		logDir := "logs"
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			os.MkdirAll(logDir, os.ModePerm)
		}
		timestamp := time.Now().Format("20060102_150405")
		fileName := fmt.Sprintf("failed_insert_%s.json", timestamp)
		filePath := filepath.Join(logDir, fileName)

		err := os.WriteFile(filePath, body, 0644)
		if err != nil {
			log.Printf("⚠️ Failed to write failed insert log: %v", err)
		} else {
			log.Printf("📝 Saved failed insert response to: %s", filePath)
		}

		return "", fmt.Errorf("failed to insert: HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Parse normal success response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse insert response: %w", err)
	}

	// ERPNext usually returns: {"data": {"name": "NEW-DOC-NAME"}}
	if dataField, ok := result["data"].(map[string]interface{}); ok {
		if name, ok := dataField["name"].(string); ok && name != "" {
			return name, nil
		}
	}

	return "", fmt.Errorf("could not extract document name from response")
}

func (s *ERPNextService) postWithoutResponse(endpoint string, payload map[string]interface{}) error {
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// ManuallyCloneDocument creates a new document by cloning an existing one
// This is used as a last resort when standard ERPNext amendment methods fail
func (s *ERPNextService) ManuallyCloneDocument(docType, docName string) (string, error) {
	log.Printf("🔄 Manually cloning document %s: %s", docType, docName)

	// Step 1: Get the original document
	originalDoc, err := s.GetDocument(docType, docName)
	if err != nil {
		return "", fmt.Errorf("failed to fetch original document: %w", err)
	}

	// Step 2: Create a new document based on the original
	newDoc := make(map[string]interface{})

	// Step 3: Copy all relevant fields from original to new document
	fieldsToSkip := map[string]bool{
		"name": true, "creation": true, "modified": true,
		"modified_by": true, "owner": true, "docstatus": true,
		"idx": true, "amended_from": true, "cancel_reason": true,
		"amendment_date": true, "submit_error": true,
		"submitted_by": true, "submission_date": true,
	}

	for key, value := range originalDoc {
		// Skip system fields and fields that start with workflow_
		if !fieldsToSkip[key] && !strings.HasPrefix(key, "workflow_") {
			newDoc[key] = value
		}
	}

	// Step 4: Set required fields for the new document
	newDoc["doctype"] = docType
	newDoc["docstatus"] = 0 // Draft status
	newDoc["amended_from"] = docName
	newDoc["amendment_date"] = time.Now().Format("2006-01-02")

	// Handle child tables (like items, taxes, etc.)
	for key, value := range newDoc {
		if childTable, ok := value.([]interface{}); ok {
			newChildTable := make([]interface{}, 0, len(childTable))
			for _, item := range childTable {
				if itemMap, ok := item.(map[string]interface{}); ok {
					newItem := make(map[string]interface{})
					// Copy each item's fields except system fields
					for itemKey, itemValue := range itemMap {
						if !fieldsToSkip[itemKey] && !strings.HasPrefix(itemKey, "workflow_") {
							newItem[itemKey] = itemValue
						}
					}
					// Add the item's doctype if it exists in the original
					if dt, ok := itemMap["doctype"].(string); ok {
						newItem["doctype"] = dt
					}
					newChildTable = append(newChildTable, newItem)
				}
			}
			newDoc[key] = newChildTable
		}
	}

	// Step 5: Insert the new document
	endpoint := fmt.Sprintf("%s/resource/%s", s.BaseURL, url.PathEscape(docType))
	jsonData, err := json.Marshal(newDoc)
	if err != nil {
		return "", fmt.Errorf("failed to marshal new document: %w", err)
	}

	// Add detailed logging
	logDir := "logs"
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		os.MkdirAll(logDir, os.ModePerm)
	}
	timestamp := time.Now().Format("20060102_150405")
	fileName := fmt.Sprintf("manual_clone_payload_%s.json", timestamp)
	filePath := filepath.Join(logDir, fileName)
	if err := os.WriteFile(filePath, jsonData, 0644); err == nil {
		log.Printf("📄 Saved manual clone payload to: %s", filePath)
	}

	// Create and send request
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	// Save response for debugging
	respFileName := fmt.Sprintf("manual_clone_response_%s.json", timestamp)
	respFilePath := filepath.Join(logDir, respFileName)
	if err := os.WriteFile(respFilePath, body, 0644); err == nil {
		log.Printf("📄 Saved manual clone response to: %s", respFilePath)
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("failed to create new document: HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Parse the response to get the new document name
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	// Extract the document name from the response
	// ERPNext usually returns: {"data": {"name": "NEW-DOC-NAME"}}
	if dataField, ok := result["data"].(map[string]interface{}); ok {
		if name, ok := dataField["name"].(string); ok && name != "" {
			log.Printf("✅ Successfully created new document: %s", name)
			return name, nil
		}
	}

	return "", fmt.Errorf("could not extract new document name from response")
}

// SubmitDocumentUsingWorkflow submits a document using the submit_doc method
func (s *ERPNextService) SubmitDocumentUsingWorkflow(docType, docName string) error {
	// Validate inputs
	if docType == "" {
		return fmt.Errorf("document type cannot be empty")
	}

	if docName == "" {
		return fmt.Errorf("document name cannot be empty")
	}

	// Ensure docName doesn't have any spaces (trim if needed)
	docName = strings.TrimSpace(docName)

	log.Printf("Submitting document using submit_doc method: %s - %s", docType, docName)

	// Prepare the request data for document submission using submit_doc
	data := map[string]interface{}{
		"doctype": docType,
		"name":    docName,
		"action":  "Submit",
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("Error marshaling document data for submission: %v", err)
		return err
	}

	// Use the submit_doc endpoint
	endpoint := fmt.Sprintf("%s/method/frappe.client.submit", s.BaseURL)
	log.Printf("Using submit_doc endpoint: %s", endpoint)

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating HTTP request: %v", err)
		return err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Send request
	client := &http.Client{Timeout: 60 * time.Second}
	log.Printf("Sending submit_doc request to ERPNext...")
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("HTTP request failed: %v", err)
		return err
	}
	defer resp.Body.Close()

	// Read response body for logging
	respBody, _ := ioutil.ReadAll(resp.Body)
	log.Printf("ERPNext submit_doc response (status %d): %s", resp.StatusCode, string(respBody))

	// Check response
	if resp.StatusCode >= 400 {
		errorMsg := string(respBody)
		log.Printf("[ERPNext][SubmitDocumentUsingWorkflow] ❌ Failed to submit %s %s: %s", docType, docName, errorMsg)

		return s.formatERPNextError(errorMsg, fmt.Sprintf("document submission using workflow of %s %s", docType, docName))
	}

	// Try to parse the response to check for errors in the JSON
	var response map[string]interface{}
	if err := json.Unmarshal(respBody, &response); err == nil {
		if errMsg, exists := response["_error"].(string); exists && errMsg != "" {
			log.Printf("ERPNext submit_doc error: %s", errMsg)

			return s.formatERPNextError(errMsg, fmt.Sprintf("document submission using workflow of %s %s", docType, docName))
		}
	}

	log.Printf("Document submitted successfully using submit_doc: %s - %s", docType, docName)
	return nil
}

// SubmitDocumentUsingWorkflowWithRetry submits a document using workflow with retry mechanism
func (s *ERPNextService) SubmitDocumentUsingWorkflowWithRetry(docType, docName string, maxRetries int) error {
	return s.RetryWithFallback(func() error {
		return s.SubmitDocumentUsingWorkflow(docType, docName)
	}, maxRetries, fmt.Sprintf("document submission using workflow of %s %s", docType, docName))
}

// CreateCOGSAdjustmentJournalEntry membuat Journal Entry untuk menyesuaikan expense account
// dari Stock Received But Not Billed ke Cost of Goods Sold
func (s *ERPNextService) CreateCOGSAdjustmentJournalEntry(docType, docName, company string, amount float64) (string, error) {
	log.Printf("📝 Creating COGS adjustment Journal Entry for %s - %s", docType, docName)

	// Dapatkan abbreviation perusahaan
	abbr, err := s.GetCompanyAbbr(company)
	if err != nil {
		return "", fmt.Errorf("failed to get company abbreviation: %w", err)
	}

	// Definisikan akun yang terlibat
	stockAccount := fmt.Sprintf("Stock Received But Not Billed - %s", abbr)
	cogsAccount := fmt.Sprintf("Cost of Goods Sold - %s", abbr)

	// Buat Journal Entry untuk penyesuaian
	journalEntry := map[string]interface{}{
		"doctype":      "Journal Entry",
		"posting_date": time.Now().Format("2006-01-02"),
		"company":      company,
		"user_remark":  fmt.Sprintf("COGS Adjustment for %s %s", docType, docName),
		"accounts": []map[string]interface{}{
			{
				"account":                    stockAccount,
				"credit":                     amount,
				"credit_in_account_currency": amount,
				"is_advance":                 "No",
			},
			{
				"account":                   cogsAccount,
				"debit":                     amount,
				"debit_in_account_currency": amount,
				"is_advance":                "No",
			},
		},
	}

	// Buat Journal Entry di ERPNext
	jeName, err := s.CreateDocument("Journal Entry", journalEntry)
	if err != nil {
		return "", fmt.Errorf("failed to create Journal Entry: %w", err)
	}

	// Submit Journal Entry
	if err := s.SubmitDocument("Journal Entry", jeName); err != nil {
		return jeName, fmt.Errorf("failed to submit Journal Entry: %w", err)
	}

	log.Printf("✅ COGS adjustment Journal Entry created and submitted: %s", jeName)
	return jeName, nil
}

// ListAllCompanies mengambil daftar semua company yang ada di ERPNext
func (s *ERPNextService) ListAllCompanies() ([]map[string]interface{}, error) {
	log.Printf("🔍 Listing all companies in ERPNext")

	// Query untuk mengambil semua company
	endpoint := fmt.Sprintf("%s/resource/Company", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters untuk mengambil fields yang dibutuhkan
	q := req.URL.Query()
	q.Add("fields", `["name", "company_name", "abbr", "country", "default_currency"]`)
	q.Add("limit_page_length", "0") // Ambil semua data
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📥 Response status: %s", resp.Status)
	log.Printf("📥 Response body: %s", string(body))

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("✅ Found %d companies", len(result.Data))
	return result.Data, nil
}

// ListAllReports mengambil daftar semua laporan yang tersedia di ERPNext
func (s *ERPNextService) ListAllReports() ([]map[string]interface{}, error) {
	log.Printf("🔍 Listing all reports in ERPNext")

	// Query untuk mengambil semua report
	endpoint := fmt.Sprintf("%s/resource/Report", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters untuk mengambil fields yang dibutuhkan
	q := req.URL.Query()
	q.Add("fields", `["name", "report_name", "report_type", "module", "is_standard"]`)
	q.Add("limit_page_length", "0")                                                // Ambil semua data
	q.Add("filters", `[["name", "like", "%profit%"], ["name", "like", "%loss%"]]`) // Filter untuk P&L reports
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📥 Response status: %s", resp.Status)
	log.Printf("📥 Response body: %s", string(body))

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("✅ Found %d reports", len(result.Data))
	return result.Data, nil
}

// TestAccountStructure checks what accounts exist for a company
func (s *ERPNextService) TestAccountStructure(company string) ([]map[string]interface{}, error) {
	log.Printf("🔍 Testing account structure for company: %s", company)

	// Query untuk mengambil semua accounts untuk company ini
	endpoint := fmt.Sprintf("%s/resource/Account", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters
	q := req.URL.Query()
	q.Add("fields", `["name", "account_name", "account_type", "root_type", "company", "is_group"]`)
	q.Add("filters", fmt.Sprintf(`[["company", "=", "%s"], ["root_type", "in", ["Income", "Expense"]]]`, company))
	q.Add("limit_page_length", "0")
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📥 Response status: %s", resp.Status)
	log.Printf("📥 Response body: %s", string(body))

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("✅ Found %d accounts", len(result.Data))
	return result.Data, nil
}

// TestTransactionData checks if there are any transactions for a company
func (s *ERPNextService) TestTransactionData(company string) (map[string]interface{}, error) {
	log.Printf("🔍 Testing transaction data for company: %s", company)

	// Check Journal Entries for this company
	endpoint := fmt.Sprintf("%s/resource/Journal Entry", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters
	q := req.URL.Query()
	q.Add("fields", `["name", "posting_date", "total_debit", "total_credit", "company"]`)
	q.Add("filters", fmt.Sprintf(`[["company", "=", "%s"], ["posting_date", ">=", "2025-01-01"]]`, company))
	q.Add("limit_page_length", "10") // Limit to 10 untuk test
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📥 Response status: %s", resp.Status)
	log.Printf("📥 Response body: %s", string(body))

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var jeResult struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(body, &jeResult); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Also check GL Entries (General Ledger)
	glEndpoint := fmt.Sprintf("%s/resource/GL Entry", s.BaseURL)

	glReq, err := http.NewRequest("GET", glEndpoint, nil)
	if err != nil {
		return map[string]interface{}{
			"journal_entries": jeResult.Data,
			"je_count":        len(jeResult.Data),
			"gl_entries":      nil,
			"gl_error":        err.Error(),
		}, nil
	}

	glReq.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	glReq.Header.Set("Content-Type", "application/json")

	glQ := glReq.URL.Query()
	glQ.Add("fields", `["name", "posting_date", "account", "debit", "credit", "company"]`)
	glQ.Add("filters", fmt.Sprintf(`[["company", "=", "%s"], ["posting_date", ">=", "2025-01-01"]]`, company))
	glQ.Add("limit_page_length", "10")
	glReq.URL.RawQuery = glQ.Encode()

	glResp, err := client.Do(glReq)
	if err != nil {
		return map[string]interface{}{
			"journal_entries": jeResult.Data,
			"je_count":        len(jeResult.Data),
			"gl_entries":      nil,
			"gl_error":        err.Error(),
		}, nil
	}
	defer glResp.Body.Close()

	glBody, err := io.ReadAll(glResp.Body)
	if err != nil {
		return map[string]interface{}{
			"journal_entries": jeResult.Data,
			"je_count":        len(jeResult.Data),
			"gl_entries":      nil,
			"gl_error":        err.Error(),
		}, nil
	}

	var glResult struct {
		Data []map[string]interface{} `json:"data"`
	}

	json.Unmarshal(glBody, &glResult)

	result := map[string]interface{}{
		"journal_entries": jeResult.Data,
		"je_count":        len(jeResult.Data),
		"gl_entries":      glResult.Data,
		"gl_count":        len(glResult.Data),
		"message":         fmt.Sprintf("Found %d Journal Entries and %d GL Entries", len(jeResult.Data), len(glResult.Data)),
	}

	log.Printf("✅ Transaction check complete: %d JE, %d GL entries", len(jeResult.Data), len(glResult.Data))
	return result, nil
}

// TestGeneralLedgerReport tries to get GL report as alternative to P&L
func (s *ERPNextService) TestGeneralLedgerReport(company string) (map[string]interface{}, error) {
	log.Printf("🔍 Testing General Ledger report for company: %s", company)

	// Try General Ledger report which we know has data
	payload := map[string]interface{}{
		"report_name": "General Ledger",
		"filters": map[string]interface{}{
			"company":   company,
			"from_date": "2025-01-01",
			"to_date":   "2025-12-31",
		},
	}

	body, _ := json.Marshal(payload)
	endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)

	req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := ioutil.ReadAll(resp.Body)
	log.Printf("🧪 GL Report Response: %s", string(respBody))

	var result map[string]interface{}
	json.Unmarshal(respBody, &result)
	return result, nil
}

// ConstructProfitAndLossFromGL creates a P&L report from General Ledger data
func (s *ERPNextService) ConstructProfitAndLossFromGL(company string) (map[string]interface{}, error) {
	log.Printf("🔨 Constructing P&L report from General Ledger data for: %s", company)

	// First get the General Ledger data
	glData, err := s.TestGeneralLedgerReport(company)
	if err != nil {
		return nil, fmt.Errorf("failed to get GL data: %w", err)
	}

	// Extract GL entries from the response
	var glEntries []map[string]interface{}
	if message, ok := glData["message"].(map[string]interface{}); ok {
		if result, ok := message["result"].([]interface{}); ok {
			for _, entry := range result {
				if entryMap, ok := entry.(map[string]interface{}); ok {
					glEntries = append(glEntries, entryMap)
				}
			}
		}
	}

	log.Printf("📊 Processing %d GL entries for P&L construction", len(glEntries))

	// Initialize P&L structure
	plData := map[string]interface{}{
		"income":         map[string]float64{},
		"expenses":       map[string]float64{},
		"total_income":   0.0,
		"total_expenses": 0.0,
		"net_profit":     0.0,
		"source":         "constructed_from_gl",
		"company":        company,
		"period":         "2025-01-01 to 2025-12-31",
	}

	incomeAccounts := make(map[string]float64)
	expenseAccounts := make(map[string]float64)

	// Process each GL entry
	for _, entry := range glEntries {
		account, _ := entry["account"].(string)
		if account == "" || account == "'Opening'" || account == "'Total'" || account == "'Closing (Opening + Total)'" {
			continue // Skip totals and opening entries
		}

		debit := 0.0
		credit := 0.0

		// Handle different number formats
		if d, ok := entry["debit"].(float64); ok {
			debit = d
		} else if d, ok := entry["debit"].(string); ok {
			if parsed, err := strconv.ParseFloat(d, 64); err == nil {
				debit = parsed
			}
		}

		if c, ok := entry["credit"].(float64); ok {
			credit = c
		} else if c, ok := entry["credit"].(string); ok {
			if parsed, err := strconv.ParseFloat(c, 64); err == nil {
				credit = parsed
			}
		}

		// Categorize accounts based on typical P&L structure
		// In ERPNext: Income accounts typically have credits, Expense accounts have debits
		if strings.Contains(strings.ToLower(account), "income") ||
			strings.Contains(strings.ToLower(account), "sales") ||
			strings.Contains(strings.ToLower(account), "revenue") {
			// Income account - credits increase income
			if credit > 0 {
				incomeAccounts[account] = incomeAccounts[account] + credit
			}
			if debit > 0 {
				incomeAccounts[account] = incomeAccounts[account] - debit
			}
		} else if strings.Contains(strings.ToLower(account), "cost") ||
			strings.Contains(strings.ToLower(account), "expense") ||
			strings.Contains(strings.ToLower(account), "goods sold") ||
			account == "Cost of Goods Sold - PEB" {
			// Expense account - debits increase expenses
			if debit > 0 {
				expenseAccounts[account] = expenseAccounts[account] + debit
			}
			if credit > 0 {
				expenseAccounts[account] = expenseAccounts[account] - credit
			}
		}
		// Other accounts (like Creditors, Stock, etc.) are typically balance sheet items
	}

	// Calculate totals
	var totalIncome, totalExpenses float64
	for _, amount := range incomeAccounts {
		totalIncome += amount
	}
	for _, amount := range expenseAccounts {
		totalExpenses += amount
	}

	// Update P&L data
	plData["income"] = incomeAccounts
	plData["expenses"] = expenseAccounts
	plData["total_income"] = totalIncome
	plData["total_expenses"] = totalExpenses
	plData["net_profit"] = totalIncome - totalExpenses

	log.Printf("💰 P&L Summary - Income: %.2f, Expenses: %.2f, Net Profit: %.2f",
		totalIncome, totalExpenses, totalIncome-totalExpenses)

	// Return in a format similar to ERPNext P&L response
	result := map[string]interface{}{
		"message": map[string]interface{}{
			"doc": plData,
			"columns": []map[string]interface{}{
				{"fieldname": "account", "label": "Account", "width": 200},
				{"fieldname": "amount", "label": "Amount (IDR)", "width": 150, "fieldtype": "Currency"},
			},
			"result": []map[string]interface{}{
				{
					"account": "== INCOME ==",
					"amount":  totalIncome,
					"indent":  0,
				},
			},
		},
		"status": "success",
		"source": "constructed_from_general_ledger",
	}

	// Add income accounts to result
	resultData := result["message"].(map[string]interface{})["result"].([]map[string]interface{})
	for account, amount := range incomeAccounts {
		if amount != 0 {
			resultData = append(resultData, map[string]interface{}{
				"account": account,
				"amount":  amount,
				"indent":  1,
			})
		}
	}

	// Add expenses section
	resultData = append(resultData, map[string]interface{}{
		"account": "== EXPENSES ==",
		"amount":  totalExpenses,
		"indent":  0,
	})

	for account, amount := range expenseAccounts {
		if amount != 0 {
			resultData = append(resultData, map[string]interface{}{
				"account": account,
				"amount":  amount,
				"indent":  1,
			})
		}
	}

	// Add net profit
	resultData = append(resultData, map[string]interface{}{
		"account": "== NET PROFIT ==",
		"amount":  totalIncome - totalExpenses,
		"indent":  0,
	})

	// Update the result with the complete data
	resultMessage := result["message"].(map[string]interface{})
	resultMessage["result"] = resultData

	return result, nil
}

// GetBOMsByCompanyName mengambil daftar semua BOM berdasarkan nama company dari ERPNext
func (s *ERPNextService) GetBOMsByCompanyName(companyName string) ([]map[string]interface{}, error) {
	log.Printf("🔍 Getting BOMs for company: %s", companyName)

	// Query untuk mengambil BOM berdasarkan company
	endpoint := fmt.Sprintf("%s/resource/BOM", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters dengan filters untuk company
	q := req.URL.Query()
	q.Add("fields", `["name", "item", "company", "is_active", "is_default", "quantity", "uom"]`)
	q.Add("filters", fmt.Sprintf(`[["company", "=", "%s"]]`, companyName))
	q.Add("limit_page_length", "0") // Ambil semua data
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📥 Response status: %s", resp.Status)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	log.Printf("✅ Found %d BOMs for company %s", len(result.Data), companyName)
	return result.Data, nil
}

// GetAllBOMs mengambil daftar semua BOM dari ERPNext
func (s *ERPNextService) GetAllBOMs() ([]map[string]interface{}, error) {
	log.Printf("🔍 Getting all BOMs from ERPNext")

	// Query untuk mengambil semua BOM
	endpoint := fmt.Sprintf("%s/resource/BOM", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters
	q := req.URL.Query()
	q.Add("fields", `["name", "item", "company", "is_active", "is_default", "quantity", "uom"]`)
	q.Add("limit_page_length", "0") // Ambil semua data
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	log.Printf("📥 Response status: %s", resp.Status)

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []map[string]interface{} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Enrich BOMs with item names
	for i, bom := range result.Data {
		if itemCode, exists := bom["item"]; exists {
			if itemCodeStr, ok := itemCode.(string); ok {
				// Get item name from ERPNext
				if itemName, err := s.getItemNameByCode(itemCodeStr); err == nil {
					result.Data[i]["item_name"] = itemName
				} else {
					log.Printf("Warning: Failed to get item name for %s: %v", itemCodeStr, err)
					result.Data[i]["item_name"] = itemCodeStr // Fallback to item code
				}
			}
		}
	}

	log.Printf("✅ Found %d BOMs total", len(result.Data))
	return result.Data, nil
}

// getItemNameByCode gets item name from ERPNext by item code
func (s *ERPNextService) getItemNameByCode(itemCode string) (string, error) {
	endpoint := fmt.Sprintf("%s/resource/Item/%s", s.BaseURL, itemCode)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Add query parameters to get only item_name field
	q := req.URL.Query()
	q.Add("fields", `["item_name"]`)
	req.URL.RawQuery = q.Encode()

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data struct {
			ItemName string `json:"item_name"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Data.ItemName, nil
}

// ListWorkOrders mengambil daftar semua Work Orders dari ERPNext
func (s *ERPNextService) ListWorkOrders() ([]map[string]interface{}, error) {
	log.Printf("🔍 Listing all Work Orders from ERPNext")

	// Query untuk mengambil semua Work Orders
	endpoint := fmt.Sprintf("%s/resource/Work Order", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters untuk mengambil fields yang dibutuhkan
	q := req.URL.Query()
	q.Add("fields", `["name", "production_item", "item_name", "bom_no", "qty", "status", "company", "source_warehouse", "fg_warehouse", "wip_warehouse", "planned_start_date", "creation", "modified"]`)
	q.Add("limit_page_length", "0") // Ambil semua data
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ ERPNext API error: %d - %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("ERPNext API error: %d - %s", resp.StatusCode, string(body))
	}

	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Printf("✅ Successfully retrieved %d Work Orders from ERPNext", len(response.Data))
	return response.Data, nil
}

// ListWorkOrdersByCompany mengambil daftar Work Orders dari ERPNext berdasarkan company
func (s *ERPNextService) ListWorkOrdersByCompany(company string) ([]map[string]interface{}, error) {
	log.Printf("🔍 Listing Work Orders from ERPNext for company: %s", company)

	// Query untuk mengambil Work Orders berdasarkan company
	endpoint := fmt.Sprintf("%s/resource/Work Order", s.BaseURL)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "token "+s.APIKey+":"+s.Secret)
	req.Header.Set("Content-Type", "application/json")

	// Tambahkan query parameters dengan filter company
	q := req.URL.Query()
	q.Add("fields", `["name", "production_item", "item_name", "bom_no", "qty", "status", "company", "source_warehouse", "fg_warehouse", "wip_warehouse", "planned_start_date", "creation", "modified"]`)
	q.Add("filters", fmt.Sprintf(`[["Work Order","company","=","%s"]]`, company))
	q.Add("limit_page_length", "0") // Ambil semua data
	req.URL.RawQuery = q.Encode()

	log.Printf("📤 GET %s", req.URL.String())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ ERPNext API error: %d - %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("ERPNext API error: %d - %s", resp.StatusCode, string(body))
	}

	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Printf("✅ Successfully retrieved %d Work Orders from ERPNext for company: %s", len(response.Data), company)
	return response.Data, nil
}

// StartWorkOrder starts a work order in ERPNext using make_stock_entry method
func (s *ERPNextService) StartWorkOrder(workOrderName string) error {
	log.Printf("🎬 Starting Work Order: %s", workOrderName)

	// First get the work order to get the qty
	workOrder, err := s.GetDocument("Work Order", workOrderName)
	if err != nil {
		return fmt.Errorf("failed to get work order details: %w", err)
	}

	// Extract quantity from work order
	qty, ok := workOrder["qty"].(float64)
	if !ok {
		return fmt.Errorf("failed to get quantity from work order")
	}

	// Create stock entry using make_stock_entry method
	endpoint := fmt.Sprintf("%s/method/erpnext.manufacturing.doctype.work_order.work_order.make_stock_entry", s.BaseURL)

	// Prepare request data
	requestData := map[string]interface{}{
		"work_order_id": workOrderName,
		"qty":           qty,
		"purpose":       "Material Transfer for Manufacture",
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return fmt.Errorf("failed to marshal request data: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Execute request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ Failed to create stock entry for work order %s: %s - %s", workOrderName, resp.Status, string(body))
		return fmt.Errorf("failed to create stock entry: %s - %s", resp.Status, string(body))
	}

	// Parse response to get stock entry details
	var stockEntryResponse map[string]interface{}
	if err := json.Unmarshal(body, &stockEntryResponse); err != nil {
		log.Printf("⚠️ Failed to parse stock entry response: %v", err)
		return fmt.Errorf("failed to parse stock entry response: %w", err)
	}

	// Extract stock entry document from response
	if message, ok := stockEntryResponse["message"].(map[string]interface{}); ok {
		log.Printf("📦 Stock Entry created with data")

		// Auto-save the stock entry using the document data
		stockEntryName, err := s.SaveStockEntryDocument(message)
		if err != nil {
			log.Printf("⚠️ Failed to save stock entry: %v", err)
			return fmt.Errorf("failed to save stock entry: %w", err)
		}

		log.Printf("📦 Stock Entry saved successfully: %s", stockEntryName)

		// Submit the stock entry
		if err := s.SubmitDocument("Stock Entry", stockEntryName); err != nil {
			log.Printf("⚠️ Failed to submit stock entry %s: %v", stockEntryName, err)
			return fmt.Errorf("failed to submit stock entry: %w", err)
		}

		log.Printf("✅ Stock Entry saved and submitted: %s", stockEntryName)
	} else {
		return fmt.Errorf("invalid response format from make_stock_entry")
	}

	log.Printf("✅ Work Order started successfully: %s", workOrderName)
	return nil
}

// FinishWorkOrder completes a work order in ERPNext by creating manufacturing stock entry
func (s *ERPNextService) FinishWorkOrder(workOrderName string) error {
	log.Printf("🏁 Finishing Work Order: %s", workOrderName)

	// First get the work order to get the qty and produced_qty
	workOrder, err := s.GetDocument("Work Order", workOrderName)
	if err != nil {
		return fmt.Errorf("failed to get work order details: %w", err)
	}

	// Extract quantity from work order
	qty, ok := workOrder["qty"].(float64)
	if !ok {
		return fmt.Errorf("failed to get quantity from work order")
	}

	// Create manufacturing stock entry using make_stock_entry method
	endpoint := fmt.Sprintf("%s/method/erpnext.manufacturing.doctype.work_order.work_order.make_stock_entry", s.BaseURL)

	// Prepare request data for manufacturing (finish) purpose
	requestData := map[string]interface{}{
		"work_order_id": workOrderName,
		"qty":           qty,
		"purpose":       "Manufacture",
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return fmt.Errorf("failed to marshal request data: %w", err)
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	// Execute request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ Failed to create manufacturing stock entry for work order %s: %s - %s", workOrderName, resp.Status, string(body))
		return fmt.Errorf("failed to create manufacturing stock entry: %s - %s", resp.Status, string(body))
	}

	// Parse response to get stock entry details
	var stockEntryResponse map[string]interface{}
	if err := json.Unmarshal(body, &stockEntryResponse); err != nil {
		log.Printf("⚠️ Failed to parse manufacturing stock entry response: %v", err)
		return fmt.Errorf("failed to parse manufacturing stock entry response: %w", err)
	}

	// Extract stock entry document from response
	if message, ok := stockEntryResponse["message"].(map[string]interface{}); ok {
		log.Printf("📦 Manufacturing Stock Entry created with data")

		// Auto-save the manufacturing stock entry using the document data
		stockEntryName, err := s.SaveStockEntryDocument(message)
		if err != nil {
			log.Printf("⚠️ Failed to save manufacturing stock entry: %v", err)
			return fmt.Errorf("failed to save manufacturing stock entry: %w", err)
		}

		log.Printf("📦 Manufacturing Stock Entry saved successfully: %s", stockEntryName)

		// Submit the manufacturing stock entry
		if err := s.SubmitDocument("Stock Entry", stockEntryName); err != nil {
			log.Printf("⚠️ Failed to submit manufacturing stock entry %s: %v", stockEntryName, err)
			return fmt.Errorf("failed to submit manufacturing stock entry: %w", err)
		}

		log.Printf("✅ Manufacturing Stock Entry saved and submitted: %s", stockEntryName)
	} else {
		return fmt.Errorf("invalid response format from make_stock_entry for manufacturing")
	}

	log.Printf("✅ Work Order finished successfully: %s", workOrderName)
	return nil
}

// UpdateWorkOrderStatus updates work order status
func (s *ERPNextService) UpdateWorkOrderStatus(workOrderName, status string) error {
	log.Printf("🔄 Updating Work Order status: %s -> %s", workOrderName, status)

	// Get the work order document first
	doc, err := s.GetDocument("Work Order", workOrderName)
	if err != nil {
		return fmt.Errorf("failed to get work order: %w", err)
	}

	// Update status
	doc["status"] = status

	// Update the document
	err = s.UpdateDocument("Work Order", workOrderName, doc)
	if err != nil {
		return fmt.Errorf("failed to update work order status: %w", err)
	}

	log.Printf("✅ Work Order status updated successfully: %s -> %s", workOrderName, status)
	return nil
}

// SaveStockEntryDocument saves a stock entry document using frappe.desk.form.save.savedocs
func (s *ERPNextService) SaveStockEntryDocument(stockEntryDoc map[string]interface{}) (string, error) {
	log.Printf("💾 Saving Stock Entry document")

	// Ensure the document has a name field for saving
	// If name is empty or nil, generate one using format "new-stock-entry-1"
	if name, exists := stockEntryDoc["name"]; !exists || name == nil || name == "" {
		stockEntryDoc["name"] = "new-stock-entry-1"
		log.Printf("📝 Setting default name for new stock entry: new-stock-entry-1")
	}

	// Ensure doctype is set
	if _, exists := stockEntryDoc["doctype"]; !exists {
		stockEntryDoc["doctype"] = "Stock Entry"
	}

	// Use frappe.desk.form.save.savedocs endpoint
	saveEndpoint := fmt.Sprintf("%s/method/frappe.desk.form.save.savedocs", s.BaseURL)

	// Prepare the document data - encode as URL-encoded form data
	docJson, err := json.Marshal(stockEntryDoc)
	if err != nil {
		return "", fmt.Errorf("failed to marshal stock entry document: %w", err)
	}

	// Create form data
	data := url.Values{}
	data.Set("doc", string(docJson))
	data.Set("action", "Save")

	req, err := http.NewRequest("POST", saveEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create save request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("save request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read save response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("❌ Failed to save stock entry: %s - %s", resp.Status, string(body))
		return "", fmt.Errorf("failed to save stock entry: %s - %s", resp.Status, string(body))
	}

	// Parse response to get saved stock entry name
	var saveResponse map[string]interface{}
	if err := json.Unmarshal(body, &saveResponse); err != nil {
		log.Printf("⚠️ Failed to parse save response, but save succeeded")
		// Extract name from original document if possible
		if name, ok := stockEntryDoc["name"].(string); ok {
			log.Printf("✅ Stock Entry document saved successfully: %s", name)
			return name, nil
		}
		return "", fmt.Errorf("failed to extract stock entry name after save")
	}

	// Try to extract name from response
	var stockEntryName string
	if docs, ok := saveResponse["docs"].([]interface{}); ok && len(docs) > 0 {
		if doc, ok := docs[0].(map[string]interface{}); ok {
			if name, ok := doc["name"].(string); ok {
				stockEntryName = name
			}
		}
	} else if message, ok := saveResponse["message"].(map[string]interface{}); ok {
		if name, ok := message["name"].(string); ok {
			stockEntryName = name
		}
	}

	// Fallback to original document name
	if stockEntryName == "" {
		if name, ok := stockEntryDoc["name"].(string); ok {
			stockEntryName = name
		}
	}

	if stockEntryName == "" {
		return "", fmt.Errorf("failed to extract stock entry name from save response")
	}

	log.Printf("✅ Stock Entry document saved successfully: %s", stockEntryName)
	return stockEntryName, nil
}

// SaveAndSubmitStockEntry saves and submits a stock entry
func (s *ERPNextService) SaveAndSubmitStockEntry(stockEntryName string) error {
	log.Printf("💾 Saving and submitting Stock Entry: %s", stockEntryName)

	// First, save the stock entry using frappe.client.save
	saveEndpoint := fmt.Sprintf("%s/method/frappe.client.save", s.BaseURL)

	// Get the stock entry document first
	stockEntry, err := s.GetDocument("Stock Entry", stockEntryName)
	if err != nil {
		return fmt.Errorf("failed to get stock entry: %w", err)
	}

	// Prepare save data
	saveData := map[string]interface{}{
		"doc": stockEntry,
	}

	jsonData, err := json.Marshal(saveData)
	if err != nil {
		return fmt.Errorf("failed to marshal save data: %w", err)
	}

	req, err := http.NewRequest("POST", saveEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create save request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("save request failed: %w", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("⚠️ Save failed with status %s, trying to submit anyway", resp.Status)
	} else {
		log.Printf("✅ Stock Entry saved: %s", stockEntryName)
	}

	// Now submit the stock entry
	if err := s.SubmitDocument("Stock Entry", stockEntryName); err != nil {
		return fmt.Errorf("failed to submit stock entry: %w", err)
	}

	log.Printf("✅ Stock Entry saved and submitted successfully: %s", stockEntryName)
	return nil
}

// GetStockReport gets stock report for a specific company from ERPNext using Stock Balance Report
func (s *ERPNextService) GetStockReport(company string, fromDate, toDate *time.Time) (map[string]interface{}, error) {
	// Set default dates if not provided
	var from, to string
	if fromDate != nil {
		from = fromDate.Format("2006-01-02")
	} else {
		from = "2020-01-01" // Get all historical data
	}

	if toDate != nil {
		to = toDate.Format("2006-01-02")
	} else {
		to = time.Now().Format("2006-01-02")
	}

	log.Printf("📊 Getting stock report for company: %s (from: %s, to: %s)", company, from, to)

	// Build filters for stock balance report
	filters := map[string]interface{}{
		"company":              company,
		"from_date":            from,
		"to_date":              to,
		"item_code":            []interface{}{}, // Empty array for all items
		"warehouse":            []interface{}{}, // Empty array for all warehouses
		"valuation_field_type": "Currency",
	}

	// Convert filters to JSON string
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal filters: %w", err)
	}

	// Build query parameters
	params := url.Values{}
	params.Set("report_name", "Stock Balance")
	params.Set("filters", string(filtersJSON))
	params.Set("ignore_prepared_report", "false")
	params.Set("are_default_filters", "false")

	// Create request to query report endpoint
	endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create stock report request: %w", err)
	}

	// Add query parameters
	req.URL.RawQuery = params.Encode()
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stock report request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read stock report response: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ Stock report failed with status %d: %s", resp.StatusCode, string(body))
		return nil, s.formatERPNextError(string(body), fmt.Sprintf("stock report generation for company %s", company))
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse stock report response: %w", err)
	}

	log.Printf("✅ Stock report retrieved successfully for company: %s", company)
	return response, nil
}

// WaitForPreparedReport waits for prepared report to be ready with polling
func (s *ERPNextService) WaitForPreparedReport(company string, fromDate, toDate *time.Time, maxWaitSeconds int) (map[string]interface{}, error) {
	log.Printf("⏳ Waiting for prepared report to be ready for company: %s (max %d seconds)", company, maxWaitSeconds)

	pollInterval := 2 * time.Second
	maxPolls := maxWaitSeconds / 2

	for i := 0; i < maxPolls; i++ {
		log.Printf("🔍 Polling attempt %d/%d for company: %s", i+1, maxPolls, company)

		// Try to get the report
		response, err := s.GetStockReport(company, fromDate, toDate)
		if err == nil {
			// Check if response has actual data
			if messageData, ok := response["message"].(map[string]interface{}); ok {
				if result, exists := messageData["result"]; exists && result != nil {
					if resultArray, ok := result.([]interface{}); ok && len(resultArray) > 0 {
						log.Printf("✅ Prepared report is ready with data for company: %s", company)
						return response, nil
					}
				}
			}
		}

		// Wait before next poll
		if i < maxPolls-1 {
			log.Printf("⏳ Report not ready yet, waiting %v before next attempt...", pollInterval)
			time.Sleep(pollInterval)
		}
	}

	log.Printf("⏰ Timeout waiting for prepared report for company: %s", company)

	// Return the last response we got, even if empty
	lastResponse, _ := s.GetStockReport(company, fromDate, toDate)
	return lastResponse, fmt.Errorf("timeout waiting for prepared report after %d seconds", maxWaitSeconds)
}

// GeneratePreparedReport generates a new prepared report in ERPNext
func (s *ERPNextService) GeneratePreparedReport(reportName string, filters map[string]interface{}) error {
	log.Printf("📋 Generating prepared report: %s with filters: %+v", reportName, filters)

	// Convert filters to JSON string
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return fmt.Errorf("failed to marshal filters: %w", err)
	}

	// Build form data exactly as specified
	data := url.Values{}
	data.Set("filters", string(filtersJSON))
	data.Set("report_name", reportName)

	log.Printf("📋 [DEBUG] Request payload: filters=%s, report_name=%s", string(filtersJSON), reportName)

	// Create request to generate prepared report
	endpoint := fmt.Sprintf("%s/method/frappe.core.doctype.prepared_report.prepared_report.make_prepared_report", s.BaseURL)
	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create prepared report request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	log.Printf("📋 [DEBUG] Sending request to: %s", endpoint)
	log.Printf("📋 [DEBUG] Request body: %s", data.Encode())

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("prepared report request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read prepared report response: %w", err)
	}

	log.Printf("📋 [DEBUG] Generate report response status: %d", resp.StatusCode)
	log.Printf("📋 [DEBUG] Generate report response body: %s", string(body))

	if resp.StatusCode >= 400 {
		log.Printf("❌ Prepared report generation failed with status %d: %s", resp.StatusCode, string(body))
		return s.formatERPNextError(string(body), fmt.Sprintf("prepared report generation for %s", reportName))
	}

	// Try to parse response to check for any errors or success confirmation
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err == nil {
		if message, exists := response["message"]; exists {
			log.Printf("📋 [DEBUG] Generate report message: %+v", message)
		}
	}

	log.Printf("✅ Prepared report generation initiated for: %s", reportName)
	return nil
}

// CheckPreparedReportStatus checks if prepared report is ready
func (s *ERPNextService) CheckPreparedReportStatus(reportName string, filters map[string]interface{}) (bool, error) {
	log.Printf("🔍 Checking prepared report status: %s", reportName)

	// Convert filters to JSON string
	filtersJSON, err := json.Marshal(filters)
	if err != nil {
		return false, fmt.Errorf("failed to marshal filters: %w", err)
	}

	// Build form data
	data := url.Values{}
	data.Set("filters", string(filtersJSON))
	data.Set("report_name", reportName)

	// Create request to check prepared report status
	endpoint := fmt.Sprintf("%s/method/frappe.core.doctype.prepared_report.prepared_report.get_reports_in_queued_state", s.BaseURL)
	req, err := http.NewRequest("POST", endpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return false, fmt.Errorf("failed to create status check request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return false, fmt.Errorf("status check request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("failed to read status check response: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ Status check failed with status %d: %s", resp.StatusCode, string(body))
		return false, s.formatERPNextError(string(body), fmt.Sprintf("status check for %s", reportName))
	}

	// Parse response to check if report is ready
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return false, fmt.Errorf("failed to parse status check response: %w", err)
	}

	log.Printf("📊 Report status check completed for: %s", reportName)
	return true, nil
}

// GetStockReportWithAutoGeneration gets stock report and automatically generates it if not available
func (s *ERPNextService) GetStockReportWithAutoGeneration(company string, fromDate, toDate *time.Time) (map[string]interface{}, error) {
	log.Printf("📊 Getting fresh stock report for company: %s", company)

	// Set default dates: 1 month back to today if not provided
	var from, to time.Time
	if fromDate != nil {
		from = *fromDate
	} else {
		from = time.Now().AddDate(0, -1, 0) // 1 month ago
	}

	if toDate != nil {
		to = *toDate
	} else {
		to = time.Now() // Today
	}

	// Build filters for stock balance report
	filters := map[string]interface{}{
		"company":              company,
		"from_date":            from.Format("2006-01-02"),
		"to_date":              to.Format("2006-01-02"),
		"item_code":            []interface{}{}, // Empty array for all items
		"warehouse":            []interface{}{}, // Empty array for all warehouses
		"valuation_field_type": "Currency",
	}

	log.Printf("🔄 Always generating fresh prepared report for company: %s (from: %s, to: %s)",
		company, from.Format("2006-01-02"), to.Format("2006-01-02"))

	// Always generate new report first
	if genErr := s.GeneratePreparedReport("Stock Balance", filters); genErr != nil {
		log.Printf("❌ Failed to generate prepared report: %v", genErr)
		return nil, fmt.Errorf("failed to generate prepared report: %w", genErr)
	}

	// Wait for report generation (poll up to 30 seconds)
	log.Printf("⏳ Waiting for report generation to complete...")
	finalResponse, waitErr := s.WaitForPreparedReport(company, &from, &to, 30)
	if waitErr != nil {
		log.Printf("⏰ Timeout or error waiting for report: %v", waitErr)

		// Return a response indicating the report is being processed
		return map[string]interface{}{
			"message": map[string]interface{}{
				"result":          []interface{}{},
				"prepared_report": true,
				"status":          "processing",
				"info":            "Report generation initiated. Please try again in a few minutes.",
			},
		}, nil
	}

	// Check if the response has valid data
	if messageData, ok := finalResponse["message"].(map[string]interface{}); ok {
		if result, exists := messageData["result"]; exists && result != nil {
			// Check if result is an array with actual data
			if resultArray, ok := result.([]interface{}); ok && len(resultArray) > 0 {
				log.Printf("✅ Fresh stock report with data retrieved successfully for company: %s", company)
				return finalResponse, nil
			}
		}
	}

	// If still no data, return empty result but don't error
	log.Printf("⚠️ Report generated but contains no data for company: %s", company)
	return finalResponse, nil
}

// GetStockLedgerEntries gets stock ledger entries for specific item and company
func (s *ERPNextService) GetStockLedgerEntries(company, itemCode string, fromDate, toDate time.Time) ([]map[string]interface{}, error) {
	log.Printf("📋 Getting stock ledger entries for item %s in company %s", itemCode, company)

	// Build filters for stock ledger query
	filters := map[string]interface{}{
		"company": company,
	}

	if itemCode != "" {
		filters["item_code"] = itemCode
	}

	if !fromDate.IsZero() {
		filters["posting_date"] = []string{">=", fromDate.Format("2006-01-02")}
	}

	if !toDate.IsZero() {
		if !fromDate.IsZero() {
			// If we already have a date filter, make it a range
			filters["posting_date"] = []interface{}{"between", []string{fromDate.Format("2006-01-02"), toDate.Format("2006-01-02")}}
		} else {
			filters["posting_date"] = []string{"<=", toDate.Format("2006-01-02")}
		}
	}

	// Create request to get stock ledger entries
	endpoint := fmt.Sprintf("%s/resource/Stock Ledger Entry", s.BaseURL)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create stock ledger request: %w", err)
	}

	// Add query parameters
	q := req.URL.Query()
	filtersJSON, _ := json.Marshal(filters)
	q.Set("filters", string(filtersJSON))
	q.Set("fields", `["item_code", "item_name", "warehouse", "posting_date", "posting_time", "voucher_type", "voucher_no", "actual_qty", "qty_after_transaction", "stock_uom", "valuation_rate", "stock_value_difference", "stock_value"]`)
	q.Set("order_by", "posting_date desc, posting_time desc")
	q.Set("limit", "1000") // Limit to avoid too much data
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stock ledger request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read stock ledger response: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ Stock ledger request failed with status %d: %s", resp.StatusCode, string(body))
		return nil, s.formatERPNextError(string(body), fmt.Sprintf("stock ledger entries for company %s", company))
	}

	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse stock ledger response: %w", err)
	}

	log.Printf("✅ Retrieved %d stock ledger entries for company: %s", len(response.Data), company)
	return response.Data, nil
}

// GetCurrentStockBalance gets current stock balance for all items in a company
func (s *ERPNextService) GetCurrentStockBalance(company string) ([]map[string]interface{}, error) {
	log.Printf("📦 Getting current stock balance for company: %s", company)

	// Create request to get bin data (current stock balance)
	endpoint := fmt.Sprintf("%s/resource/Bin", s.BaseURL)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create stock balance request: %w", err)
	}

	// Build filters to get stock for specific company
	companyFilter := fmt.Sprintf(`[["warehouse", "like", "%%%s"]]`, company)

	// Add query parameters
	q := req.URL.Query()
	q.Set("filters", companyFilter)
	q.Set("fields", `["item_code", "warehouse", "actual_qty", "planned_qty", "reserved_qty", "reserved_qty_for_production", "reserved_qty_for_sub_contract", "projected_qty", "valuation_rate", "stock_value"]`)
	q.Set("order_by", "item_code, warehouse")
	q.Set("limit", "5000") // Large limit for comprehensive data
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stock balance request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read stock balance response: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ Stock balance request failed with status %d: %s", resp.StatusCode, string(body))
		return nil, s.formatERPNextError(string(body), fmt.Sprintf("current stock balance for company %s", company))
	}

	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse stock balance response: %w", err)
	}

	log.Printf("✅ Retrieved %d stock balance records for company: %s", len(response.Data), company)
	return response.Data, nil
}

// TransferMaterialForManufacturing creates stock entry to transfer materials from source to WIP warehouse
func (s *ERPNextService) TransferMaterialForManufacturing(workOrderName string) error {
	log.Printf("📦 Transferring materials for Work Order: %s", workOrderName)

	// This is now handled by StartWorkOrder method using make_stock_entry
	// So we just call StartWorkOrder which already handles material transfer
	return s.StartWorkOrder(workOrderName)
}

// GetAvailableFiscalYears retrieves available fiscal years from ERPNext for a specific company
func (s *ERPNextService) GetAvailableFiscalYears(company string) ([]int, error) {
	log.Printf("📅 Fetching available fiscal years for company: %s", company)

	// Try multiple methods to get fiscal years
	years, err := s.tryGetFiscalYears(company)
	if err == nil && len(years) > 0 {
		return years, nil
	}

	log.Printf("⚠️ Primary fiscal year fetch failed, trying alternative methods...")

	// Alternative method 1: Try using frappe.client.get_list
	years, err = s.tryGetFiscalYearsAlternative(company)
	if err == nil && len(years) > 0 {
		return years, nil
	}

	log.Printf("⚠️ Alternative fiscal year fetch also failed, using fallback years...")

	// Fallback: Return sensible default years based on current year
	currentYear := time.Now().Year()
	fallbackYears := []int{currentYear - 2, currentYear - 1, currentYear}

	log.Printf("📅 Using fallback fiscal years for company %s: %v", company, fallbackYears)
	return fallbackYears, nil
}

// tryGetFiscalYears attempts to get fiscal years using the standard ERPNext API
func (s *ERPNextService) tryGetFiscalYears(company string) ([]int, error) {
	// Create request to get fiscal years using frappe.client.get_list
	apiURL := fmt.Sprintf("%s/api/method/frappe.client.get_list", s.BaseURL)

	requestData := map[string]interface{}{
		"doctype": "Fiscal Year",
		"fields":  []string{"name", "year_start_date", "year_end_date", "disabled"},
		"filters": map[string]interface{}{
			"disabled": 0, // Only enabled fiscal years
		},
		"order_by": "year_start_date asc",
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal fiscal year request: %w", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create fiscal year request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fiscal year request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read fiscal year response: %w", err)
	}

	if resp.StatusCode >= 400 {
		log.Printf("❌ Fiscal year request failed with status %d: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("fiscal year API returned status %d", resp.StatusCode)
	}

	var response struct {
		Message []map[string]interface{} `json:"message"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse fiscal year response: %w", err)
	}

	return s.extractYearsFromFiscalYearData(response.Message), nil
}

// tryGetFiscalYearsAlternative tries an alternative method to get fiscal years
func (s *ERPNextService) tryGetFiscalYearsAlternative(company string) ([]int, error) {
	// Try to get fiscal years using resource endpoint
	apiURL := fmt.Sprintf("%s/api/resource/Fiscal Year", s.BaseURL)
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create alternative fiscal year request: %w", err)
	}

	q := req.URL.Query()
	q.Set("fields", `["name", "year_start_date", "year_end_date", "disabled"]`)
	q.Set("filters", `[["disabled", "!=", 1]]`)
	q.Set("order_by", "year_start_date asc")
	req.URL.RawQuery = q.Encode()

	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("alternative fiscal year request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read alternative fiscal year response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("alternative fiscal year API returned status %d", resp.StatusCode)
	}

	var response struct {
		Data []map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse alternative fiscal year response: %w", err)
	}

	return s.extractYearsFromFiscalYearData(response.Data), nil
}

// extractYearsFromFiscalYearData extracts year integers from fiscal year data
func (s *ERPNextService) extractYearsFromFiscalYearData(fiscalYears []map[string]interface{}) []int {
	var availableYears []int
	currentYear := time.Now().Year()

	for _, fiscalYear := range fiscalYears {
		if yearStartDate, ok := fiscalYear["year_start_date"].(string); ok {
			// Parse year from start date (format: YYYY-MM-DD)
			if len(yearStartDate) >= 4 {
				if year, err := strconv.Atoi(yearStartDate[:4]); err == nil {
					// Only include years that are not in the future
					if year <= currentYear {
						availableYears = append(availableYears, year)
					}
				}
			}
		}
	}

	// Remove duplicates and sort
	uniqueYears := make(map[int]bool)
	var result []int
	for _, year := range availableYears {
		if !uniqueYears[year] {
			uniqueYears[year] = true
			result = append(result, year)
		}
	}

	// Sort years in ascending order
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[i] > result[j] {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	return result
}
