package gtip

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

// Client represents the GTIP payment client
type Client struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

// NewClient creates a new GTIP payment client
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTP:    &http.Client{Timeout: 15 * time.Second},
	}
}

// InvoiceItemDto represents an item in an invoice
type InvoiceItemDto struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

// OrderFeeDto represents fees or deductions
type OrderFeeDto struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// CreateInvoiceDto represents an invoice to be created
type CreateInvoiceDto struct {
	OrderId    string           `json:"orderId"`
	UserPk     int64            `json:"userPk"`
	TenantPk   int64            `json:"tenantPk"`
	Items      []InvoiceItemDto `json:"items"`
	Fees       []OrderFeeDto    `json:"fees"`
	Deductions []OrderFeeDto    `json:"deductions"`
	Amount     float64          `json:"amount"`
}

// CreateTransactionDto represents the request to create a transaction
type CreateTransactionDto struct {
	UserPk   int64              `json:"userPk"`
	TenantPk int64              `json:"tenantPk"`
	Duration int64              `json:"duration"` // in seconds, usually 12 hours (43200)
	Invoices []CreateInvoiceDto `json:"invoices"`
}

// ApiResponse represents the standard API response format
type ApiResponse[T any] struct {
	IsSuccess bool   `json:"isSuccess"`
	Message   string `json:"message"`
	Data      T      `json:"data"`
	ErrorCode string `json:"errorCode,omitempty"`
}

// CreateTransactionResponse represents the response from creating a transaction
type CreateTransactionResponse struct {
	TransactionId string `json:"transactionId"`
	PaymentUrl    string `json:"paymentUrl"`   // template: http://...:8102/?skey={skey}
	PaymentV2Url  string `json:"paymentV2Url"` // New format: http://...:8102/transaction/{transactionId}
}

// GetTransactionStatusResponse represents the detailed transaction status response from GTIP
type GetTransactionStatusResponse struct {
	TransactionId string            `json:"transactionId"`
	Amount        float64           `json:"amount"`
	ExpiredAt     time.Time         `json:"expiredAt"`
	CreatedAt     time.Time         `json:"createdAt"`
	StatusId      int               `json:"statusId"`
	Status        string            `json:"status"`
	IsPaid        bool              `json:"isPaid"`
	PaymentMethod string            `json:"paymentMethod,omitempty"`
	PaidAt        *time.Time        `json:"paidAt,omitempty"`
	PaymentUrl    string            `json:"paymentUrl"`
	PaymentV2Url  string            `json:"paymentV2Url"` // New format: http://...:8102/transaction/{transactionId}
	Invoices      []InvoiceDetails  `json:"invoices"`
	Statement     *StatementDetails `json:"statement,omitempty"`
}

// InvoiceDetails represents detailed invoice information
type InvoiceDetails struct {
	Pk                int64                `json:"pk"`
	InvoiceId         string               `json:"invoiceId"`
	UserPk            int64                `json:"userPk"`
	TenantPk          int64                `json:"tenantPk"`
	TransactionPk     int64                `json:"transactionPk"`
	OrderId           string               `json:"orderId"`
	Amount            float64              `json:"amount"`
	Status            int                  `json:"status"`
	CreatedAt         time.Time            `json:"createdAt"`
	UpdatedAt         time.Time            `json:"updatedAt"`
	DeletedAt         *time.Time           `json:"deletedAt"`
	Year              int                  `json:"year"`
	Month             int                  `json:"month"`
	Day               int                  `json:"day"`
	InvoiceItems      []InvoiceItemDetails `json:"invoiceItems"`
	InvoiceFees       []InvoiceFeeDetails  `json:"invoiceFees"`
	InvoiceDeductions []InvoiceFeeDetails  `json:"invoiceDeductions"`
}

// InvoiceItemDetails represents detailed invoice item information
type InvoiceItemDetails struct {
	Id        int64   `json:"id"`
	InvoicePk int64   `json:"invoicePk"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

// InvoiceFeeDetails represents detailed invoice fee/deduction information
type InvoiceFeeDetails struct {
	Id        int64   `json:"id"`
	InvoicePk int64   `json:"invoicePk"`
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
}

// StatementDetails represents payment statement information
type StatementDetails struct {
	Id            int64      `json:"id"`
	TransactionPk int64      `json:"transactionPk"`
	DeclaredAt    time.Time  `json:"declaredAt"`
	Amount        float64    `json:"amount"`
	PaymentMethod string     `json:"paymentMethod"`
	Deduction     float64    `json:"deduction"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	DeletedAt     *time.Time `json:"deletedAt"`
	IsDeclared    bool       `json:"isDeclared"`
}

// CreateTransaction creates a new payment transaction
func (c *Client) CreateTransaction(ctx context.Context, req CreateTransactionDto) (*CreateTransactionResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/transactions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("security-key", c.APIKey)

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out ApiResponse[CreateTransactionResponse]
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	if !out.IsSuccess {
		message := out.Message
		if message == "" {
			message = "GTIP CreateTransaction failed"
		}
		errorCode := out.ErrorCode
		if errorCode != "" {
			message += " (code: " + errorCode + ")"
		}
		return nil, errors.New(message)
	}

	return &out.Data, nil
}

// GetTransactionStatus gets transaction status by order ID from GTIP
func (c *Client) GetTransactionStatus(ctx context.Context, orderId string) (*GetTransactionStatusResponse, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/transactions/services-get-transaction/"+orderId, nil)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("security-key", c.APIKey)

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var out ApiResponse[GetTransactionStatusResponse]
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	if !out.IsSuccess {
		message := out.Message
		if message == "" {
			message = "GTIP GetTransactionStatus failed"
		}
		errorCode := out.ErrorCode
		if errorCode != "" {
			message += " (code: " + errorCode + ")"
		}
		return nil, errors.New(message)
	}

	return &out.Data, nil
}
