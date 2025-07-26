package handlers

import (
	"net/http"
	"strconv"

	"finance-manager/models"
	"finance-manager/services"

	"github.com/gin-gonic/gin"
)

type ClientItemHandler struct {
	service *services.ClientItemService
}

func NewClientItemHandler(service *services.ClientItemService) *ClientItemHandler {
	return &ClientItemHandler{service: service}
}

func (h *ClientItemHandler) AddClientItems(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(http.StatusBadRequest, "Invalid transaction ID", err.Error()))
		return
	}

	var items []models.ClientTransactionItem
	if err := c.ShouldBindJSON(&items); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(http.StatusBadRequest, "Invalid input", err.Error()))
		return
	}

	err = h.service.AddClientItems(uint(id), items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(http.StatusInternalServerError, "Failed to save client items", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse(nil, "Client items added"))
}

func (h *ClientItemHandler) GetClientItems(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(http.StatusBadRequest, "Invalid transaction ID", err.Error()))
		return
	}

	items, err := h.service.GetClientItems(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(http.StatusInternalServerError, "Failed to fetch client items", err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(items, "Client items fetched"))
}

// ✅ Get client items (only from logged-in client)
func (h *ClientItemHandler) GetAllClientItemsForUser(c *gin.Context) {
	gtipId := c.GetString(models.GtipUserIDKey)
	if gtipId == "" {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(http.StatusUnauthorized, "Unauthorized", "Missing user ID"))
		return
	}

	items, err := h.service.GetClientItemsByUser(gtipId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(http.StatusInternalServerError, "Failed to fetch client items", err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(items, "Client items for user"))
}

// ✅ Get all client items (admin only)
func (h *ClientItemHandler) GetAllClientItemsAdmin(c *gin.Context) {
	items, err := h.service.GetAllClientItems()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(http.StatusInternalServerError, "Failed to fetch all client items", err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(items, "All client items"))
}
