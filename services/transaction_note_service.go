package services

import (
	"finance-manager/models"
	"fmt"

	"gorm.io/gorm"
)

// TransactionNoteService handles operations related to transaction notes
type TransactionNoteService struct {
	db *gorm.DB
}

// NewTransactionNoteService creates a new transaction note service
func NewTransactionNoteService(db *gorm.DB) *TransactionNoteService {
	return &TransactionNoteService{
		db: db,
	}
}

// CreateNote creates a new transaction note
func (s *TransactionNoteService) CreateNote(note *models.TransactionNote) error {
	return s.db.Create(note).Error
}

// GetNotesByTransactionID gets all notes for a transaction
func (s *TransactionNoteService) GetNotesByTransactionID(transactionID uint) ([]models.TransactionNote, error) {
	var notes []models.TransactionNote
	err := s.db.Where("transaction_id = ?", transactionID).
		Order("created_at ASC").
		Find(&notes).Error
	return notes, err
}

// CanUserAddNote checks if user can add a note to a transaction
// Users can add notes if transaction status is 'recorded', 'submitted' or 'approved'
func (s *TransactionNoteService) CanUserAddNote(transactionID uint, userGTIPID string) (bool, error) {
	var transaction models.Transaction
	if err := s.db.First(&transaction, transactionID).Error; err != nil {
		return false, fmt.Errorf("transaction not found: %w", err)
	}

	// Allow feedback on recorded, submitted, or approved transactions
	allowedStatuses := []models.TransactionStatus{
		models.TransactionStatusRecorded, // BARU: Tambahkan status recorded
		models.TransactionStatusSubmitted,
		models.TransactionStatusApproved,
	}

	for _, status := range allowedStatuses {
		if transaction.Status == status {
			// Check if user is the owner of the transaction
			return transaction.GTIPID == userGTIPID, nil
		}
	}

	return false, nil
}

// GetLatestNoteByUser gets the latest note from a specific user for a transaction
func (s *TransactionNoteService) GetLatestNoteByUser(transactionID uint, userGTIPID string) (*models.TransactionNote, error) {
	var note models.TransactionNote
	err := s.db.Where("transaction_id = ? AND user_gt_ip_id = ?", transactionID, userGTIPID).
		Order("created_at DESC").
		First(&note).Error
	if err != nil {
		return nil, err
	}
	return &note, nil
}

// CreateNoteWithUserInfo creates a new transaction note and automatically fills user name
func (s *TransactionNoteService) CreateNoteWithUserInfo(note *models.TransactionNote) error {
	// Get user name from GTIP ID
	var user models.User
	if err := s.db.Where("gt_ip_id = ?", note.UserGTIPID).First(&user).Error; err != nil {
		return fmt.Errorf("failed to get user info: %w", err)
	}

	// Set user name
	note.UserName = user.FullName

	// Create the note
	return s.db.Create(note).Error
}
