package services

import (
	"bytes"
	"encoding/json"
	"finance-manager/config"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
)

type ERPNextProxyService struct {
	BaseURL    string
	APIKey     string
	Secret     string
	HTTPClient *http.Client
}

func NewERPNextProxyService() *ERPNextProxyService {
	cfg := config.LoadConfig()

	// Debug logging for authentication
	log.Printf("[DEBUG] ERPNext Proxy Service Init - BaseURL: %s", cfg.ERPNextBaseURL)
	if cfg.ERPNextAPIKey == "" || cfg.ERPNextSecret == "" {
		log.Printf("[ERROR] ERPNext Proxy Service Init - API credentials are EMPTY!")
		log.Printf("[ERROR] APIKey empty: %v, Secret empty: %v", cfg.ERPNextAPIKey == "", cfg.ERPNextSecret == "")
	} else {
		// Mask the credentials for security, only show first 10 characters
		maskedAPIKey := cfg.ERPNextAPIKey
		if len(cfg.ERPNextAPIKey) > 10 {
			maskedAPIKey = cfg.ERPNextAPIKey[:10] + "..."
		}
		maskedSecret := cfg.ERPNextSecret
		if len(cfg.ERPNextSecret) > 10 {
			maskedSecret = cfg.ERPNextSecret[:10] + "..."
		}
		log.Printf("[DEBUG] ERPNext Proxy Service Init - APIKey: %s, Secret: %s", maskedAPIKey, maskedSecret)
	}

	return &ERPNextProxyService{
		BaseURL:    cfg.ERPNextBaseURL,
		APIKey:     cfg.ERPNextAPIKey,
		Secret:     cfg.ERPNextSecret,
		HTTPClient: &http.Client{},
	}
}

func (s *ERPNextProxyService) ProxyRequest(path string, query string) ([]byte, error) {
	url := fmt.Sprintf("%s%s?%s", s.BaseURL, path, query)
	log.Printf("[DEBUG] ERPNext Proxy: Making request to %s", url)

	// Debug authentication before making request
	if s.APIKey == "" || s.Secret == "" {
		log.Printf("[ERROR] ERPNext Proxy: API credentials are EMPTY! Cannot authenticate with ERPNext")
		log.Printf("[ERROR] APIKey empty: %v, Secret empty: %v", s.APIKey == "", s.Secret == "")
		return nil, fmt.Errorf("ERPNext API credentials are not configured")
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("[ERROR] ERPNext Proxy: Failed to create request: %v", err)
		return nil, err
	}

	// Use the same authentication format as ERPNextService
	authHeader := fmt.Sprintf("token %s:%s", s.APIKey, s.Secret)
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")

	// Log masked authorization header for debugging
	maskedAuth := fmt.Sprintf("token %s:***", s.APIKey)
	if len(s.APIKey) > 10 {
		maskedAuth = fmt.Sprintf("token %s...:***", s.APIKey[:10])
	}
	log.Printf("[DEBUG] ERPNext Proxy: Using Authorization: %s", maskedAuth)

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		log.Printf("[ERROR] ERPNext Proxy: HTTP request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("[ERROR] ERPNext Proxy: Bad response status %d. Response: %s", resp.StatusCode, string(bodyBytes))
		return nil, fmt.Errorf("ERPNext API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[ERROR] ERPNext Proxy: Failed to read response body: %v", err)
		return nil, err
	}

	log.Printf("[DEBUG] ERPNext Proxy: Response received successfully, size: %d bytes", len(bodyBytes))
	return bodyBytes, nil
}

func (s *ERPNextProxyService) ProxyPostRequest(path string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s%s", s.BaseURL, path)

	// Serialize body to JSON
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	// Use the same authentication format as ERPNextService
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (s *ERPNextProxyService) GetItemByCode(itemCode string) ([]byte, error) {
	url := fmt.Sprintf("%s/resource/Item/%s", s.BaseURL, itemCode)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Use the same authentication format as ERPNextService
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// GetItemsByCompany retrieves items filtered by company name
func (s *ERPNextProxyService) GetItemsByCompany(companyName string, query string) ([]byte, error) {
	// Build the filter for company name using custom_company field
	companyFilter := fmt.Sprintf(`[["Item","custom_company","=","%s"]]`, companyName)

	// Create URL values for proper encoding
	params := url.Values{}

	// If there are existing query parameters, parse them first
	if query != "" {
		existingParams, err := url.ParseQuery(query)
		if err != nil {
			log.Printf("[ERROR] GetItemsByCompany: Failed to parse existing query: %v", err)
			return nil, fmt.Errorf("invalid query parameters: %v", err)
		}
		// Add existing parameters
		for key, values := range existingParams {
			for _, value := range values {
				params.Add(key, value)
			}
		}
		// Add the company filter
		params.Set("filters", companyFilter)
	} else {
		// Default query with company filter and essential fields
		params.Set("limit_start", "0")
		params.Set("limit_page_length", "20")
		params.Set("fields", `["name","item_name","description","stock_uom","item_group","disabled","custom_company"]`)
		params.Set("filters", companyFilter)
	}

	// Encode the parameters
	encodedQuery := params.Encode()

	log.Printf("[DEBUG] GetItemsByCompany: Using query for company '%s': %s", companyName, encodedQuery)

	data, err := s.ProxyRequest("/resource/Item", encodedQuery)
	if err != nil {
		log.Printf("[ERROR] GetItemsByCompany: %v", err)
		return nil, err
	}

	return data, nil
}

// GetCompanies retrieves all companies from ERPNext
func (s *ERPNextProxyService) GetCompanies(query string) ([]byte, error) {
	// Create URL values for proper encoding
	params := url.Values{}

	// If there are existing query parameters, parse them first
	if query != "" {
		existingParams, err := url.ParseQuery(query)
		if err != nil {
			log.Printf("[ERROR] GetCompanies: Failed to parse existing query: %v", err)
			return nil, fmt.Errorf("invalid query parameters: %v", err)
		}
		// Add existing parameters
		for key, values := range existingParams {
			for _, value := range values {
				params.Add(key, value)
			}
		}
	} else {
		// Default query with essential fields
		params.Set("limit_start", "0")
		params.Set("limit_page_length", "100")
		params.Set("fields", `["name"]`)
	}

	// Encode the parameters
	encodedQuery := params.Encode()

	log.Printf("[DEBUG] GetCompanies: Using query: %s", encodedQuery)

	data, err := s.ProxyRequest("/resource/Company", encodedQuery)
	if err != nil {
		log.Printf("[ERROR] GetCompanies: %v", err)
		return nil, err
	}

	return data, nil
}

// GetCompanyByName retrieves a specific company by name from ERPNext
func (s *ERPNextProxyService) GetCompanyByName(companyName string) ([]byte, error) {
	// Use path encoding instead of query encoding for path segments
	// ERPNext expects company names with spaces to be URL path encoded properly
	encodedCompanyName := url.PathEscape(companyName)
	path := fmt.Sprintf("/resource/Company/%s", encodedCompanyName)

	log.Printf("[DEBUG] GetCompanyByName: Fetching company data for: %s (encoded: %s)", companyName, encodedCompanyName)

	data, err := s.ProxyRequest(path, "")
	if err != nil {
		log.Printf("[ERROR] GetCompanyByName: %v", err)
		return nil, err
	}

	return data, nil
}

// GetCompanyByNameWithFilter retrieves a company using filters (alternative method)
func (s *ERPNextProxyService) GetCompanyByNameWithFilter(companyName string) ([]byte, error) {
	// Use filter approach instead of direct path
	params := url.Values{}
	params.Set("filters", fmt.Sprintf(`[["Company","name","=","%s"]]`, companyName))
	params.Set("fields", `["name","abbr","company_name"]`)
	params.Set("limit_page_length", "1")

	encodedQuery := params.Encode()
	log.Printf("[DEBUG] GetCompanyByNameWithFilter: Using filter query for company '%s': %s", companyName, encodedQuery)

	data, err := s.ProxyRequest("/resource/Company", encodedQuery)
	if err != nil {
		log.Printf("[ERROR] GetCompanyByNameWithFilter: %v", err)
		return nil, err
	}

	return data, nil
}

// CreateUOM creates a new Unit of Measure in ERPNext
func (s *ERPNextProxyService) CreateUOM(uomName string) ([]byte, error) {
	log.Printf("[DEBUG] CreateUOM: Creating UOM with name: %s", uomName)

	uomData := map[string]interface{}{
		"uom_name":             uomName,
		"must_be_whole_number": 0,
		"is_default":           0,
	}

	url := fmt.Sprintf("%s/resource/UOM", s.BaseURL)

	// Serialize body to JSON
	jsonBody, err := json.Marshal(uomData)
	if err != nil {
		log.Printf("[ERROR] CreateUOM: JSON marshal failed: %v", err)
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("[ERROR] CreateUOM: Failed to create request: %v", err)
		return nil, err
	}

	// Use the same authentication format as ERPNextService
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		log.Printf("[ERROR] CreateUOM: HTTP request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[ERROR] CreateUOM: Failed to read response body: %v", err)
		return nil, err
	}

	log.Printf("[DEBUG] CreateUOM: ERPNext response status: %d, body: %s", resp.StatusCode, string(bodyBytes))

	// Handle different response status codes
	switch resp.StatusCode {
	case http.StatusOK:
		log.Printf("[DEBUG] CreateUOM: Successfully created UOM: %s", uomName)
		return bodyBytes, nil
	case http.StatusConflict:
		log.Printf("[WARN] CreateUOM: UOM already exists: %s", uomName)
		// Return the error response for the handler to process
		return bodyBytes, fmt.Errorf("UOM_DUPLICATE:%s", string(bodyBytes))
	default:
		log.Printf("[ERROR] CreateUOM: Unexpected status %d: %s", resp.StatusCode, string(bodyBytes))
		return nil, fmt.Errorf("ERPNext API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}
}
