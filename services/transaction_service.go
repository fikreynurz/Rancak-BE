package services

import (
	"finance-manager/models"
	"time"

	"gorm.io/gorm"
)

// TransactionService handles transaction operations
type TransactionService struct {
	db              *gorm.DB
	erpNextService  *ERPNextService
	userInfoService *UserInfoService // Added for user name resolution
}

// NewTransactionService creates a new transaction service
func NewTransactionService(db *gorm.DB, erpNextService *ERPNextService, userInfoService *UserInfoService) *TransactionService {
	return &TransactionService{db: db, erpNextService: erpNextService, userInfoService: userInfoService}
}

// CreateTransaction creates a new transaction
func (s *TransactionService) CreateTransaction(transaction *models.Transaction) error {
	// Tidak perlu lagi memeriksa apakah user ada di database lokal
	return s.db.Create(transaction).Error
}

// GetTransactionByID retrieves a transaction by ID
func (s *TransactionService) GetTransactionByID(id uint) (*models.Transaction, error) {
	var tx models.Transaction
	err := s.db.Preload("DocumentFiles").Preload("Items").First(&tx, id).Error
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
		Preload("Items").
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
		Preload("Items").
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

// GetRecorderAssignmentsByGTIPID gets transactions assigned to a recorder using GTIP ID with optional filters
func (s *TransactionService) GetRecorderAssignmentsByGTIPID(recorderGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Base query
	query := s.db.Model(&models.Transaction{}).Where("recorder_gt_ip_id = ?", recorderGTIPID)

	// Apply status filter - default to assigned or revision if not specified
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		query = query.Where("(status = ? OR status = ?)",
			models.TransactionStatusAssigned,
			models.TransactionStatusRevision)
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
		Order("assigned_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetReviewerAssignmentsByGTIPID gets transactions assigned to a reviewer using GTIP ID with optional filters
func (s *TransactionService) GetReviewerAssignmentsByGTIPID(reviewerGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var total int64

	offset := (page - 1) * pageSize

	// Base query
	query := s.db.Model(&models.Transaction{}).Where("reviewer_gt_ip_id = ?", reviewerGTIPID)

	// Apply status filter - default to recorded if not specified
	if status != "" {
		query = query.Where("status = ?", status)
	} else {
		query = query.Where("status = ?", models.TransactionStatusRecorded)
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
		Order("recorded_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&transactions).Error

	return transactions, total, err
}

// GetTransactionDTOByID retrieves a transaction by ID and includes user full names
func (s *TransactionService) GetTransactionDTOByID(id uint) (*models.TransactionDTO, error) {
	// Get the transaction
	tx, err := s.GetTransactionByID(id)
	if err != nil {
		return nil, err
	}

	// Collect all GTIP IDs
	gtipIDs := []string{tx.GTIPID}
	if tx.RecorderGTIPID != "" {
		gtipIDs = append(gtipIDs, tx.RecorderGTIPID)
	}
	if tx.ReviewerGTIPID != "" {
		gtipIDs = append(gtipIDs, tx.ReviewerGTIPID)
	}

	// Add uploader GTIPIDs from document files
	for _, file := range tx.DocumentFiles {
		if file.UploadedByGTIPID != "" {
			gtipIDs = append(gtipIDs, file.UploadedByGTIPID)
		}
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserMapByGTIPIDs(gtipIDs)
	if err != nil {
		return nil, err
	}

	// Convert to DTO with document files
	dto := models.TransactionDTOFromTransaction(*tx, userNames)

	return &dto, nil
}

// GetTransactionsDTOByUserGTIPID gets transactions for a user including user full names with optional filters
func (s *TransactionService) GetTransactionsDTOByUserGTIPID(gtipID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	// Get transactions with filters
	txs, total, err := s.GetTransactionsByUserGTIPID(gtipID, page, pageSize, status, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Collect all GTIP IDs
	gtipIDSet := make(map[string]bool)
	for _, tx := range txs {
		gtipIDSet[tx.GTIPID] = true
		if tx.RecorderGTIPID != "" {
			gtipIDSet[tx.RecorderGTIPID] = true
		}
		if tx.ReviewerGTIPID != "" {
			gtipIDSet[tx.ReviewerGTIPID] = true
		}

		// Add uploader GTIPIDs from document files
		for _, file := range tx.DocumentFiles {
			if file.UploadedByGTIPID != "" {
				gtipIDSet[file.UploadedByGTIPID] = true
			}
		}
	}

	// Convert set to slice
	var gtipIDs []string
	for id := range gtipIDSet {
		gtipIDs = append(gtipIDs, id)
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserMapByGTIPIDs(gtipIDs)
	if err != nil {
		return nil, 0, err
	}

	// Convert to DTOs
	txDTOs := models.TransactionDTOsFromTransactions(txs, userNames)
	return txDTOs, total, nil
}

// GetRecorderAssignmentsDTOByGTIPID gets transactions assigned to a recorder with user names and optional filters
func (s *TransactionService) GetRecorderAssignmentsDTOByGTIPID(recorderGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	// Get assignments with filters
	txs, total, err := s.GetRecorderAssignmentsByGTIPID(recorderGTIPID, page, pageSize, status, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Collect all GTIP IDs
	gtipIDSet := make(map[string]bool)
	for _, tx := range txs {
		gtipIDSet[tx.GTIPID] = true
		gtipIDSet[tx.RecorderGTIPID] = true
		if tx.ReviewerGTIPID != "" {
			gtipIDSet[tx.ReviewerGTIPID] = true
		}

		// Add uploader GTIPIDs from document files
		for _, file := range tx.DocumentFiles {
			if file.UploadedByGTIPID != "" {
				gtipIDSet[file.UploadedByGTIPID] = true
			}
		}
	}

	// Convert set to slice
	var gtipIDs []string
	for id := range gtipIDSet {
		gtipIDs = append(gtipIDs, id)
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserMapByGTIPIDs(gtipIDs)
	if err != nil {
		return nil, 0, err
	}

	// Convert to DTOs
	txDTOs := models.TransactionDTOsFromTransactions(txs, userNames)
	return txDTOs, total, nil
}

// GetReviewerAssignmentsDTOByGTIPID gets transactions assigned to a reviewer with user names and optional filters
func (s *TransactionService) GetReviewerAssignmentsDTOByGTIPID(reviewerGTIPID string, page, pageSize int, status string, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	// Get assignments with filters
	txs, total, err := s.GetReviewerAssignmentsByGTIPID(reviewerGTIPID, page, pageSize, status, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Collect all GTIP IDs
	gtipIDSet := make(map[string]bool)
	for _, tx := range txs {
		gtipIDSet[tx.GTIPID] = true
		if tx.RecorderGTIPID != "" {
			gtipIDSet[tx.RecorderGTIPID] = true
		}
		gtipIDSet[tx.ReviewerGTIPID] = true

		// Add uploader GTIPIDs from document files
		for _, file := range tx.DocumentFiles {
			if file.UploadedByGTIPID != "" {
				gtipIDSet[file.UploadedByGTIPID] = true
			}
		}
	}

	// Convert set to slice
	var gtipIDs []string
	for id := range gtipIDSet {
		gtipIDs = append(gtipIDs, id)
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserMapByGTIPIDs(gtipIDs)
	if err != nil {
		return nil, 0, err
	}

	// Convert to DTOs
	txDTOs := models.TransactionDTOsFromTransactions(txs, userNames)
	return txDTOs, total, nil
}

// GetAllTransactionsDTOs gets all transactions with user names and optional filters
func (s *TransactionService) GetAllTransactionsDTOs(status string, page, pageSize int, startDate, endDate *time.Time) ([]models.TransactionDTO, int64, error) {
	// Get all transactions with filters
	txs, total, err := s.GetAllTransactions(status, page, pageSize, startDate, endDate)
	if err != nil {
		return nil, 0, err
	}

	// Collect all GTIP IDs
	gtipIDSet := make(map[string]bool)
	for _, tx := range txs {
		gtipIDSet[tx.GTIPID] = true
		if tx.RecorderGTIPID != "" {
			gtipIDSet[tx.RecorderGTIPID] = true
		}
		if tx.ReviewerGTIPID != "" {
			gtipIDSet[tx.ReviewerGTIPID] = true
		}

		// Add uploader GTIPIDs from document files
		for _, file := range tx.DocumentFiles {
			if file.UploadedByGTIPID != "" {
				gtipIDSet[file.UploadedByGTIPID] = true
			}
		}
	}

	// Convert set to slice
	var gtipIDs []string
	for id := range gtipIDSet {
		gtipIDs = append(gtipIDs, id)
	}

	// Get user names
	userNames, err := s.userInfoService.GetUserMapByGTIPIDs(gtipIDs)
	if err != nil {
		return nil, 0, err
	}

	// Convert to DTOs
	txDTOs := models.TransactionDTOsFromTransactions(txs, userNames)
	return txDTOs, total, nil
}
