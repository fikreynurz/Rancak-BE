// handlers/transaction_revision_handler.go
package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type TransactionRevisionHandler struct {
	RevisionService *services.TransactionRevisionService
}

func NewTransactionRevisionHandler(revisionService *services.TransactionRevisionService) *TransactionRevisionHandler {
	return &TransactionRevisionHandler{RevisionService: revisionService}
}

// GET /transactions/:id/revision-items
func (h *TransactionRevisionHandler) GetRevisionItems(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(400, "Invalid transaction ID", err.Error()))
		return
	}

	revisions, err := h.RevisionService.GetRevisionsByTransactionID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(500, "Failed to fetch revision items", err.Error()))
		return
	}

	c.JSON(http.StatusOK, revisions)
}

// POST /transactions/:id/revision-items
func (h *TransactionRevisionHandler) SaveRevisionItems(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(400, "Invalid transaction ID", err.Error()))
		return
	}

	var items []models.TransactionRevision
	if err := c.ShouldBindJSON(&items); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(400, "Invalid input", err.Error()))
		return
	}

	if err := h.RevisionService.SaveOrUpdateRevisions(uint(id), items); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(500, "Failed to save revision items", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Revision items saved successfully"})
}
