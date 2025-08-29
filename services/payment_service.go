package services

import (
	"context"
	"finance-manager/config"
	"finance-manager/models"
	"finance-manager/services/gtip"
	"finance-manager/utils"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const floatEps = 0.0001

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
func (s *PaymentService) getTodaySerialNumber() (int, error) {
	var count int64
	today := time.Now().Format("2006-01-02")
	err := s.db.Model(&models.PaymentTransaction{}).Where("DATE(created_at) = ?", today).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to get today's serial number: %v", err)
	}
	return int(count), nil
}

// CreatePaymentTransaction creates a new payment transaction
func (s *PaymentService) CreatePaymentTransaction(ctx context.Context, userPk int64, accessToken string, req models.CreatePaymentTransactionRequest) (*models.CreatePaymentTransactionResponse, error) {
	if len(req.Invoices) == 0 {
		return nil, fmt.Errorf("at least one invoice is required")
	}
	if req.TenantPk == 0 {
		return nil, fmt.Errorf("tenant PK is required and must be provided dynamically")
	}

	todaySerial, err := s.getTodaySerialNumber()
	if err != nil {
		return nil, fmt.Errorf("failed to get today's serial number: %v", err)
	}
	generatedOrderID := utils.GenerateOrderID(todaySerial)

	var totalAmount float64
	var gtipInvoices []gtip.CreateInvoiceDto

	for i, invoice := range req.Invoices {
		if len(invoice.Items) == 0 {
			return nil, fmt.Errorf("invoice %d must have at least one item", i+1)
		}

		var gtipItems []gtip.InvoiceItemDto
		var itemsTotal float64
		for _, item := range invoice.Items {
			gtipItems = append(gtipItems, gtip.InvoiceItemDto{Name: item.Name, Quantity: item.Quantity, Price: item.Price})
			itemsTotal += (item.Price * float64(item.Quantity)) // ✅ Corrected amount calculation
		}

		var gtipFees []gtip.OrderFeeDto
		var feesTotal float64
		for _, fee := range invoice.Fees {
			gtipFees = append(gtipFees, gtip.OrderFeeDto{Name: fee.Name, Value: fee.Value})
			feesTotal += fee.Value
		}

		var gtipDeductions []gtip.OrderFeeDto
		var deductionsTotal float64
		for _, deduction := range invoice.Deductions {
			gtipDeductions = append(gtipDeductions, gtip.OrderFeeDto{Name: deduction.Name, Value: deduction.Value})
			deductionsTotal += deduction.Value
		}

		calculatedAmount := itemsTotal + feesTotal - deductionsTotal
		if math.Abs(calculatedAmount-invoice.Amount) > floatEps { // ✅ Corrected float comparison
			return nil, fmt.Errorf("invoice %d amount mismatch: expected %.2f, got %.2f", i+1, calculatedAmount, invoice.Amount)
		}

		gtipInvoices = append(gtipInvoices, gtip.CreateInvoiceDto{
			OrderId:    generatedOrderID,
			UserPk:     userPk,
			TenantPk:   req.TenantPk,
			Items:      gtipItems,
			Fees:       gtipFees,
			Deductions: gtipDeductions,
			Amount:     invoice.Amount,
		})
		totalAmount += invoice.Amount
	}

	duration := req.Duration
	if duration == 0 {
		duration = 43200 // 12 hours
	}

	gtipReq := gtip.CreateTransactionDto{
		UserPk:   userPk,
		TenantPk: req.TenantPk,
		Duration: duration,
		Invoices: gtipInvoices,
	}

	gtipResp, err := s.gtipClient.CreateTransaction(ctx, gtipReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create GTIP transaction: %v", err)
	}

	expiresAt := time.Now().Add(time.Duration(duration) * time.Second)

	// ✅ Generate secure skey
	skey, err := utils.GeneratePaymentSkeySecure(utils.SkeyClaims{
		TxnID:    gtipResp.TransactionId,
		UserPk:   userPk,
		TenantPk: req.TenantPk,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to generate secure skey: %v", err)
	}

	actualPaymentUrl := strings.Replace(gtipResp.PaymentUrl, "{skey}", skey, -1)

	paymentTx := models.PaymentTransaction{
		TransactionId: gtipResp.TransactionId,
		OrderId:       generatedOrderID,
		UserPk:        userPk,
		TenantPk:      req.TenantPk,
		Amount:        totalAmount,
		Status:        models.PaymentStatusPending,
		PaymentUrl:    actualPaymentUrl,
		Skey:          skey,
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
		for _, fee := range invoice.Fees {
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
		for _, deduction := range invoice.Deductions {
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
		OrderId:       generatedOrderID,
		PaymentUrl:    actualPaymentUrl,
		Skey:          skey,
		ExpiresAt:     expiresAt.Format(time.RFC3339),
		Amount:        totalAmount,
		Status:        string(models.PaymentStatusPending),
	}, nil
}

// GetPaymentTransaction retrieves a payment transaction by ID
func (s *PaymentService) GetPaymentTransaction(ctx context.Context, userPk int64, tenantPk int64, transactionId string) (*models.GetPaymentTransactionResponse, error) {
	var paymentTx models.PaymentTransaction
	query := s.db.Where("transaction_id = ? AND user_pk = ? AND tenant_pk = ?", transactionId, userPk, tenantPk)

	if err := query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("payment transaction not found")
		}
		return nil, fmt.Errorf("failed to get payment transaction: %v", err)
	}

	if paymentTx.Status == models.PaymentStatusPending && time.Now().Before(paymentTx.ExpiresAt) {
		_ = s.ReconcileStatusByOrderID(ctx, paymentTx.OrderId)
		_ = query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx)
	}

	var fees []models.PaymentTransactionFeeDto
	var deductions []models.PaymentTransactionFeeDto
	for _, fee := range paymentTx.Fees {
		if fee.Type == "fee" {
			fees = append(fees, models.PaymentTransactionFeeDto{Name: fee.Name, Value: fee.Value})
		}
	}
	for _, deduction := range paymentTx.Deductions {
		if deduction.Type == "deduction" {
			deductions = append(deductions, models.PaymentTransactionFeeDto{Name: deduction.Name, Value: deduction.Value})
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
func (s *PaymentService) GetPaymentTransactionByOrderId(ctx context.Context, userPk int64, tenantPk int64, orderId string) (*models.GetPaymentTransactionResponse, error) {
	var paymentTx models.PaymentTransaction
	query := s.db.Where("order_id = ? AND user_pk = ? AND tenant_pk = ?", orderId, userPk, tenantPk)

	if err := query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("payment transaction not found")
		}
		return nil, fmt.Errorf("failed to get payment transaction: %v", err)
	}

	if paymentTx.Status == models.PaymentStatusPending && time.Now().Before(paymentTx.ExpiresAt) {
		_ = s.ReconcileStatusByOrderID(ctx, paymentTx.OrderId)
		_ = query.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTx)
	}

	var fees []models.PaymentTransactionFeeDto
	var deductions []models.PaymentTransactionFeeDto
	for _, fee := range paymentTx.Fees {
		if fee.Type == "fee" {
			fees = append(fees, models.PaymentTransactionFeeDto{Name: fee.Name, Value: fee.Value})
		}
	}
	for _, deduction := range paymentTx.Deductions {
		if deduction.Type == "deduction" {
			deductions = append(deductions, models.PaymentTransactionFeeDto{Name: deduction.Name, Value: deduction.Value})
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

// ListPaymentTransactions retrieves payment transactions with pagination
func (s *PaymentService) ListPaymentTransactions(ctx context.Context, userPk int64, tenantPk int64, page, pageSize int, status string) (*models.PaymentTransactionListResponse, error) {
	query := s.db.Model(&models.PaymentTransaction{}).Where("user_pk = ? AND tenant_pk = ?", userPk, tenantPk)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count payment transactions: %v", err)
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize
	totalPages := (int(total) + pageSize - 1) / pageSize

	var paymentTxs []models.PaymentTransaction
	if err := query.Preload("Items").Preload("Fees").Preload("Deductions").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&paymentTxs).Error; err != nil {
		return nil, fmt.Errorf("failed to get payment transactions: %v", err)
	}

	for i := range paymentTxs {
		if paymentTxs[i].Status == models.PaymentStatusPending && time.Now().Before(paymentTxs[i].ExpiresAt) {
			if err := s.ReconcileStatusByOrderID(ctx, paymentTxs[i].OrderId); err == nil {
				s.db.Preload("Items").Preload("Fees").Preload("Deductions").First(&paymentTxs[i], paymentTxs[i].ID)
			}
		}
	}

	var transactions []models.GetPaymentTransactionResponse
	for _, paymentTx := range paymentTxs {
		var fees []models.PaymentTransactionFeeDto
		var deductions []models.PaymentTransactionFeeDto
		for _, fee := range paymentTx.Fees {
			if fee.Type == "fee" {
				fees = append(fees, models.PaymentTransactionFeeDto{Name: fee.Name, Value: fee.Value})
			}
		}
		for _, deduction := range paymentTx.Deductions {
			if deduction.Type == "deduction" {
				deductions = append(deductions, models.PaymentTransactionFeeDto{Name: deduction.Name, Value: deduction.Value})
			}
		}

		resp := models.GetPaymentTransactionResponse{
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
	return s.db.Transaction(func(tx *gorm.DB) error {
		var p models.PaymentTransaction
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("transaction_id = ?", req.TransactionId).First(&p).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return fmt.Errorf("payment transaction not found")
			}
			return err
		}

		current := p.Status
		next := models.PaymentStatus(req.Status)

		allowed := map[models.PaymentStatus][]models.PaymentStatus{
			models.PaymentStatusPending:  {models.PaymentStatusPaid, models.PaymentStatusFailed, models.PaymentStatusExpired, models.PaymentStatusCanceled},
			models.PaymentStatusPaid:     {},
			models.PaymentStatusFailed:   {},
			models.PaymentStatusExpired:  {},
			models.PaymentStatusCanceled: {},
		}

		if !contains(allowed[current], next) {
			if current == next {
				return nil // Idempotent OK
			}
			return fmt.Errorf("invalid status transition: %s -> %s", current, next)
		}

		updates := map[string]interface{}{"status": next}
		now := time.Now()

		switch next {
		case models.PaymentStatusPaid:
			if p.PaidAt == nil {
				updates["paid_at"] = now
			}
		case models.PaymentStatusFailed:
			updates["failed_at"] = now
			if req.ErrorMessage != "" {
				updates["error_message"] = req.ErrorMessage
			}
		}

		if err := tx.Model(&p).Updates(updates).Error; err != nil {
			return err
		}

		if next == models.PaymentStatusPaid {
			if err := s.onPaidAwardQuota(tx, &p); err != nil {
				return err // Rollback transaction if quota award fails
			}
		}
		return nil
	})
}

// ReconcileStatusByOrderID fetches status from GTIP and updates the DB
func (s *PaymentService) ReconcileStatusByOrderID(ctx context.Context, orderId string) error {
	gtipResp, err := s.gtipClient.GetTransactionStatus(ctx, orderId)
	if err != nil {
		return fmt.Errorf("failed to get GTIP status: %w", err)
	}

	var nextStatus models.PaymentStatus
	switch strings.ToLower(gtipResp.Status) {
	case "paid", "success", "settlement":
		nextStatus = models.PaymentStatusPaid
	case "failed", "failure":
		nextStatus = models.PaymentStatusFailed
	case "expired", "timeout":
		nextStatus = models.PaymentStatusExpired
	case "canceled", "cancelled":
		nextStatus = models.PaymentStatusCanceled
	default:
		return nil // No change if status is unknown or still pending
	}

	updateReq := models.UpdatePaymentStatusRequest{
		TransactionId: gtipResp.TransactionId,
		Status:        string(nextStatus),
	}

	return s.UpdatePaymentStatus(ctx, updateReq)
}

// ExpireOverduePending sets pending transactions to expired status if they are past their expiry time.
func (s *PaymentService) ExpireOverduePending(ctx context.Context) error {
	return s.db.Model(&models.PaymentTransaction{}).
		Where("status = ? AND expires_at < ?", models.PaymentStatusPending, time.Now()).
		Updates(map[string]interface{}{"status": models.PaymentStatusExpired}).Error
}

// onPaidAwardQuota handles awarding quota to a user after a successful payment.
func (s *PaymentService) onPaidAwardQuota(tx *gorm.DB, p *models.PaymentTransaction) error {
	credit := models.PaymentCredit{TransactionId: p.TransactionId}
	result := tx.Where(&credit).First(&credit)
	if result.Error == nil {
		log.Printf("Quota for transaction %s already awarded. Skipping.", p.TransactionId)
		return nil
	}
	if result.Error != gorm.ErrRecordNotFound {
		return fmt.Errorf("failed to check for existing payment credit: %w", result.Error)
	}

	units := mapAmountToUnits(p.Amount)

	credit = models.PaymentCredit{
		TransactionId: p.TransactionId,
		UserPk:        p.UserPk,
		Units:         units,
		CreatedAt:     time.Now(),
	}
	if err := tx.Create(&credit).Error; err != nil {
		return fmt.Errorf("failed to create payment credit record: %w", err)
	}

	var quota models.Quota
	if err := tx.Where("user_id = ?", p.UserPk).First(&quota).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			quota = models.Quota{UserID: uint(p.UserPk), Total: units, Used: 0}
			return tx.Create(&quota).Error
		}
		return err
	}

	return tx.Model(&quota).Update("total", gorm.Expr("total + ?", units)).Error
}

func contains(slice []models.PaymentStatus, item models.PaymentStatus) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

func mapAmountToUnits(amount float64) int {
	switch int(amount) {
	case 60000:
		return 60
	case 110000:
		return 120
	case 170000:
		return 200
	case 310000:
		return 400
	default:
		return int(math.Round(amount / 1000))
	}
}

// GetTransactionStatusFromGTIP gets detailed transaction status directly from GTIP API by order ID
func (s *PaymentService) GetTransactionStatusFromGTIP(ctx context.Context, orderId string) (*gtip.GetTransactionStatusResponse, error) {
	gtipResp, err := s.gtipClient.GetTransactionStatus(ctx, orderId)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction status from GTIP: %v", err)
	}
	return gtipResp, nil
}