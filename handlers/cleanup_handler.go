package handlers

import (
	"finance-manager/database"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CleanupHandler struct {
	DB *gorm.DB
}

// NewCleanupHandler creates a new cleanup handler
func NewCleanupHandler(db *gorm.DB) *CleanupHandler {
	return &CleanupHandler{DB: db}
}

type CleanupRequest struct {
	Type               string `json:"type" binding:"required,oneof=all transactions"`
	ConfirmationPhrase string `json:"confirmationPhrase" binding:"required"`
}

type CleanupResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// CleanupData handles data cleanup requests (ADMIN ONLY)
func (h *CleanupHandler) CleanupData(c *gin.Context) {
	var req CleanupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	// Require exact confirmation phrase for security
	if req.ConfirmationPhrase != "YES DELETE ALL DATA" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid confirmation phrase. Must be exactly: 'YES DELETE ALL DATA'",
		})
		return
	}

	var err error
	var message string

	switch req.Type {
	case "all":
		err = database.CleanupAllTransactionData_20250812(h.DB)
		message = "All transaction data and companies have been deleted"

	case "transactions":
		err = database.CleanupSafeTransactionData_20250812(h.DB)
		message = "All transaction data has been deleted (companies preserved)"

	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid cleanup type. Must be 'all' or 'transactions'",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Cleanup failed: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, CleanupResponse{
		Success: true,
		Message: message,
		Type:    req.Type,
	})
}

// GetCleanupStatus returns information about tables and their row counts
func (h *CleanupHandler) GetCleanupStatus(c *gin.Context) {
	tables := []string{
		"transactions",
		"transaction_items",
		"client_transaction_items",
		"document_files",
		"companies",
	}

	status := make(map[string]int64)

	for _, table := range tables {
		var count int64
		if err := h.DB.Raw("SELECT COUNT(*) FROM " + table).Scan(&count).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get count for table " + table + ": " + err.Error(),
			})
			return
		}
		status[table] = count
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"tables":  status,
		"message": "Current table row counts",
	})
}
