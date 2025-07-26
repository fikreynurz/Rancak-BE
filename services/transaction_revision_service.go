// services/transaction_revision_service.go
package services

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

type TransactionRevisionService struct {
	db *gorm.DB
}

func NewTransactionRevisionService(db *gorm.DB) *TransactionRevisionService {
	return &TransactionRevisionService{db: db}
}

// CopyItemsFromTransaction copies all original transaction_items into transaction_revisions
func (s *TransactionRevisionService) CopyItemsFromTransaction(transactionID uint) error {
	var items []models.TransactionItem
	if err := s.db.Where("transaction_id = ?", transactionID).Find(&items).Error; err != nil {
		return err
	}

	var revisions []models.TransactionRevision
	for _, item := range items {
		revision := models.TransactionRevision{
			TransactionID: transactionID,
			Name:          item.Name,
			Quantity:      item.Quantity,
			Unit:          item.Unit,
			Price:         item.Price,
			Discount:      item.Discount,
			Tax:           item.Tax,
			Total:         item.Total,
			Description:   item.Description,
			ItemCode:      item.ItemCode,
			RequiredBy:    item.RequiredBy,
		}
		revisions = append(revisions, revision)
	}

	if len(revisions) > 0 {
		if err := s.db.Create(&revisions).Error; err != nil {
			return err
		}
	}

	return nil
}

// GetRevisionsByTransactionID fetches all revision items for a transaction
func (s *TransactionRevisionService) GetRevisionsByTransactionID(transactionID uint) ([]models.TransactionRevision, error) {
	var revisions []models.TransactionRevision
	err := s.db.Where("transaction_id = ?", transactionID).Find(&revisions).Error
	return revisions, err
}

// SaveOrUpdateRevisions replaces all existing revision items with new ones
func (s *TransactionRevisionService) SaveOrUpdateRevisions(transactionID uint, items []models.TransactionRevision) error {
	// delete existing
	if err := s.db.Where("transaction_id = ?", transactionID).Delete(&models.TransactionRevision{}).Error; err != nil {
		return err
	}
	// insert new
	for i := range items {
		items[i].TransactionID = transactionID
	}
	return s.db.Create(&items).Error
}
