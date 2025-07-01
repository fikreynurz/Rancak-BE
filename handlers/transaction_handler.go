package handlers

import (
	"finance-manager/middleware"
	"finance-manager/models"
	"finance-manager/services"
	"finance-manager/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// TransactionHandler handles transaction-related requests
type TransactionHandler struct {
	transactionService *services.TransactionService
	quotaService       *services.QuotaService
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(transactionService *services.TransactionService, quotaService *services.QuotaService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
		quotaService:       quotaService,
	}
}

// CreateTransaction handles the creation of a new transaction
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var input struct {
		Type         models.TransactionType `json:"type" binding:"required"`
		Description  string                 `json:"description" binding:"required"`
		DocumentDate string                 `json:"documentDate" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Create transaction
	transaction := &models.Transaction{
		UserID:      userID,
		Type:        input.Type,
		Description: input.Description,
		Status:      models.TransactionStatusPending,
	}

	// Save transaction
	if err := h.transactionService.CreateTransaction(transaction); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not create transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse(
		transaction,
		"Transaction created successfully",
	))
}

// GetTransaction gets a transaction by ID
func (h *TransactionHandler) GetTransaction(c *gin.Context) {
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

	// Get transaction
	transaction, err := h.transactionService.GetTransactionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Check if user has access to this transaction
	userID := c.GetUint(models.GtipUserPkKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Check if user is owner, admin, recorder, or reviewer of this transaction
	isOwner := transaction.UserID == userID
	isAdmin := contains(userRoles, "FINANCIAL_ADMIN")
	isRecorder := transaction.RecorderID != nil && *transaction.RecorderID == userID
	isReviewer := transaction.ReviewerID != nil && *transaction.ReviewerID == userID

	if !isOwner && !isAdmin && !isRecorder && !isReviewer {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to view this transaction",
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		transaction,
		"Transaction retrieved successfully",
	))
}

// GetUserTransactions gets transactions for the authenticated user
func (h *TransactionHandler) GetUserTransactions(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Get user info from context
	userID := c.GetUint(models.GtipUserPkKey)
	userEmail := c.GetString(models.GtipUserEmailKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Log API access using our standard utility
	utils.LogAPIAccess(
		"GET /api/transactions",
		userID,
		userEmail,
		userRoles,
		[]string{middleware.RoleClient},
	)

	// Get transactions
	transactions, total, err := h.transactionService.GetTransactionsByUserID(userID, page, pageSize)
	if err != nil {
		utils.ErrorLogger.Printf("Failed to get transactions for user %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve transactions",
			err.Error(),
		))
		return
	}

	// Create pagination
	pagination := models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalRows:  int(total),
		TotalPages: calculateTotalPages(total, pageSize),
	}

	// Log successful transaction fetch
	utils.InfoLogger.Printf("Successfully retrieved %d transactions for user %d (page %d/%d)",
		total, userID, page, pagination.TotalPages)

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		models.PaginatedResponse{
			Data:       transactions,
			Pagination: pagination,
		},
		"Transactions retrieved successfully",
	))
}

// GetTransactionStatus gets the status of a transaction
func (h *TransactionHandler) GetTransactionStatus(c *gin.Context) {
	idStr := c.Query("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid ID",
			"ID must be a number",
		))
		return
	}

	// Get transaction
	transaction, err := h.transactionService.GetTransactionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Check if user has access to this transaction
	userID := c.GetUint(models.GtipUserPkKey)
	if transaction.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to view this transaction",
		))
		return
	}

	// Return just the status
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"status": transaction.Status,
		},
		"Transaction status retrieved successfully",
	))
}

// GetRecorderAssignments gets transactions assigned to the recorder
func (h *TransactionHandler) GetRecorderAssignments(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Get assignments
	transactions, total, err := h.transactionService.GetRecorderAssignments(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve assignments",
			err.Error(),
		))
		return
	}

	// Create pagination
	pagination := models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalRows:  int(total),
		TotalPages: calculateTotalPages(total, pageSize),
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		models.PaginatedResponse{
			Data:       transactions,
			Pagination: pagination,
		},
		"Recorder assignments retrieved successfully",
	))
}

// RecordTransaction records a transaction
func (h *TransactionHandler) RecordTransaction(c *gin.Context) {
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

	var input struct {
		ERPNextDocType string `json:"erpNextDocType" binding:"required"`
		ERPNextDocName string `json:"erpNextDocName" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Get transaction to check if user is assigned
	transaction, err := h.transactionService.GetTransactionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Check if user is assigned as recorder
	userID := c.GetUint(models.GtipUserPkKey)
	if transaction.RecorderID == nil || *transaction.RecorderID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You are not assigned as the recorder for this transaction",
		))
		return
	}

	// Record transaction
	if err := h.transactionService.RecordTransaction(uint(id), input.ERPNextDocType, input.ERPNextDocName); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not record transaction",
			err.Error(),
		))
		return
	}

	// Use quota
	// Use 1 quota unit for each transaction recorded
	success, err := h.quotaService.UseQuota(transaction.UserID, 1)
	if err != nil {
		// Log the error but don't stop the process
		// In a real app, you might want to handle this differently
	}

	if !success {
		// Log that quota was exceeded
		// In a real app, you might want to handle this differently
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Transaction recorded successfully",
	))
}

// GetReviewerAssignments gets transactions assigned to the reviewer
func (h *TransactionHandler) GetReviewerAssignments(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Get assignments
	transactions, total, err := h.transactionService.GetReviewerAssignments(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve assignments",
			err.Error(),
		))
		return
	}

	// Create pagination
	pagination := models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalRows:  int(total),
		TotalPages: calculateTotalPages(total, pageSize),
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		models.PaginatedResponse{
			Data:       transactions,
			Pagination: pagination,
		},
		"Reviewer assignments retrieved successfully",
	))
}

// ReviewTransaction reviews a transaction
func (h *TransactionHandler) ReviewTransaction(c *gin.Context) {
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

	var input struct {
		Status models.TransactionStatus `json:"status" binding:"required"`
		Notes  string                   `json:"notes"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Validate status
	if input.Status != models.TransactionStatusApproved &&
		input.Status != models.TransactionStatusRejected &&
		input.Status != models.TransactionStatusRevision {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid status",
			"Status must be 'approved', 'rejected', or 'revision'",
		))
		return
	}

	// Get transaction to check if user is assigned
	transaction, err := h.transactionService.GetTransactionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Check if user is assigned as reviewer
	userID := c.GetUint(models.GtipUserPkKey)
	if transaction.ReviewerID == nil || *transaction.ReviewerID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You are not assigned as the reviewer for this transaction",
		))
		return
	}

	// Review transaction
	if err := h.transactionService.ReviewTransaction(uint(id), input.Status, input.Notes); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not review transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Transaction reviewed successfully",
	))
}

// AssignTransaction assigns a transaction to recorder and reviewer
func (h *TransactionHandler) AssignTransaction(c *gin.Context) {
	var input struct {
		TransactionID uint `json:"transactionId" binding:"required"`
		RecorderID    uint `json:"recorderId" binding:"required"`
		ReviewerID    uint `json:"reviewerId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Assign transaction
	if err := h.transactionService.AssignTransaction(input.TransactionID, input.RecorderID, input.ReviewerID); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not assign transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Transaction assigned successfully",
	))
}

// GetAllTransactions gets all transactions (admin only)
func (h *TransactionHandler) GetAllTransactions(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.Query("status")

	// Get transactions
	transactions, total, err := h.transactionService.GetAllTransactions(status, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve transactions",
			err.Error(),
		))
		return
	}

	// Create pagination
	pagination := models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalRows:  int(total),
		TotalPages: calculateTotalPages(total, pageSize),
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		models.PaginatedResponse{
			Data:       transactions,
			Pagination: pagination,
		},
		"All transactions retrieved successfully",
	))
}

// Helper function to check if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// Helper function to calculate total pages
func calculateTotalPages(total int64, pageSize int) int {
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return pages
}
