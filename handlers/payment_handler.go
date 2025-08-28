package handlers

import (
	"finance-manager/config"
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// PaymentHandler handles payment-related HTTP requests
type PaymentHandler struct {
	paymentService *services.PaymentService
	config         *config.Config
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentService *services.PaymentService, cfg *config.Config) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		config:         cfg,
	}
}

// CreatePaymentTransaction creates a new payment transaction
// @Summary Create Payment Transaction
// @Description Create a new payment transaction with GTIP payment gateway
// @Tags payments
// @Accept json
// @Produce json
// @Param request body models.CreatePaymentTransactionRequest true "Payment transaction request"
// @Success 200 {object} models.ResponseBody{data=models.CreatePaymentTransactionResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/payments/transactions [post]
func (h *PaymentHandler) CreatePaymentTransaction(c *gin.Context) {
	// Get access token from Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "Authorization token required",
			"errorCode": "0001",
		})
		return
	}

	// Extract token from "Bearer <token>" format
	accessToken := strings.TrimPrefix(authHeader, "Bearer ")
	if accessToken == authHeader {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "Invalid authorization format",
			"errorCode": "0001",
		})
		return
	}

	// Get user from context (from JWT middleware) - consistent with other handlers
	userPk := c.GetUint(models.GtipUserPkKey)
	if userPk == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "User not authenticated",
			"errorCode": "0001",
		})
		return
	}

	// Get tenant ID from context for validation
	tenantID, exists := c.Get(models.GtipUserTenantIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"isSuccess": false,
			"message":   "Tenant ID not found",
			"errorCode": "0002",
		})
		return
	}

	_, ok := tenantID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Invalid tenant ID format",
			"errorCode": "0002",
		})
		return
	}

	// Parse request body
	var req models.CreatePaymentTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Invalid request body: " + err.Error(),
			"errorCode": "0003",
		})
		return
	}

	// SECURITY: Validate that frontend provided a valid tenant PK
	if req.TenantPk == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Tenant PK is required and must be provided by client",
			"errorCode": "0006",
		})
		return
	}

	// Optional: If you want to restrict to specific mapping, uncomment this:
	// expectedTenantPK := h.config.GetTenantPK(tenantIDStr)
	// if expectedTenantPK != 0 && req.TenantPk != expectedTenantPK {
	// 	c.JSON(http.StatusForbidden, gin.H{
	// 		"isSuccess": false,
	// 		"message":   "Tenant PK mismatch for tenant: " + tenantIDStr,
	// 		"errorCode": "0007",
	// 	})
	// 	return
	// }

	// Ensure all invoices use the same tenant PK
	for i := range req.Invoices {
		req.Invoices[i].TenantPk = req.TenantPk
	}

	// Add default duration if not provided (12 hours = 43200 seconds)
	if req.Duration == 0 {
		req.Duration = 43200
	}

	// Create payment transaction (convert uint to int64)
	resp, err := h.paymentService.CreatePaymentTransaction(c.Request.Context(), int64(userPk), accessToken, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to create payment transaction: " + err.Error(),
			"errorCode": "0004",
		})
		return
	}

	// Return GTIP-PAYMENT format response
	c.JSON(http.StatusOK, gin.H{
		"isSuccess": true,
		"message":   "OK",
		"data":      resp,
	})
}

// GetPaymentTransaction retrieves a payment transaction by ID
// @Summary Get Payment Transaction
// @Description Get payment transaction details by transaction ID
// @Tags payments
// @Produce json
// @Param transactionId path string true "Transaction ID"
// @Success 200 {object} models.ResponseBody{data=models.GetPaymentTransactionResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 404 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/payments/transactions/{transactionId} [get]
func (h *PaymentHandler) GetPaymentTransaction(c *gin.Context) {
	// Get user from context
	userPkInterface, exists := c.Get(models.GtipUserPkKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Missing user information",
		))
		return
	}

	// Handle both uint and int64 types from context
	var userPk int64
	switch v := userPkInterface.(type) {
	case uint:
		userPk = int64(v)
	case int64:
		userPk = v
	default:
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"Invalid user information",
			"User PK is not valid",
		))
		return
	}

	// Get transaction ID from path
	transactionId := c.Param("transactionId")
	if transactionId == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid request",
			"Transaction ID is required",
		))
		return
	}

	// Get payment transaction
	resp, err := h.paymentService.GetPaymentTransaction(c.Request.Context(), userPk, transactionId)
	if err != nil {
		if err.Error() == "payment transaction not found" {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"Transaction not found",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get payment transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(resp, "Payment transaction retrieved successfully"))
}

// GetPaymentTransactionByOrderId retrieves a payment transaction by order ID
// @Summary Get Payment Transaction by Order ID
// @Description Get payment transaction details by order ID
// @Tags payments
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} models.ResponseBody{data=models.GetPaymentTransactionResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 404 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/payments/transactions/order/{orderId} [get]
func (h *PaymentHandler) GetPaymentTransactionByOrderId(c *gin.Context) {
	// Get user from context
	userPkInterface, exists := c.Get(models.GtipUserPkKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Missing user information",
		))
		return
	}

	// Handle both uint and int64 types from context
	var userPk int64
	switch v := userPkInterface.(type) {
	case uint:
		userPk = int64(v)
	case int64:
		userPk = v
	default:
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"Invalid user information",
			"User PK is not valid",
		))
		return
	}

	// Get order ID from path
	orderId := c.Param("orderId")
	if orderId == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid request",
			"Order ID is required",
		))
		return
	}

	// Get payment transaction by order ID
	resp, err := h.paymentService.GetPaymentTransactionByOrderId(c.Request.Context(), userPk, orderId)
	if err != nil {
		if err.Error() == "payment transaction not found" {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"Transaction not found",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get payment transaction",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(resp, "Payment transaction retrieved successfully"))
}

// GetTransactionStatusFromGTIP gets detailed transaction status from GTIP API
// @Summary Get Transaction Status from GTIP
// @Description Get detailed transaction status directly from GTIP API by order ID - matches GTIP-PAYMENT API spec
// @Tags payments
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} models.ResponseBody{data=gtip.GetTransactionStatusResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 404 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/transactions/services-get-transaction/{orderId} [get]
func (h *PaymentHandler) GetTransactionStatusFromGTIP(c *gin.Context) {
	// Get order ID from path
	orderId := c.Param("orderId")
	if orderId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Order ID is required",
			"errorCode": "0001",
		})
		return
	}

	// Get transaction status from GTIP API
	resp, err := h.paymentService.GetTransactionStatusFromGTIP(c.Request.Context(), orderId)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"isSuccess": false,
				"message":   "Transaction not found",
				"errorCode": "0002",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to get transaction status",
			"errorCode": "0003",
		})
		return
	}

	// Auto-reconcile: Update our local database with the current status from GTIP
	// This ensures that status changes are reflected in our system automatically
	_ = h.paymentService.ReconcileStatusByOrderID(c.Request.Context(), orderId)

	// Return GTIP-PAYMENT format response (exact match with documentation)
	c.JSON(http.StatusOK, gin.H{
		"isSuccess": true,
		"message":   "OK",
		"data":      resp,
	})
}

// ListPaymentTransactions retrieves payment transactions with pagination
// @Summary List Payment Transactions
// @Description Get paginated list of payment transactions for the authenticated user
// @Tags payments
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Param status query string false "Filter by status (pending, paid, failed, expired, canceled)"
// @Success 200 {object} models.ResponseBody{data=models.PaymentTransactionListResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/payments/transactions [get]
func (h *PaymentHandler) ListPaymentTransactions(c *gin.Context) {
	// Get user from context
	userPkInterface, exists := c.Get(models.GtipUserPkKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Missing user information",
		))
		return
	}

	// Handle both uint and int64 types from context
	var userPk int64
	switch v := userPkInterface.(type) {
	case uint:
		userPk = int64(v)
	case int64:
		userPk = v
	default:
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"Invalid user information",
			"User PK is not valid",
		))
		return
	}

	// Parse query parameters
	page := 1
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	pageSize := 10
	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 && ps <= 100 {
			pageSize = ps
		}
	}

	status := c.Query("status")

	// Get payment transactions
	resp, err := h.paymentService.ListPaymentTransactions(c.Request.Context(), userPk, page, pageSize, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get payment transactions",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(resp, "Payment transactions retrieved successfully"))
}

// UpdatePaymentStatus updates payment status (webhook endpoint)
// @Summary Update Payment Status
// @Description Update payment transaction status (used by payment gateway webhook)
// @Tags payments
// @Accept json
// @Produce json
// @Param request body models.UpdatePaymentStatusRequest true "Payment status update request"
// @Success 200 {object} models.ResponseBody
// @Failure 400 {object} models.ResponseBody
// @Failure 404 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/payments/webhook/status [post]
func (h *PaymentHandler) UpdatePaymentStatus(c *gin.Context) {
	// Parse request body
	var req models.UpdatePaymentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid request",
			err.Error(),
		))
		return
	}

	// Normalize and validate status (support multiple formats from different providers)
	status := strings.ToLower(req.Status) // normalize to lowercase

	// Map from various provider formats to internal status
	switch status {
	case "1", "pending":
		status = "pending"
	case "2", "paid", "success", "settlement":
		status = "paid"
	case "3", "failed", "failure":
		status = "failed"
	case "4", "expired", "timeout":
		status = "expired"
	case "5", "canceled", "cancelled":
		status = "canceled"
	default:
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid status",
			"Status must be one of: pending, paid, failed, expired, canceled (received: "+req.Status+")",
		))
		return
	}

	// Update normalized status back to request
	req.Status = status

	// Update payment status
	err := h.paymentService.UpdatePaymentStatus(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "payment transaction not found" {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"Transaction not found",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to update payment status",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(nil, "Payment status updated successfully"))
}

// ReconcilePaymentByOrderID manually reconciles payment status with GTIP
// @Summary Reconcile Payment Status
// @Description Fetch payment status from GTIP and update local database
// @Tags payments
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} models.ResponseBody
// @Failure 400 {object} models.ResponseBody
// @Failure 404 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/payments/reconcile/{orderId} [post]
func (h *PaymentHandler) ReconcilePaymentByOrderID(c *gin.Context) {
	orderId := c.Param("orderId")
	if orderId == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid request",
			"Order ID is required",
		))
		return
	}

	// Reconcile payment status
	err := h.paymentService.ReconcileStatusByOrderID(c.Request.Context(), orderId)
	if err != nil {
		if strings.Contains(err.Error(), "no payment transaction found") {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"Transaction not found",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to reconcile payment status",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(nil, "Payment status reconciled successfully"))
}
