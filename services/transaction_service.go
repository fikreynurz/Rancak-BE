package services

import (
	"errors"
	"finance-manager/models"
	"finance-manager/utils"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

// TransactionService handles transaction operations
// CATATAN PENTING TENTANG EXPENSE ACCOUNT DAN STOCK MANAGEMENT:
// Sistem ini menangani stock management berdasarkan business type company:
// - Service companies: Fokus pada akuntansi saja tanpa update stock (update_stock=0)
//   - Menggunakan "Cost of Goods Sold" sebagai expense account
//   - Manual COGS adjustment via Journal Entry jika diperlukan
//
// - Trading companies: Update stock secara otomatis (update_stock=1)
//   - Menggunakan "Stock In Hand" sebagai expense account
//   - ERPNext mengelola stock ledger dan COGS secara otomatis
//
// - Manufacturing companies: Update stock dan manufacturing features (update_stock=1)
//   - Menggunakan "Stock In Hand" sebagai expense account
//   - ERPNext mengelola stock ledger dan COGS secara otomatis
//
// AUTOMATIC PAYMENT PROCESSING:
// - Sistem otomatis membuat Payment Entry setelah invoice berhasil disubmit
// - Purchase Invoice: Creates "Pay" type Payment Entry (Cash -> Creditors)
// - Sales Invoice: Creates "Receive" type Payment Entry (Debtors -> Cash)
// - Payment Entry langsung di-submit agar invoice status berubah menjadi "Paid"
//
// Untuk Purchase Invoice dengan stock management:
// - ERPNext secara otomatis membuat stock ledger entries
// - Account "Stock In Hand" digunakan untuk inventory valuation
// - COGS dihitung otomatis saat item dijual
//
// Tujuannya adalah memastikan proper stock management untuk trading/manufacturing
// sambil mempertahankan accounting focus untuk service companies dan semua invoice
// otomatis berstatus "paid" untuk mempermudah cash flow tracking.
type TransactionService struct {
	db                  *gorm.DB
	erpNextService      *ERPNextService
	userInfoService     *UserInfoService     // Added for user name resolution
	notificationService *NotificationService // Added for notification system
	externalLogger      LoggerInterface      // Added for external logging
}

// CopyItemsToRevisions copies all items from transaction_items into transaction_revisions

// preloadItems is a helper function to consistently preload transaction items with all required fields including item_name
func preloadItems(db *gorm.DB) *gorm.DB {
	return db.Select("id, transaction_id, name, description, quantity, unit, price, discount, tax, total, " +
		"item_code, required_by, is_asset, asset_name, asset_category, useful_life_months, depreciation_method, item_name")
}

// preloadClientItems is a helper function to consistently preload client transaction items with all required fields including item_name
func preloadClientItems(db *gorm.DB) *gorm.DB {
	return db.Select("id, transaction_id, name, description, quantity, unit, price, discount, tax, total, " +
		"item_code, required_by, is_asset, asset_name, asset_category, useful_life_months, depreciation_method, item_name")
}
func (s *TransactionService) CopyItemsToRevisions(transactionID uint) error {
	revisionService := NewTransactionRevisionService(s.db)
	return revisionService.CopyItemsFromTransaction(transactionID)
}

// NewTransactionService creates a new transaction service
func NewTransactionService(db *gorm.DB, erpNextService *ERPNextService, userInfoService *UserInfoService, notificationService *NotificationService, externalLogger LoggerInterface) *TransactionService {
	return &TransactionService{
		db:                  db,
		erpNextService:      erpNextService,
		userInfoService:     userInfoService,
		notificationService: notificationService,
		externalLogger:      externalLogger,
	}
}

// GetCompanyByUserID retrieves company information for a user from database
func (s *TransactionService) GetCompanyByUserID(userGTIPID string) (*models.Company, error) {
	var user models.User
	if err := s.db.Preload("Companies").Where("gt_ip_id = ?", userGTIPID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if len(user.Companies) == 0 {
		return nil, fmt.Errorf("no company found for user: %s", userGTIPID)
	}

	// Return the first company (or you can add logic to select specific company)
	company := user.Companies[0]
	log.Printf("✅ Found company for user %s: %s", userGTIPID, company.Name)
	return &company, nil
}

// GetCompanyByID retrieves a company by its ID.
func (s *TransactionService) GetCompanyByID(companyID uint) (*models.Company, error) {
	var company models.Company
	if err := s.db.Where("id = ?", companyID).First(&company).Error; err != nil {
		return nil, fmt.Errorf("company with ID %d not found: %w", companyID, err)
	}
	return &company, nil
}

// GetCompanyByName retrieves a company by its name.
func (s *TransactionService) GetCompanyByName(companyName string) (*models.Company, error) {
	var company models.Company
	if err := s.db.Where("name = ?", companyName).First(&company).Error; err != nil {
		return nil, fmt.Errorf("company with name '%s' not found: %w", companyName, err)
	}
	return &company, nil
}

// GetUserCompanies retrieves all companies for a user from database
func (s *TransactionService) GetUserCompanies(userGTIPID string) ([]models.Company, error) {
	var user models.User
	if err := s.db.Preload("Companies").Where("gt_ip_id = ?", userGTIPID).First(&user).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	log.Printf("✅ Found %d companies for user %s", len(user.Companies), userGTIPID)
	return user.Companies, nil
}

// GetERPNextCompanyByUser retrieves company from ERPNext based on user ID
func (s *TransactionService) GetERPNextCompanyByUser(userGTIPID string) (map[string]interface{}, error) {
	return s.erpNextService.GetCompanyByUser(userGTIPID)
}

// CreateTransaction creates a new transaction
func (s *TransactionService) CreateTransaction(transaction *models.Transaction) error {
	// Ambil user dan preload quota
	var user models.User
	if err := s.db.Preload("Quota").Where("gt_ip_id = ?", transaction.GTIPID).First(&user).Error; err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Cek quota user
	if user.Quota.Used >= user.Quota.Total {
		return fmt.Errorf("quota exceeded: you have no remaining quota")
	}

	// Validasi bahwa company sudah tersinkronisasi dengan ERPNext
	if transaction.CompanyID != nil {
		var company models.Company
		if err := s.db.Where("id = ?", *transaction.CompanyID).First(&company).Error; err != nil {
			return fmt.Errorf("company not found: %w", err)
		}

		// Cek status sinkronisasi dengan ERPNext
		if !company.ERPNextSynced {
			return fmt.Errorf("company is not synchronized with ERPNext: please sync the company first")
		}

		// Validasi transaction type berdasarkan company settings
		if err := s.validateTransactionTypeForCompany(transaction.Type, company); err != nil {
			return err
		}

		// Store company in transaction for later reference
		transaction.Company = company
	} else {
		return fmt.Errorf("company ID is required for creating transactions")
	}

	// Simpan transaksi
	if err := s.db.Create(transaction).Error; err != nil {
		return err
	}

	return nil
}

// GetTransactionByID retrieves a transaction by ID with optimized query
func (s *TransactionService) GetTransactionByID(id uint) (*models.Transaction, error) {
	var tx models.Transaction

	// Use more specific SELECT instead of SELECT * to reduce data transfer
	// Also preload related data in parallel queries to avoid N+1 problem
	err := s.db.
		Select("id, created_at, updated_at, deleted_at, gt_ip_id, user_id, company_id, "+
			"type, status, description, document_date, recorder_gt_ip_id, "+
			"reviewer_gt_ip_id, review_notes, clarification_notes, erp_next_doc_type, "+
			"erp_next_doc_name").
		Preload("DocumentFiles", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, transaction_id, file_path, file_name, file_type, file_size, created_at, uploaded_by_gt_ip_id")
		}).
		Preload("Items", preloadItems).
		Preload("ClientItems", preloadClientItems).
		Preload("Company", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, address, phone_number, erp_next_id, abbreviation, business_type, maintain_stock, enable_manufacturing")
		}).
		Preload("Notes", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC") // Urutkan catatan dari yang terbaru
		}).
		First(&tx, id).Error

	return &tx, err
}

// UpdateTransactionStatusOnly updates only the status of a transaction
func (s *TransactionService) UpdateTransactionStatusOnly(txID uint, status models.TransactionStatus) error {
	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Update("status", status).Error
}

// GetTransactionsByUserID retrieves transactions for a user
func (s *TransactionService) GetTransactionsByUserID(userID uint, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// Get paginated transactions
	err := s.db.Where("user_id = ?", userID).
		Preload("DocumentFiles").
		Preload("Items", preloadItems).
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetAllTransactions retrieves all transactions with pagination and optional filters
func (s *TransactionService) GetAllTransactions(status string, page, pageSize int, startDate, endDate *time.Time) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize
	query := s.db.Model(&models.Transaction{})

	// Apply status filter if provided
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Apply date range filters if provided
	if startDate != nil {
		query = query.Where("document_date >= ?", startDate)
	}

	if endDate != nil {
		query = query.Where("document_date <= ?", endDate)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// Get paginated transactions
	err := query.
		Preload("DocumentFiles").
		Preload("Company").
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// AssignTransaction assigns a transaction to a recorder and reviewer
func (s *TransactionService) AssignTransaction(txID, recorderID, reviewerID uint) error {
	now := time.Now()
	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"recorder_id": recorderID,
			"reviewer_id": reviewerID,
			"assigned_at": now,
			"status":      models.TransactionStatusAssigned,
		}).Error
}

// RecordTransaction marks a transaction as recorded
func (s *TransactionService) RecordTransaction(txID uint, erpNextDocType, erpNextDocName string) error {
	now := time.Now()
	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"recorded_at":      now,
			"status":           models.TransactionStatusRecorded,
			"erpnext_doc_type": erpNextDocType,
			"erpnext_doc_name": erpNextDocName,
		}).Error
}

// ReviewTransaction reviews a transaction and updates its status
func (s *TransactionService) ReviewTransaction(txID uint, status models.TransactionStatus, notes string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"reviewed_at":  now,
		"status":       status,
		"review_notes": notes,
	}

	// If approved, submit to ERPNext
	if status == models.TransactionStatusApproved {
		updates["status"] = models.TransactionStatusSubmitted
		updates["submitted_at"] = now
	}

	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(updates).Error
}

// GetRecorderAssignments gets transactions assigned to a recorder
func (s *TransactionService) GetRecorderAssignments(recorderID uint, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).
		Where("recorder_id = ? AND (status = ? OR status = ?)",
			recorderID,
			models.TransactionStatusAssigned,
			models.TransactionStatusRevision).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := s.db.Where("recorder_id = ? AND (status = ? OR status = ?)",
		recorderID,
		models.TransactionStatusAssigned,
		models.TransactionStatusRevision).
		Preload("DocumentFiles").
		Preload("User").
		Order("assigned_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetReviewerAssignments gets transactions assigned to a reviewer
func (s *TransactionService) GetReviewerAssignments(reviewerID uint, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).
		Where("reviewer_id = ? AND status = ?", reviewerID, models.TransactionStatusRecorded).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := s.db.Where("reviewer_id = ? AND status = ?", reviewerID, models.TransactionStatusRecorded).
		Preload("DocumentFiles").
		Preload("User").
		Preload("Recorder").
		Order("recorded_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetTransactionsByStatus gets transactions by status
func (s *TransactionService) GetTransactionsByStatus(status models.TransactionStatus, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).Where("status = ?", status).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// Get paginated transactions
	err := s.db.Where("status = ?", status).
		Preload("DocumentFiles").
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetUserByGTIPID retrieves a user by GTIP ID
func (s *TransactionService) GetUserByGTIPID(gtipID string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("gt_ip_id = ?", gtipID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetDocumentFileByID retrieves a document file by ID
func (s *TransactionService) GetDocumentFileByID(fileID uint) (*models.DocumentFile, error) {
	var file models.DocumentFile
	result := s.db.First(&file, fileID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &file, nil
}

// SaveDocumentFile saves a document file record to the database
func (s *TransactionService) SaveDocumentFile(file *models.DocumentFile) error {
	return s.db.Create(file).Error
}

// UpdateDocumentFile updates a document file record
func (s *TransactionService) UpdateDocumentFile(file *models.DocumentFile) error {
	return s.db.Save(file).Error
}

// DeleteDocumentFile deletes a document file
func (s *TransactionService) DeleteDocumentFile(fileID uint) error {
	return s.db.Delete(&models.DocumentFile{}, fileID).Error
}

// UpdateDocumentFileWithProcessedData updates a document file with processed data
func (s *TransactionService) UpdateDocumentFileWithProcessedData(fileID uint, processedData, extractedData string) error {
	now := time.Now()
	return s.db.Model(&models.DocumentFile{}).
		Where("id = ?", fileID).
		Updates(map[string]interface{}{
			"processed_data":    processedData,
			"extracted_data":    extractedData,
			"processed_at":      now,
			"processing_status": "completed",
		}).Error
}

// GetDocumentFilesByTransactionID retrieves all document files for a transaction
func (s *TransactionService) GetDocumentFilesByTransactionID(transactionID uint) ([]models.DocumentFile, error) {
	var files []models.DocumentFile
	result := s.db.Where("transaction_id = ?", transactionID).Find(&files)
	if result.Error != nil {
		return nil, result.Error
	}
	return files, nil
}

// GetTransactionsByUserGTIPID gets transactions by GTIP user ID with optional filters
func (s *TransactionService) GetTransactionsByUserGTIPID(gtipID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Base query
	query := s.db.Model(&models.Transaction{}).Where("gt_ip_id = ?", gtipID)

	// Apply filters if provided
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if startDate != nil {
		query = query.Where("document_date >= ?", startDate)
	}

	if endDate != nil {
		query = query.Where("document_date <= ?", endDate)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get transactions with pagination
	if err := query.
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Preload("DocumentFiles").
		Preload("Items", preloadItems).
		Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// AssignTransactionWithGTIPIDs assigns a transaction to a recorder and reviewer using GTIP IDs
func (s *TransactionService) AssignTransactionWithGTIPIDs(txID uint, recorderGTIPID, reviewerGTIPID string) error {
	now := time.Now()
	err := s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"recorder_gt_ip_id": recorderGTIPID,
			"reviewer_gt_ip_id": reviewerGTIPID,
			"assigned_at":       now,
			"status":            models.TransactionStatusAssigned,
		}).Error
	if err != nil {
		return err
	}

	_ = s.CopyItemsToRevisions(txID)

	// NOTE: Notifikasi "Transaksi Sedang Diproses" dihapus sesuai permintaan
	// Notifikasi akan dikirim hanya saat status recorded, approved, submitted, dll.
	log.Printf("✅ AssignTransaction: Transaction %d assigned successfully (no notification sent)", txID)

	return nil
}

// SaveTransactionItems saves items for a transaction
func (s *TransactionService) SaveTransactionItems(transactionID uint, items []models.TransactionItem) error {
	// Hapus item yang ada (jika ada) untuk mencegah duplikat
	if err := s.db.Where("transaction_id = ?", transactionID).Delete(&models.TransactionItem{}).Error; err != nil {
		return err
	}

	// Set transaction ID untuk semua item dan pastikan AssetQuantity diisi untuk asset items
	for i := range items {
		items[i].TransactionID = transactionID

		// Ensure AssetQuantity is set equal to Quantity for asset items
		if items[i].IsAsset {
			items[i].AssetQuantity = items[i].Quantity
		}
	}

	// Simpan semua item baru
	return s.db.Create(&items).Error
}

// RecordTransactionWithGTIPID marks a transaction as recorded using recorder's GTIP ID and saves items
func (s *TransactionService) RecordTransactionWithGTIPID(txID uint, recorderGTIPID, erpNextDocType, erpNextDocName string) error {
	now := time.Now()
	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"recorder_gt_ip_id": recorderGTIPID,
			"recorded_at":       now,
			"status":            models.TransactionStatusRecorded,
			"erp_next_doc_type": erpNextDocType,
			"erp_next_doc_name": erpNextDocName,
		}).Error
}

// RecordTransactionWithItemsAndGTIPID marks a transaction as recorded and saves items
func (s *TransactionService) RecordTransactionWithItemsAndGTIPID(
	txID uint,
	recorderGTIPID,
	erpNextDocType,
	erpNextDocName string,
	items []models.TransactionItem) error {

	// Get transaction with old status for notification
	var oldTx models.Transaction
	if err := s.db.First(&oldTx, txID).Error; err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}
	oldStatus := oldTx.Status

	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	now := time.Now()
	quotaUsed := len(items) // Hitung tapi tidak kurangi quota yet

	// Update informasi transaksi
	if err := tx.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"recorder_gt_ip_id": recorderGTIPID,
			"recorded_at":       now,
			"status":            models.TransactionStatusRecorded,
			"erp_next_doc_type": erpNextDocType,
			"erp_next_doc_name": erpNextDocName,
			"quota_used":        quotaUsed,
		}).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Where("transaction_id = ?", txID).Delete(&models.TransactionItem{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	for i := range items {
		items[i].TransactionID = txID

		// Ensure AssetQuantity is set equal to Quantity for asset items
		if items[i].IsAsset {
			items[i].AssetQuantity = items[i].Quantity
		}
	}

	if len(items) > 0 {
		if err := tx.Create(&items).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	// Create notification after successful update (send to reviewer)
	log.Printf("🔄 RecordTransaction: Attempting to create notification for transaction %d", txID)
	var updatedTx models.Transaction
	if err := s.db.First(&updatedTx, txID).Error; err == nil && s.notificationService != nil {
		log.Printf("📧 RecordTransaction: Calling CreateTransactionNotification for tx %d (%s → %s)", txID, oldStatus, updatedTx.Status)
		if err := s.notificationService.CreateTransactionNotification(&updatedTx, oldStatus); err != nil {
			log.Printf("❌ RecordTransaction: Failed to create notification for transaction %d: %v", txID, err)
			// Don't fail the whole operation just because notification failed
		}
	} else if err != nil {
		log.Printf("⚠️ RecordTransaction: Failed to get updated transaction %d: %v", txID, err)
	} else if s.notificationService == nil {
		log.Printf("⚠️ RecordTransaction: NotificationService is nil for transaction %d", txID)
	}

	return nil
}

// ReviewTransactionWithGTIPID reviews a transaction using reviewer's GTIP ID
func (s *TransactionService) ReviewTransactionWithGTIPID(txID uint, reviewerGTIPID string, status models.TransactionStatus, notes string) error {
	// Get transaction with old status for notification
	var oldTx models.Transaction
	if err := s.db.First(&oldTx, txID).Error; err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}
	oldStatus := oldTx.Status

	now := time.Now()
	updates := map[string]interface{}{
		"reviewer_gt_ip_id": reviewerGTIPID,
		"reviewed_at":       now,
		"status":            status,
	}

	// === LOGIKA BARU UNTUK MEMISAHKAN NOTES ===
	if status == models.TransactionStatusRevision {
		// Jika statusnya REVISION, simpan di kolom review_notes
		updates["review_notes"] = notes
	} else if status == models.TransactionStatusNeedCorrection {
		// Jika statusnya NEED_CORRECTION, buat entri baru di transaction_notes
		if notes != "" {
			// Panggil service untuk membuat note baru
			transactionNoteService := NewTransactionNoteService(s.db)
			correctionNote := &models.TransactionNote{
				TransactionID: txID,
				UserGTIPID:    reviewerGTIPID, // Catatan dibuat oleh reviewer
				Note:          notes,
				NoteType:      models.NoteTypeCorrection, // Gunakan tipe yang baru
			}
			if err := transactionNoteService.CreateNoteWithUserInfo(correctionNote); err != nil {
				log.Printf("❌ ReviewTransaction: Failed to create correction note for tx %d: %v", txID, err)
				return fmt.Errorf("failed to create correction note: %w", err)
			}
			log.Printf("✅ Correction note created for transaction %d", txID)
		}
	} else {
		// Untuk status lain, tetap gunakan review_notes seperti biasa
		updates["review_notes"] = notes
	}
	// ==========================================

	// BARU: Kurangi quota jika approved
	if status == models.TransactionStatusApproved {
		// Get full transaction dengan preload Company dan Items
		var fullTx models.Transaction
		if err := s.db.Preload("Items", preloadItems).Preload("Company").First(&fullTx, txID).Error; err != nil {
			return fmt.Errorf("failed to get transaction: %w", err)
		}

		// VALIDASI STOCK UNTUK SALES INVOICE SEBELUM APPROVE
		if fullTx.Type == models.TransactionTypeSales {
			if err := s.validateStockBeforeApproval(&fullTx); err != nil {
				return fmt.Errorf("validasi stock gagal: %w", err)
			}
		}

		quotaUsed := len(fullTx.Items)

		// Kurangi quota dari user yang membuat transaksi (GTIPID), bukan reviewer
		if quotaUsed > 0 {
			// Cek quota tersedia dulu
			var user models.User
			if err := s.db.Preload("Quota").Where("gt_ip_id = ?", fullTx.GTIPID).First(&user).Error; err != nil {
				return fmt.Errorf("user not found for quota check: %w", err)
			}

			// Validasi quota masih cukup
			if user.Quota.Used+quotaUsed > user.Quota.Total {
				return fmt.Errorf("quota exceeded: user %s needs %d quota but only has %d remaining",
					fullTx.GTIPID, quotaUsed, user.Quota.Total-user.Quota.Used)
			}

			// Kurangi quota
			if err := s.db.Model(&models.Quota{}).
				Where("gt_ip_id = ?", fullTx.GTIPID).
				UpdateColumn("used", gorm.Expr("used + ?", quotaUsed)).Error; err != nil {
				return fmt.Errorf("failed to increment quota usage: %w", err)
			}

			log.Printf("✅ Quota reduced by %d for user %s after transaction approval", quotaUsed, fullTx.GTIPID)
		}

		// Update quota_used di transaction record
		updates["quota_used"] = quotaUsed

		// Submit to ERPNext (existing logic)
		log.Printf("Attempting to submit transaction %d to ERPNext...", txID)
		docType, docName, err := s.submitToERPNext(&fullTx)

		// Always update ERPNext document references if available, even on partial failure
		if docType != "" && docName != "" {
			log.Printf("ERPNext document created with type=%s, name=%s", docType, docName)
			updates["erp_next_doc_type"] = docType
			updates["erp_next_doc_name"] = docName
		}

		if err != nil {
			// Log error but continue with approval status
			log.Printf("ERROR: Failed to submit transaction %d to ERPNext: %v", txID, err)
			// Tetap set status approved meskipun ERPNext gagal
		} else {
			// Successfully submitted to ERPNext, update status
			log.Printf("SUCCESS: Transaction %d submitted to ERPNext successfully", txID)
			updates["status"] = models.TransactionStatusSubmitted
			updates["submitted_at"] = now
		}
	}

	// Update transaction
	err := s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(updates).Error

	if err != nil {
		return err
	}

	// Create notification after successful update
	log.Printf("🔄 ReviewTransactionWithGTIPID: Attempting to create notification for transaction %d", txID)
	var updatedTx models.Transaction
	if err := s.db.First(&updatedTx, txID).Error; err == nil && s.notificationService != nil {
		log.Printf("📧 ReviewTransactionWithGTIPID: Calling CreateTransactionNotification for tx %d (%s → %s)", txID, oldStatus, updatedTx.Status)
		if err := s.notificationService.CreateTransactionNotification(&updatedTx, oldStatus); err != nil {
			log.Printf("❌ ReviewTransactionWithGTIPID: Failed to create notification for transaction %d: %v", txID, err)
			// Don't fail the whole operation just because notification failed
		}
	} else if err != nil {
		log.Printf("⚠️ ReviewTransactionWithGTIPID: Failed to get updated transaction %d: %v", txID, err)
	} else if s.notificationService == nil {
		log.Printf("⚠️ ReviewTransactionWithGTIPID: NotificationService is nil for transaction %d", txID)
	}

	return nil
}

func (s *TransactionService) RefundQuotaForRejectedTransaction(txID uint) error {
	var transaction models.Transaction
	if err := s.db.Preload("Items", preloadItems).First(&transaction, txID).Error; err != nil {
		return err
	}

	// Hanya refund jika transaksi pernah approved dan ada quota yang digunakan
	if transaction.QuotaUsed > 0 {
		return s.db.Model(&models.Quota{}).
			Where("gt_ip_id = ?", transaction.GTIPID).
			UpdateColumn("used", gorm.Expr("used - ?", transaction.QuotaUsed)).Error
	}

	return nil
}

func (s *TransactionService) HandleRevisionQuotaLogic(txID uint) error {
	var transaction models.Transaction
	if err := s.db.First(&transaction, txID).Error; err != nil {
		return err
	}

	// Jika transaksi sebelumnya sudah approved dan menggunakan quota,
	// kembalikan quota saat di-revision
	if transaction.Status == models.TransactionStatusApproved && transaction.QuotaUsed > 0 {
		if err := s.RefundQuotaForRejectedTransaction(txID); err != nil {
			log.Printf("Warning: Failed to refund quota for revision: %v", err)
		} else {
			log.Printf("✅ Quota refunded (%d) for transaction %d due to revision", transaction.QuotaUsed, txID)
		}

		// Reset quota_used di transaction
		s.db.Model(&models.Transaction{}).Where("id = ?", txID).Update("quota_used", 0)
	}

	return nil
}

func (s *TransactionService) GetTaskSummaryByRole(gtipId string, role string) (map[string]int, error) {
	var txs []models.Transaction

	query := s.db.Model(&models.Transaction{})

	if role == "RECORDER" {
		query = query.Where("recorder_gt_ip_id = ?", gtipId)
	} else if role == "REVIEWER" {
		query = query.Where("reviewer_gt_ip_id = ?", gtipId)
	}

	if err := query.Find(&txs).Error; err != nil {
		return nil, err
	}

	summary := map[string]int{
		string(models.TransactionStatusAssigned):  0,
		string(models.TransactionStatusRecorded):  0,
		string(models.TransactionStatusSubmitted): 0,
		string(models.TransactionStatusApproved):  0,
		string(models.TransactionStatusRevision):  0,
		string(models.TransactionStatusRejected):  0,
		"total":                                   len(txs),
	}

	for _, tx := range txs {
		if _, ok := summary[string(tx.Status)]; ok {
			summary[string(tx.Status)]++
		}
	}

	return summary, nil
}

// GetAllTransactionsDTOs gets all transactions with user names and optional filters
func (s *TransactionService) GetAllTransactionsDTOs(status string, page, pageSize int, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	txs, total, err := s.GetAllTransactions(status, page, pageSize, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	gtipIDSet := make(map[string]bool)
	for _, tx := range txs {
		gtipIDSet[tx.GTIPID] = true
		if tx.RecorderGTIPID != "" {
			gtipIDSet[tx.RecorderGTIPID] = true
		}
		if tx.ReviewerGTIPID != "" {
			gtipIDSet[tx.ReviewerGTIPID] = true
		}
		for _, file := range tx.DocumentFiles {
			if file.UploadedByGTIPID != "" {
				gtipIDSet[file.UploadedByGTIPID] = true
			}
		}
	}

	var gtipIDs []string
	for id := range gtipIDSet {
		gtipIDs = append(gtipIDs, id)
	}

	userNames, err := s.userInfoService.GetUserMapByGTIPIDs(gtipIDs)
	if err != nil {
		return nil, 0, err
	}

	var dtos []models.TransactionDTO
	for _, tx := range txs {
		var clientItems []models.ClientTransactionItem
		_ = s.db.Where("transaction_id = ?", tx.ID).Find(&clientItems).Error

		dto := models.TransactionDTOFromTransaction(tx, userNames)
		dto.ClientItems = clientItems
		dtos = append(dtos, dto)
	}

	return dtos, total, nil
}

// GetTransactionDTOByID retrieves a transaction by ID and converts it to a DTO with user names
func (s *TransactionService) GetTransactionDTOByID(id uint) (*models.TransactionDTO, error) {
	transaction, err := s.GetTransactionByID(id)
	if err != nil {
		return nil, err
	}

	// Get user names for all parties involved in the transaction
	gtipIDs := []string{transaction.GTIPID}
	if transaction.RecorderGTIPID != "" {
		gtipIDs = append(gtipIDs, transaction.RecorderGTIPID)
	}
	if transaction.ReviewerGTIPID != "" {
		gtipIDs = append(gtipIDs, transaction.ReviewerGTIPID)
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserNamesMap(gtipIDs)
	if err != nil {
		// Log the error but continue with empty names
		log.Printf("Error getting user names: %v", err)
		userNames = make(map[string]string)
	}

	dto := models.TransactionDTOFromTransaction(*transaction, userNames)

	// Get and set company abbreviation
	if transaction.CompanyID != nil && transaction.Company.Name != "" {
		dto.CompanyAbbr = s.getCompanyAbbrWithFallback(transaction.Company.Name)
	}

	return &dto, nil
}

// GetTransactionDTOByIDWithRoles retrieves a transaction by ID and converts it to a DTO with conditional BOM data based on user roles
func (s *TransactionService) GetTransactionDTOByIDWithRoles(id uint, userRoles []string) (*models.TransactionDTO, error) {
	transaction, err := s.GetTransactionByID(id)
	if err != nil {
		return nil, err
	}

	// Get user names for all parties involved in the transaction
	gtipIDs := []string{transaction.GTIPID}
	if transaction.RecorderGTIPID != "" {
		gtipIDs = append(gtipIDs, transaction.RecorderGTIPID)
	}
	if transaction.ReviewerGTIPID != "" {
		gtipIDs = append(gtipIDs, transaction.ReviewerGTIPID)
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserNamesMap(gtipIDs)
	if err != nil {
		// Log the error but continue with empty names
		log.Printf("Error getting user names: %v", err)
		userNames = make(map[string]string)
	}

	dto := models.TransactionDTOFromTransactionWithRoles(*transaction, userNames, userRoles)

	// Get and set company abbreviation
	if transaction.CompanyID != nil && transaction.Company.Name != "" {
		dto.CompanyAbbr = s.getCompanyAbbrWithFallback(transaction.Company.Name)
	}

	return &dto, nil
}

// GetTransactionsDTOByUserGTIPID retrieves transactions for a user by GTIP ID with filtering and converts to DTOs
func (s *TransactionService) GetTransactionsDTOByUserGTIPID(gtipID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize
	query := s.db.Model(&models.Transaction{}).Where("gt_ip_id = ?", gtipID)

	// Apply status filter if provided
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Apply date range filters if provided
	if startDate != nil {
		query = query.Where("document_date >= ?", startDate)
	}
	if endDate != nil {
		query = query.Where("document_date <= ?", endDate)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := query.
		Preload("DocumentFiles").
		Preload("Items", preloadItems).
		Preload("Company").
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error
	if err != nil {
		return nil, 0, err
	}

	// Get user names for all parties involved in the transactions
	var gtipIDs []string
	for _, tx := range transactions {
		gtipIDs = append(gtipIDs, tx.GTIPID)
		if tx.RecorderGTIPID != "" {
			gtipIDs = append(gtipIDs, tx.RecorderGTIPID)
		}
		if tx.ReviewerGTIPID != "" {
			gtipIDs = append(gtipIDs, tx.ReviewerGTIPID)
		}
	}

	userNames, err := s.userInfoService.GetUserNamesMap(gtipIDs)
	if err != nil {
		log.Printf("Error getting user names: %v", err)
		userNames = make(map[string]string)
	}

	// Populate DTOs
	var dtos []models.TransactionDTO
	for _, tx := range transactions {
		var clientItems []models.ClientTransactionItem
		_ = s.db.Where("transaction_id = ?", tx.ID).Find(&clientItems).Error

		dto := models.TransactionDTOFromTransaction(tx, userNames)
		dto.ClientItems = clientItems
		dtos = append(dtos, dto)
	}

	return dtos, total, nil
}

// GetRecorderAssignmentsByGTIPID gets transactions assigned to a recorder by GTIP ID
func (s *TransactionService) GetRecorderAssignmentsByGTIPID(
	recorderGTIPID string,
	page, pageSize int,
	status string,
	startDate, endDate *time.Time,
) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	query := s.db.Model(&models.Transaction{}).Where("recorder_gt_ip_id = ?", recorderGTIPID)

	// Only show assigned, revision, and need_correction status transactions
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		query = query.Where("status IN ?", []models.TransactionStatus{
			models.TransactionStatusAssigned,
			models.TransactionStatusRevision,
			models.TransactionStatusNeedCorrection,
		})
	}

	// Apply date range filters if provided
	if startDate != nil {
		query = query.Where("document_date >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("document_date <= ?", *endDate)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Preload related data including client items
	err := query.
		Preload("DocumentFiles").
		Preload("Items", preloadItems).
		Preload("ClientItems", preloadClientItems). // ✅ Tambahan penting
		Preload("Company").
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetRecorderAssignmentsDTOByGTIPID gets transactions assigned to a recorder by GTIP ID with user names
func (s *TransactionService) GetRecorderAssignmentsDTOByGTIPID(recorderGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	transactions, total, err := s.GetRecorderAssignmentsByGTIPID(recorderGTIPID, page, pageSize, status, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Get user names for all parties involved in the transactions
	var gtipIDs []string
	for _, tx := range transactions {
		gtipIDs = append(gtipIDs, tx.GTIPID)
		if tx.RecorderGTIPID != "" {
			gtipIDs = append(gtipIDs, tx.RecorderGTIPID)
		}
		if tx.ReviewerGTIPID != "" {
			gtipIDs = append(gtipIDs, tx.ReviewerGTIPID)
		}
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserNamesMap(gtipIDs)
	if err != nil {
		// Log the error but continue with empty names
		log.Printf("Error getting user names: %v", err)
		userNames = make(map[string]string)
	}

	dtos := models.TransactionDTOsFromTransactions(transactions, userNames)
	return dtos, total, nil
}

// GetReviewerAssignmentsByGTIPID gets transactions assigned to a reviewer by GTIP ID
func (s *TransactionService) GetReviewerAssignmentsByGTIPID(reviewerGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize
	query := s.db.Model(&models.Transaction{}).Where("reviewer_gt_ip_id = ?", reviewerGTIPID)

	// Only show recorded, revision, approved, submitted, and need_correction status transactions
	if status != "" {
		// If status filter is provided, use it (but verify it's valid)
		query = query.Where("status = ?", status)
	} else {
		// Otherwise show all reviewer-relevant statuses
		query = query.Where("status IN ?", []models.TransactionStatus{
			models.TransactionStatusRecorded,
			models.TransactionStatusRevision,
			models.TransactionStatusApproved,
			models.TransactionStatusSubmitted,
			models.TransactionStatusNeedCorrection,
		})
	}

	// Apply date range filters if provided
	if startDate != nil {
		query = query.Where("document_date >= ?", startDate)
	}

	if endDate != nil {
		query = query.Where("document_date <= ?", endDate)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := query.
		Preload("DocumentFiles").
		Preload("Items", preloadItems).
		Preload("ClientItems", preloadClientItems). // ✅ Tambahan penting
		Preload("Company").
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetReviewerAssignmentsDTOByGTIPID gets transactions assigned to a reviewer by GTIP ID with user names
func (s *TransactionService) GetReviewerAssignmentsDTOByGTIPID(reviewerGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	transactions, total, err := s.GetReviewerAssignmentsByGTIPID(reviewerGTIPID, page, pageSize, status, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Get user names for all parties involved in the transactions
	var gtipIDs []string
	for _, tx := range transactions {
		gtipIDs = append(gtipIDs, tx.GTIPID)
		if tx.RecorderGTIPID != "" {
			gtipIDs = append(gtipIDs, tx.RecorderGTIPID)
		}
		if tx.ReviewerGTIPID != "" {
			gtipIDs = append(gtipIDs, tx.ReviewerGTIPID)
		}
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserNamesMap(gtipIDs)
	if err != nil {
		// Log the error but continue with empty names
		log.Printf("Error getting user names: %v", err)
		userNames = make(map[string]string)
	}

	dtos := models.TransactionDTOsFromTransactions(transactions, userNames)
	return dtos, total, nil
}

// validateStockBeforeApproval validates stock availability for sales transactions before approval
func (s *TransactionService) validateStockBeforeApproval(tx *models.Transaction) error {
	// Only validate for manufacturing and trading companies (companies that manage stock)
	if tx.Company.BusinessType == "service" {
		return nil // Service companies don't manage stock
	}

	// Get company abbreviation for warehouse
	abbr := s.getCompanyAbbrWithFallback(tx.Company.Name)
	warehouse := fmt.Sprintf("Stores - %s", abbr)

	// Check stock for each item
	for _, item := range tx.Items {
		// Get current stock and item name from ERPNext
		currentStock, actualItemName, err := s.getCurrentStockFromERPNextWithName(item.ItemCode, warehouse, tx.Company.Name)
		if err != nil {
			return fmt.Errorf("gagal mengecek stock untuk item %s: %w", item.ItemCode, err)
		}

		// Check if stock is sufficient
		if currentStock < item.Quantity {
			// Use actual item name from ERPNext stock report if available, otherwise fall back to item.Name
			itemDisplayName := actualItemName
			if itemDisplayName == "" {
				itemDisplayName = item.Name
			}
			return fmt.Errorf("stok tidak mencukupi untuk item %s (%s). Stok tersedia: %.2f, dibutuhkan: %.2f",
				item.ItemCode, itemDisplayName, currentStock, item.Quantity)
		}

		log.Printf("✅ Stock validation passed for item %s: Available=%.2f, Required=%.2f",
			item.ItemCode, currentStock, item.Quantity)
	}

	return nil
}

// getCurrentStockFromERPNextWithName gets current stock balance and item name from ERPNext using Stock Report
func (s *TransactionService) getCurrentStockFromERPNextWithName(itemCode, warehouse, company string) (float64, string, error) {
	// Create report service to use the same API that works for the frontend
	reportService := NewReportService(s.db, s.erpNextService)

	// Use current date for stock report (current stock as of today)
	now := time.Now()
	fromDate := now.AddDate(0, -1, 0) // 1 month ago for comprehensive data

	// Get stock report using the proven working service
	stockReport, err := reportService.GetStockReport(company, &fromDate, &now)
	if err != nil {
		log.Printf("Warning: Failed to get stock report for %s: %v", itemCode, err)
		return 0, "", fmt.Errorf("tidak dapat mengakses data stock di ERPNext: %v", err)
	}

	// Look for the specific item and warehouse in the stock items
	for _, item := range stockReport.Items {
		// Check if this item matches our criteria
		if item.ItemCode == itemCode && item.Warehouse == warehouse {
			log.Printf("✅ Found stock for item %s (%s) in warehouse %s: %.2f", itemCode, item.ItemName, warehouse, item.BalanceQty)
			return item.BalanceQty, item.ItemName, nil
		}
	}

	// Item not found in stock report
	log.Printf("⚠️ Item %s not found in warehouse %s, assuming 0 stock", itemCode, warehouse)
	return 0, "", nil
}

// getCurrentStockFromERPNext gets current stock balance from ERPNext using Stock Report
func (s *TransactionService) getCurrentStockFromERPNext(itemCode, warehouse, company string) (float64, error) {
	// Create report service to use the same API that works for the frontend
	reportService := NewReportService(s.db, s.erpNextService)

	// Use current date for stock report (current stock as of today)
	now := time.Now()
	fromDate := now.AddDate(0, -1, 0) // 1 month ago for comprehensive data

	// Get stock report using the proven working service
	stockReport, err := reportService.GetStockReport(company, &fromDate, &now)
	if err != nil {
		log.Printf("Warning: Failed to get stock report for %s: %v", itemCode, err)
		return 0, fmt.Errorf("tidak dapat mengakses data stock di ERPNext: %v", err)
	}

	// Look for the specific item and warehouse in the stock items
	for _, item := range stockReport.Items {
		// Check if this item matches our criteria
		if item.ItemCode == itemCode && item.Warehouse == warehouse {
			log.Printf("✅ Found stock for item %s in warehouse %s: %.2f", itemCode, warehouse, item.BalanceQty)
			return item.BalanceQty, nil
		}
	}

	// Item not found in stock report
	log.Printf("⚠️ Item %s not found in warehouse %s, assuming 0 stock", itemCode, warehouse)
	return 0, nil
}

// extractStockErrorMessage extracts a user-friendly message from ERPNext stock error
func extractStockErrorMessage(errorMsg string) string {
	// Look for pattern: "X.0 units of Item ITEM-CODE: Item Name needed in Warehouse WAREHOUSE-NAME"
	re := regexp.MustCompile(`<strong>([0-9.]+)</strong> units of.*?Item ([^:]+): ([^<]+)</a> needed in.*?Warehouse ([^<]+)</a>`)
	matches := re.FindStringSubmatch(errorMsg)

	if len(matches) >= 5 {
		qty := matches[1]
		itemCode := matches[2]
		itemName := matches[3]
		warehouse := matches[4]
		return fmt.Sprintf("Stok tidak mencukupi. Dibutuhkan %s unit dari item %s (%s) di warehouse %s", qty, itemCode, itemName, warehouse)
	}

	// Fallback if regex doesn't match
	return "Stok tidak mencukupi untuk menyelesaikan transaksi ini"
}

// submitToERPNext submits a transaction to ERPNext
func (s *TransactionService) submitToERPNext(tx *models.Transaction) (string, string, error) {
	if len(tx.Items) == 0 {
		return "", "", errors.New("cannot submit transaction without items")
	}

	// Check if this transaction has any asset items
	hasAssetItems := false
	for i, item := range tx.Items {
		if item.IsAsset {
			hasAssetItems = true
			log.Printf("🔍 Asset item detected at index %d: %s (ItemCode: %s)",
				i, item.Name, item.ItemCode)
		}
	}

	// Determine document type based on transaction type and whether it contains assets
	var docType string
	if tx.Type == models.TransactionTypePurchase && hasAssetItems {
		// For asset purchases, we start with a Purchase Receipt first
		docType = "Purchase Receipt"
		log.Printf("🏢 Asset purchase detected. Using special workflow starting with Purchase Receipt")
	} else {
		// For regular transactions, use the standard document type
		docType = getERPNextDocType(tx.Type)
		log.Printf("📝 Regular transaction. Using standard workflow with %s", docType)
	}

	if tx.Company.Name == "" {
		return "", "", errors.New("transaction must have a valid company")
	}

	companyName := tx.Company.Name
	log.Printf("📋 Using company from transaction: %s (Business Type: %s, Manufacturing: %v)",
		companyName, tx.Company.BusinessType, tx.Company.EnableManufacturing)

	if !tx.Company.ERPNextSynced {
		return "", "", fmt.Errorf("company '%s' is not synced to ERPNext. Please sync the company first", companyName)
	}

	abbr := s.getCompanyAbbrWithFallback(companyName)
	log.Printf("🏭 Company abbreviation: %s", abbr)

	defaultWarehouse := fmt.Sprintf("Stores - %s", abbr)
	if tx.Company.DefaultWarehouse != "" && !strings.Contains(tx.Company.DefaultWarehouse, "Stores - ") {
		defaultWarehouse = tx.Company.DefaultWarehouse
	}
	log.Printf("📦 Using warehouse: %s", defaultWarehouse)

	items := s.prepareERPNextItems(tx.Items, abbr, defaultWarehouse, tx.Company.BusinessType, docType)

	totalAmount := calculateTotal(tx.Items)
	erpData := s.prepareERPNextDoc(tx, docType, items, companyName, abbr, totalAmount)

	log.Printf("Sending document to ERPNext (type: %s): %+v", docType, erpData)

	if err := s.ensureERPItemsExist(items, abbr); err != nil {
		return "", "", err
	}

	if err := s.ensureSupplierCustomerExists(tx.Type, companyName); err != nil {
		return "", "", err
	}

	docName, err := s.erpNextService.CreateDocument(docType, erpData)
	if err != nil {
		log.Printf("❌ Failed to create %s in ERPNext for company %s (abbr: %s): %v",
			docType, companyName, abbr, err)
		log.Printf("📋 Document data sent to ERPNext: %+v", erpData)
		return "", "", fmt.Errorf("failed to create document in ERPNext: %w", err)
	}

	log.Printf("✅ Successfully created %s in ERPNext: %s", docType, docName)

	// Only update expense account to COGS for service companies
	// Trading and manufacturing companies use proper stock management
	if tx.Company.BusinessType == "service" {
		log.Printf("Updating expense account to COGS before submitting document (Service Company)")
		if err := s.erpNextService.UpdateItemsExpenseAccountToCOGS(docType, docName, companyName); err != nil {
			log.Printf("⚠️ Warning: Failed to update expense account to COGS: %v", err)
			// Lanjutkan meskipun gagal update
		}
	} else {
		log.Printf("📦 %s company - using ERPNext stock management, skipping manual COGS update", strings.Title(tx.Company.BusinessType))
	}

	// Check if we should skip auto-submit due to ERPNext database schema issues
	skipAutoSubmit := false
	err = s.erpNextService.SubmitDocument(docType, docName)
	if err != nil {
		// Check for database schema error that requires manual intervention
		if strings.Contains(err.Error(), "Unknown column") && strings.Contains(err.Error(), "fieldname") {
			log.Printf("⚠️ ERPNext database schema issue detected. Document created but NOT submitted automatically.")
			log.Printf("📋 Document %s created with name: %s", docType, docName)
			log.Printf("🔧 To submit manually: Go to ERPNext > %s > %s > Submit", docType, docName)
			log.Printf("💡 Recommendation: Contact ERPNext administrator to fix database schema (missing p.fieldname column)")
			skipAutoSubmit = true
		} else if strings.Contains(err.Error(), "NegativeStockError") {
			// Check if this is a Sales Invoice or Stock Entry - don't auto-add stock for sales
			if docType == "Sales Invoice" {
				// Extract item information from error for better user experience
				errorMsg := "Stok tidak mencukupi untuk menyelesaikan transaksi penjualan ini"
				if strings.Contains(err.Error(), "units of") && strings.Contains(err.Error(), "needed") {
					errorMsg = fmt.Sprintf("Gagal menyimpan transaksi: %s", extractStockErrorMessage(err.Error()))
				}
				return docType, docName, fmt.Errorf("%s. Silakan periksa stok di ERPNext atau hubungi administrator", errorMsg)
			}

			// For Purchase Invoice and other document types, attempt auto stock entry
			log.Printf("⚠️ Submission failed due to negative stock. Attempting auto stock entry...")
			if err := s.autoAddStock(docType, docName, defaultWarehouse, companyName); err != nil {
				return docType, docName, err
			}
			err = s.erpNextService.SubmitDocument(docType, docName)
		}

		// If still error after retry and not a schema issue, return error
		if err != nil && !skipAutoSubmit {
			return docType, docName, fmt.Errorf("submit retry failed: %w", err)
		}
	}

	// Only create COGS adjustment for service companies and only if document was submitted
	// Trading and manufacturing companies use ERPNext's built-in stock management
	if tx.Company.BusinessType == "service" && !skipAutoSubmit {
		log.Printf("Updating expense account to COGS after document submission (Service Company)")
		if err := s.erpNextService.UpdateItemsExpenseAccountToCOGS(docType, docName, companyName); err != nil {
			log.Printf("⚠️ Warning: Failed to update expense account to COGS after submission: %v", err)

			// Jika gagal update setelah submit, coba buat Journal Entry untuk penyesuaian
			if docType == "Purchase Invoice" {
				log.Printf("Attempting to create COGS adjustment Journal Entry")

				jeAmount := totalAmount

				jeDocName, jeErr := s.erpNextService.CreateCOGSAdjustmentJournalEntry(
					docType, docName, companyName, jeAmount)

				if jeErr != nil {
					log.Printf("⚠️ Warning: Failed to create COGS adjustment Journal Entry: %v", jeErr)
				} else {
					log.Printf("✅ COGS adjustment Journal Entry created: %s", jeDocName)
				}
			}
		}
	} else if tx.Company.BusinessType == "service" && skipAutoSubmit {
		log.Printf("⚠️ COGS adjustment skipped - document not submitted due to database schema issues")
		log.Printf("📋 Manual action required: After manually submitting document in ERPNext, COGS adjustment may be needed")
	} else {
		log.Printf("📦 %s company - ERPNext handles stock ledger and COGS automatically", strings.Title(tx.Company.BusinessType))
	}

	// Create automatic payment entry for invoices to mark them as paid (only if document was submitted)
	if (docType == "Purchase Invoice" || docType == "Sales Invoice") && !skipAutoSubmit {
		log.Printf("Creating automatic Payment Entry for %s: %s", docType, docName)
		paymentEntryName, paymentErr := s.createAutomaticPaymentEntry(docType, docName, companyName, abbr, totalAmount)
		if paymentErr != nil {
			log.Printf("⚠️ Warning: Failed to create automatic Payment Entry: %v", paymentErr)
		} else {
			log.Printf("✅ Automatic Payment Entry created and submitted: %s", paymentEntryName)
		}
	} else if (docType == "Purchase Invoice" || docType == "Sales Invoice") && skipAutoSubmit {
		log.Printf("⚠️ Payment Entry creation skipped - document not submitted due to database schema issues")
		log.Printf("📋 Manual action required: After manually submitting document in ERPNext, create Payment Entry manually")
	}

	// Setelah Purchase Invoice berhasil disubmit, periksa apakah ada item aset yang perlu dibuat.
	// Skip asset creation if document was not submitted due to database issues
	if docType == "Purchase Invoice" && !skipAutoSubmit {
		log.Printf("Checking for asset items in transaction %d", tx.ID)
		// For non-asset purchase workflow, create asset documents directly after Purchase Invoice
		assetCreationAttempted := false

		// Debug: Print all items in the transaction
		log.Printf("🔍 DEBUG: Transaction has %d items", len(tx.Items))
		for i, item := range tx.Items {
			log.Printf("🔍 DEBUG: Item %d: Name=%s, ItemCode=%s, IsAsset=%v",
				i, item.Name, item.ItemCode, item.IsAsset)
		}

		// Check if ERPNext response indicates items are fixed assets
		erpnextResponse, err := s.erpNextService.GetDocument(docType, docName)
		if err != nil {
			log.Printf("❌ WARNING: Failed to retrieve Purchase Invoice from ERPNext for asset check: %v", err)
		} else {
			log.Printf("✅ Successfully retrieved Purchase Invoice from ERPNext")
			if items, ok := erpnextResponse["items"].([]interface{}); ok {
				log.Printf("🔍 DEBUG: ERPNext response has %d items", len(items))
				for i, itemInterface := range items {
					if item, ok := itemInterface.(map[string]interface{}); ok {
						isFixedAsset := 0
						if fixedAsset, ok := item["is_fixed_asset"].(float64); ok {
							isFixedAsset = int(fixedAsset)
						} else if fixedAsset, ok := item["is_fixed_asset"].(int); ok {
							isFixedAsset = fixedAsset
						}
						log.Printf("🔍 DEBUG: ERPNext item %d: Name=%v, ItemCode=%v, is_fixed_asset=%v",
							i, item["item_name"], item["item_code"], isFixedAsset)

						// If ERPNext says it's an asset but our records don't, fix the mismatch
						if isFixedAsset == 1 {
							itemCode := ""
							if ic, ok := item["item_code"].(string); ok {
								itemCode = ic
							}

							// Find the matching item in our transaction
							for _, txItem := range tx.Items {
								if txItem.ItemCode == itemCode {
									if !txItem.IsAsset {
										log.Printf("⚠️ WARNING: Item %s is marked as fixed asset in ERPNext but not in our records. Creating asset.", itemCode)
										// Create a copy of the item to avoid modifying the original
										itemCopy := txItem
										// Temporarily mark it as an asset for the asset creation function
										itemCopy.IsAsset = true
										err := s.createERPNextAssetFromItem(&itemCopy, docName, companyName, tx.DocumentDate)
										if err != nil {
											log.Printf("❌ WARNING: Failed to create Asset doc for auto-detected item %s: %v", txItem.Name, err)
										} else {
											log.Printf("✅ Successfully created Asset document for auto-detected item: %s", txItem.Name)
											assetCreationAttempted = true
										}
										break
									}
								}
							}
						}
					}
				}
			}
		}

		for i, item := range tx.Items {
			if item.IsAsset {
				assetCreationAttempted = true
				log.Printf("🏗️ Direct workflow: Creating asset document for item %d: %s (IsAsset=%v)",
					i, item.Name, item.IsAsset)
				err := s.createERPNextAssetFromItem(&item, docName, companyName, tx.DocumentDate)
				if err != nil {
					log.Printf("⚠️ WARNING: Failed to create Asset doc for item %s: %v", item.Name, err)
				} else {
					log.Printf("✅ Successfully created Asset document for item: %s", item.Name)
				}
			}
		}

		// Check if we expected to create assets but didn't
		if hasAssetItems && !assetCreationAttempted {
			log.Printf("⚠️ WARNING: Transaction had asset items but no asset creation was attempted in direct workflow. Check item.IsAsset flags.")
		}
	} else if docType == "Purchase Invoice" && skipAutoSubmit {
		log.Printf("⚠️ Asset creation skipped - document not submitted due to database schema issues")
		log.Printf("📋 Manual action required: After manually submitting document in ERPNext, check if any assets need to be created manually")
	} // If this was a Purchase Receipt for assets, continue with Purchase Invoice
	if docType == "Purchase Receipt" && tx.Type == models.TransactionTypePurchase {
		log.Printf("✅ Purchase Receipt created and submitted. Continuing with Purchase Invoice for asset workflow")

		// Create Purchase Invoice referencing the Purchase Receipt
		piDocType := "Purchase Invoice"
		piData := s.prepareERPNextDoc(tx, piDocType, items, companyName, abbr, totalAmount)

		// Add reference to the Purchase Receipt
		piData["update_stock"] = 0 // Don't update stock again, already done by Purchase Receipt
		piData["items"] = s.addPurchaseReceiptReferencesToItems(items, docName)

		log.Printf("Creating Purchase Invoice referencing Purchase Receipt: %s", docName)
		piDocName, piErr := s.erpNextService.CreateDocument(piDocType, piData)
		if piErr != nil {
			log.Printf("❌ Failed to create Purchase Invoice from Purchase Receipt: %v", piErr)
			return docType, docName, fmt.Errorf("asset workflow incomplete, Purchase Invoice creation failed: %w", piErr)
		}

		// Submit Purchase Invoice
		piSubmitErr := s.erpNextService.SubmitDocument(piDocType, piDocName)
		if piSubmitErr != nil {
			log.Printf("❌ Failed to submit Purchase Invoice: %v", piSubmitErr)
			return docType, docName, fmt.Errorf("asset workflow incomplete, Purchase Invoice submission failed: %w", piSubmitErr)
		}

		log.Printf("✅ Successfully created and submitted Purchase Invoice: %s", piDocName)

		// Create Payment Entry for the Purchase Invoice
		log.Printf("Creating automatic Payment Entry for Purchase Invoice: %s", piDocName)
		paymentEntryName, paymentErr := s.createAutomaticPaymentEntry(piDocType, piDocName, companyName, abbr, totalAmount)
		if paymentErr != nil {
			log.Printf("⚠️ Warning: Failed to create automatic Payment Entry: %v", paymentErr)
		} else {
			log.Printf("✅ Automatic Payment Entry created and submitted: %s", paymentEntryName)
		}

		// Create Asset documents for each asset item
		assetCreationAttempted := false
		for i, item := range tx.Items {
			if item.IsAsset {
				assetCreationAttempted = true
				log.Printf("🏗️ Attempting to create Asset document for item %d: %s (IsAsset=%v)",
					i, item.Name, item.IsAsset)

				// Ensure AssetQuantity is set to Quantity if not already set
				if item.AssetQuantity <= 0 {
					item.AssetQuantity = item.Quantity
					log.Printf("🔄 Set AssetQuantity to %.2f for item: %s", item.AssetQuantity, item.Name)
				}

				err := s.createERPNextAssetFromItem(&item, piDocName, companyName, tx.DocumentDate)
				if err != nil {
					log.Printf("⚠️ WARNING: Failed to create Asset doc for item %s: %v", item.Name, err)
				} else {
					log.Printf("✅ Successfully created Asset document for item: %s", item.Name)
				}
			}
		}

		if hasAssetItems && !assetCreationAttempted {
			log.Printf("⚠️ WARNING: Transaction had asset items but no asset creation was attempted. This indicates a potential bug.")
		}

		// Return the Purchase Invoice info as the final document
		return piDocType, piDocName, nil
	}

	log.Printf("✅ Successfully submitted transaction %d to ERPNext as %s: %s", tx.ID, docType, docName)
	return docType, docName, nil
}

func (s *TransactionService) getClientName(gtipID string) string {
	userNames, err := s.userInfoService.GetUserNamesMap([]string{gtipID})
	if err == nil {
		if name, ok := userNames[gtipID]; ok && name != "" {
			return name
		}
	}
	return "Unknown Client"
}

func (s *TransactionService) getCompanyAbbrWithFallback(company string) string {
	// First, try to get abbreviation from database cache
	var dbCompany models.Company
	err := s.db.Where("name = ?", company).First(&dbCompany).Error

	if err == nil && dbCompany.Abbreviation != "" {
		// Check if cache is still valid (within 24 hours)
		if dbCompany.AbbreviationCachedAt != nil &&
			time.Since(*dbCompany.AbbreviationCachedAt) < 24*time.Hour {
			log.Printf("📋 Using database cached abbreviation for '%s': %s", company, dbCompany.Abbreviation)
			return dbCompany.Abbreviation
		}
	}

	// Try to fetch from ERPNext (with circuit breaker and timeout)
	abbr, err := s.erpNextService.GetCompanyAbbr(company)
	if err != nil {
		log.Printf("⚠️ Failed to fetch company abbreviation for '%s': %v", company, err)

		// If we have an old cached value, use it as fallback
		if dbCompany.Abbreviation != "" {
			log.Printf("🔄 Using old cached abbreviation as fallback: %s", dbCompany.Abbreviation)
			return dbCompany.Abbreviation
		}

		// Generate fallback abbreviation from company name
		fallbackAbbr := s.generateAbbrFromCompanyName(company)
		log.Printf("🔄 Using generated fallback abbreviation: %s", fallbackAbbr)

		// Cache the fallback in database for future use
		s.cacheAbbreviationInDB(company, fallbackAbbr)

		return fallbackAbbr
	}

	// Cache successful result in database
	s.cacheAbbreviationInDB(company, abbr)

	return abbr
}

// cacheAbbreviationInDB caches the abbreviation in the database
func (s *TransactionService) cacheAbbreviationInDB(companyName, abbreviation string) {
	now := time.Now()

	// Update or create company record with cached abbreviation
	err := s.db.Model(&models.Company{}).Where("name = ?", companyName).Updates(map[string]interface{}{
		"abbreviation":           abbreviation,
		"abbreviation_cached_at": now,
	}).Error

	if err != nil {
		log.Printf("⚠️ Failed to cache abbreviation in database for '%s': %v", companyName, err)
	} else {
		log.Printf("💾 Cached abbreviation for '%s' in database: %s", companyName, abbreviation)
	}
}

// GetCompanyAbbrWithFallback is a public method to get company abbreviation
// with fallback generation for external use
func (s *TransactionService) GetCompanyAbbrWithFallback(company string) string {
	return s.getCompanyAbbrWithFallback(company)
}

// generateAbbrFromCompanyName generates abbreviation from company name as fallback
func (s *TransactionService) generateAbbrFromCompanyName(companyName string) string {
	// Remove common prefixes and suffixes
	name := companyName
	name = strings.ReplaceAll(name, "PT ", "")
	name = strings.ReplaceAll(name, "CV ", "")
	name = strings.ReplaceAll(name, "Ltd", "")
	name = strings.ReplaceAll(name, "Inc", "")

	// Split by space and take first letters
	words := strings.Fields(name)
	if len(words) == 0 {
		return "COM" // default fallback
	}

	var abbr strings.Builder
	for i, word := range words {
		if i >= 3 { // max 3 letters
			break
		}
		if len(word) > 0 {
			abbr.WriteString(strings.ToUpper(string(word[0])))
		}
	}

	result := abbr.String()
	if len(result) < 2 {
		// If too short, pad with company name chars
		cleanName := strings.ReplaceAll(strings.ToUpper(companyName), " ", "")
		if len(cleanName) >= 3 {
			return cleanName[:3]
		}
		return "COM"
	}

	return result
}

func (s *TransactionService) prepareERPNextItems(srcItems []models.TransactionItem, abbr, defaultWarehouse string, companyBusinessType string, docType string) []map[string]interface{} {
	log.Printf("🔍 DEBUG: prepareERPNextItems called with %d items", len(srcItems))

	// Debug: Print source items
	for i, item := range srcItems {
		log.Printf("🔍 DEBUG: Source item %d: Name=%s, ItemCode=%s, IsAsset=%v",
			i, item.Name, item.ItemCode, item.IsAsset)
	}

	items := s.convertItemsToERPNextFormat(srcItems)

	// Debug: Print converted items
	log.Printf("🔍 DEBUG: convertItemsToERPNextFormat returned %d items", len(items))
	for i, item := range items {
		isAsset, hasIsAsset := item["IsAsset"].(bool)
		isFixedAsset := item["is_fixed_asset"]

		log.Printf("🔍 DEBUG: Converted item %d: Name=%v, ItemCode=%v, IsAsset=%v (exists=%v), is_fixed_asset=%v",
			i, item["item_name"], item["item_code"], isAsset, hasIsAsset, isFixedAsset)
	}

	// Count total assets for validation
	assetCount := 0
	for _, item := range items {
		if _, ok := item["warehouse"]; !ok {
			item["warehouse"] = defaultWarehouse
		}

		// Improve asset detection and flagging in ERPNext format
		if isAsset, ok := item["IsAsset"].(bool); ok && isAsset {
			assetCount++
			log.Printf("🏢 Asset detected: %s (marked as fixed asset)", item["item_name"])

			// ERPNext uses numeric 1 for fixed assets, not boolean true
			if fixedAsset, ok := item["is_fixed_asset"].(int); ok {
				if fixedAsset != 1 {
					log.Printf("⚠️ Fixing asset flag: Changing is_fixed_asset from %v to 1 for item %s",
						fixedAsset, item["item_name"])
					item["is_fixed_asset"] = 1
				}
			} else {
				log.Printf("⚠️ Setting is_fixed_asset to 1 for item %s", item["item_name"])
				item["is_fixed_asset"] = 1
			}

			// Log the item details for debugging
			log.Printf("📦 Asset item details: Item Code=%v, Name=%v, is_fixed_asset=%v",
				item["item_code"], item["item_name"], item["is_fixed_asset"])
		}

		// Set account fields dinamis berdasarkan business type dan document type
		item["income_account"] = fmt.Sprintf("Sales - %s", abbr)

		// PERBAIKAN UTAMA: Bedakan expense account berdasarkan document type
		if docType == "Sales Invoice" {
			// Sales Invoice SELALU gunakan COGS untuk expense account (P&L account)
			item["expense_account"] = fmt.Sprintf("Cost of Goods Sold - %s", abbr)
		} else if docType == "Purchase Invoice" {
			// Purchase Invoice: gunakan account berdasarkan business type
			if companyBusinessType == "service" {
				item["expense_account"] = fmt.Sprintf("Cost of Goods Sold - %s", abbr)
			} else {
				// Trading dan manufacturing companies menggunakan Stock In Hand untuk purchase
				item["expense_account"] = fmt.Sprintf("Stock In Hand - %s", abbr)
			}
		} else {
			// Default fallback untuk document types lain
			if companyBusinessType == "service" {
				item["expense_account"] = fmt.Sprintf("Cost of Goods Sold - %s", abbr)
			} else {
				item["expense_account"] = fmt.Sprintf("Stock In Hand - %s", abbr)
			}
		}

		item["stock_received_but_not_billed"] = fmt.Sprintf("Stock Received But Not Billed - %s", abbr)
	}
	return items
}

func calculateTotal(items []models.TransactionItem) float64 {
	total := 0.0
	for _, item := range items {
		total += item.Total
	}
	return total
}

func (s *TransactionService) prepareERPNextDoc(tx *models.Transaction, docType string, items []map[string]interface{}, company, abbr string, total float64) map[string]interface{} {
	doc := map[string]interface{}{
		"doctype":      docType,
		"title":        fmt.Sprintf("Transaction #%d", tx.ID),
		"posting_date": tx.DocumentDate.Format("2006-01-02"),
		"items":        items,
		"company":      company,
	}

	switch tx.Type {
	case models.TransactionTypeSales:
		doc["customer"] = "PT Rancak Customer"
		doc["due_date"] = time.Now().AddDate(0, 0, 30).Format("2006-01-02")
		doc["debit_to"] = fmt.Sprintf("Debtors - %s", abbr)
		doc["is_pos"] = 0
		// Set update_stock based on business type
		if tx.Company.BusinessType == "service" {
			doc["update_stock"] = 0 // Service companies don't manage stock
			log.Printf("📋 Service company - skipping stock updates for Sales Invoice")
		} else {
			doc["update_stock"] = 1 // Trading/manufacturing companies update stock
			log.Printf("📦 %s company - enabling stock updates for Sales Invoice", strings.Title(tx.Company.BusinessType))
		}
		doc["total"] = total

	case models.TransactionTypePurchase:
		doc["supplier"] = "PT Rancak Supplier"
		doc["due_date"] = time.Now().AddDate(0, 0, 30).Format("2006-01-02")
		doc["credit_to"] = fmt.Sprintf("Creditors - %s", abbr)
		// Set update_stock based on business type
		if tx.Company.BusinessType == "service" {
			doc["update_stock"] = 0 // Service companies don't manage stock
			log.Printf("📋 Service company - skipping stock updates for Purchase Invoice")
		} else {
			doc["update_stock"] = 1 // Trading/manufacturing companies update stock
			log.Printf("📦 %s company - enabling stock updates for Purchase Invoice", strings.Title(tx.Company.BusinessType))
		}
		doc["total"] = total

		// Manufacturing companies might need additional fields
		if tx.Company.EnableManufacturing {
			log.Printf("🏭 Adding manufacturing-specific fields for Purchase Invoice")
			doc["is_subcontracted"] = 0 // Explicitly set to avoid issues
		}

	case models.TransactionTypePayment:
		doc["payment_type"] = "Receive"
		doc["party_type"] = "Customer"
		doc["party"] = "PT Rancak Customer"
		doc["paid_amount"] = total
		doc["received_amount"] = total

	case models.TransactionTypeExpense:
		doc["approval_status"] = "Approved"
		doc["total_claimed_amount"] = total
	}

	return doc
}

func (s *TransactionService) ensureERPItemsExist(items []map[string]interface{}, companyAbbr string) error {
	for _, item := range items {
		// Auto-generate item_code if not provided
		itemCode, hasItemCode := item["item_code"].(string)
		if !hasItemCode || itemCode == "" {
			// Generate item code based on item name if available
			if itemName, hasName := item["item_name"].(string); hasName && itemName != "" {
				itemCode = utils.GenerateItemCodeFromName(itemName, companyAbbr)
			} else if name, hasName := item["name"].(string); hasName && name != "" {
				itemCode = utils.GenerateItemCodeFromName(name, companyAbbr)
			} else {
				itemCode = utils.GenerateItemCode("auto")
			}
			item["item_code"] = itemCode
			log.Printf("🔄 Auto-generated item_code: %s", itemCode)
		}

		exists, err := s.erpNextService.ItemExists(itemCode)
		if err != nil {
			log.Printf("⚠️ Error checking item %s: %v", itemCode, err)
			continue
		}
		if !exists {
			if err := s.erpNextService.CreateItem(item); err != nil {
				log.Printf("❌ Failed to create item %s: %v", itemCode, err)
				return fmt.Errorf("item creation failed: %w", err)
			}
			log.Printf("✅ Created missing item: %s", itemCode)
		}
	}
	return nil
}

// ensureSupplierCustomerExists ensures that the default supplier and customer exist in ERPNext
func (s *TransactionService) ensureSupplierCustomerExists(txType models.TransactionType, companyName string) error {
	switch txType {
	case models.TransactionTypePurchase:
		return s.ensureSupplierExists("PT Rancak Supplier", companyName)
	case models.TransactionTypeSales:
		return s.ensureCustomerExists("PT Rancak Customer", companyName)
	}
	return nil
}

// ensureSupplierExists ensures that a supplier exists in ERPNext
func (s *TransactionService) ensureSupplierExists(supplierName, companyName string) error {
	// Check if supplier exists
	_, err := s.erpNextService.GetDocument("Supplier", supplierName)
	if err == nil {
		log.Printf("✅ Supplier '%s' already exists", supplierName)
		return nil
	}

	// Supplier doesn't exist, create it
	log.Printf("🔄 Creating supplier '%s' in ERPNext...", supplierName)

	supplierData := map[string]interface{}{
		"doctype":          "Supplier",
		"supplier_name":    supplierName,
		"supplier_type":    "Company",
		"country":          "Indonesia",
		"default_currency": "IDR",
	}

	_, err = s.erpNextService.CreateDocument("Supplier", supplierData)
	if err != nil {
		return fmt.Errorf("failed to create supplier '%s': %w", supplierName, err)
	}

	log.Printf("✅ Successfully created supplier '%s'", supplierName)
	return nil
}

// ensureCustomerExists ensures that a customer exists in ERPNext
func (s *TransactionService) ensureCustomerExists(customerName, companyName string) error {
	// Check if customer exists
	_, err := s.erpNextService.GetDocument("Customer", customerName)
	if err == nil {
		log.Printf("✅ Customer '%s' already exists", customerName)
		return nil
	}

	// Customer doesn't exist, create it
	log.Printf("🔄 Creating customer '%s' in ERPNext...", customerName)

	customerData := map[string]interface{}{
		"doctype":          "Customer",
		"customer_name":    customerName,
		"customer_type":    "Company",
		"customer_group":   "All Customer Groups",
		"territory":        "All Territories",
		"default_currency": "IDR",
	}

	_, err = s.erpNextService.CreateDocument("Customer", customerData)
	if err != nil {
		return fmt.Errorf("failed to create customer '%s': %w", customerName, err)
	}

	log.Printf("✅ Successfully created customer '%s'", customerName)
	return nil
}

// ensureCashAccountExists ensures that Cash account exists for automatic payments
func (s *TransactionService) ensureCashAccountExists(companyName, abbr string) error {
	cashAccountName := fmt.Sprintf("Cash - %s", abbr)

	// Check if Cash account exists
	_, err := s.erpNextService.GetDocument("Account", cashAccountName)
	if err == nil {
		log.Printf("✅ Cash account '%s' already exists", cashAccountName)
		return nil
	}

	// Cash account doesn't exist, create it
	log.Printf("🔄 Creating cash account '%s' in ERPNext...", cashAccountName)

	cashAccountData := map[string]interface{}{
		"doctype":          "Account",
		"account_name":     "Cash",
		"parent_account":   fmt.Sprintf("Cash and Bank Accounts - %s", abbr),
		"company":          companyName,
		"is_group":         0,
		"account_type":     "Cash",
		"root_type":        "Asset",
		"account_currency": "IDR",
	}

	_, err = s.erpNextService.CreateDocument("Account", cashAccountData)
	if err != nil {
		// If creation fails, it might be because parent account doesn't exist
		// Try creating under Assets instead
		log.Printf("⚠️ Failed to create under Cash and Bank Accounts, trying under Assets")
		cashAccountData["parent_account"] = fmt.Sprintf("Assets - %s", abbr)

		_, err = s.erpNextService.CreateDocument("Account", cashAccountData)
		if err != nil {
			return fmt.Errorf("failed to create cash account '%s': %w", cashAccountName, err)
		}
	}

	log.Printf("✅ Successfully created cash account '%s'", cashAccountName)
	return nil
}

func (s *TransactionService) autoAddStock(docType, docName, defaultWarehouse, company string) error {
	// Get company information to check business type
	var companyModel models.Company
	if err := s.db.Where("name = ?", company).First(&companyModel).Error; err != nil {
		log.Printf("❌ Failed to get company info for %s: %v", company, err)
		return fmt.Errorf("failed to get company info: %v", err)
	}

	// Only skip stock updates for service companies
	if companyModel.BusinessType == "service" {
		log.Printf("📋 Service company - skipping stock updates as we're focusing only on accounting")
		return nil
	}

	// For trading and manufacturing companies, attempt to add stock
	log.Printf("📦 %s company - attempting to add stock for negative stock situation", strings.Title(companyModel.BusinessType))

	// Get the document to extract item information
	docData, err := s.erpNextService.GetDocument(docType, docName)
	if err != nil {
		log.Printf("❌ Failed to get document %s %s: %v", docType, docName, err)
		return fmt.Errorf("failed to get document: %v", err)
	}

	// Extract items from the document
	var stockItems []map[string]interface{}
	if items, ok := docData["items"].([]interface{}); ok {
		for _, item := range items {
			if itemMap, ok := item.(map[string]interface{}); ok {
				if itemCode, exists := itemMap["item_code"]; exists {
					// Add stock for each item with a reasonable default quantity
					stockItems = append(stockItems, map[string]interface{}{
						"item_code":   itemCode,
						"qty":         100, // Default quantity to add
						"rate":        1,   // Default rate
						"t_warehouse": defaultWarehouse,
					})
				}
			}
		}
	}

	// If no items found, create a default item
	if len(stockItems) == 0 {
		log.Printf("⚠️ No items found in document, creating default stock entry")
		stockItems = []map[string]interface{}{
			{
				"item_code":   "Default Item",
				"qty":         100,
				"rate":        1,
				"t_warehouse": defaultWarehouse,
			},
		}
	}

	// Create a Stock Entry to add initial stock
	stockEntry := map[string]interface{}{
		"doctype":          "Stock Entry",
		"stock_entry_type": "Material Receipt",
		"company":          company,
		"posting_date":     time.Now().Format("2006-01-02"),
		"to_warehouse":     defaultWarehouse,
		"items":            stockItems,
	}

	// Create and submit the stock entry
	stockEntryName, err := s.erpNextService.CreateDocument("Stock Entry", stockEntry)
	if err != nil {
		log.Printf("❌ Failed to create Stock Entry: %v", err)
		return fmt.Errorf("failed to create stock entry: %v", err)
	}

	err = s.erpNextService.SubmitDocument("Stock Entry", stockEntryName)
	if err != nil {
		log.Printf("❌ Failed to submit Stock Entry: %v", err)
		return fmt.Errorf("failed to submit stock entry: %v", err)
	}

	log.Printf("✅ Successfully created and submitted Stock Entry: %s for %d items", stockEntryName, len(stockItems))
	return nil
}

// createAutomaticPaymentEntry creates and submits a Payment Entry to mark invoice as paid
func (s *TransactionService) createAutomaticPaymentEntry(docType, docName, company, abbr string, amount float64) (string, error) {
	log.Printf("🏦 Creating Payment Entry for %s: %s (Amount: %.2f)", docType, docName, amount)

	var paymentType, partyType, party, paidFromAccount, paidToAccount string

	if docType == "Purchase Invoice" {
		// Payment for Purchase Invoice (paying to supplier)
		paymentType = "Pay"
		partyType = "Supplier"
		party = "PT Rancak Supplier"
		paidFromAccount = fmt.Sprintf("Cash - %s", abbr)    // Paying from cash
		paidToAccount = fmt.Sprintf("Creditors - %s", abbr) // Paying to creditors
	} else if docType == "Sales Invoice" {
		// Payment for Sales Invoice (receiving from customer)
		paymentType = "Receive"
		partyType = "Customer"
		party = "PT Rancak Customer"
		paidFromAccount = fmt.Sprintf("Debtors - %s", abbr) // Receiving from debtors
		paidToAccount = fmt.Sprintf("Cash - %s", abbr)      // Receiving to cash
	} else {
		return "", fmt.Errorf("unsupported document type for payment: %s", docType)
	}

	// Ensure cash account exists for automatic payments
	if err := s.ensureCashAccountExists(company, abbr); err != nil {
		log.Printf("⚠️ Warning: Failed to ensure cash account exists: %v", err)
		// Continue anyway, ERPNext might have the account already
	}

	// Prepare Payment Entry data
	paymentData := map[string]interface{}{
		"doctype":         "Payment Entry",
		"payment_type":    paymentType,
		"company":         company,
		"posting_date":    time.Now().Format("2006-01-02"),
		"party_type":      partyType,
		"party":           party,
		"paid_amount":     amount,
		"received_amount": amount,
		"paid_from":       paidFromAccount,
		"paid_to":         paidToAccount,
		"reference_no":    fmt.Sprintf("AUTO-PAY-%s", docName),
		"reference_date":  time.Now().Format("2006-01-02"),
		"references": []map[string]interface{}{
			{
				"reference_doctype":  docType,
				"reference_name":     docName,
				"total_amount":       amount,
				"outstanding_amount": amount,
				"allocated_amount":   amount,
			},
		},
	}

	// Create Payment Entry
	paymentEntryName, err := s.erpNextService.CreateDocument("Payment Entry", paymentData)
	if err != nil {
		log.Printf("❌ Failed to create Payment Entry: %v", err)
		return "", fmt.Errorf("failed to create payment entry: %w", err)
	}

	log.Printf("✅ Payment Entry created: %s", paymentEntryName)

	// Submit Payment Entry to make it effective
	err = s.erpNextService.SubmitDocument("Payment Entry", paymentEntryName)
	if err != nil {
		log.Printf("❌ Failed to submit Payment Entry: %v", err)
		return paymentEntryName, fmt.Errorf("failed to submit payment entry: %w", err)
	}

	log.Printf("✅ Payment Entry submitted successfully: %s", paymentEntryName)
	return paymentEntryName, nil
}

// getERPNextDocType menentukan jenis dokumen ERPNext berdasarkan tipe transaksi
// Catatan: Khusus untuk tipe Purchase dengan asset items, gunakan Purchase Receipt
// sebagai starting point, diikuti Purchase Invoice - lihat submitToERPNext
func getERPNextDocType(txType models.TransactionType) string {
	switch txType {
	case models.TransactionTypePurchase:
		return "Purchase Invoice"
	case models.TransactionTypeSales:
		return "Sales Invoice"
	case models.TransactionTypePayment:
		return "Payment Entry"
	case models.TransactionTypeExpense:
		return "Expense Claim"
	case models.TransactionTypeInventory:
		return "Stock Entry"
	default:
		return "Journal Entry"
	}
}

// getDefaultIfEmpty returns default value if str is empty
func getDefaultIfEmpty(str string, defaultVal string) string {
	if str == "" {
		return defaultVal
	}
	return str
}

// convertItemsToERPNextFormat mengkonversi item transaksi ke format ERPNext
func (s *TransactionService) convertItemsToERPNextFormat(items []models.TransactionItem) []map[string]interface{} {
	result := make([]map[string]interface{}, len(items))

	for i, item := range items {
		// Jika item code kosong, gunakan default
		itemCode := item.ItemCode
		if itemCode == "" {
			itemCode = "DEFAULT-ITEM-001"
		}

		// Get UOM (Unit of Measure)
		uom := getDefaultIfEmpty(item.Unit, "Nos") // Default UOM jika kosong

		result[i] = map[string]interface{}{
			"item_code":         itemCode,
			"item_name":         item.Name,
			"description":       item.Description,
			"qty":               item.Quantity,
			"rate":              item.Price,
			"uom":               uom,
			"stock_uom":         uom, // Sama dengan UOM untuk kasus sederhana
			"conversion_factor": 1.0, // Default conversion factor
			"discount_amount":   item.Discount,
			"amount":            item.Total,
			"is_fixed_asset":    0,             // Default to 0 (not an asset)
			"IsAsset":           item.IsAsset,  // Keep a record of the IsAsset flag for internal use
			"asset_quantity":    item.Quantity, // Set asset_quantity same as quantity
			// Account fields will be set in prepareERPNextItems (dinamis by abbr)
		}

		// If it's an asset, add additional asset properties
		if item.IsAsset {
			log.Printf("🔍 Item %s is marked as a fixed asset", item.Name)
			result[i]["is_fixed_asset"] = 1 // Set to 1 (numeric) for ERPNext compatibility
			result[i]["asset_category"] = getDefaultIfEmpty(item.AssetCategory, "Office Equipment")
			result[i]["asset_name"] = getDefaultIfEmpty(item.AssetName, item.Name) // Use asset_name or fallback to item name
			result[i]["useful_life_months"] = item.UsefulLifeMonths
			result[i]["depreciation_method"] = getDefaultIfEmpty(item.DepreciationMethod, "Straight Line")
		}

		// stock_received_but_not_billed will be set in prepareERPNextItems
	}

	return result
}

// RequestClarification allows a recorder to request more info from a user
func (s *TransactionService) RequestClarification(txID uint, notes string) error {
	// Cari transaksi yang dimaksud
	var transaction models.Transaction
	if err := s.db.First(&transaction, txID).Error; err != nil {
		return errors.New("transaction not found")
	}

	oldStatus := transaction.Status

	// Pastikan hanya transaksi yang sedang dikerjakan yang bisa minta klarifikasi
	// Mengizinkan status 'assigned' dan 'revision'
	allowedStatuses := []models.TransactionStatus{
		models.TransactionStatusAssigned,
		models.TransactionStatusRevision,
	}
	isAllowed := false
	for _, status := range allowedStatuses {
		if transaction.Status == status {
			isAllowed = true
			break
		}
	}

	if !isAllowed {
		return fmt.Errorf("clarification can only be requested for 'assigned' or 'revision' status, but current status is '%s'", transaction.Status)
	}

	// Update status dan tambahkan catatan dari recorder
	updates := map[string]interface{}{
		"status":              models.TransactionStatusClarificationNeeded,
		"clarification_notes": notes, // Gunakan kolom khusus untuk catatan klarifikasi
	}

	if err := s.db.Model(&transaction).Updates(updates).Error; err != nil {
		return err
	}

	log.Printf("INFO: Clarification requested for transaction %d. Notes: %s", txID, notes)

	// Create notification after successful update
	var updatedTx models.Transaction
	if err := s.db.First(&updatedTx, txID).Error; err == nil && s.notificationService != nil {
		if err := s.notificationService.CreateTransactionNotification(&updatedTx, oldStatus); err != nil {
			log.Printf("Failed to create notification for transaction %d: %v", txID, err)
			// Don't fail the whole operation just because notification failed
		}
	}

	return nil
}

// ResolveClarification changes status back to 'assigned' after user provides new files
func (s *TransactionService) ResolveClarification(txID uint) error {
	// Cari transaksi yang dimaksud
	var transaction models.Transaction
	if err := s.db.First(&transaction, txID).Error; err != nil {
		return errors.New("transaction not found")
	}

	oldStatus := transaction.Status

	// Hanya ubah status jika sebelumnya adalah 'clarification_needed'
	if transaction.Status == models.TransactionStatusClarificationNeeded {
		if err := s.db.Model(&transaction).Update("status", models.TransactionStatusAssigned).Error; err != nil {
			return err
		}
		log.Printf("INFO: Clarification resolved for transaction %d. Status reverted to 'assigned'.", txID)

		// Create notification to notify recorder that clarification has been resolved
		var updatedTx models.Transaction
		if err := s.db.First(&updatedTx, txID).Error; err == nil && s.notificationService != nil {
			if err := s.notificationService.CreateTransactionNotification(&updatedTx, oldStatus); err != nil {
				log.Printf("Failed to create notification for transaction %d: %v", txID, err)
				// Don't fail the whole operation just because notification failed
			}
		}
	}

	return nil
}

// addPurchaseReceiptReferencesToItems adds Purchase Receipt references to items for Purchase Invoice
func (s *TransactionService) addPurchaseReceiptReferencesToItems(items []map[string]interface{}, purchaseReceiptName string) []map[string]interface{} {
	result := make([]map[string]interface{}, len(items))

	for i, item := range items {
		// Create a copy of the original item
		newItem := make(map[string]interface{})
		for k, v := range item {
			newItem[k] = v
		}

		// Add Purchase Receipt reference
		newItem["purchase_receipt"] = purchaseReceiptName

		result[i] = newItem
	}

	return result
}

// validateTransactionTypeForCompany validates if a transaction type is allowed for a company based on its settings
func (s *TransactionService) validateTransactionTypeForCompany(txType models.TransactionType, company models.Company) error {
	if !company.MaintainStock {
		// Non-stock companies: only allow basic transaction types
		allowedTypes := []models.TransactionType{
			models.TransactionTypeSales,
			models.TransactionTypePurchase,
			models.TransactionTypeExpense,
			models.TransactionTypeJournal,
			models.TransactionTypePayment,
			models.TransactionTypeBankRecon,
		}

		for _, allowed := range allowedTypes {
			if txType == allowed {
				return nil
			}
		}
		return fmt.Errorf("transaction type %s not allowed for non-stock companies", txType)

	} else if company.BusinessType == "manufacturing" && company.EnableManufacturing {
		// Manufacturing companies: allow all transaction types including manufacturing-specific ones
		return nil // All types allowed for manufacturing companies

	} else if company.MaintainStock {
		// Stock companies (trading): allow stock transactions but not manufacturing-specific ones
		manufacturingOnlyTypes := []models.TransactionType{
			models.TransactionTypeManufacturing,
			models.TransactionTypeMaterialRequest,
			models.TransactionTypeMaterialIssue,
			models.TransactionTypeMaterialReceipt,
			models.TransactionTypeJobWork,
			models.TransactionTypeQualityInspection,
		}

		for _, mfgType := range manufacturingOnlyTypes {
			if txType == mfgType {
				return fmt.Errorf("transaction type %s is only allowed for manufacturing companies", txType)
			}
		}

		return nil // Other stock types allowed
	}

	return fmt.Errorf("invalid company configuration")
}

// createERPNextAssetFromItem membuat dokumen Asset di ERPNext dari item transaksi
// yang telah dibeli melalui Purchase Invoice.
func (s *TransactionService) createERPNextAssetFromItem(item *models.TransactionItem, purchaseInvoice, company string, purchaseDate time.Time) error {
	log.Printf("🏗️ Creating Asset document for Item Code: %s (IsAsset=%v)", item.ItemCode, item.IsAsset)

	// For ERPNext auto-detected assets: The calling code might force asset creation
	// even when item.IsAsset=false, so we'll check if this is coming from the ERPNext detection
	isForceCreate := false
	if !item.IsAsset {
		// Look up the item in ERPNext to see if it's marked as a fixed asset there
		erpnextItem, err := s.erpNextService.GetDocument("Item", item.ItemCode)
		if err == nil {
			// Check if the item is marked as a fixed asset in ERPNext
			if isFixedAsset, ok := erpnextItem["is_fixed_asset"].(float64); ok && isFixedAsset == 1 {
				log.Printf("✅ Item %s is marked as fixed asset in ERPNext, proceeding with asset creation", item.ItemCode)
				isForceCreate = true
				// Temporarily set IsAsset to true for this item instance for the asset creation process
				item.IsAsset = true
				log.Printf("🔄 Temporarily changed item.IsAsset from false to true for asset creation")
			} else if isFixedAsset, ok := erpnextItem["is_fixed_asset"].(int); ok && isFixedAsset == 1 {
				log.Printf("✅ Item %s is marked as fixed asset in ERPNext, proceeding with asset creation", item.ItemCode)
				isForceCreate = true
				// Temporarily set IsAsset to true for this item instance for the asset creation process
				item.IsAsset = true
				log.Printf("🔄 Temporarily changed item.IsAsset from false to true for asset creation")
			}
		} else {
			log.Printf("⚠️ Could not check if item is marked as fixed asset in ERPNext: %v", err)
		}

		if !isForceCreate {
			log.Printf("⚠️ Warning: createERPNextAssetFromItem called for non-asset item: %s. Skipping.", item.Name)
			return fmt.Errorf("cannot create asset document for non-asset item: %s", item.Name)
		}
	} // Get company abbreviation for asset category creation
	abbr := s.getCompanyAbbrWithFallback(company)
	log.Printf("📋 Company abbreviation: %s", abbr)

	// WAJIB: Gunakan Asset Category dengan format "Asset Items - {abbr}"
	// Tidak peduli apa yang diinput user, sistem akan menggunakan format standar ini
	standardAssetCategory := fmt.Sprintf("Asset Items - %s", abbr)
	log.Printf("📂 Using standardized asset category: %s (ignoring user input)", standardAssetCategory)

	// Ensure Asset Category exists before creating Asset
	if err := s.ensureAssetCategoryExists(standardAssetCategory, company, abbr); err != nil {
		log.Printf("❌ Failed to ensure asset category exists: %v", err)
		return fmt.Errorf("failed to ensure asset category exists: %v", err)
	}

	// Determine asset name - use provided asset name or fall back to item name
	assetName := item.AssetName
	if assetName == "" {
		assetName = item.Name
	}

	// Get the default depreciation period for this company if not specified in the item
	defaultDepreciationPeriod := s.getAssetDepreciationPeriod(company)

	// Use the item's specified useful life if available, otherwise use the default
	assetDepreciationPeriod := item.UsefulLifeMonths
	if assetDepreciationPeriod <= 0 {
		assetDepreciationPeriod = defaultDepreciationPeriod
		log.Printf("⚠️ No useful life specified for asset, using default: %d months", defaultDepreciationPeriod)
	}

	log.Printf("📊 Asset creation details: ItemCode=%s, AssetQuantity=%.2f, UsefulLife=%d months",
		item.ItemCode, item.AssetQuantity, assetDepreciationPeriod)

	// 1. Siapkan data untuk dokumen Asset
	assetData := map[string]interface{}{
		"doctype":               "Asset",
		"asset_name":            assetName, // Nama aset spesifik, e.g., "Laptop Dell Kantor"
		"item_code":             item.ItemCode,
		"company":               company,
		"purchase_invoice":      purchaseInvoice,
		"purchase_date":         purchaseDate.Format("2006-01-02"),
		"gross_purchase_amount": item.Total,
		"asset_category":        standardAssetCategory, // Always use standardized category
		"location":              "Rancak - Kantor",     // Default location as specified
		"asset_quantity":        item.AssetQuantity,    // Quantity of assets
		// Informasi Depresiasi
		"calculate_depreciation":        1,
		"available_for_use_date":        purchaseDate.Format("2006-01-02"),
		"is_existing_asset":             0,
		"depreciation_start_date":       purchaseDate.Format("2006-01-02"),
		"total_number_of_depreciations": assetDepreciationPeriod, // Using dynamic value
		"frequency_of_depreciation":     1,                       // Depresiasi per bulan
	}

	// Set depreciation method if specified, otherwise use default
	if item.DepreciationMethod != "" {
		assetData["depreciation_method"] = item.DepreciationMethod
	} else {
		assetData["depreciation_method"] = "Straight Line"
	}

	// Get the depreciation method to use
	depreciationMethod := "Straight Line"
	if item.DepreciationMethod != "" {
		depreciationMethod = item.DepreciationMethod
	}

	// Add finance_books - this is required by ERPNext for asset creation
	assetData["finance_books"] = []map[string]interface{}{
		{
			"depreciation_method":           depreciationMethod,
			"total_number_of_depreciations": assetDepreciationPeriod,
			"frequency_of_depreciation":     1,
			"depreciation_start_date":       purchaseDate.Format("2006-01-02"),
		},
	}

	log.Printf("📄 Asset data prepared: %+v", assetData)

	// 2. Buat dokumen Asset di ERPNext
	assetName, err := s.erpNextService.CreateDocument("Asset", assetData)
	if err != nil {
		log.Printf("❌ Failed to create Asset doc for item %s. Error: %v", item.ItemCode, err)
		log.Printf("🔍 Asset data that failed: %+v", assetData)

		// Check if the error is about depreciation details
		if strings.Contains(err.Error(), "depreciation details") {
			log.Printf("⚠️ ERPNext requires depreciation details. Check if finance_books is properly configured.")
			return fmt.Errorf("failed to create asset document in ERPNext (missing depreciation details): %w", err)
		}

		return fmt.Errorf("failed to create asset document in ERPNext: %w", err)
	}
	log.Printf("✅ Successfully created Asset document: %s", assetName)

	// 3. Submit dokumen Asset untuk memulai depresiasi
	err = s.erpNextService.SubmitDocument("Asset", assetName)
	if err != nil {
		log.Printf("⚠️ Warning: Asset created but submission failed: %v", err)
		// Don't return error since asset is created, just log the warning
		// User can manually submit the asset in ERPNext if needed
	} else {
		log.Printf("✅ Successfully submitted Asset document: %s", assetName)
	}

	return nil
}

// ensureAssetCategoryExists ensures that an Asset Category exists in ERPNext
func (s *TransactionService) ensureAssetCategoryExists(categoryName, companyName, abbr string) error {
	// Check if Asset Category exists
	_, err := s.erpNextService.GetDocument("Asset Category", categoryName)
	if err == nil {
		log.Printf("✅ Asset Category '%s' already exists", categoryName)
		return nil
	}

	// Asset Category doesn't exist, create it
	log.Printf("🔄 Creating Asset Category '%s' in ERPNext...", categoryName)

	// Get default depreciation period from system configuration or use a sensible default
	depreciationPeriod := s.getAssetDepreciationPeriod(companyName)
	log.Printf("📊 Using depreciation period of %d months for new asset category", depreciationPeriod)

	// Prepare Asset Category data
	assetCategoryData := map[string]interface{}{
		"doctype":                       "Asset Category",
		"asset_category_name":           categoryName,
		"depreciation_method":           "Straight Line",
		"total_number_of_depreciations": depreciationPeriod, // Use the configurable period
		"accounts": []map[string]interface{}{
			{
				"company_name":                     companyName,
				"fixed_asset_account":              fmt.Sprintf("Office Equipments - %s", abbr),
				"depreciation_expense_account":     fmt.Sprintf("Depreciation - %s", abbr),
				"accumulated_depreciation_account": fmt.Sprintf("Accumulated Depreciation - %s", abbr),
			},
		},
	}

	_, err = s.erpNextService.CreateDocument("Asset Category", assetCategoryData)
	if err != nil {
		return fmt.Errorf("failed to create Asset Category '%s': %w", categoryName, err)
	}

	log.Printf("✅ Successfully created Asset Category '%s'", categoryName)
	return nil
}

// ensureWarehouseExists memastikan bahwa warehouse sudah ada di ERPNext
func (s *TransactionService) ensureWarehouseExists(warehouseName, companyName string) error {
	// Check if warehouse exists
	_, err := s.erpNextService.GetDocument("Warehouse", warehouseName)
	if err == nil {
		log.Printf("✅ Warehouse '%s' already exists", warehouseName)
		return nil
	}

	// Warehouse doesn't exist, create it
	log.Printf("🔄 Creating warehouse '%s' in ERPNext...", warehouseName)

	// Extract warehouse type from name
	warehouseType := "Stores"
	if strings.Contains(strings.ToLower(warehouseName), "finished goods") {
		warehouseType = "Finished Goods"
	} else if strings.Contains(strings.ToLower(warehouseName), "work in progress") {
		warehouseType = "Work In Progress"
	} else if strings.Contains(strings.ToLower(warehouseName), "raw material") {
		warehouseType = "Raw Material"
	}

	warehouseData := map[string]interface{}{
		"doctype":        "Warehouse",
		"warehouse_name": strings.TrimSuffix(warehouseName, fmt.Sprintf(" - %s", s.getCompanyAbbrWithFallback(companyName))),
		"company":        companyName,
		"warehouse_type": warehouseType,
		"is_group":       0,
		"account":        "", // ERPNext will auto-assign the appropriate account
	}

	_, err = s.erpNextService.CreateDocument("Warehouse", warehouseData)
	if err != nil {
		return fmt.Errorf("failed to create warehouse '%s': %w", warehouseName, err)
	}

	log.Printf("✅ Successfully created warehouse '%s'", warehouseName)
	return nil
}

// createWorkOrder membuat Work Order di ERPNext berdasarkan BOM
func (s *TransactionService) createWorkOrder(
	tx models.Transaction,
	bomRef, finishedGoodItem string,
	productionQty float64,
	sourceWarehouse, targetWarehouse, wipWarehouse string) (string, error) {

	log.Printf("🏭 Creating Work Order for BOM: %s, Item: %s, Qty: %.2f",
		bomRef, finishedGoodItem, productionQty)

	// Hitung tanggal mulai dan selesai (default hari ini dan besok)
	startDate := time.Now().Format("2006-01-02")
	endDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	// Siapkan data Work Order
	workOrderData := map[string]interface{}{
		"doctype":                "Work Order",
		"company":                tx.Company.Name,
		"bom_no":                 bomRef,
		"production_item":        finishedGoodItem,
		"qty":                    productionQty,
		"source_warehouse":       sourceWarehouse,
		"fg_warehouse":           targetWarehouse, // Finished Goods warehouse
		"wip_warehouse":          wipWarehouse,    // Work In Progress warehouse
		"planned_start_date":     startDate,
		"expected_delivery_date": endDate,
		"stock_uom":              "Nos", // Default UOM, bisa diganti sesuai kebutuhan
	}

	// Buat Work Order di ERPNext
	workOrderName, err := s.erpNextService.CreateDocument("Work Order", workOrderData)
	if err != nil {
		return "", fmt.Errorf("failed to create Work Order: %w", err)
	}

	// Submit Work Order
	err = s.erpNextService.SubmitDocument("Work Order", workOrderName)
	if err != nil {
		return workOrderName, fmt.Errorf("work order created but submission failed: %w", err)
	}

	log.Printf("✅ Work Order created and submitted: %s", workOrderName)
	return workOrderName, nil
}

// createMaterialTransfer membuat Stock Entry untuk material transfer for manufacture
func (s *TransactionService) createMaterialTransfer(workOrderName, companyName, sourceWarehouse, targetWarehouse string) (string, error) {
	log.Printf("🔄 Creating Material Transfer for Work Order: %s", workOrderName)

	// Dapatkan detail Work Order untuk referensi saja
	_, err := s.erpNextService.GetDocument("Work Order", workOrderName)
	if err != nil {
		return "", fmt.Errorf("failed to get Work Order details: %w", err)
	}

	// Siapkan Stock Entry untuk material transfer
	stockEntryData := map[string]interface{}{
		"doctype":          "Stock Entry",
		"stock_entry_type": "Material Transfer for Manufacture",
		"company":          companyName,
		"posting_date":     time.Now().Format("2006-01-02"),
		"from_warehouse":   sourceWarehouse,
		"to_warehouse":     targetWarehouse,
		"work_order":       workOrderName,
	}

	// Buat Stock Entry
	stockEntryName, err := s.erpNextService.CreateDocument("Stock Entry", stockEntryData)
	if err != nil {
		return "", fmt.Errorf("failed to create Material Transfer Stock Entry: %w", err)
	}

	// Get items secara manual jika ERPNext API tidak mendukung RunDocMethod
	items, err := s.getItemsForStockEntry(workOrderName, "Material Transfer for Manufacture")
	if err != nil {
		log.Printf("⚠️ Warning: Failed to get items for Material Transfer: %v", err)
		// Tidak perlu hapus, kita akan update secara manual
	} else {
		// Update stock entry dengan item yang benar menggunakan fungsi yang sudah dibuat
		if err := s.updateERPNextStockEntryItems(stockEntryName, items); err != nil {
			log.Printf("⚠️ Warning: Failed to update Stock Entry items: %v", err)
		}
	}

	// Submit Stock Entry
	err = s.erpNextService.SubmitDocument("Stock Entry", stockEntryName)
	if err != nil {
		return stockEntryName, fmt.Errorf("material transfer created but submission failed: %w", err)
	}

	log.Printf("✅ Material Transfer Stock Entry created and submitted: %s", stockEntryName)
	return stockEntryName, nil
}

// createManufactureEntry membuat Stock Entry untuk proses manufaktur
func (s *TransactionService) createManufactureEntry(workOrderName, companyName, sourceWarehouse, targetWarehouse string) (string, error) {
	log.Printf("🏭 Creating Manufacture Entry for Work Order: %s", workOrderName)

	// Siapkan Stock Entry untuk manufacture
	stockEntryData := map[string]interface{}{
		"doctype":          "Stock Entry",
		"stock_entry_type": "Manufacture",
		"company":          companyName,
		"posting_date":     time.Now().Format("2006-01-02"),
		"from_warehouse":   sourceWarehouse,
		"to_warehouse":     targetWarehouse,
		"work_order":       workOrderName,
	}

	// Buat Stock Entry
	stockEntryName, err := s.erpNextService.CreateDocument("Stock Entry", stockEntryData)
	if err != nil {
		return "", fmt.Errorf("failed to create Manufacture Stock Entry: %w", err)
	}

	// Get items secara manual
	items, err := s.getItemsForStockEntry(workOrderName, "Manufacture")
	if err != nil {
		log.Printf("⚠️ Warning: Failed to get items for Manufacture Entry: %v", err)
	} else {
		// Update stock entry dengan item yang benar - panggil API ERPNext langsung
		// Karena UpdateDocument mungkin belum ada di ERPNextService
		if err := s.updateERPNextStockEntryItems(stockEntryName, items); err != nil {
			log.Printf("⚠️ Warning: Failed to update Stock Entry items: %v", err)
		}
	}

	// Submit Stock Entry
	err = s.erpNextService.SubmitDocument("Stock Entry", stockEntryName)
	if err != nil {
		return stockEntryName, fmt.Errorf("manufacture entry created but submission failed: %w", err)
	}

	log.Printf("✅ Manufacture Stock Entry created and submitted: %s", stockEntryName)
	return stockEntryName, nil
}

// updateERPNextStockEntryItems updates the items in a Stock Entry using direct API call
func (s *TransactionService) updateERPNextStockEntryItems(stockEntryName string, items []map[string]interface{}) error {
	// Dapatkan existing Stock Entry
	stockEntryData, err := s.erpNextService.GetDocument("Stock Entry", stockEntryName)
	if err != nil {
		return fmt.Errorf("failed to get Stock Entry: %w", err)
	}

	// Karena tidak ada metode DeleteDocument, kita akan mencoba cara alternatif
	// Simpan informasi penting yang perlu dipertahankan
	docType := "Stock Entry"
	stockEntryType, _ := stockEntryData["stock_entry_type"].(string)
	company, _ := stockEntryData["company"].(string)
	postingDate, _ := stockEntryData["posting_date"].(string)
	fromWarehouse, _ := stockEntryData["from_warehouse"].(string)
	toWarehouse, _ := stockEntryData["to_warehouse"].(string)
	workOrder, _ := stockEntryData["work_order"].(string)

	// Coba cancel dokumen jika sudah di-submit
	if status, ok := stockEntryData["docstatus"].(float64); ok && status == 1 {
		if err := s.erpNextService.CancelDocument(docType, stockEntryName); err != nil {
			log.Printf("⚠️ Warning: Failed to cancel Stock Entry: %v", err)
			// Lanjutkan meskipun error, buat dokumen baru
		}
	}

	// Buat dokumen baru dengan data yang diupdate
	newStockEntryData := map[string]interface{}{
		"doctype":          docType,
		"stock_entry_type": stockEntryType,
		"company":          company,
		"posting_date":     postingDate,
		"from_warehouse":   fromWarehouse,
		"to_warehouse":     toWarehouse,
		"work_order":       workOrder,
		"items":            items,
	}

	// Buat dokumen baru
	newStockEntryName, err := s.erpNextService.CreateDocument(docType, newStockEntryData)
	if err != nil {
		return fmt.Errorf("failed to create new Stock Entry: %w", err)
	}

	log.Printf("✅ Successfully created new Stock Entry with updated items: %s (replacing %s)", newStockEntryName, stockEntryName)
	return nil
}

// getItemsForStockEntry mengambil items untuk Stock Entry berdasarkan Work Order
func (s *TransactionService) getItemsForStockEntry(workOrderName, stockEntryType string) ([]map[string]interface{}, error) {
	// Dapatkan detail Work Order
	workOrderData, err := s.erpNextService.GetDocument("Work Order", workOrderName)
	if err != nil {
		return nil, fmt.Errorf("failed to get Work Order: %w", err)
	}

	// Dapatkan BOM dari Work Order
	bomNo, ok := workOrderData["bom_no"].(string)
	if !ok || bomNo == "" {
		return nil, fmt.Errorf("BOM not found in Work Order")
	}

	// Dapatkan detail BOM
	bomData, err := s.erpNextService.GetDocument("BOM", bomNo)
	if err != nil {
		return nil, fmt.Errorf("failed to get BOM: %w", err)
	}

	// Dapatkan finished good item dan qty dari Work Order
	productionItem, _ := workOrderData["production_item"].(string)
	productionQty, _ := workOrderData["qty"].(float64)
	if productionQty <= 0 {
		productionQty = 1 // Default to 1 if not set
	}

	var items []map[string]interface{}

	if stockEntryType == "Material Transfer for Manufacture" {
		// Untuk Material Transfer, ambil raw materials dari BOM
		rawMaterials, ok := bomData["items"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("failed to get raw materials from BOM")
		}

		for _, material := range rawMaterials {
			if materialMap, ok := material.(map[string]interface{}); ok {
				itemCode, _ := materialMap["item_code"].(string)
				qty, _ := materialMap["qty"].(float64)
				if itemCode != "" && qty > 0 {
					items = append(items, map[string]interface{}{
						"item_code":   itemCode,
						"qty":         qty * productionQty,               // Sesuaikan dengan production qty
						"t_warehouse": workOrderData["wip_warehouse"],    // Target adalah WIP
						"s_warehouse": workOrderData["source_warehouse"], // Source adalah raw material
					})
				}
			}
		}
	} else if stockEntryType == "Manufacture" {
		// Untuk Manufacture:
		// 1. Tambahkan semua raw materials sebagai consumed materials (source dari WIP)
		rawMaterials, ok := bomData["items"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("failed to get raw materials from BOM")
		}

		for _, material := range rawMaterials {
			if materialMap, ok := material.(map[string]interface{}); ok {
				itemCode, _ := materialMap["item_code"].(string)
				qty, _ := materialMap["qty"].(float64)
				if itemCode != "" && qty > 0 {
					items = append(items, map[string]interface{}{
						"item_code":   itemCode,
						"qty":         qty * productionQty,            // Sesuaikan dengan production qty
						"s_warehouse": workOrderData["wip_warehouse"], // Source adalah WIP
					})
				}
			}
		}

		// 2. Tambahkan finished good item (target ke FG warehouse)
		items = append(items, map[string]interface{}{
			"item_code":        productionItem,
			"qty":              productionQty,
			"t_warehouse":      workOrderData["fg_warehouse"], // Target adalah Finished Goods
			"is_finished_item": 1,
		})
	}

	return items, nil
}

// completeWorkOrder mengubah status Work Order menjadi Completed
func (s *TransactionService) completeWorkOrder(workOrderName string) error {
	log.Printf("🏁 Completing Work Order: %s", workOrderName)

	// Dapatkan Work Order
	workOrderData, err := s.erpNextService.GetDocument("Work Order", workOrderName)
	if err != nil {
		return fmt.Errorf("failed to get Work Order: %w", err)
	}

	// Check if already completed
	if status, ok := workOrderData["status"].(string); ok && status == "Completed" {
		log.Printf("✅ Work Order is already completed: %s", workOrderName)
		return nil
	}

	// Update status to Completed
	updateData := map[string]interface{}{
		"status":  "Completed",
		"doctype": "Work Order",
	}

	err = s.erpNextService.UpdateDocument("Work Order", workOrderName, updateData)
	if err != nil {
		return fmt.Errorf("failed to update Work Order status: %w", err)
	}

	log.Printf("✅ Work Order status updated to Completed: %s", workOrderName)
	return nil
}

// processManufacturingWorkflow menangani keseluruhan alur manufacturing
// dari pembuatan Work Order hingga Stock Entry untuk manufaktur
func (s *TransactionService) processManufacturingWorkflow(
	tx models.Transaction,
	bomRef, finishedGoodItem string,
	productionQty float64,
	sourceWarehouse, targetWarehouse, wipWarehouse string) {

	// Step 1: Pastikan warehouse ada
	companyName := tx.Company.Name
	abbr := s.getCompanyAbbrWithFallback(companyName)

	// Gunakan default warehouse jika tidak disediakan
	if sourceWarehouse == "" {
		sourceWarehouse = fmt.Sprintf("Stores - %s", abbr)
	}
	if targetWarehouse == "" {
		targetWarehouse = fmt.Sprintf("Finished Goods - %s", abbr)
	}
	if wipWarehouse == "" {
		wipWarehouse = fmt.Sprintf("Work In Progress - %s", abbr)
	}

	// Pastikan semua warehouse ada
	if err := s.ensureWarehouseExists(sourceWarehouse, companyName); err != nil {
		log.Printf("❌ Failed to ensure source warehouse exists: %v", err)
		return
	}

	if err := s.ensureWarehouseExists(targetWarehouse, companyName); err != nil {
		log.Printf("❌ Failed to ensure target warehouse exists: %v", err)
		return
	}

	if err := s.ensureWarehouseExists(wipWarehouse, companyName); err != nil {
		log.Printf("❌ Failed to ensure WIP warehouse exists: %v", err)
		return
	}

	// Step 2: Buat Work Order
	workOrderName, err := s.createWorkOrder(tx, bomRef, finishedGoodItem, productionQty,
		sourceWarehouse, targetWarehouse, wipWarehouse)

	if err != nil {
		log.Printf("❌ Failed to create Work Order: %v", err)
		return
	}

	log.Printf("✅ Successfully created Work Order: %s", workOrderName)

	// Step 3: Buat Material Transfer untuk Manufaktur
	materialTransferName, err := s.createMaterialTransfer(workOrderName, companyName,
		sourceWarehouse, wipWarehouse)

	if err != nil {
		log.Printf("❌ Failed to create Material Transfer: %v", err)
		return
	}

	log.Printf("✅ Successfully created Material Transfer: %s", materialTransferName)

	// Step 4: Buat Manufacture Entry
	manufactureEntryName, err := s.createManufactureEntry(workOrderName, companyName,
		wipWarehouse, targetWarehouse)

	if err != nil {
		log.Printf("❌ Failed to create Manufacture Entry: %v", err)
		return
	}

	log.Printf("✅ Successfully created Manufacture Entry: %s", manufactureEntryName)

	// Step 5: Update status Work Order menjadi Completed
	err = s.completeWorkOrder(workOrderName)
	if err != nil {
		log.Printf("❌ Failed to complete Work Order: %v", err)
		return
	}

	log.Printf("✅ Manufacturing workflow completed successfully for transaction %d", tx.ID)

	// Step 6: Update transaction status untuk mencatat bahwa proses manufacturing selesai
	if err := s.db.Model(&models.Transaction{}).
		Where("id = ?", tx.ID).
		Update("manufacturing_status", "completed").Error; err != nil {
		log.Printf("⚠️ Warning: Failed to update manufacturing status: %v", err)
	}
}

// getAssetDepreciationPeriod returns the default depreciation period in months for assets
// This can be configured based on company policy, asset type, or a global setting
func (s *TransactionService) getAssetDepreciationPeriod(companyName string) int {
	// Default fallback is 48 months (4 years) if no configuration exists
	defaultPeriod := 48

	// First try to get a company-specific setting from the database
	var deprecSetting struct {
		DepreciationMonths int
	}

	// Check if we have a company-specific setting in the settings table
	err := s.db.Raw("SELECT value as depreciation_months FROM settings WHERE company = ? AND `key` = 'default_depreciation_months' LIMIT 1",
		companyName).Scan(&deprecSetting).Error

	if err == nil && deprecSetting.DepreciationMonths > 0 {
		return deprecSetting.DepreciationMonths
	}

	// Then check if we have a global setting
	err = s.db.Raw("SELECT value as depreciation_months FROM settings WHERE `key` = 'global_depreciation_months' AND company = '' LIMIT 1").
		Scan(&deprecSetting).Error

	if err == nil && deprecSetting.DepreciationMonths > 0 {
		return deprecSetting.DepreciationMonths
	}

	// If no database settings, fallback to the default value
	return defaultPeriod
}

// UpdateManufacturingFields updates manufacturing-specific fields for a transaction
func (s *TransactionService) UpdateManufacturingFields(
	txID uint,
	bomRef, finishedGoodItem string,
	productionQty float64,
	sourceWarehouse, targetWarehouse, wipWarehouse string) error {

	updates := map[string]interface{}{}

	if bomRef != "" {
		updates["bom_ref"] = bomRef
	}
	if finishedGoodItem != "" {
		updates["finished_good_item"] = finishedGoodItem
	}
	if productionQty > 0 {
		updates["production_qty"] = productionQty
	}
	if sourceWarehouse != "" {
		updates["source_warehouse"] = sourceWarehouse
	}
	if targetWarehouse != "" {

		updates["target_warehouse"] = targetWarehouse
	}
	if wipWarehouse != "" {
		updates["wip_warehouse"] = wipWarehouse
	}

	if len(updates) == 0 {
		return nil // Nothing to update
	}

	err := s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(updates).Error

	if err != nil {
		return err
	}

	// Jika BOM berhasil diupdate, dan ini adalah transaksi manufacturing,
	// maka secara otomatis buat Work Order dan proses manufacturing
	if bomRef != "" && finishedGoodItem != "" && productionQty > 0 {
		// Dapatkan detail transaksi untuk membuat Work Order
		var tx models.Transaction
		if err := s.db.Preload("Company").First(&tx, txID).Error; err != nil {
			log.Printf("❌ Failed to get transaction details for manufacturing automation: %v", err)
			return nil // Tetap return nil karena update transaksi sudah berhasil
		}

		// Pastikan company mendukung manufacturing
		if tx.Company.BusinessType == "manufacturing" && tx.Company.EnableManufacturing {
			// Buat dan proses Work Order secara asynchronous
			go s.processManufacturingWorkflow(tx, bomRef, finishedGoodItem, productionQty,
				sourceWarehouse, targetWarehouse, wipWarehouse)
		}
	}

	return nil
}
