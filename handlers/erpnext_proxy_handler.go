package handlers

import (
	"finance-manager/services"
	"fmt"
	"log"
	"net/http"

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
		// Default query kalau tidak ada query dari frontend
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
	c.Data(http.StatusOK, "application/json", data)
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

	// Auto-set asset category untuk item yang merupakan asset
	if err := h.setStandardAssetCategory(requestBody); err != nil {
		log.Printf("⚠️ Warning: Failed to set standard asset category: %v", err)
		// Continue with item creation even if asset category setting fails
	}

	log.Printf("🔍 CreateItem: Modified request body: %+v", requestBody)

	data, err := h.ProxyService.ProxyPostRequest("/resource/Item", requestBody)
	if err != nil {
		log.Printf("❌ CreateItem: ERPNext API error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create item in ERPNext"})
		return
	}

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

// setStandardAssetCategory automatically sets asset category to "Asset Items - {abbr}" format
// if the item is marked as an asset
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

	// Set standardized asset category
	standardAssetCategory := fmt.Sprintf("Asset Items - %s", abbr)
	requestBody["asset_category"] = standardAssetCategory

	// Ensure company field is set for ERPNext (use the company name we found)
	requestBody["company"] = companyName

	log.Printf("✅ Auto-set asset category: %s for company: %s", standardAssetCategory, companyName)

	return nil
}
