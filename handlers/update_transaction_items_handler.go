package handlers

import (
	"finance-manager/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// UpdateTransactionItems handles updating items in a transaction
func (h *TransactionHandler) UpdateTransactionItems(c *gin.Context) {
	// Parse transaction ID
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid ID",
			"ID must be a number",
		))
		return
	}

	// Get transaction to check if user is owner
	transaction, err := h.transactionService.GetTransactionByID(uint(id))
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
	} // Check if transaction is still in pending status
	if transaction.Status != models.TransactionStatusPending {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Transaction locked",
			"Items cannot be modified after a transaction has been assigned or processed",
		))
		return
	}

	// Parse input items
	var input struct {
		Items []models.TransactionItem `json:"items" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}
	// Validate items
	if len(input.Items) == 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"At least one item is required",
		))
		return
	}

	// Check if user has available quota (check current quota vs limit)
	// Only needed if they're adding more items than before
	quota, err := h.quotaService.GetUserQuotaByGTIPID(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve quota information",
			err.Error(),
		))
		return
	}

	// If limit is set (not 0) and used quota has reached the limit,
	// block updating items if they're adding more items
	existingItemCount := len(transaction.Items)
	newItemCount := len(input.Items)

	if quota.Limit > 0 && quota.Used >= quota.Limit && newItemCount > existingItemCount {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Quota limit exceeded",
			"You have reached your quota limit and cannot add more items. Please contact an administrator to increase your quota.",
		))
		return
	}

	// Validate each item
	for i, item := range input.Items {
		if item.Name == "" {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid input",
				"Item name is required",
			))
			return
		}
		if item.Quantity <= 0 {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid input",
				"Item quantity must be greater than zero",
			))
			return
		}
		if item.Price < 0 {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid input",
				"Item price cannot be negative",
			))
			return
		}

		// If total is not provided, calculate it
		if item.Total <= 0 {
			input.Items[i].Total = item.Price * item.Quantity
			// Apply discount if provided
			if item.Discount > 0 {
				input.Items[i].Total -= item.Discount
			}
			// Apply tax if provided
			if item.Tax > 0 {
				input.Items[i].Total += item.Tax
			}
		}

		// Set asset quantity equal to quantity for asset items
		if item.IsAsset {
			input.Items[i].AssetQuantity = item.Quantity
		}
	}

	// Update items in transaction (this will replace all existing items)
	if err := h.transactionService.SaveTransactionItems(uint(id), input.Items); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not update transaction items",
			err.Error(),
		))
		return
	}

	// Get updated transaction with items
	updatedTransaction, err := h.transactionService.GetTransactionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve updated transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		updatedTransaction,
		"Transaction items updated successfully",
	))
}
