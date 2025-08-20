package handlers

import (
	"finance-manager/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ERPNextProxyHandler struct {
	ProxyService *services.ERPNextProxyService
}

func NewERPNextProxyHandler(proxyService *services.ERPNextProxyService) *ERPNextProxyHandler {
	return &ERPNextProxyHandler{ProxyService: proxyService}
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

	data, err := h.ProxyService.ProxyPostRequest("/resource/Item", requestBody)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create item in ERPNext"})
		return
	}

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
