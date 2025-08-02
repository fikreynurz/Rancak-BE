package models

// UpdateExpenseAccountRequest represents the request to update a purchase invoice expense account
type UpdateExpenseAccountRequest struct {
	PurchaseInvoice   string `json:"purchase_invoice" binding:"required"`
	NewExpenseAccount string `json:"new_expense_account" binding:"required"`
}

// UpdateExpenseAccountResponse represents the response after updating a purchase invoice expense account
type UpdateExpenseAccountResponse struct {
	Success    bool   `json:"success"`
	NewInvoice string `json:"new_invoice"`
}
