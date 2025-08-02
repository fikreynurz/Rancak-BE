package services

import (
	"finance-manager/models"
)

// GetClientEmail makes the previously private getClientEmail method accessible to InvoiceHandler
func (s *TransactionService) GetClientEmail(gtipID string) string {
	userEmails, err := s.userInfoService.GetUserEmailsMap([]string{gtipID})
	if err == nil {
		if email, ok := userEmails[gtipID]; ok && email != "" {
			return email
		}
	}
	return "Unknown Client"
}

// UpdateTransaction updates a transaction in the database
func (s *TransactionService) UpdateTransaction(transaction *models.Transaction) error {
	return s.db.Save(transaction).Error
}

// AddItems adds or replaces items for a transaction
// This is an alias for SaveTransactionItems to maintain API compatibility
func (s *TransactionService) AddItems(transactionID uint, items []models.TransactionItem) error {
	return s.SaveTransactionItems(transactionID, items)
}
