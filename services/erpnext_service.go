package services

import (
	"bytes"
	"encoding/json"
	"finance-manager/config"
	"fmt"
	"net/http"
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
			"company":   "Your Company",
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
			"company":           "Your Company",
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

// Helper to create a document in ERPNext
func (s *ERPNextService) createDocument(docType string, data map[string]interface{}) (string, error) {
	endpoint := fmt.Sprintf("%s/api/resource/%s", s.BaseURL, docType)

	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var response struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
		Error string `json:"_error,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}

	if response.Error != "" {
		return "", fmt.Errorf("ERPNext error: %s", response.Error)
	}

	return response.Data.Name, nil
}
