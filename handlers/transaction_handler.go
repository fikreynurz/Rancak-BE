package handlers

import (
	"finance-manager/middleware"
	"finance-manager/models"
	"finance-manager/services"
	"finance-manager/utils"
	"net/http"
	"strconv"
	"time"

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
		Type        models.TransactionType `json:"type" binding:"required"`
		Description string                 `json:"description" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Use current time for documentDate
	documentDate := time.Now()

	// Get GTIP ID from context
	gtipUserID := c.GetString(models.GtipUserIDKey)
	// Get GTIP PK from context (untuk backward compatibility)
	gtipUserPk := c.GetUint(models.GtipUserPkKey)
	// Create transaction with GTIP ID
	transaction := &models.Transaction{
		GTIPID:       gtipUserID, // Gunakan GTIP ID
		UserID:       gtipUserPk, // Tetap simpan PK untuk backward compatibility
		Type:         input.Type,
		Description:  input.Description,
		Status:       models.TransactionStatusPending,
		DocumentDate: documentDate,
		IsReady:      false, // Default to not ready for assignment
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

	// Get GTIP ID from context
	gtipUserID := c.GetString(models.GtipUserIDKey)
	userEmail := c.GetString(models.GtipUserEmailKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Log API access using our standard utility
	utils.LogAPIAccess(
		"GET /api/transactions",
		0, // user ID tidak lagi relevan
		userEmail,
		userRoles,
		[]string{middleware.RoleClient},
	)

	// Get transactions using GTIP ID
	transactions, total, err := h.transactionService.GetTransactionsByUserGTIPID(gtipUserID, page, pageSize)
	if err != nil {
		utils.ErrorLogger.Printf("Failed to get transactions for user %s: %v", gtipUserID, err)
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
	utils.InfoLogger.Printf("Successfully retrieved %d transactions for user %s (page %d/%d)",
		total, gtipUserID, page, pagination.TotalPages)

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

	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Get assignments using GTIP ID
	transactions, total, err := h.transactionService.GetRecorderAssignmentsByGTIPID(gtipID, page, pageSize)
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

// RecordTransaction records a transaction with items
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
		ERPNextDocType string                   `json:"erpNextDocType" binding:"required"`
		ERPNextDocName string                   `json:"erpNextDocName" binding:"required"`
		Items          []models.TransactionItem `json:"items" binding:"required"` // Item-item transaksi
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Validasi item transaksi
	if len(input.Items) == 0 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"At least one item is required",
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

	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Check if user is assigned as recorder using GTIP ID
	if transaction.RecorderGTIPID != gtipID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You are not assigned as the recorder for this transaction",
		))
		return
	}

	// Record transaction with items and GTIP ID
	if err := h.transactionService.RecordTransactionWithItemsAndGTIPID(
		uint(id),
		gtipID,
		input.ERPNextDocType,
		input.ERPNextDocName,
		input.Items,
	); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not record transaction",
			err.Error(),
		))
		return
	}

	// Hitung kuota berdasarkan jumlah item yang direkam
	quotaToUse := len(input.Items)

	// Use quota with GTIP ID
	// Gunakan kuota sebanyak jumlah item yang direkam
	_, err = h.quotaService.UseQuotaByGTIPID(transaction.GTIPID, quotaToUse)
	if err != nil {
		// Log the error but don't stop the process
		utils.ErrorLogger.Printf("Error using quota for user %s: %v", transaction.GTIPID, err)
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"transactionId": id,
			"itemCount":     len(input.Items),
			"quotaUsed":     quotaToUse,
		},
		"Transaction recorded successfully",
	))
}

// GetReviewerAssignments gets transactions assigned to the reviewer
func (h *TransactionHandler) GetReviewerAssignments(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Get assignments using GTIP ID
	transactions, total, err := h.transactionService.GetReviewerAssignmentsByGTIPID(gtipID, page, pageSize)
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

	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Check if user is assigned as reviewer using GTIP ID
	if transaction.ReviewerGTIPID != gtipID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You are not assigned as the reviewer for this transaction",
		))
		return
	}

	// Review transaction with GTIP ID
	if err := h.transactionService.ReviewTransactionWithGTIPID(uint(id), gtipID, input.Status, input.Notes); err != nil {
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

// MarkTransactionReady marks a transaction as ready for assignment
func (h *TransactionHandler) MarkTransactionReady(c *gin.Context) {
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

	// Get GTIP ID and user ID from context
	gtipID := c.GetString(models.GtipUserIDKey)
	userID := c.GetUint(models.GtipUserPkKey)

	// Check if user is the owner of the transaction
	if transaction.GTIPID != gtipID || transaction.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to modify this transaction",
		))
		return
	}

	// Check if transaction is already assigned
	if transaction.Status != models.TransactionStatusPending {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid transaction status",
			"Only pending transactions can be marked as ready",
		))
		return
	}

	// Mark transaction as ready
	if err := h.transactionService.MarkTransactionReady(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not update transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Transaction marked as ready for assignment",
	))
}

// AssignTransaction assigns a transaction to recorder and reviewer
func (h *TransactionHandler) AssignTransaction(c *gin.Context) {
	var input struct {
		TransactionID  uint   `json:"transactionId" binding:"required"`
		RecorderGTIPID string `json:"recorderGtipId" binding:"required"`
		ReviewerGTIPID string `json:"reviewerGtipId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Check if transaction is ready for assignment
	transaction, err := h.transactionService.GetTransactionByID(input.TransactionID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	if !transaction.IsReady {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Transaction not ready",
			"This transaction is not ready for assignment. The client must mark it as ready first.",
		))
		return
	}

	// Assign transaction using GTIP IDs
	if err := h.transactionService.AssignTransactionWithGTIPIDs(input.TransactionID, input.RecorderGTIPID, input.ReviewerGTIPID); err != nil {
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
