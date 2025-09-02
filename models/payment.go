package models

import (
	"time"
)

// PaymentStatus represents the status of a payment transaction
type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusExpired  PaymentStatus = "expired"
	PaymentStatusCanceled PaymentStatus = "canceled"
)

// PaymentTransaction represents a payment transaction record
type PaymentTransaction struct {
	Base
	TransactionId string        `gorm:"not null;index:uq_tenant_txn,unique" json:"transactionId"`
	OrderId       string        `gorm:"not null;index:uq_tenant_order,unique" json:"orderId"`
	UserPk        int64         `gorm:"not null;index" json:"userPk"`
	TenantPk      int64         `gorm:"not null;index:uq_tenant_txn,unique;index:uq_tenant_order,unique;index" json:"tenantPk"`
	Amount        float64       `gorm:"not null" json:"amount"`
	Status        PaymentStatus `gorm:"default:'pending'" json:"status"`
	PaymentUrl    string        `gorm:"type:text" json:"paymentUrl"` // Template URL
	Skey          string        `gorm:"type:text" json:"skey"`       // Actual skey for payment URL (supports long JWT tokens)
	ExpiresAt     time.Time     `json:"expiresAt"`
	PaidAt        *time.Time    `json:"paidAt,omitempty"`
	FailedAt      *time.Time    `json:"failedAt,omitempty"`
	ErrorMessage  string        `gorm:"type:text" json:"errorMessage,omitempty"`
	 IsQuotaAwarded  bool          `gorm:"default:false" json:"isQuotaAwarded"`
	// Relations
	Items      []PaymentTransactionItem `gorm:"foreignKey:PaymentTransactionID" json:"items,omitempty"`
	Fees       []PaymentTransactionFee  `gorm:"foreignKey:PaymentTransactionID;constraint:OnDelete:CASCADE" json:"fees,omitempty"`
	Deductions []PaymentTransactionFee  `gorm:"foreignKey:PaymentTransactionID;constraint:OnDelete:CASCADE" json:"deductions,omitempty"`
}

// PaymentTransactionItem represents items in a payment transaction
type PaymentTransactionItem struct {
	Base
	PaymentTransactionID uint    `gorm:"not null;index" json:"paymentTransactionId"`
	Name                 string  `gorm:"not null" json:"name"`
	Quantity             int     `gorm:"not null" json:"quantity"`
	Price                float64 `gorm:"not null" json:"price"`
}

// PaymentTransactionFee represents fees or deductions in a payment transaction
type PaymentTransactionFee struct {
	Base
	PaymentTransactionID uint    `gorm:"not null;index" json:"paymentTransactionId"`
	Name                 string  `gorm:"not null" json:"name"`
	Value                float64 `gorm:"not null" json:"value"`
	Type                 string  `gorm:"not null" json:"type"` // "fee" or "deduction"
}

// PaymentCredit represents a credit awarded to a user after a successful payment.
// This is used to ensure idempotency for quota awards.
type PaymentCredit struct {
	ID            uint `gorm:"primaryKey"`
	TransactionId string `gorm:"uniqueIndex"`
	UserPk        int64
	Units         int
	CreatedAt     time.Time
}