package handlers

import (
	"finance-manager/services"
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
	data, err := h.ProxyService.ProxyRequest("/resource/UOM", query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch data from ERPNext"})
		return
	}
	c.Data(http.StatusOK, "application/json", data)
}

func (h *ERPNextProxyHandler) GetItems(c *gin.Context) {
	query := c.Request.URL.RawQuery
	data, err := h.ProxyService.ProxyRequest("/resource/Item", query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch Items from ERPNext"})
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
