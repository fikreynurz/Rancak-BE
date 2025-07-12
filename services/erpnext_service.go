package services

import (
	"bytes"
	"encoding/json"
	"finance-manager/config"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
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
	endpoint := fmt.Sprintf("%s/api/method/frappe.desk.query_report.run", s.BaseURL)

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
	endpoint := fmt.Sprintf("%s/api/method/frappe.desk.query_report.run", s.BaseURL)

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
	endpoint := fmt.Sprintf("%s/api/method/ping", s.BaseURL)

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
	endpoint := fmt.Sprintf("%s/api/method/frappe.auth.get_logged_user", s.BaseURL)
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
	endpoint := fmt.Sprintf("%s/api/resource/%s", s.BaseURL, docType)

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

// SubmitDocument submits a document in ERPNext
// SubmitDocument submits a document in ERPNext, with fallback if ERPNext expects 'doc'
func (s *ERPNextService) SubmitDocument(docType, docName string) error {
	if docType == "" || docName == "" {
		return fmt.Errorf("docType and docName must not be empty")
	}

	endpoint := fmt.Sprintf("%s/api/method/frappe.client.submit", s.BaseURL)
	payload := map[string]interface{}{
		"doctype": docType,
		"name":    docName,
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return fmt.Errorf("submit request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("Document submitted successfully: %s - %s", docType, docName)
		return nil
	}

	// Try to parse error
	var errResp map[string]interface{}
	json.Unmarshal(body, &errResp)
	exc, _ := errResp["exception"].(string)

	// If method expects 'doc' instead
	if strings.Contains(exc, "missing 1 required positional argument: 'doc'") {
		log.Printf("Fallback: ERPNext expects full doc, fetching doc first...")

		// Fetch full doc
		fetchedDoc, fetchErr := s.GetDocument(docType, docName)
		if fetchErr != nil {
			return fmt.Errorf("fallback fetch doc failed: %w", fetchErr)
		}

		// Submit using doc
		fallbackPayload := map[string]interface{}{
			"doc": fetchedDoc,
		}
		fallbackData, _ := json.Marshal(fallbackPayload)
		fallbackReq, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(fallbackData))
		fallbackReq.Header.Set("Content-Type", "application/json")
		fallbackReq.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

		fallbackResp, fallbackErr := s.Client.Do(fallbackReq)
		if fallbackErr != nil {
			return fmt.Errorf("fallback submit failed: %w", fallbackErr)
		}
		defer fallbackResp.Body.Close()

		fallbackBody, _ := ioutil.ReadAll(fallbackResp.Body)
		if fallbackResp.StatusCode >= 200 && fallbackResp.StatusCode < 300 {
			log.Printf("Document submitted successfully (fallback): %s - %s", docType, docName)
			return nil
		}

		return fmt.Errorf("fallback submit failed: %s", string(fallbackBody))
	}

	return fmt.Errorf("submit failed: %s", string(body))
}

// GetDocument fetches full document by doctype and name
func (s *ERPNextService) GetDocument(docType, docName string) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("%s/api/resource/%s/%s", s.BaseURL, docType, docName)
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
	endpoint := fmt.Sprintf("%s/api/method/frappe.client.submit", s.BaseURL)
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
