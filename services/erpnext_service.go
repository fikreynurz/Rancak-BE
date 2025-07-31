package services

import (
	"bytes"
	"encoding/json"
	"finance-manager/config"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"regexp"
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

func (s *ERPNextService) CreateCompanyIfNotExists(userID, fullName string) error {
	if userID == "" || fullName == "" {
		return fmt.Errorf("userID and fullName cannot be empty")
	}

	// Format: 8-char prefix of userID + full name
	shortID := userID
	if len(userID) >= 8 {
		shortID = userID[:8]
	}
	companyName := fmt.Sprintf("%s - %s", shortID, fullName)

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

func (s *ERPNextService) UpdateExpenseAccountToCOGS(docType, docName, abbr string) error {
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
		expense, _ := item["expense_account"].(string)
		if strings.HasPrefix(expense, "Stock In Hand") {
			newExpense := fmt.Sprintf("Cost of Goods Sold - %s", abbr)
			item["expense_account"] = newExpense
			updated = true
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

// SubmitDocument submits a document in ERPNext, with fallback if ERPNext expects 'doc'.
// Now it also auto-updates warehouse default_inventory_account if needed,
// and updates expense_account in items before submit.
func (s *ERPNextService) SubmitDocument(docType, docName string) error {
	if docType == "" || docName == "" {
		return fmt.Errorf("docType and docName must not be empty")
	}

	// Step 1: Special handling for Purchase Invoice
	if docType == "Purchase Invoice" {
		log.Printf("🔎 Pre-check: Fetching document %s - %s for warehouse/account validation...", docType, docName)
		doc, err := s.GetDocument(docType, docName)
		if err != nil {
			log.Printf("⚠️ Failed to fetch doc before submit: %v", err)
		} else {
			company, _ := doc["company"].(string)
			items, _ := doc["items"].([]interface{})
			if company != "" && len(items) > 0 {
				firstItem, _ := items[0].(map[string]interface{})
				warehouse, _ := firstItem["warehouse"].(string)

				var targetAccount string
				abbr, err := s.GetCompanyAbbr(company)
				if err != nil {
					log.Printf("⚠️ Failed to get company abbreviation: %v", err)
				} else if warehouse != "" {
					targetAccount = fmt.Sprintf("Cost of Goods Sold - %s", abbr)
					stockInHand := fmt.Sprintf("Stock In Hand - %s", abbr)

					// Step 1a: Update warehouse default_inventory_account
					warehouseDoc, err := s.GetDocument("Warehouse", warehouse)
					if err != nil {
						log.Printf("⚠️ Failed to get warehouse doc: %v", err)
					} else {
						currentAccount, _ := warehouseDoc["default_inventory_account"].(string)
						if currentAccount == "" || currentAccount == stockInHand {
							log.Printf("✏️ Updating warehouse %s default_inventory_account from '%s' to '%s'", warehouse, currentAccount, targetAccount)
							updatePayload := map[string]interface{}{
								"default_inventory_account": targetAccount,
							}
							if err := s.UpdateDocument("Warehouse", warehouse, updatePayload); err != nil {
								log.Printf("❌ Failed to update warehouse default_inventory_account: %v", err)
							} else {
								log.Printf("✅ Warehouse %s default_inventory_account updated to %s", warehouse, targetAccount)
							}
						} else {
							log.Printf("ℹ️ Warehouse %s already has correct default_inventory_account: %s", warehouse, currentAccount)
						}
					}

					// Step 1b: Update expense_account di semua items (langsung PATCH ke ERPNext)
					for idx, item := range items {
						if itemMap, ok := item.(map[string]interface{}); ok {
							oldAccount, _ := itemMap["expense_account"].(string)
							if oldAccount != targetAccount {
								log.Printf("✏️ Updating item[%d] expense_account from '%s' to '%s'", idx, oldAccount, targetAccount)
								itemMap["expense_account"] = targetAccount
							}
						}
					}

					// Update ke ERPNext: PATCH /api/resource/Purchase Invoice/{name}
					updatePayload := map[string]interface{}{
						"items": items,
					}
					endpoint := fmt.Sprintf("%s/api/resource/%s/%s", s.BaseURL, url.PathEscape(docType), url.PathEscape(docName))
					jsonData, _ := json.Marshal(updatePayload)
					req, _ := http.NewRequest("PUT", endpoint, bytes.NewBuffer(jsonData))
					req.Header.Set("Content-Type", "application/json")
					req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

					resp, err := s.Client.Do(req)
					if err != nil {
						log.Printf("❌ Failed to update items expense_account: %v", err)
					} else {
						defer resp.Body.Close()
						body, _ := ioutil.ReadAll(resp.Body)
						if resp.StatusCode >= 200 && resp.StatusCode < 300 {
							log.Printf("✅ Successfully updated items expense_account before submit")
						} else {
							log.Printf("❌ Failed to update items expense_account: %s", string(body))
						}
					}
				}
			}
		}
	}

	// Step 2: Normal submit
	endpoint := fmt.Sprintf("%s/method/frappe.client.submit", s.BaseURL)
	payload := map[string]interface{}{
		"doctype": docType,
		"name":    docName,
	}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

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

	// Step 3: Fallback jika ERPNext butuh full doc
	var errResp map[string]interface{}
	if err := json.Unmarshal(body, &errResp); err == nil {
		if exc, ok := errResp["exception"].(string); ok && strings.Contains(exc, "missing 1 required positional argument: 'doc'") {
			log.Printf("⚠️ ERPNext expects full document object. Attempting fallback...")

			fetchedDoc, fetchErr := s.GetDocument(docType, docName)
			if fetchErr != nil {
				return fmt.Errorf("fallback fetch failed: %w", fetchErr)
			}

			fallbackPayload := map[string]interface{}{
				"doc": fetchedDoc,
			}
			fallbackData, err := json.Marshal(fallbackPayload)
			if err != nil {
				return fmt.Errorf("failed to marshal fallback payload: %w", err)
			}

			fallbackReq, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(fallbackData))
			if err != nil {
				return fmt.Errorf("failed to create fallback request: %w", err)
			}
			fallbackReq.Header.Set("Content-Type", "application/json")
			fallbackReq.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

			fallbackResp, err := s.Client.Do(fallbackReq)
			if err != nil {
				return fmt.Errorf("fallback submit request failed: %w", err)
			}
			defer fallbackResp.Body.Close()

			fallbackBody, _ := ioutil.ReadAll(fallbackResp.Body)
			if fallbackResp.StatusCode >= 200 && fallbackResp.StatusCode < 300 {
				log.Printf("✅ Document submitted successfully (fallback): %s - %s", docType, docName)
				return nil
			}

			return fmt.Errorf("fallback submit failed: %s", string(fallbackBody))
		}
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
