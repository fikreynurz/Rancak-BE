package handlers

import (
	"context"
	"finance-manager/config"
	"finance-manager/models"
	"finance-manager/services"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// getAuth is a helper to extract authenticated user and tenant PKs from context.
func getAuth(c *gin.Context) (userPk int64, tenantPk int64, err error) {
	userPkUint := c.GetUint(models.GtipUserPkKey)
	if userPkUint == 0 {
		return 0, 0, fmt.Errorf("unauthenticated: user pk is zero")
	}
	userPk = int64(userPkUint)

	tenantPkAny, ok := c.Get(models.GtipUserTenantPKKey)
	if !ok {
		return 0, 0, fmt.Errorf("unauthenticated: tenant pk missing")
	}

	switch v := tenantPkAny.(type) {
	case int64:
		tenantPk = v
	case int:
		tenantPk = int64(v)
	default:
		return 0, 0, fmt.Errorf("unauthenticated: tenant pk has invalid type")
	}

	if tenantPk == 0 {
		return 0, 0, fmt.Errorf("unauthenticated: tenant pk is zero")
	}

	return
}

// PaymentHandler handles payment-related HTTP requests
type PaymentHandler struct {
	paymentService *services.PaymentService
	quotaService   *services.QuotaService
	config         *config.Config
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentService *services.PaymentService, quotaService *services.QuotaService, cfg *config.Config) *PaymentHandler {
	return &PaymentHandler{
		paymentService: paymentService,
		quotaService:   quotaService,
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

	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"isSuccess": false, "message": err.Error()})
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

	// SECURITY: Override tenant PK and user PK from request with values from context
	req.UserPk = userPk
	req.TenantPk = tenantPk
	for i := range req.Invoices {
		req.Invoices[i].UserPk = userPk
		req.Invoices[i].TenantPk = tenantPk
	}

	// Add default duration if not provided (12 hours = 43200 seconds)
	if req.Duration == 0 {
		req.Duration = 43200
	}

	// Create payment transaction
	resp, err := h.paymentService.CreatePaymentTransaction(c.Request.Context(), userPk, accessToken, req)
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
	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(http.StatusUnauthorized, "Authentication failed", err.Error()))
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
	resp, err := h.paymentService.GetPaymentTransaction(c.Request.Context(), userPk, tenantPk, transactionId)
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
	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(http.StatusUnauthorized, "Authentication failed", err.Error()))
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
	resp, err := h.paymentService.GetPaymentTransactionByOrderId(c.Request.Context(), userPk, tenantPk, orderId)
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
	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(http.StatusUnauthorized, "Authentication failed", err.Error()))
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
	resp, err := h.paymentService.ListPaymentTransactions(c.Request.Context(), userPk, tenantPk, page, pageSize, status)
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

	// If payment is successful, allocate quota to user
	if status == "paid" {
		err := h.allocateQuotaFromPayment(c.Request.Context(), req.OrderId)
		if err != nil {
			// Log error but don't fail the webhook response
			// The payment status was already updated successfully
			fmt.Printf("Warning: Failed to allocate quota for order %s: %v\n", req.OrderId, err)
		}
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

// allocateQuotaFromPayment allocates quota to user based on successful payment
func (h *PaymentHandler) allocateQuotaFromPayment(ctx context.Context, orderId string) error {
	// Skip allocation if orderId is empty
	if orderId == "" {
		return fmt.Errorf("order ID is required for quota allocation")
	}

	// Check if this is a quota purchase order (starts with QT-)
	if !strings.HasPrefix(orderId, "QT-") {
		// Not a quota purchase, skip allocation
		return nil
	}

	// Parse order ID to extract information
	// Format: QT-FIXED-20250908143022-418-15 or QT-CUSTOM-20250908143022-418-5
	parts := strings.Split(orderId, "-")
	if len(parts) < 5 {
		return fmt.Errorf("invalid quota order ID format: %s", orderId)
	}

	packageType := parts[1]   // FIXED or CUSTOM
	userPkStr := parts[3]     // User PK
	templateIdStr := parts[4] // Template ID

	// Convert user PK
	userPk, err := strconv.ParseInt(userPkStr, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid user PK in order ID %s: %v", orderId, err)
	}

	// Convert template ID
	templateId, err := strconv.ParseUint(templateIdStr, 10, 32)
	if err != nil {
		return fmt.Errorf("invalid template ID in order ID %s: %v", orderId, err)
	}

	// Get package template to determine quota amount
	templates, err := h.quotaService.GetAvailablePackageTemplates()
	if err != nil {
		return fmt.Errorf("failed to fetch package templates: %v", err)
	}

	var selectedTemplate *models.QuotaPackageTemplate
	for _, template := range templates {
		if template.ID == uint(templateId) {
			selectedTemplate = &template
			break
		}
	}

	if selectedTemplate == nil {
		return fmt.Errorf("package template not found for ID %d", templateId)
	}

	var quotaAmount int
	if packageType == "FIXED" {
		// Fixed package: use template quantity
		quotaAmount = selectedTemplate.Quantity
	} else if packageType == "CUSTOM" {
		// Custom package: extract quantity from GTIP payment details
		// We need to get the payment transaction to see the actual quantity purchased
		quotaAmount, err = h.getQuotaQuantityFromPaymentTransaction(ctx, orderId)
		if err != nil {
			return fmt.Errorf("failed to get quota quantity for custom package: %v", err)
		}
	} else {
		return fmt.Errorf("unknown package type: %s", packageType)
	}

	// Add quota to user account
	err = h.quotaService.AddQuota(uint(userPk), quotaAmount)
	if err != nil {
		return fmt.Errorf("failed to add quota to user %d: %v", userPk, err)
	}

	log.Printf("Successfully allocated %d quota to user %d for order %s", quotaAmount, userPk, orderId)
	return nil
}

// getQuotaQuantityFromPaymentTransaction retrieves the quantity from payment transaction for custom packages
func (h *PaymentHandler) getQuotaQuantityFromPaymentTransaction(ctx context.Context, orderId string) (int, error) {
	// Get transaction status from GTIP to extract quantity
	resp, err := h.paymentService.GetTransactionStatusFromGTIP(ctx, orderId)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction status: %v", err)
	}

	// Parse GTIP response to find quantity
	// The quantity should be in the invoice items
	if len(resp.Invoices) > 0 && len(resp.Invoices[0].InvoiceItems) > 0 {
		// Assuming the first item contains the quota quantity
		quantity := resp.Invoices[0].InvoiceItems[0].Quantity
		return quantity, nil
	}

	return 0, fmt.Errorf("no invoice items found in transaction response")
}

// CreateQuotaPaymentRequest represents the request for purchasing a fixed quota package
type CreateQuotaPaymentRequest struct {
	PackageTemplateID uint `json:"packageTemplateId" binding:"required"`
}

// CreateCustomQuotaPaymentRequest represents the request for purchasing a custom quota package
type CreateCustomQuotaPaymentRequest struct {
	PackageTemplateID uint `json:"packageTemplateId" binding:"required"`
	Quantity          int  `json:"quantity" binding:"required,min=1"`
}

// CreateQuotaPayment creates a payment transaction for purchasing a fixed quota package
// @Summary Purchase Fixed Quota Package
// @Description Create payment transaction for purchasing a predefined quota package
// @Tags quota
// @Accept json
// @Produce json
// @Param request body CreateQuotaPaymentRequest true "Quota package purchase request"
// @Success 200 {object} models.ResponseBody{data=models.CreatePaymentTransactionResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/quota/packages/buy [post]
func (h *PaymentHandler) CreateQuotaPayment(c *gin.Context) {
	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"isSuccess": false, "message": err.Error()})
		return
	}

	// Parse request body
	var req CreateQuotaPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Invalid request format: " + err.Error(),
			"errorCode": "0002",
		})
		return
	}

	// Get quota package template
	templates, err := h.quotaService.GetAvailablePackageTemplates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to fetch package templates",
			"errorCode": "0003",
		})
		return
	}

	var selectedTemplate *models.QuotaPackageTemplate
	for _, template := range templates {
		if template.ID == req.PackageTemplateID && !template.IsCustomizable {
			selectedTemplate = &template
			break
		}
	}

	if selectedTemplate == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Invalid package template ID or package is customizable",
			"errorCode": "0004",
		})
		return
	}

	// Generate unique order ID with timestamp
	timestamp := time.Now().Format("20060102150405")
	orderId := fmt.Sprintf("QT-FIXED-%s-%d-%d", timestamp, userPk, selectedTemplate.ID)

	// Create payment transaction request (matching GTIP Payment Hub format)
	paymentReq := models.CreatePaymentTransactionRequest{
		UserPk:   userPk,   // From authorization token
		TenantPk: tenantPk, // From authorization token
		Duration: 43200,    // 12 hours
		Invoices: []models.CreatePaymentInvoiceRequest{
			{
				OrderId:  orderId, // Auto-generated by backend
				UserPk:   userPk,
				TenantPk: tenantPk,
				Items: []models.PaymentTransactionItemDto{
					{
						Name:     "Kuota Rancak",
						Quantity: selectedTemplate.Quantity,
						Price:    selectedTemplate.FinalPrice,
					},
				},
				Fees: []models.PaymentTransactionFeeDto{
					{
						Name:  "Biaya Admin",
						Value: 2500, // Admin fee (can be configurable)
					},
				},
				Deductions: []models.PaymentTransactionFeeDto{},
				Amount:     selectedTemplate.FinalPrice + 2500, // Include admin fee in total
			},
		},
	}

	// Get access token from Authorization header
	authHeader := c.GetHeader("Authorization")
	accessToken := strings.TrimPrefix(authHeader, "Bearer ")

	// Create payment transaction
	resp, err := h.paymentService.CreatePaymentTransaction(c.Request.Context(), userPk, accessToken, paymentReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to create payment transaction: " + err.Error(),
			"errorCode": "0005",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isSuccess": true,
		"message":   "Payment transaction created successfully",
		"data":      resp,
	})
}

// CreateCustomQuotaPayment creates a payment transaction for purchasing a custom quota package
// @Summary Purchase Custom Quota Package
// @Description Create payment transaction for purchasing a customizable quota package with custom quantity
// @Tags quota
// @Accept json
// @Produce json
// @Param request body CreateCustomQuotaPaymentRequest true "Custom quota package purchase request"
// @Success 200 {object} models.ResponseBody{data=models.CreatePaymentTransactionResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/quota/packages/buy-custom [post]
func (h *PaymentHandler) CreateCustomQuotaPayment(c *gin.Context) {
	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"isSuccess": false, "message": err.Error()})
		return
	}

	// Parse request body
	var req CreateCustomQuotaPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Invalid request format: " + err.Error(),
			"errorCode": "0002",
		})
		return
	}

	// Get quota package template
	templates, err := h.quotaService.GetAvailablePackageTemplates()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to fetch package templates",
			"errorCode": "0003",
		})
		return
	}

	var selectedTemplate *models.QuotaPackageTemplate
	for _, template := range templates {
		if template.ID == req.PackageTemplateID && template.IsCustomizable {
			selectedTemplate = &template
			break
		}
	}

	if selectedTemplate == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Invalid package template ID or package is not customizable",
			"errorCode": "0004",
		})
		return
	}

	// Validate quantity within limits
	if req.Quantity < selectedTemplate.MinQuantity || req.Quantity > selectedTemplate.MaxQuantity {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   fmt.Sprintf("Quantity must be between %d and %d", selectedTemplate.MinQuantity, selectedTemplate.MaxQuantity),
			"errorCode": "0006",
		})
		return
	}

	// Calculate total price (for custom packages, FinalPrice is price per unit)
	totalPrice := selectedTemplate.FinalPrice * float64(req.Quantity)

	// Generate unique order ID with timestamp
	timestamp := time.Now().Format("20060102150405")
	orderId := fmt.Sprintf("QT-CUSTOM-%s-%d-%d", timestamp, userPk, selectedTemplate.ID)

	// Create payment transaction request (matching GTIP Payment Hub format)
	paymentReq := models.CreatePaymentTransactionRequest{
		UserPk:   userPk,   // From authorization token
		TenantPk: tenantPk, // From authorization token
		Duration: 43200,    // 12 hours
		Invoices: []models.CreatePaymentInvoiceRequest{
			{
				OrderId:  orderId, // Auto-generated by backend
				UserPk:   userPk,
				TenantPk: tenantPk,
				Items: []models.PaymentTransactionItemDto{
					{
						Name:     "Kuota Rancak",
						Quantity: req.Quantity,
						Price:    totalPrice,
					},
				},
				Fees: []models.PaymentTransactionFeeDto{
					{
						Name:  "Biaya Admin",
						Value: 2500, // Admin fee (can be configurable)
					},
				},
				Deductions: []models.PaymentTransactionFeeDto{},
				Amount:     totalPrice + 2500, // Include admin fee in total
			},
		},
	}

	// Get access token from Authorization header
	authHeader := c.GetHeader("Authorization")
	accessToken := strings.TrimPrefix(authHeader, "Bearer ")

	// Create payment transaction
	resp, err := h.paymentService.CreatePaymentTransaction(c.Request.Context(), userPk, accessToken, paymentReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to create payment transaction: " + err.Error(),
			"errorCode": "0005",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isSuccess": true,
		"message":   "Payment transaction created successfully",
		"data":      resp,
	})
}

// GetQuotaPurchaseStatus gets the status of a quota purchase by order ID
// @Summary Get Quota Purchase Status
// @Description Get the payment status of a quota purchase transaction
// @Tags quota
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} models.ResponseBody{data=models.GetPaymentTransactionResponse}
// @Failure 400 {object} models.ResponseBody
// @Failure 401 {object} models.ResponseBody
// @Failure 404 {object} models.ResponseBody
// @Failure 500 {object} models.ResponseBody
// @Router /api/quota/purchases/{orderId}/status [get]
func (h *PaymentHandler) GetQuotaPurchaseStatus(c *gin.Context) {
	userPk, tenantPk, err := getAuth(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"isSuccess": false, "message": err.Error()})
		return
	}

	orderId := c.Param("orderId")
	if orderId == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"isSuccess": false,
			"message":   "Order ID is required",
			"errorCode": "0002",
		})
		return
	}

	// Get payment transaction by order ID
	resp, err := h.paymentService.GetPaymentTransactionByOrderId(c.Request.Context(), userPk, tenantPk, orderId)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{
				"isSuccess": false,
				"message":   "Purchase transaction not found",
				"errorCode": "0007",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"isSuccess": false,
			"message":   "Failed to get purchase status: " + err.Error(),
			"errorCode": "0008",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"isSuccess": true,
		"message":   "Purchase status retrieved successfully",
		"data":      resp,
	})
}
