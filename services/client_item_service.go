package services

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

type ClientItemService struct {
	db *gorm.DB
}

func NewClientItemService(db *gorm.DB) *ClientItemService {
	return &ClientItemService{db: db}
}

func (s *ClientItemService) AddClientItems(transactionID uint, items []models.ClientTransactionItem) error {
	for i := range items {
		items[i].TransactionID = transactionID
	}
	return s.db.Create(&items).Error
}

func (s *ClientItemService) GetClientItems(transactionID uint) ([]models.ClientTransactionItem, error) {
	var items []models.ClientTransactionItem
	err := s.db.Where("transaction_id = ?", transactionID).Find(&items).Error
	return items, err
}

// ✅ Get client items by GTIP user ID (client view only their own items)
func (s *ClientItemService) GetClientItemsByUser(gtipId string) ([]models.ClientTransactionItem, error) {
	var items []models.ClientTransactionItem

	err := s.db.
		Joins("JOIN transactions ON transactions.id = client_transaction_items.transaction_id").
		Where("transactions.gt_ip_id = ?", gtipId).
		Find(&items).Error

	if err != nil {
		return nil, err
	}

	return items, nil
}

// ✅ Admin can see all client items
func (s *ClientItemService) GetAllClientItems() ([]models.ClientTransactionItem, error) {
	var items []models.ClientTransactionItem
	err := s.db.Find(&items).Error
	return items, err
}
