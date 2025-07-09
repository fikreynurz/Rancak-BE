package handlers

import (
	"finance-manager/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DeleteTransactionItem handles deleting an item from a transaction
func (h *TransactionHandler) DeleteTransactionItem(c *gin.Context) {
	// Parse transaction ID
	txIDStr := c.Param("id")
	txID, err := strconv.ParseUint(txIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid transaction ID",
			"Transaction ID must be a number",
		))
		return
	}

	// Parse item ID
	itemIDStr := c.Param("itemId")
	itemID, err := strconv.ParseUint(itemIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid item ID",
			"Item ID must be a number",
		))
		return
	}

	// Get transaction to check if user is owner
	transaction, err := h.transactionService.GetTransactionByID(uint(txID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Get user IDs from context
	userID := c.GetUint(models.GtipUserPkKey)
	gtipID := c.GetString(models.GtipUserIDKey)

	// Check if user is owner of the transaction
	if transaction.UserID != userID || transaction.GTIPID != gtipID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to modify this transaction",
		))
		return
	}

	// Check if transaction is still in pending status
	if transaction.Status != models.TransactionStatusPending {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Transaction locked",
			"Items cannot be deleted after a transaction has been assigned or processed",
		))
		return
	}

	// Delete the item
	if err := h.transactionService.DeleteTransactionItem(uint(itemID), uint(txID)); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not delete transaction item",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Transaction item deleted successfully",
	))
}
