package models

// UpdateExpenseAccountWithValueRequest represents the request to update a purchase invoice expense account with a specific value
type UpdateExpenseAccountWithValueRequest struct {
	PurchaseInvoice   string `json:"purchase_invoice" binding:"required"`
	NewExpenseAccount string `json:"new_expense_account" binding:"required"`
}
