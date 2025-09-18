package handlers

import (
	"finance-manager/middleware"
	"finance-manager/models"
	"finance-manager/services"
	"finance-manager/utils"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// TransactionHandler handles transaction-related requests
type TransactionHandler struct {
	transactionService *services.TransactionService
	quotaService       *services.QuotaService
	companyService     *services.CompanyService
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(transactionService *services.TransactionService, quotaService *services.QuotaService, companyService *services.CompanyService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
		quotaService:       quotaService,
		companyService:     companyService,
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

	// Get user's default company automatically
	company, err := h.companyService.GetDefaultCompanyForUser(gtipUserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"No company found",
			"You must create a company before creating transactions",
		))
		return
	}

	// Check if user has available quota (check current quota vs limit)
	quota, err := h.quotaService.GetUserQuotaByGTIPID(gtipUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve quota information",
			err.Error(),
		))
		return
	}

	// If limit is set (not 0) and used quota has reached the limit, block the transaction
	if quota.Limit > 0 && quota.Used >= quota.Limit {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Quota limit exceeded",
			"You have reached your quota limit. Please contact an administrator to increase your quota.",
		))
		return
	}

	// Create transaction with GTIP ID and Company ID
	companyID := company.ID
	transaction := &models.Transaction{
		GTIPID:       gtipUserID, // Gunakan GTIP ID
		UserID:       gtipUserPk, // Tetap simpan PK untuk backward compatibility
		CompanyID:    &companyID, // Auto-set company ID from user's default company
		Type:         input.Type,
		Description:  input.Description,
		Status:       models.TransactionStatusPending,
		DocumentDate: documentDate,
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

	// Load company data in response
	transaction.Company = *company

	c.JSON(http.StatusCreated, models.NewSuccessResponse(
		transaction,
		"Transaction created successfully",
	))
}

func (h *TransactionHandler) GetTasksSummary(c *gin.Context) {
	gtipId := c.GetString(models.GtipUserIDKey)
	roles := c.GetStringSlice(models.GtipUserRoleKey)

	// DEBUG log
	log.Printf("🧪 [DEBUG] GetTasksSummary called by GTIPID=%s", gtipId)
	log.Printf("🧪 [DEBUG] Roles from context: %v", roles)

	var role string
	for _, r := range roles {
		if r == "RECORDER" || strings.Contains(r, "RECO") {
			role = "RECORDER"
			break
		}
		if r == "REVIEWER" || strings.Contains(r, "REVI") {
			role = "REVIEWER"
			break
		}
		if r == "SUPER_ADMIN" || strings.Contains(r, "SUPE") {
			role = "SUPER_ADMIN"
			break
		}
	}

	if gtipId == "" || role == "" {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(http.StatusUnauthorized, "Unauthorized", "Missing user context or role"))
		return
	}

	summary, err := h.transactionService.GetTaskSummaryByRole(gtipId, role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(http.StatusInternalServerError, "Failed to fetch summary", err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(summary, "Task summary retrieved"))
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

// GetTransactionWithNames gets a transaction by ID with full names
func (h *TransactionHandler) GetTransactionWithNames(c *gin.Context) {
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

	// Get transaction with full names and conditional BOM data
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)
	transaction, err := h.transactionService.GetTransactionDTOByIDWithRoles(uint(id), userRoles)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Check if user has access to this transaction
	gtipID := c.GetString(models.GtipUserIDKey)

	// Check if user is owner, admin, recorder, or reviewer of this transaction
	isOwner := transaction.GTIPID == gtipID
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)
	isRecorder := transaction.RecorderGTIPID == gtipID
	isReviewer := transaction.ReviewerGTIPID == gtipID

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

	// Parse optional filters
	status := c.Query("status")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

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

	// Get transactions using GTIP ID with filters
	transactions, total, err := h.transactionService.GetTransactionsByUserGTIPID(gtipUserID, page, pageSize, status, startDate, endDate)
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

// GetUserTransactionsWithNames gets transactions for the authenticated user with full names
// If user is admin, returns all transactions; if user is client, returns only their transactions
func (h *TransactionHandler) GetUserTransactionsWithNames(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Parse optional filters
	status := c.Query("status")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Check if user is admin
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)

	var transactions []models.TransactionDTO
	var total int64
	var err error

	if isAdmin {
		// Admin can see all transactions
		transactions, total, err = h.transactionService.GetAllTransactionsDTOs(status, page, pageSize, startDate, endDate)
	} else {
		// Regular users can only see their own transactions
		gtipUserID := c.GetString(models.GtipUserIDKey)
		transactions, total, err = h.transactionService.GetTransactionsDTOByUserGTIPID(gtipUserID, page, pageSize, status, startDate, endDate)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve transactions",
			err.Error(),
		))
		return
	}

	message := "Transactions retrieved successfully"
	if isAdmin {
		message = "All transactions retrieved successfully"
	}

	c.JSON(http.StatusOK, models.NewSuccessPaginatedResponse(
		transactions,
		message,
		page,
		pageSize,
		total,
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
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)
	userID := c.GetUint(models.GtipUserPkKey)

	// Admin can access any transaction status
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)
	isOwner := transaction.UserID == userID

	if !isOwner && !isAdmin {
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

	// Parse optional filters
	status := c.Query("status")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Get assignments using GTIP ID with filters
	transactions, total, err := h.transactionService.GetRecorderAssignmentsByGTIPID(gtipID, page, pageSize, status, startDate, endDate)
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

// GetRecorderAssignmentsWithNames gets transactions assigned to the recorder with full names
func (h *TransactionHandler) GetRecorderAssignmentsWithNames(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Parse optional filters
	status := c.Query("status")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Get GTIP ID from context
	gtipUserID := c.GetString(models.GtipUserIDKey)

	// Get assignments with full names and filters
	transactions, total, err := h.transactionService.GetRecorderAssignmentsDTOByGTIPID(gtipUserID, page, pageSize, status, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve assignments",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessPaginatedResponse(
		transactions,
		"Assignments retrieved successfully",
		page,
		pageSize,
		total,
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
		ERPNextDocType string `json:"erpNextDocType" binding:"required"`
		ERPNextDocName string `json:"erpNextDocName" binding:"required"`
		Items          []struct {
			Name        string     `json:"name"`
			ItemName    string     `json:"itemName"` // Nama lengkap item dari ERPNext
			Quantity    float64    `json:"quantity"`
			Unit        string     `json:"unit"`
			Price       float64    `json:"price"`
			Discount    float64    `json:"discount"`
			Tax         float64    `json:"tax"`
			Total       float64    `json:"total"`
			Description string     `json:"description"`
			ItemCode    string     `json:"itemCode"`
			RequiredBy  *time.Time `json:"required_by"` // Tanggal required_by

			// Asset-specific fields
			IsAsset          bool   `json:"isAsset"`
			AssetName        string `json:"assetName,omitempty"`
			UsefulLifeMonths int    `json:"usefulLifeMonths,omitempty"`
		} `json:"items" binding:"required"`

		// ENHANCED Manufacturing-specific fields for Option 1 workflow
		BOMRef             string  `json:"bomRef,omitempty"`             // Selected BOM reference
		FinishedGoodItem   string  `json:"finishedGoodItem,omitempty"`   // Target finished good from BOM
		ProductionQty      float64 `json:"productionQty,omitempty"`      // Production quantity
		UseCalculatedItems bool    `json:"useCalculatedItems,omitempty"` // NEW: Use BOM calculation
		SourceWarehouse    string  `json:"sourceWarehouse,omitempty"`    // Source warehouse
		TargetWarehouse    string  `json:"targetWarehouse,omitempty"`    // Target warehouse
		WIPWarehouse       string  `json:"wipWarehouse,omitempty"`       // Work in progress warehouse

		// NEW: Item overrides for BOM-calculated items
		ItemOverrides []struct {
			ItemCode      string  `json:"itemCode"`
			CalculatedQty float64 `json:"calculatedQty"` // From BOM calculation
			ActualQty     float64 `json:"actualQty"`     // Manual override
			Reason        string  `json:"reason"`        // Override reason
		} `json:"itemOverrides,omitempty"`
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

	// Konversi input.Items ke []models.TransactionItem dengan field RequiredBy dan Asset
	var items []models.TransactionItem
	for _, item := range input.Items {
		var requiredBy *time.Time
		if item.RequiredBy != nil {
			requiredBy = item.RequiredBy
		}
		items = append(items, models.TransactionItem{
			Name:        item.Name,
			ItemName:    item.ItemName, // Tambahkan field ItemName
			Quantity:    item.Quantity,
			Unit:        item.Unit,
			Price:       item.Price,
			Discount:    item.Discount,
			Tax:         item.Tax,
			Total:       item.Total,
			Description: item.Description,
			ItemCode:    item.ItemCode,
			RequiredBy:  requiredBy, // RequiredBy should be *time.Time

			// Asset-specific fields
			IsAsset:          item.IsAsset,
			AssetName:        item.AssetName,
			UsefulLifeMonths: item.UsefulLifeMonths,
		})
	}

	// Record transaction with items and GTIP ID
	if err := h.transactionService.RecordTransactionWithItemsAndGTIPID(
		uint(id),
		gtipID,
		input.ERPNextDocType,
		input.ERPNextDocName,
		items,
	); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not record transaction",
			err.Error(),
		))
		return
	}

	// Update manufacturing-specific fields if provided (Enhanced Option 1 workflow)
	if input.BOMRef != "" || input.FinishedGoodItem != "" || input.ProductionQty > 0 {
		log.Printf("🏭 Recording manufacturing data for transaction %d: BOM=%s, Item=%s, Qty=%.2f",
			id, input.BOMRef, input.FinishedGoodItem, input.ProductionQty)

		// Enhanced logging for Option 1 features
		if input.UseCalculatedItems {
			log.Printf("📊 Using BOM-calculated items with %d overrides", len(input.ItemOverrides))
		}

		if err := h.transactionService.UpdateManufacturingFields(uint(id),
			input.BOMRef, input.FinishedGoodItem, input.ProductionQty,
			input.SourceWarehouse, input.TargetWarehouse, input.WIPWarehouse); err != nil {

			log.Printf("⚠️ Warning: Failed to update manufacturing fields: %v", err)
			// Don't return error - manufacturing fields are supplementary
		} else {
			log.Printf("✅ Manufacturing fields updated successfully for transaction %d", id)
		}
	}

	// Enhanced response for manufacturing workflows
	responseData := map[string]interface{}{
		"transactionId": id,
		"itemCount":     len(input.Items),
	}

	// Add manufacturing context to response if applicable
	if input.BOMRef != "" {
		responseData["manufacturingFields"] = map[string]interface{}{
			"bomRef":             input.BOMRef,
			"finishedGoodItem":   input.FinishedGoodItem,
			"productionQty":      input.ProductionQty,
			"useCalculatedItems": input.UseCalculatedItems,
			"overrideCount":      len(input.ItemOverrides),
		}

		if len(input.ItemOverrides) > 0 {
			responseData["itemOverrides"] = input.ItemOverrides
		}
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		responseData,
		"Transaction recorded successfully",
	))
}

// GetReviewerAssignments gets transactions assigned to the reviewer
func (h *TransactionHandler) GetReviewerAssignments(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Parse optional filters
	status := c.Query("status")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Get GTIP ID from context
	gtipID := c.GetString(models.GtipUserIDKey)

	// Get assignments using GTIP ID with filters
	transactions, total, err := h.transactionService.GetReviewerAssignmentsByGTIPID(gtipID, page, pageSize, status, startDate, endDate)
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

// GetReviewerAssignmentsWithNames gets transactions assigned to the reviewer with full names
func (h *TransactionHandler) GetReviewerAssignmentsWithNames(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Parse optional filters
	status := c.Query("status")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Get GTIP ID from context
	gtipUserID := c.GetString(models.GtipUserIDKey)

	// Get assignments with full names and filters
	transactions, total, err := h.transactionService.GetReviewerAssignmentsDTOByGTIPID(gtipUserID, page, pageSize, status, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve assignments",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessPaginatedResponse(
		transactions,
		"Assignments retrieved successfully",
		page,
		pageSize,
		total,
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
		Status      models.TransactionStatus `json:"status" binding:"required"`
		ReviewNotes string                   `json:"review_notes"`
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
	if err := h.transactionService.ReviewTransactionWithGTIPID(uint(id), gtipID, input.Status, input.ReviewNotes); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not review transaction",
			err.Error(),
		))
		return
	}

	// Get updated transaction to check if it was submitted
	updatedTx, err := h.transactionService.GetTransactionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not get updated transaction status",
			err.Error(),
		))
		return
	}

	message := "Transaction reviewed successfully"
	if input.Status == models.TransactionStatusApproved {
		if updatedTx.Status == models.TransactionStatusSubmitted {
			message = "Transaction approved and successfully submitted to ERPNext"
		} else if updatedTx.ERPNextDocType != "" && updatedTx.ERPNextDocName != "" {
			message = "Transaction approved and document created in ERPNext, but document submission failed"
		} else {
			message = "Transaction approved, but could not be submitted to ERPNext automatically"
		}
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"status":         updatedTx.Status,
			"erpNextDocType": updatedTx.ERPNextDocType,
			"erpNextDocName": updatedTx.ERPNextDocName,
		},
		message,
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
	} // Check if transaction exists
	_, err := h.transactionService.GetTransactionByID(input.TransactionID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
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

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Get transactions with filters
	transactions, total, err := h.transactionService.GetAllTransactions(status, page, pageSize, startDate, endDate)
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

// GetAllTransactionsWithNames gets all transactions with full names (admin only)
func (h *TransactionHandler) GetAllTransactionsWithNames(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.DefaultQuery("status", "")

	// Parse optional date range
	startDate, endDate, ok := parseDateQueryParams(c)
	if !ok {
		return
	}

	// Get all transactions with full names and filters
	transactions, total, err := h.transactionService.GetAllTransactionsDTOs(status, page, pageSize, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve transactions",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessPaginatedResponse(
		transactions,
		"All transactions retrieved successfully",
		page,
		pageSize,
		total,
	))
}

// contains checks if a string is present in a slice
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// parseDateQueryParams parses date query parameters with flexible formats
func parseDateQueryParams(c *gin.Context) (*time.Time, *time.Time, bool) {
	var startDate, endDate *time.Time
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	if startDateStr != "" {
		parsedDate, err := parseDateWithMultipleFormats(startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid startDate",
				"Date format should be RFC3339 or YYYY-MM-DD",
			))
			return nil, nil, false
		}
		startDate = &parsedDate
	}

	if endDateStr != "" {
		parsedDate, err := parseDateWithMultipleFormats(endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid endDate",
				"Date format should be RFC3339 or YYYY-MM-DD",
			))
			return nil, nil, false
		}
		endDate = &parsedDate
	}

	return startDate, endDate, true
}

// Helper function to calculate total pages
func calculateTotalPages(total int64, pageSize int) int {
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return pages
}

// Helper function to parse dates with multiple possible formats
func parseDateWithMultipleFormats(dateStr string) (time.Time, error) {
	// Try formats in order from most specific to least specific
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		if parsedDate, err := time.Parse(format, dateStr); err == nil {
			return parsedDate, nil
		}
	}

	return time.Time{}, fmt.Errorf("failed to parse date: %s", dateStr)
}

func (h *TransactionHandler) RequestClarification(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(http.StatusBadRequest, "Invalid ID", "ID must be a number"))
		return
	}

	var input struct {
		Notes string `json:"notes" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(http.StatusBadRequest, "Invalid input", err.Error()))
		return
	}

	// Panggil service untuk meminta klarifikasi
	if err := h.transactionService.RequestClarification(uint(id), input.Notes); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(http.StatusInternalServerError, "Could not request clarification", err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(nil, "Clarification requested successfully"))
}
