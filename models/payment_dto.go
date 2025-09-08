package models

// CreatePaymentTransactionRequest represents the request to create a payment transaction
type CreatePaymentTransactionRequest struct {
	UserPk   int64                         `json:"userPk" binding:"required"`   // User making the payment
	TenantPk int64                         `json:"tenantPk" binding:"required"` // Tenant context
	Duration int64                         `json:"duration,omitempty"`          // Duration in seconds, defaults to 43200 (12 hours)
	Invoices []CreatePaymentInvoiceRequest `json:"invoices" binding:"required,min=1"`
}

// CreatePaymentInvoiceRequest represents an invoice in the payment request
type CreatePaymentInvoiceRequest struct {
	OrderId    string                      `json:"orderId,omitempty"` // Optional: will be auto-generated if not provided
	UserPk     int64                       `json:"userPk" binding:"required"`
	TenantPk   int64                       `json:"tenantPk" binding:"required"`
	Items      []PaymentTransactionItemDto `json:"items" binding:"required,min=1"`
	Fees       []PaymentTransactionFeeDto  `json:"fees,omitempty"`
	Deductions []PaymentTransactionFeeDto  `json:"deductions,omitempty"`
	Amount     float64                     `json:"amount" binding:"required,gt=0"`
}

// PaymentTransactionItemDto represents an item DTO
type PaymentTransactionItemDto struct {
	Name     string  `json:"name" binding:"required"`
	Quantity int     `json:"quantity" binding:"required,gt=0"`
	Price    float64 `json:"price" binding:"required,gt=0"`
}

// PaymentTransactionFeeDto represents a fee or deduction DTO
type PaymentTransactionFeeDto struct {
	Name  string  `json:"name" binding:"required"`
	Value float64 `json:"value" binding:"required,gt=0"`
}

// CreatePaymentTransactionResponse represents the response after creating a payment transaction
type CreatePaymentTransactionResponse struct {
	TransactionId string  `json:"transactionId"`
	OrderId       string  `json:"orderId"`    // Generated unique OrderID
	PaymentUrl    string  `json:"paymentUrl"` // Payment URL using transaction ID
	ExpiresAt     string  `json:"expiresAt"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
}

// GetPaymentTransactionResponse represents payment transaction details
type GetPaymentTransactionResponse struct {
	TransactionId string                     `json:"transactionId"`
	OrderId       string                     `json:"orderId"`
	Amount        float64                    `json:"amount"`
	Status        string                     `json:"status"`
	PaymentUrl    string                     `json:"paymentUrl,omitempty"`
	ExpiresAt     string                     `json:"expiresAt"`
	CreatedAt     string                     `json:"createdAt"`
	PaidAt        *string                    `json:"paidAt,omitempty"`
	Items         []PaymentTransactionItem   `json:"items"`
	Fees          []PaymentTransactionFeeDto `json:"fees"`
	Deductions    []PaymentTransactionFeeDto `json:"deductions"`
}

// PaymentTransactionListResponse represents paginated payment transactions
type PaymentTransactionListResponse struct {
	Transactions []GetPaymentTransactionResponse `json:"transactions"`
	Pagination   Pagination                      `json:"pagination"`
}

// UpdatePaymentStatusRequest represents request to update payment status (for webhook/callback)
type UpdatePaymentStatusRequest struct {
	TransactionId string `json:"transactionId" binding:"required"`
	OrderId       string `json:"orderId"` // Order ID for quota allocation
	Status        string `json:"status" binding:"required"`
	PaidAt        string `json:"paidAt,omitempty"`
	ErrorMessage  string `json:"errorMessage,omitempty"`
}
