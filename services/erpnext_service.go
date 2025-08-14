package services

import (
	"bytes"
	"encoding/json"
	"finance-manager/config"
	"fmt"
	"io"
	"io/ioutil"
	"log"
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
	BaseURL string
	APIKey  string
	Secret  string
	Client  *http.Client
}

// NewERPNextService creates a new ERPNext service
func NewERPNextService(cfg *config.Config) *ERPNextService {
	return &ERPNextService{
		BaseURL: cfg.ERPNextBaseURL,
		APIKey:  cfg.ERPNextAPIKey,
		Secret:  cfg.ERPNextSecret,
		Client:  &http.Client{},
	}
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

// GetProfitAndLossStatement mengambil Profit and Loss Statement dari ERPNext
// - company: nama atau ID Company di ERPNext
// - periodStart, periodEnd: format "YYYY-MM-DD"
func (s *ERPNextService) GetProfitAndLossStatement(
	company, periodStart, periodEnd string,
) (*ProfitAndLossData, error) {
	// 1. Siapkan payload body
	payload := map[string]interface{}{
		"report_name": "Profit and Loss Statement",
		"filters": map[string]interface{}{
			"company":                   company,
			"period_start_date":         periodStart,
			"period_end_date":           periodEnd,
			"periodicity":               "Monthly",
			"accumulated_values":        1,
			"ignore_closing_entries":    1,
			"with_period_closing_entry": 0,
			"show_income_and_expense":   1,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal P&L payload: %w", err)
	}

	// 2. Kirim request ke ERPNext
	endpoint := fmt.Sprintf("%s/method/frappe.desk.query_report.run", s.BaseURL)
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create P&L request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exec P&L request: %w", err)
	}
	defer resp.Body.Close()

	// 3. Decode response
	var wrapper struct {
		Message ProfitAndLossData `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, fmt.Errorf("decode P&L response: %w", err)
	}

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

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error creating HTTP request: %v", err)
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		log.Printf("Error sending HTTP request: %v", err)
		return "", err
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
	itemData := map[string]interface{}{
		"doctype":           "Item",
		"item_code":         item["item_code"],
		"item_name":         item["item_name"],
		"stock_uom":         item["uom"],
		"uom":               item["uom"],
		"is_stock_item":     1,
		"item_group":        "Products",
		"default_warehouse": item["warehouse"],
	}

	// Tambahkan expense_account jika warehouse dan company abbr tersedia
	if wh, ok := item["warehouse"].(string); ok && wh != "" {
		// Coba tebak nama company dari warehouse, format: "Stores - ABR"
		parts := strings.Split(wh, " - ")
		abbr := "GTI"
		if len(parts) == 2 {
			abbr = parts[1]
		}
		itemData["expense_account"] = fmt.Sprintf("Cost of Goods Sold - %s", abbr)
	}

	_, err := s.CreateDocument("Item", itemData)
	if err != nil {
		return fmt.Errorf("failed to create item %v: %w", item["item_code"], err)
	}
	log.Printf("✅ Created missing item: %v", item["item_code"])
	return nil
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

	endpoint := fmt.Sprintf("%s/resource/Company/%s", s.BaseURL, url.PathEscape(companyName))
	log.Printf("🔎 Fetching abbreviation for company: %s", companyName)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := ioutil.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to fetch company data: %s", string(body))
	}

	var response struct {
		Data struct {
			Abbr string `json:"abbr"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if response.Data.Abbr == "" {
		return "", fmt.Errorf("company abbreviation not found in response")
	}

	log.Printf("✅ Company abbreviation for %s is: %s", companyName, response.Data.Abbr)
	return response.Data.Abbr, nil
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

	log.Printf("[ERPNext][SubmitDocument] ❌ Failed to submit %s %s: %s", docType, docName, string(body))
	return fmt.Errorf("submit failed: %s", string(body))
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
	client := &http.Client{Timeout: 30 * time.Second}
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
		return fmt.Errorf("ERPNext submit_doc API error (%d): %s", resp.StatusCode, string(respBody))
	}

	// Try to parse the response to check for errors in the JSON
	var response map[string]interface{}
	if err := json.Unmarshal(respBody, &response); err == nil {
		if errMsg, exists := response["_error"].(string); exists && errMsg != "" {
			log.Printf("ERPNext submit_doc error: %s", errMsg)
			return fmt.Errorf("ERPNext submit_doc error: %s", errMsg)
		}
	}

	log.Printf("Document submitted successfully using submit_doc: %s - %s", docType, docName)
	return nil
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
