package services

import "finance-manager/models"

// DeleteTransactionItem deletes a specific item from a transaction
func (s *TransactionService) DeleteTransactionItem(itemID, transactionID uint) error {
	// Delete the item ensuring it belongs to the specified transaction
	return s.db.Where("id = ? AND transaction_id = ?", itemID, transactionID).Delete(&models.TransactionItem{}).Error
}
