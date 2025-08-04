package handlers

import (
	"finance-manager/services"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ExpenseAccountHandler handles API requests for updating expense accounts
type ExpenseAccountHandler struct {
	ERPNextService *services.ERPNextService
}

// NewExpenseAccountHandler creates a new handler instance
func NewExpenseAccountHandler(erpNextService *services.ERPNextService) *ExpenseAccountHandler {
	return &ExpenseAccountHandler{
		ERPNextService: erpNextService,
	}
}

// UpdateDocumentExpenseAccount godoc
// @Summary Update expense accounts of a submitted document to COGS
// @Description Performs a complete workflow: cancels the document, amends it, updates expense accounts to COGS, and submits it again
// @Description Berguna untuk mengubah expense account dokumen yang sudah ada menjadi Cost of Goods Sold agar masuk ke P&L Statement
// @Description TIDAK mengupdate stok fisik (update_stock=0)
// @Tags ERPNext
// @Accept json
// @Produce json
// @Param request body UpdateExpenseAccountRequest true "Document information"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/erpnext/update-expense-account [post]
func (h *ExpenseAccountHandler) UpdateDocumentExpenseAccount(c *gin.Context) {
	var request UpdateExpenseAccountRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	if request.DocType == "" || request.DocName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Document type and name are required fields"})
		return
	}

	// Update the document's expense accounts
	newDocName, err := h.ERPNextService.UpdateDocumentExpenseAccount(request.DocType, request.DocName)
	if err != nil {
		// Enhance error response with more details
		errorMsg := err.Error()
		errorResponse := gin.H{
			"success": false,
			"error":   "Failed to update expense accounts: " + errorMsg,
		}

		// Add specific error codes for different failure points
		if strings.Contains(errorMsg, "cancel") {
			errorResponse["errorStage"] = "cancel"
			errorResponse["errorCode"] = "CANCEL_FAILED"
		} else if strings.Contains(errorMsg, "amendment") || strings.Contains(errorMsg, "amend") || strings.Contains(errorMsg, "make_copy") {
			errorResponse["errorStage"] = "amendment"
			errorResponse["errorCode"] = "AMENDMENT_FAILED"
		} else if strings.Contains(errorMsg, "expense account") || strings.Contains(errorMsg, "COGS") {
			errorResponse["errorStage"] = "update_accounts"
			errorResponse["errorCode"] = "UPDATE_ACCOUNTS_FAILED"
		} else if strings.Contains(errorMsg, "submit") {
			errorResponse["errorStage"] = "submit"
			errorResponse["errorCode"] = "SUBMIT_FAILED"
		}

		c.JSON(http.StatusInternalServerError, errorResponse)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Document expense accounts updated successfully. The original document was cancelled and a new one with COGS accounts was created and submitted.",
		"details": gin.H{
			"docType":         request.DocType,
			"originalDocName": request.DocName,
			"newDocName":      newDocName,
			"timestamp":       time.Now().Format(time.RFC3339),
		},
	})
}

// UpdateExpenseAccountRequest defines the request structure for updating expense accounts
type UpdateExpenseAccountRequest struct {
	DocType string `json:"docType" binding:"required" example:"Purchase Invoice"`
	DocName string `json:"docName" binding:"required" example:"PINV-GTI-2023-00001"`
}
