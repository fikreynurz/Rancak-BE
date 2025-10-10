package handlers

import (
	"encoding/json"
	"finance-manager/services"
	"finance-manager/utils"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type ERPNextProxyHandler struct {
	ProxyService       *services.ERPNextProxyService
	TransactionService *services.TransactionService
}

func NewERPNextProxyHandler(proxyService *services.ERPNextProxyService, transactionService *services.TransactionService) *ERPNextProxyHandler {
	return &ERPNextProxyHandler{
		ProxyService:       proxyService,
		TransactionService: transactionService,
	}
}

func (h *ERPNextProxyHandler) GetUOM(c *gin.Context) {
	// Forward query string (limit_start, limit_page_length, dll)
	query := c.Request.URL.RawQuery
	data, err := h.ProxyService.ProxyRequest("/resource/UOM?limit_start=0&limit_page_length=2500", query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch data from ERPNext"})
		return
	}
	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) GetItems(c *gin.Context) {
	// Cek apakah frontend sudah kirim fields
	query := c.Request.URL.RawQuery
	if query == "" {
		// Default query kalau tidak ada query dari frontend - back to working version first
		query = `limit_start=0&limit_page_length=20&fields=["name","item_name","description","stock_uom","item_group","disabled"]`
	}
	log.Printf("[DEBUG] GetItems: Using query: %s", query)

	data, err := h.ProxyService.ProxyRequest("/resource/Item", query)
	if err != nil {
		log.Printf("[ERROR] GetItems: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch Items from ERPNext",
			"details": err.Error(),
		})
		return
	}

	// TODO: In the future, we can enhance this to fetch company information
	// from a separate endpoint or add custom_company field once it's created in ERPNext
	log.Printf("[INFO] GetItems: Successfully fetched %d items", len(data))
	c.Data(http.StatusOK, "application/json", data)
}

// GetItemsWithCompany uses ERPNext's reportview method to get items with custom_company field
func (h *ERPNextProxyHandler) GetItemsWithCompany(c *gin.Context) {
	// Parse query parameters for limit and pagination
	limitStart := c.DefaultQuery("limit_start", "0")
	limitPageLength := c.DefaultQuery("limit_page_length", "20")
	includeValuationRate := c.DefaultQuery("include_valuation_rate", "false")

	log.Printf("[DEBUG] GetItemsWithCompany: limit_start=%s, limit_page_length=%s, include_valuation_rate=%s", limitStart, limitPageLength, includeValuationRate)

	// Create request body for ERPNext reportview method
	requestBody := map[string]interface{}{
		"doctype": "Item",
		"fields": []string{
			"`tabItem`.`name`",
			"`tabItem`.`item_name`",
			"`tabItem`.`description`",
			"`tabItem`.`stock_uom`",
			"`tabItem`.`item_group`",
			"`tabItem`.`disabled`",
			"`tabItem`.`custom_company`",
			"`tabItem`.`standard_rate`",
		},
		"limit_start":       limitStart,
		"limit_page_length": limitPageLength,
	}

	// Use reportview method to get data with custom fields
	data, err := h.ProxyService.ProxyPostRequest("/method/frappe.desk.reportview.get", requestBody)
	if err != nil {
		log.Printf("[ERROR] GetItemsWithCompany: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch Items with company from ERPNext",
			"details": err.Error(),
		})
		return
	}

	// Parse the ERPNext response and transform to desired format
	var erpResponse map[string]interface{}
	if err := json.Unmarshal(data, &erpResponse); err != nil {
		log.Printf("[ERROR] GetItemsWithCompany: Failed to parse ERPNext response: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to parse ERPNext response",
			"details": err.Error(),
		})
		return
	}

	// Transform the response format from keys/values to array of objects
	transformedResponse := h.transformReportviewResponse(erpResponse)

	// Add valuation rate if requested
	if includeValuationRate == "true" {
		transformedResponse = h.enrichWithValuationRate(transformedResponse)
	}

	log.Printf("[INFO] GetItemsWithCompany: Successfully fetched and transformed %d items with company data", len(transformedResponse))
	c.JSON(http.StatusOK, gin.H{
		"data": transformedResponse,
	})
}

// transformReportviewResponse converts ERPNext reportview response format to array of objects
func (h *ERPNextProxyHandler) transformReportviewResponse(erpResponse map[string]interface{}) []map[string]interface{} {
	var result []map[string]interface{}

	// Extract message object
	message, ok := erpResponse["message"].(map[string]interface{})
	if !ok {
		log.Printf("[WARN] transformReportviewResponse: No message field in response")
		return result
	}

	// Extract keys and values
	keys, keysOk := message["keys"].([]interface{})
	values, valuesOk := message["values"].([]interface{})

	if !keysOk || !valuesOk {
		log.Printf("[WARN] transformReportviewResponse: Missing keys or values in response")
		return result
	}

	// Convert keys to string array
	keyStrings := make([]string, len(keys))
	for i, key := range keys {
		if keyStr, ok := key.(string); ok {
			keyStrings[i] = keyStr
		}
	}

	// Transform each row of values into an object
	for _, valueRow := range values {
		if rowArray, ok := valueRow.([]interface{}); ok {
			item := make(map[string]interface{})

			// Map each value to its corresponding key
			for i, value := range rowArray {
				if i < len(keyStrings) {
					item[keyStrings[i]] = value
				}
			}

			result = append(result, item)
		}
	}

	log.Printf("[DEBUG] transformReportviewResponse: Transformed %d rows into objects", len(result))
	return result
}

// enrichWithValuationRate adds valuation rate information to each item
func (h *ERPNextProxyHandler) enrichWithValuationRate(items []map[string]interface{}) []map[string]interface{} {
	for i, item := range items {
		itemCode, ok := item["name"].(string)
		if !ok || itemCode == "" {
			log.Printf("[WARN] enrichWithValuationRate: Item without valid item code found")
			items[i]["valuation_rate"] = 0
			continue
		}

		customCompany, ok := item["custom_company"].(string)
		if !ok || customCompany == "" {
			log.Printf("[WARN] enrichWithValuationRate: Item %s without valid company found", itemCode)
			items[i]["valuation_rate"] = 0
			continue
		}

		// Get valuation rate for this item
		valuationRate := h.getItemValuationRate(itemCode, customCompany)
		items[i]["valuation_rate"] = valuationRate
	}

	return items
}

// getItemValuationRate gets the best available valuation rate for an item
func (h *ERPNextProxyHandler) getItemValuationRate(itemCode, companyName string) float64 {
	// Strategy 1: Try to get from Stock Ledger via Stock Balance report
	if rate := h.getValuationRateFromStockBalance(itemCode, companyName); rate > 0 {
		return rate
	}

	// Strategy 2: Get standard_rate from Item master (already included in the query)
	if rate := h.getStandardRateFromItem(itemCode); rate > 0 {
		return rate
	}

	// Strategy 3: Fallback to a reasonable default
	log.Printf("[WARN] getItemValuationRate: No valuation rate found for item %s in company %s, using default 1000", itemCode, companyName)
	return 1000.0
}

// getValuationRateFromStockBalance gets valuation rate from Stock Balance report
func (h *ERPNextProxyHandler) getValuationRateFromStockBalance(itemCode, companyName string) float64 {
	// Use Stock Balance report to get current valuation rate
	requestBody := map[string]interface{}{
		"filters": map[string]interface{}{
			"company":   companyName,
			"item_code": itemCode,
		},
	}

	data, err := h.ProxyService.ProxyPostRequest("/method/erpnext.stock.utils.get_stock_balance", requestBody)
	if err != nil {
		log.Printf("[DEBUG] getValuationRateFromStockBalance: Failed to get stock balance for %s: %v", itemCode, err)
		return 0
	}

	// Parse response to extract valuation rate
	var response map[string]interface{}
	if err := json.Unmarshal(data, &response); err != nil {
		return 0
	}

	if message, ok := response["message"].(map[string]interface{}); ok {
		if valuationRate, ok := message["valuation_rate"].(float64); ok {
			return valuationRate
		}
	}

	return 0
}

// getStandardRateFromItem gets standard_rate from Item doctype
func (h *ERPNextProxyHandler) getStandardRateFromItem(itemCode string) float64 {
	data, err := h.ProxyService.ProxyRequest("/resource/Item/"+itemCode+"?fields=[\"standard_rate\"]", "")
	if err != nil {
		log.Printf("[DEBUG] getStandardRateFromItem: Failed to get item %s: %v", itemCode, err)
		return 0
	}

	var response map[string]interface{}
	if err := json.Unmarshal(data, &response); err != nil {
		return 0
	}

	if dataObj, ok := response["data"].(map[string]interface{}); ok {
		if standardRate, ok := dataObj["standard_rate"].(float64); ok {
			return standardRate
		}
	}

	return 0
}

func (h *ERPNextProxyHandler) GetItemGroups(c *gin.Context) {
	query := c.Request.URL.RawQuery
	data, err := h.ProxyService.ProxyRequest("/resource/Item Group", query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch Item Groups from ERPNext"})
		return
	}
	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) CreateItem(c *gin.Context) {
	var requestBody map[string]interface{}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	log.Printf("🔍 CreateItem: Original request body: %+v", requestBody)

	// Check if the incoming item code has "DEF" in it - this might indicate a problem
	if itemCode, exists := requestBody["item_code"]; exists && itemCode != "" {
		if itemCodeStr, ok := itemCode.(string); ok && strings.Contains(itemCodeStr, "-DEF-") {
			log.Printf("⚠️ WARNING: Incoming item code '%s' contains default placeholder. Will regenerate.", itemCodeStr)
			// Force regeneration by setting to empty
			requestBody["item_code"] = ""
		}
	}

	// Auto-generate item_code if not provided
	if itemCode, exists := requestBody["item_code"]; !exists || itemCode == "" {
		var generatedCode string
		if itemName, hasName := requestBody["item_name"].(string); hasName && itemName != "" {
			// Extract company abbreviation from various sources
			companyAbbr := "DEF" // Default abbreviation

			// Try to get company abbreviation from warehouse field
			if warehouse, ok := requestBody["default_warehouse"].(string); ok && warehouse != "" {
				// Extract from warehouse format: "Stores - ABR"
				parts := strings.Split(warehouse, " - ")
				if len(parts) == 2 {
					companyAbbr = parts[1]
				}
			}

			// Try to get company abbreviation if company is provided
			if company, ok := requestBody["company"].(string); ok && company != "" && companyAbbr == "DEF" {
				// Use TransactionService to get the company abbreviation
				companyAbbr = h.TransactionService.GetCompanyAbbrWithFallback(company)
				log.Printf("🔍 Using company '%s' abbreviation: %s", company, companyAbbr)
			}

			// If we still have DEF and custom_company exists, try that too
			if companyAbbr == "DEF" {
				if customCompany, ok := requestBody["custom_company"].(string); ok && customCompany != "" {
					companyAbbr = h.TransactionService.GetCompanyAbbrWithFallback(customCompany)
					log.Printf("🔍 Using custom_company '%s' abbreviation: %s", customCompany, companyAbbr)
				}
			}

			// Generate item code based on item name and company
			generatedCode = utils.GenerateItemCodeFromName(itemName, companyAbbr)
			log.Printf("🔄 Generated item_code from name '%s' with company '%s': %s", itemName, companyAbbr, generatedCode)
		} else {
			// Generate generic item code
			generatedCode = utils.GenerateItemCode("auto")
			log.Printf("🔄 Generated generic item_code: %s", generatedCode)
		}
		requestBody["item_code"] = generatedCode
	}

	// Auto-set asset category untuk item yang merupakan asset
	if err := h.setStandardAssetCategory(requestBody); err != nil {
		log.Printf("❌ CreateItem: Failed to set standard asset category: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to process asset category",
			"details": err.Error(),
		})
		return
	}

	log.Printf("🔍 CreateItem: Modified request body: %+v", requestBody)

	data, err := h.ProxyService.ProxyPostRequest("/resource/Item", requestBody)
	if err != nil {
		// The error from ProxyPostRequest now often includes the response body
		log.Printf("❌ CreateItem: ERPNext API error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to create item in ERPNext",
			"details": err.Error(), // Send the detailed error to the client
		})
		return
	}

	log.Printf("📦 ERPNext raw response: %s", string(data))

	log.Printf("✅ CreateItem: Successfully created item in ERPNext")
	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) GetItemByCode(c *gin.Context) {
	itemCode := c.Param("item_code") // ambil path param <item_code>
	if itemCode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item_code is required"})
		return
	}

	// Request ke ERPNext (tanpa query string)
	data, err := h.ProxyService.ProxyRequest("/resource/Item/"+itemCode, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch Item from ERPNext"})
		return
	}

	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) GetItemsByCompany(c *gin.Context) {
	companyName := c.Param("company_name")
	if companyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "company_name is required"})
		return
	}

	// Forward query string parameters
	query := c.Request.URL.RawQuery
	log.Printf("[DEBUG] GetItemsByCompany: Company: %s, Query: %s", companyName, query)

	data, err := h.ProxyService.GetItemsByCompany(companyName, query)
	if err != nil {
		log.Printf("[ERROR] GetItemsByCompany: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch Items by company from ERPNext",
			"details": err.Error(),
		})
		return
	}

	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) GetCompanies(c *gin.Context) {
	// Forward query string parameters
	query := c.Request.URL.RawQuery
	log.Printf("[DEBUG] GetCompanies: Query: %s", query)

	data, err := h.ProxyService.GetCompanies(query)
	if err != nil {
		log.Printf("[ERROR] GetCompanies: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to fetch Companies from ERPNext",
			"details": err.Error(),
		})
		return
	}

	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) ensureAssetCategoryExists(categoryName string, companyName string, companyAbbr string, totalDepreciations int) error {
	encodedCategoryName := url.PathEscape(categoryName)
	checkURL := fmt.Sprintf("/resource/Asset Category/%s", encodedCategoryName)

	log.Printf("🔍 Checking if Asset Category '%s' exists...", categoryName)
	_, err := h.ProxyService.ProxyRequest(checkURL, "")

	// Jika tidak ada error, berarti kategori sudah ada.
	if err == nil {
		log.Printf("✅ Asset Category '%s' already exists.", categoryName)
		return nil
	}

	log.Printf("⚠️ Asset Category '%s' not found. Attempting to create it.", categoryName)

	// Construct the request body
	assetCategoryBody := map[string]interface{}{
		"asset_category_name":           categoryName,
		"depreciation_method":           "Straight Line",
		"total_number_of_depreciations": totalDepreciations,
		"custom_company":                companyName,
		"accounts": []map[string]interface{}{
			{
				"company_name":                     companyName,
				"fixed_asset_account":              fmt.Sprintf("Office Equipments - %s", companyAbbr),
				"depreciation_expense_account":     fmt.Sprintf("Depreciation - %s", companyAbbr),
				"accumulated_depreciation_account": fmt.Sprintf("Accumulated Depreciation - %s", companyAbbr),
			},
		},
	}

	log.Printf("📦 Attempting to create Asset Category with body: %+v", assetCategoryBody)
	respData, createErr := h.ProxyService.ProxyPostRequest("/resource/Asset Category", assetCategoryBody)
	if createErr != nil {
		log.Printf("❌ Failed to create Asset Category '%s'. Error: %v. Response: %s", categoryName, createErr, string(respData))
		return fmt.Errorf("failed to create asset category '%s': %w. ERPNext response: %s", categoryName, createErr, string(respData))
	}

	log.Printf("✅ Successfully posted request to create Asset Category '%s'.", categoryName)

	// Polling Logic
	maxRetries := 10
	retryInterval := 500 * time.Millisecond
	log.Printf("🔍 Starting polling to confirm Asset Category '%s' is available...", categoryName)

	for i := 0; i < maxRetries; i++ {
		log.Printf("...Polling attempt #%d", i+1)
		_, checkErr := h.ProxyService.ProxyRequest(checkURL, "")
		if checkErr == nil {
			log.Printf("✅ Confirmed: Asset Category '%s' is now available.", categoryName)
			return nil // Sukses, kategori sudah bisa diakses.
		}
		// delay
		time.Sleep(retryInterval)
	}
	// --- POLLING LOGIC ENDS HERE ---

	// Jika setelah semua percobaan kategori masih tidak ditemukan, lemparkan error.
	log.Printf("❌ Polling failed. Asset Category '%s' not available after %d attempts.", categoryName, maxRetries)
	return fmt.Errorf("asset category '%s' was not available after creation", categoryName)
}

// setStandardAssetCategory automatically sets asset category to "Asset Items - {abbr}" format
// if the item is marked as an asset. It will also ensure the category exists.
func (h *ERPNextProxyHandler) setStandardAssetCategory(requestBody map[string]interface{}) error {
	log.Printf("🔍 setStandardAssetCategory: Processing request body: %+v", requestBody)

	// Check if this is an asset item
	isAsset, exists := requestBody["is_fixed_asset"]
	log.Printf("🔍 setStandardAssetCategory: is_fixed_asset field - exists: %v, value: %v", exists, isAsset)

	if !exists {
		log.Printf("ℹ️ setStandardAssetCategory: No is_fixed_asset field found, not an asset item")
		return nil // Not an asset item, no need to set asset category
	}

	// Convert to boolean if it's not already
	var assetFlag bool
	switch v := isAsset.(type) {
	case bool:
		assetFlag = v
	case int:
		assetFlag = v == 1
	case float64:
		assetFlag = v == 1
	case string:
		assetFlag = v == "1" || v == "true" || v == "True"
	default:
		log.Printf("⚠️ setStandardAssetCategory: Cannot determine asset type from value: %v (type: %T)", isAsset, isAsset)
		return nil // Cannot determine if it's an asset
	}

	log.Printf("🔍 setStandardAssetCategory: Parsed asset flag: %v", assetFlag)

	if !assetFlag {
		log.Printf("ℹ️ setStandardAssetCategory: Not an asset item (flag is false)")
		return nil // Not an asset item
	}

	// Get company name from request body (check both 'company' and 'custom_company')
	var companyName string
	if company, exists := requestBody["company"]; exists {
		if name, ok := company.(string); ok && name != "" {
			companyName = name
			log.Printf("🔍 setStandardAssetCategory: Found company name from 'company' field: %s", companyName)
		}
	}

	// Fallback to custom_company if company is not found
	if companyName == "" {
		if customCompany, exists := requestBody["custom_company"]; exists {
			if name, ok := customCompany.(string); ok && name != "" {
				companyName = name
				log.Printf("🔍 setStandardAssetCategory: Found company name from 'custom_company' field: %s", companyName)
			}
		}
	}

	if companyName == "" {
		log.Printf("❌ setStandardAssetCategory: No company name found in request body")
		return fmt.Errorf("company field (or custom_company) is required for asset items")
	}

	// Get company abbreviation using TransactionService helper
	abbr := h.TransactionService.GetCompanyAbbrWithFallback(companyName)
	log.Printf("🔍 setStandardAssetCategory: Company abbreviation: %s", abbr)

	// Get total number of depreciations from the request, with a fallback.
	var totalDepreciations int = 48 // Default value
	if ulm, ok := requestBody["useful_life_months"]; ok {
		if months, ok := ulm.(float64); ok { // JSON numbers are decoded as float64
			totalDepreciations = int(months)
			log.Printf("ℹ️ Using 'useful_life_months' from request for total depreciations: %d", totalDepreciations)
		} else {
			log.Printf("⚠️ Could not parse 'useful_life_months' (value: %v). Using default: %d", ulm, totalDepreciations)
		}
	} else {
		log.Printf("⚠️ 'useful_life_months' not found in request. Using default: %d", totalDepreciations)
	}

	standardAssetCategory := fmt.Sprintf("Asset Items - %s", abbr)

	// Ensure the asset category exists before trying to use it.
	if err := h.ensureAssetCategoryExists(standardAssetCategory, companyName, abbr, totalDepreciations); err != nil {
		log.Printf("❌ Could not ensure Asset Category '%s' exists. Aborting. Error: %v", standardAssetCategory, err)
		return err // Stop processing if we can't create the category.
	}

	// Set standardized asset category
	requestBody["asset_category"] = standardAssetCategory

	// Ensure company field is set for ERPNext (use the company name we found)
	requestBody["company"] = companyName

	log.Printf("✅ Auto-set asset category: %s for company: %s", standardAssetCategory, companyName)

	return nil
}

// CreateUOM creates a new Unit of Measure in ERPNext
func (h *ERPNextProxyHandler) CreateUOM(c *gin.Context) {
	var request struct {
		UOMName string `json:"uom_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Validate UOM name
	if request.UOMName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "UOM name cannot be empty",
		})
		return
	}

	// Create UOM through proxy service
	data, err := h.ProxyService.CreateUOM(request.UOMName)
	if err != nil {
		// Check if this is a duplicate entry error
		if len(err.Error()) > 13 && err.Error()[:13] == "UOM_DUPLICATE" {
			// Extract the ERPNext error response
			erpNextResponse := err.Error()[14:] // Remove "UOM_DUPLICATE:" prefix
			log.Printf("[WARN] CreateUOM handler: UOM '%s' already exists", request.UOMName)

			// Parse the ERPNext error response to extract user-friendly message
			var erpNextError map[string]interface{}
			if jsonErr := json.Unmarshal([]byte(erpNextResponse), &erpNextError); jsonErr == nil {
				// Try to get the user-friendly message from _server_messages
				if serverMessages, exists := erpNextError["_server_messages"]; exists {
					if serverMsgStr, ok := serverMessages.(string); ok {
						var messages []map[string]interface{}
						if jsonErr := json.Unmarshal([]byte(serverMsgStr), &messages); jsonErr == nil && len(messages) > 0 {
							if message, exists := messages[0]["message"]; exists {
								c.JSON(http.StatusConflict, gin.H{
									"error":    "UOM already exists",
									"message":  message,
									"uom_name": request.UOMName,
									"details":  erpNextResponse,
								})
								return
							}
						}
					}
				}
			}

			// Fallback response if parsing fails
			c.JSON(http.StatusConflict, gin.H{
				"error":    "UOM already exists",
				"message":  fmt.Sprintf("UOM '%s' already exists in ERPNext", request.UOMName),
				"uom_name": request.UOMName,
				"details":  erpNextResponse,
			})
			return
		}

		// Handle other types of errors
		log.Printf("[ERROR] CreateUOM handler: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create UOM in ERPNext",
			"details": err.Error(),
		})
		return
	}

	// Success case - return the ERPNext response with appropriate status
	log.Printf("[SUCCESS] CreateUOM handler: Successfully created UOM '%s'", request.UOMName)
	c.Data(http.StatusCreated, "application/json", data)
}
