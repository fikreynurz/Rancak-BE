package services

import (
	"finance-manager/models"
	"time"

	"gorm.io/gorm"
)

// TransactionService handles transaction operations
type TransactionService struct {
	db             *gorm.DB
	erpNextService *ERPNextService
}

// NewTransactionService creates a new transaction service
func NewTransactionService(db *gorm.DB, erpNextService *ERPNextService) *TransactionService {
	return &TransactionService{db: db, erpNextService: erpNextService}
}

// CreateTransaction creates a new transaction
func (s *TransactionService) CreateTransaction(transaction *models.Transaction) error {
	// Tidak perlu lagi memeriksa apakah user ada di database lokal
	return s.db.Create(transaction).Error
}

// GetTransactionByID retrieves a transaction by ID
func (s *TransactionService) GetTransactionByID(id uint) (*models.Transaction, error) {
	var tx models.Transaction
	err := s.db.Preload("DocumentFiles").First(&tx, id).Error
	return &tx, err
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
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetAllTransactions retrieves all transactions with pagination
func (s *TransactionService) GetAllTransactions(status string, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize
	query := s.db.Model(&models.Transaction{})

	// Apply status filter if provided
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := query.
		Preload("DocumentFiles").
		Preload("User").
		Preload("Recorder").
		Preload("Reviewer").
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
		Preload("User").
		Preload("Recorder").
		Preload("Reviewer").
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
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

// GetTransactionsByUserGTIPID gets transactions by GTIP user ID
func (s *TransactionService) GetTransactionsByUserGTIPID(gtipID string, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).Where("gt_ip_id = ?", gtipID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get transactions with pagination
	if err := s.db.Where("gt_ip_id = ?", gtipID).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Preload("DocumentFiles").
		Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

// AssignTransactionWithGTIPIDs assigns a transaction to a recorder and reviewer using GTIP IDs
func (s *TransactionService) AssignTransactionWithGTIPIDs(txID uint, recorderGTIPID, reviewerGTIPID string) error {
	now := time.Now()
	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"recorder_gt_ip_id": recorderGTIPID,
			"reviewer_gt_ip_id": reviewerGTIPID,
			"assigned_at":       now,
			"status":            models.TransactionStatusAssigned,
		}).Error
}

// SaveTransactionItems saves items for a transaction
func (s *TransactionService) SaveTransactionItems(transactionID uint, items []models.TransactionItem) error {
	// Hapus item yang ada (jika ada) untuk mencegah duplikat
	if err := s.db.Where("transaction_id = ?", transactionID).Delete(&models.TransactionItem{}).Error; err != nil {
		return err
	}

	// Set transaction ID untuk semua item
	for i := range items {
		items[i].TransactionID = transactionID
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

	// Mulai transaksi database
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Simpan status transaksi
	now := time.Now()
	quotaUsed := len(items) // Gunakan jumlah item sebagai kuota yang dipakai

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

	// Hapus item yang ada (jika ada)
	if err := tx.Where("transaction_id = ?", txID).Delete(&models.TransactionItem{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Set transaction ID untuk semua item
	for i := range items {
		items[i].TransactionID = txID
	}

	// Simpan semua item baru
	if len(items) > 0 {
		if err := tx.Create(&items).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	// Commit transaksi database
	return tx.Commit().Error
}

// ReviewTransactionWithGTIPID reviews a transaction using reviewer's GTIP ID
func (s *TransactionService) ReviewTransactionWithGTIPID(txID uint, reviewerGTIPID string, status models.TransactionStatus, notes string) error {
	now := time.Now()
	updates := map[string]interface{}{
		"reviewer_gt_ip_id": reviewerGTIPID,
		"reviewed_at":       now,
		"status":            status,
		"review_notes":      notes,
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

// GetRecorderAssignmentsByGTIPID gets transactions assigned to a recorder using GTIP ID
func (s *TransactionService) GetRecorderAssignmentsByGTIPID(recorderGTIPID string, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).
		Where("recorder_gt_ip_id = ? AND (status = ? OR status = ?)",
			recorderGTIPID,
			models.TransactionStatusAssigned,
			models.TransactionStatusRevision).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := s.db.Where("recorder_gt_ip_id = ? AND (status = ? OR status = ?)",
		recorderGTIPID,
		models.TransactionStatusAssigned,
		models.TransactionStatusRevision).
		Preload("DocumentFiles").
		Order("assigned_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// MarkTransactionReady marks a transaction as ready for assignment
func (s *TransactionService) MarkTransactionReady(txID uint) error {
	return s.db.Model(&models.Transaction{}).
		Where("id = ?", txID).
		Updates(map[string]interface{}{
			"is_ready": true,
		}).Error
}

// GetReviewerAssignmentsByGTIPID gets transactions assigned to a reviewer using GTIP ID
func (s *TransactionService) GetReviewerAssignmentsByGTIPID(reviewerGTIPID string, page, pageSize int) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Transaction{}).
		Where("reviewer_gt_ip_id = ? AND status = ?", reviewerGTIPID, models.TransactionStatusRecorded).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated transactions
	err := s.db.Where("reviewer_gt_ip_id = ? AND status = ?", reviewerGTIPID, models.TransactionStatusRecorded).
		Preload("DocumentFiles").
		Order("recorded_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}
