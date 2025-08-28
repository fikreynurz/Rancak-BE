package services

import (
	"context"
	"finance-manager/config"
	"finance-manager/models"
	"finance-manager/services/gtip"
	"finance-manager/utils"
	"fmt"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

// PaymentService handles payment operations
type PaymentService struct {
	db         *gorm.DB
	gtipClient *gtip.Client
	config     *config.Config
}

// NewPaymentService creates a new payment service
func NewPaymentService(db *gorm.DB, gtipClient *gtip.Client, cfg *config.Config) *PaymentService {
	return &PaymentService{
		db:         db,
		gtipClient: gtipClient,
		config:     cfg,
	}
}

// getTodaySerialNumber gets the count of payment transactions created today
// This will be used as the serial number for generating OrderID
func (s *PaymentService) getTodaySerialNumber() (int, error) {
	var count int64
	today := time.Now().Format("2006-01-02")

	err := s.db.Model(&models.PaymentTransaction{}).
		Where("DATE(created_at) = ?", today).
		Count(&count).Error

	if err != nil {
		return 0, fmt.Errorf("failed to get today's serial number: %v", err)
	}

	return int(count), nil
}

// CreatePaymentTransaction creates a new payment transaction
func (s *PaymentService) CreatePaymentTransaction(ctx context.Context, userPk int64, accessToken string, req models.CreatePaymentTransactionRequest) (*models.CreatePaymentTransactionResponse, error) {
	// Validate request
	if len(req.Invoices) == 0 {
		return nil, fmt.Errorf("at least one invoice is required")
	}

	// Get tenant PK dynamically - NO HARDCODE
	// The tenant PK should be passed from the handler based on user's actual tenant
	if req.TenantPk == 0 {
		return nil, fmt.Errorf("tenant PK is required and must be provided dynamically")
	}

	// Generate unique OrderID with format: {tahun-2000}{bulan}{hari}{5 random}{0}{serial per tanggal}
	todaySerial, err := s.getTodaySerialNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to get today's serial number: %v", err)
	}

	generatedOrderID := utils.GenerateOrderID(todaySerial)

	// Calculate total amount and validate
	var totalAmount float64
	var gtipInvoices []gtip.CreateInvoiceDto

	for i, invoice := range req.Invoices {
		if len(invoice.Items) == 0 {
			return nil, fmt.Errorf("invoice %d must have at least one item", i+1)
		}

		// Validate userPk and tenantPk match in invoice
		if invoice.UserPk != 0 && invoice.UserPk != userPk {
			return nil, fmt.Errorf("invoice %d userPk mismatch: expected %d, got %d", i+1, userPk, invoice.UserPk)
		}
		if invoice.TenantPk != 0 && invoice.TenantPk != req.TenantPk {
			return nil, fmt.Errorf("invoice %d tenantPk mismatch: expected %d, got %d", i+1, req.TenantPk, invoice.TenantPk)
		}

		// Convert items
		var gtipItems []gtip.InvoiceItemDto
		var itemsTotal float64
		for _, item := range invoice.Items {
			gtipItems = append(gtipItems, gtip.InvoiceItemDto{
				Name:     item.Name,
				Quantity: item.Quantity,
				Price:    item.Price,
			})
			itemsTotal += item.Price
		}

		// Convert fees
		var gtipFees []gtip.OrderFeeDto
		var feesTotal float64
		for _, fee := range invoice.Fees {
			gtipFees = append(gtipFees, gtip.OrderFeeDto{
				Name:  fee.Name,
				Value: fee.Value,
			})
			feesTotal += fee.Value
		}

		// Convert deductions
		var gtipDeductions []gtip.OrderFeeDto
		var deductionsTotal float64
		for _, deduction := range invoice.Deductions {
			gtipDeductions = append(gtipDeductions, gtip.OrderFeeDto{
				Name:  deduction.Name,
				Value: deduction.Value,
			})
			deductionsTotal += deduction.Value
		}

		// Validate amount calculation
		calculatedAmount := itemsTotal + feesTotal - deductionsTotal
		if calculatedAmount != invoice.Amount {
			return nil, fmt.Errorf("invoice %d amount mismatch: expected %.2f, got %.2f", i+1, calculatedAmount, invoice.Amount)
		}

		gtipInvoices = append(gtipInvoices, gtip.CreateInvoiceDto{
			OrderId:    generatedOrderID, // Use generated OrderID for all invoices
			UserPk:     userPk,
			TenantPk:   req.TenantPk,
			Items:      gtipItems,
			Fees:       gtipFees,
			Deductions: gtipDeductions,
			Amount:     invoice.Amount,
		})

		totalAmount += invoice.Amount
	}

	// Set default duration if not provided (12 hours = 43200 seconds)
	duration := req.Duration
	if duration == 0 {
		duration = 43200
	}

	// Create GTIP transaction request
	gtipReq := gtip.CreateTransactionDto{
		UserPk:   userPk,
		TenantPk: req.TenantPk,
		Duration: duration,
		Invoices: gtipInvoices,
	}

	// Call GTIP API
	gtipResp, err := s.gtipClient.CreateTransaction(ctx, gtipReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create GTIP transaction: %v", err)
	}

	// Calculate expiry time based on duration
	expiresAt := time.Now().Add(time.Duration(duration) * time.Second)

	// Generate skey using GTIP format: "5bdai1" + base64(transactionId|accessToken)
	skey := utils.GeneratePaymentSkey(gtipResp.TransactionId, accessToken)

	// Replace {skey} placeholder with actual skey in payment URL
	actualPaymentUrl := strings.Replace(gtipResp.PaymentUrl, "{skey}", skey, -1)

	// Save to database
	paymentTx := models.PaymentTransaction{
		TransactionId: gtipResp.TransactionId,
		OrderId:       generatedOrderID, // Use generated unique OrderID
		UserPk:        userPk,
		TenantPk:      req.TenantPk,
		Amount:        totalAmount,
		Status:        models.PaymentStatusPending,
		PaymentUrl:    actualPaymentUrl, // Store actual payment URL with skey
		Skey:          skey,             // Store skey separately for reference
		ExpiresAt:     expiresAt,
	}

	if err := s.db.Create(&paymentTx).Error; err != nil {
		return nil, fmt.Errorf("failed to save payment transaction: %v", err)
	}

	// Save items, fees, and deductions
	for i, invoice := range req.Invoices {
		log.Printf("📝 Processing invoice %d: %d items, %d fees, %d deductions",
			i+1, len(invoice.Items), len(invoice.Fees), len(invoice.Deductions))

		// Save items
		for _, item := range invoice.Items {
			paymentItem := models.PaymentTransactionItem{
				PaymentTransactionID: paymentTx.ID,
				Name:                 item.Name,
				Quantity:             item.Quantity,
				Price:                item.Price,
			}
			if err := s.db.Create(&paymentItem).Error; err != nil {
				return nil, fmt.Errorf("failed to save payment item: %v", err)
			}
		}

		// Save fees
		for j, fee := range invoice.Fees {
			log.Printf("💰 Saving fee %d for invoice %d: %s = %.0f", j+1, i+1, fee.Name, fee.Value)
			paymentFee := models.PaymentTransactionFee{
				PaymentTransactionID: paymentTx.ID,
				Name:                 fee.Name,
				Value:                fee.Value,
				Type:                 "fee",
			}
			if err := s.db.Create(&paymentFee).Error; err != nil {
				return nil, fmt.Errorf("failed to save payment fee: %v", err)
			}
		}

		// Save deductions
		for j, deduction := range invoice.Deductions {
			log.Printf("💸 Saving deduction %d for invoice %d: %s = %.0f", j+1, i+1, deduction.Name, deduction.Value)
			paymentDeduction := models.PaymentTransactionFee{
				PaymentTransactionID: paymentTx.ID,
				Name:                 deduction.Name,
				Value:                deduction.Value,
				Type:                 "deduction",
			}
			if err := s.db.Create(&paymentDeduction).Error; err != nil {
				return nil, fmt.Errorf("failed to save payment deduction: %v", err)
			}
		}
	}

	return &models.CreatePaymentTransactionResponse{
		TransactionId: gtipResp.TransactionId,
		OrderId:       generatedOrderID, // Include generated OrderID in response
		PaymentUrl:    actualPaymentUrl, // Include actual payment URL with skey
		Skey:          skey,             // Include skey for frontend reference
		ExpiresAt:     expiresAt.Format(time.RFC3339),
		Amount:        totalAmount,
		Status:        string(models.PaymentStatusPending),
	}, nil
}

// GetPaymentTransaction retrieves a payment transaction by ID
func (s *PaymentService) GetPaymentTransaction(ctx context.Context, userPk int64, transactionId string) (*models.GetPaymentTransactionResponse, error) {
	var paymentTx models.PaymentTransaction

	query := s.db.Where("transaction_id = ?", transactionId)
	// If userPk is provided, filter by user
	if userPk > 0 {
		query = query.Where("user_pk = ?", userPk)
	}

	if err := query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("payment transaction not found")
		}
		return nil, fmt.Errorf("failed to get payment transaction: %v", err)
	}

	// Auto-reconcile if transaction is pending and not expired yet
	if paymentTx.Status == models.PaymentStatusPending && time.Now().Before(paymentTx.ExpiresAt) {
		// Try to reconcile with GTIP (ignore errors, just continue with current data)
		if err := s.ReconcileStatusByOrderID(ctx, paymentTx.OrderId); err == nil {
			// Reload the transaction if reconciliation was successful
			if err := query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx).Error; err == nil {
				// Successfully reloaded with updated status
			}
		}
	}

	// Convert fees and deductions
	var fees []models.PaymentTransactionFeeDto
	var deductions []models.PaymentTransactionFeeDto

	for _, fee := range paymentTx.Fees {
		if fee.Type == "fee" {
			fees = append(fees, models.PaymentTransactionFeeDto{
				Name:  fee.Name,
				Value: fee.Value,
			})
		}
	}

	for _, deduction := range paymentTx.Deductions {
		if deduction.Type == "deduction" {
			deductions = append(deductions, models.PaymentTransactionFeeDto{
				Name:  deduction.Name,
				Value: deduction.Value,
			})
		}
	}

	resp := &models.GetPaymentTransactionResponse{
		TransactionId: paymentTx.TransactionId,
		OrderId:       paymentTx.OrderId,
		Amount:        paymentTx.Amount,
		Status:        string(paymentTx.Status),
		PaymentUrl:    paymentTx.PaymentUrl,
		ExpiresAt:     paymentTx.ExpiresAt.Format(time.RFC3339),
		CreatedAt:     paymentTx.CreatedAt.Format(time.RFC3339),
		Items:         paymentTx.Items,
		Fees:          fees,
		Deductions:    deductions,
	}

	if paymentTx.PaidAt != nil {
		paidAtStr := paymentTx.PaidAt.Format(time.RFC3339)
		resp.PaidAt = &paidAtStr
	}

	return resp, nil
}

// GetPaymentTransactionByOrderId retrieves a payment transaction by order ID
func (s *PaymentService) GetPaymentTransactionByOrderId(ctx context.Context, userPk int64, orderId string) (*models.GetPaymentTransactionResponse, error) {
	var paymentTx models.PaymentTransaction

	query := s.db.Where("order_id = ?", orderId)
	// If userPk is provided, filter by user
	if userPk > 0 {
		query = query.Where("user_pk = ?", userPk)
	}

	if err := query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("payment transaction not found")
		}
		return nil, fmt.Errorf("failed to get payment transaction: %v", err)
	}

	// Auto-reconcile if transaction is pending and not expired yet
	if paymentTx.Status == models.PaymentStatusPending && time.Now().Before(paymentTx.ExpiresAt) {
		// Try to reconcile with GTIP (ignore errors, just continue with current data)
		if err := s.ReconcileStatusByOrderID(ctx, paymentTx.OrderId); err == nil {
			// Reload the transaction if reconciliation was successful
			if err := query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx).Error; err == nil {
				// Successfully reloaded with updated status
			}
		}
	}

	// Convert fees and deductions
	var fees []models.PaymentTransactionFeeDto
	var deductions []models.PaymentTransactionFeeDto

	for _, fee := range paymentTx.Fees {
		if fee.Type == "fee" {
			fees = append(fees, models.PaymentTransactionFeeDto{
				Name:  fee.Name,
				Value: fee.Value,
			})
		}
	}

	for _, deduction := range paymentTx.Deductions {
		if deduction.Type == "deduction" {
			deductions = append(deductions, models.PaymentTransactionFeeDto{
				Name:  deduction.Name,
				Value: deduction.Value,
			})
		}
	}

	resp := &models.GetPaymentTransactionResponse{
		TransactionId: paymentTx.TransactionId,
		OrderId:       paymentTx.OrderId,
		Amount:        paymentTx.Amount,
		Status:        string(paymentTx.Status),
		PaymentUrl:    paymentTx.PaymentUrl,
		ExpiresAt:     paymentTx.ExpiresAt.Format(time.RFC3339),
		CreatedAt:     paymentTx.CreatedAt.Format(time.RFC3339),
		Items:         paymentTx.Items,
		Fees:          fees,
		Deductions:    deductions,
	}

	if paymentTx.PaidAt != nil {
		paidAtStr := paymentTx.PaidAt.Format(time.RFC3339)
		resp.PaidAt = &paidAtStr
	}

	return resp, nil
}

// GetTransactionStatusFromGTIP gets detailed transaction status directly from GTIP API by order ID
func (s *PaymentService) GetTransactionStatusFromGTIP(ctx context.Context, orderId string) (*gtip.GetTransactionStatusResponse, error) {
	// Call GTIP API to get transaction status
	gtipResp, err := s.gtipClient.GetTransactionStatus(ctx, orderId)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction status from GTIP: %v", err)
	}

	return gtipResp, nil
}

// ListPaymentTransactions retrieves payment transactions with pagination
func (s *PaymentService) ListPaymentTransactions(ctx context.Context, userPk int64, page, pageSize int, status string) (*models.PaymentTransactionListResponse, error) {
	query := s.db.Model(&models.PaymentTransaction{}).Where("user_pk = ?", userPk)

	// Filter by status if provided
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Count total records
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count payment transactions: %v", err)
	}

	// Calculate pagination
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	totalPages := (int(total) + pageSize - 1) / pageSize

	// Get records
	var paymentTxs []models.PaymentTransaction
	if err := query.Preload("Items").Preload("Fees").Preload("Deductions").
		Offset(offset).Limit(pageSize).
		Order("created_at DESC").Find(&paymentTxs).Error; err != nil {
		return nil, fmt.Errorf("failed to get payment transactions: %v", err)
	}

	// Auto-reconcile pending transactions that are not expired yet
	// This ensures when user opens history page, they see the most current status
	for i := range paymentTxs {
		if paymentTxs[i].Status == models.PaymentStatusPending && time.Now().Before(paymentTxs[i].ExpiresAt) {
			// Try to reconcile with GTIP (ignore errors, just continue)
			if err := s.ReconcileStatusByOrderID(ctx, paymentTxs[i].OrderId); err == nil {
				// Reload this specific transaction to get updated status
				s.db.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTxs[i], paymentTxs[i].ID)
			}
		}
	}

	// Convert to response format
	var transactions []models.GetPaymentTransactionResponse
	for _, paymentTx := range paymentTxs {
		// Convert fees and deductions
		var fees []models.PaymentTransactionFeeDto
		var deductions []models.PaymentTransactionFeeDto

		for _, fee := range paymentTx.Fees {
			if fee.Type == "fee" {
				fees = append(fees, models.PaymentTransactionFeeDto{
					Name:  fee.Name,
					Value: fee.Value,
				})
			}
		}

		for _, deduction := range paymentTx.Deductions {
			if deduction.Type == "deduction" {
				deductions = append(deductions, models.PaymentTransactionFeeDto{
					Name:  deduction.Name,
					Value: deduction.Value,
				})
			}
		}

		resp := models.GetPaymentTransactionResponse{
			TransactionId: paymentTx.TransactionId,
			OrderId:       paymentTx.OrderId,
			Amount:        paymentTx.Amount,
			Status:        string(paymentTx.Status),
			PaymentUrl:    paymentTx.PaymentUrl, // Include PaymentUrl for "Lanjutkan Pembayaran" feature
			ExpiresAt:     paymentTx.ExpiresAt.Format(time.RFC3339),
			CreatedAt:     paymentTx.CreatedAt.Format(time.RFC3339),
			Items:         paymentTx.Items,
			Fees:          fees,
			Deductions:    deductions,
		}

		if paymentTx.PaidAt != nil {
			paidAtStr := paymentTx.PaidAt.Format(time.RFC3339)
			resp.PaidAt = &paidAtStr
		}

		transactions = append(transactions, resp)
	}

	return &models.PaymentTransactionListResponse{
		Transactions: transactions,
		Pagination: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			TotalRows:  int(total),
			TotalPages: totalPages,
		},
	}, nil
}

// UpdatePaymentStatus updates the status of a payment transaction (for webhook)
func (s *PaymentService) UpdatePaymentStatus(ctx context.Context, req models.UpdatePaymentStatusRequest) error {
	var paymentTx models.PaymentTransaction
	if err := s.db.Where("transaction_id = ?", req.TransactionId).First(&paymentTx).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("payment transaction not found")
		}
		return fmt.Errorf("failed to get payment transaction: %v", err)
	}

	// Update status
	updates := map[string]interface{}{
		"status": req.Status,
	}

	// Set timestamps based on status
	now := time.Now()
	switch models.PaymentStatus(req.Status) {
	case models.PaymentStatusPaid:
		if req.PaidAt != "" {
			if paidAt, err := time.Parse(time.RFC3339, req.PaidAt); err == nil {
				updates["paid_at"] = paidAt
			} else {
				updates["paid_at"] = now
			}
		} else {
			updates["paid_at"] = now
		}
	case models.PaymentStatusFailed:
		updates["failed_at"] = now
		if req.ErrorMessage != "" {
			updates["error_message"] = req.ErrorMessage
		}
	}

	if err := s.db.Model(&paymentTx).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update payment status: %v", err)
	}

	return nil
}

// ReconcileStatusByOrderID fetches status from GTIP and updates the DB (manual reconciliation)
func (s *PaymentService) ReconcileStatusByOrderID(ctx context.Context, orderId string) error {
	// Get status from GTIP
	gtipResp, err := s.gtipClient.GetTransactionStatus(ctx, orderId)
	if err != nil {
		return fmt.Errorf("failed to get GTIP status: %w", err)
	}

	// Map GTIP status to our internal status
	status := strings.ToLower(gtipResp.Status)
	switch status {
	case "paid", "success", "settlement":
		status = string(models.PaymentStatusPaid)
	case "failed", "failure":
		status = string(models.PaymentStatusFailed)
	case "expired", "timeout":
		status = string(models.PaymentStatusExpired)
	case "canceled", "cancelled":
		status = string(models.PaymentStatusCanceled)
	default:
		status = string(models.PaymentStatusPending)
	}

	// Prepare updates
	updates := map[string]interface{}{
		"status": status,
	}

	// Add paid_at timestamp if status is paid and we have the timestamp
	if status == string(models.PaymentStatusPaid) && gtipResp.PaidAt != nil {
		updates["paid_at"] = *gtipResp.PaidAt
	}

	// Update the payment transaction using transaction_id (more reliable)
	result := s.db.Model(&models.PaymentTransaction{}).
		Where("transaction_id = ?", gtipResp.TransactionId).
		Updates(updates)

	if result.Error != nil {
		return fmt.Errorf("failed to update payment status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("no payment transaction found with transaction_id: %s", gtipResp.TransactionId)
	}

	return nil
}
