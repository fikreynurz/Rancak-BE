package models

import (
	"time"

	"gorm.io/gorm"
)

// Base contains common fields for all models
type Base struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User represents a user in the system
type User struct {
	Base
	GTIPID      string `gorm:"unique" json:"gtipId"`
	Email       string `gorm:"unique" json:"email"`
	FullName    string `json:"fullName"`
	PhoneNumber string `json:"phoneNumber"`
	Role        string `json:"role"`
	CompanyID   uint   `json:"companyId"`
	Company     Company
	Quota       Quota
}

// Company represents a client company
type Company struct {
	Base
	Name        string `json:"name"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phoneNumber"`
	ERPNextID   string `json:"erpNextId"` // ID in ERPNext system
}

// Quota tracks the quota available to a client
type Quota struct {
	Base
	UserID    uint `gorm:"uniqueIndex" json:"userId"`
	Total     int  `json:"total"`
	Used      int  `json:"used"`
	Remaining int  `gorm:"-" json:"remaining"` // Calculated field
	Packages  []QuotaPackage
}

// QuotaPackage represents a purchased quota package
type QuotaPackage struct {
	Base
	QuotaID     uint      `json:"quotaId"`
	Quantity    int       `json:"quantity"`
	PurchasedAt time.Time `json:"purchasedAt"`
}

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusAssigned  TransactionStatus = "assigned"
	TransactionStatusRecorded  TransactionStatus = "recorded"
	TransactionStatusRejected  TransactionStatus = "rejected"
	TransactionStatusRevision  TransactionStatus = "revision"
	TransactionStatusApproved  TransactionStatus = "approved"
	TransactionStatusSubmitted TransactionStatus = "submitted"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeSales     TransactionType = "sales"
	TransactionTypePurchase  TransactionType = "purchase"
	TransactionTypeExpense   TransactionType = "expense"
	TransactionTypeJournal   TransactionType = "journal"
	TransactionTypePayment   TransactionType = "payment"
	TransactionTypeInventory TransactionType = "inventory"
	TransactionTypeBankRecon TransactionType = "bank_reconciliation"
)

// ServiceLevel represents the service level of the client
type ServiceLevel string

const (
	ServiceLevelBasic    ServiceLevel = "basic"
	ServiceLevelComplete ServiceLevel = "complete"
	ServiceLevelTax      ServiceLevel = "tax"
)

// Transaction represents a financial transaction to be recorded
type Transaction struct {
	Base
	UserID         uint              `json:"userId"`
	User           User              `json:"-"`
	Type           TransactionType   `json:"type"`
	Status         TransactionStatus `json:"status"`
	Description    string            `json:"description"`
	DocumentDate   time.Time         `json:"documentDate"`
	DocumentFiles  []DocumentFile    `json:"documentFiles"`
	RecorderID     *uint             `json:"recorderId"`
	Recorder       *User             `json:"-"`
	ReviewerID     *uint             `json:"reviewerId"`
	Reviewer       *User             `json:"-"`
	AssignedAt     *time.Time        `json:"assignedAt"`
	RecordedAt     *time.Time        `json:"recordedAt"`
	ReviewedAt     *time.Time        `json:"reviewedAt"`
	SubmittedAt    *time.Time        `json:"submittedAt"`
	ReviewNotes    string            `json:"reviewNotes"`
	ERPNextDocType string            `json:"erpNextDocType"`
	ERPNextDocName string            `json:"erpNextDocName"`
	QuotaUsed      int               `json:"quotaUsed"` // How many quota units used
}

// DocumentFile represents a file attached to a transaction
type DocumentFile struct {
	Base
	TransactionID    uint       `json:"transactionId"`
	FileName         string     `json:"fileName"`
	FileType         string     `json:"fileType"`
	FilePath         string     `json:"filePath"`
	FileSize         int64      `json:"fileSize"`
	UploadedBy       uint       `json:"uploadedBy"`
	ProcessedData    string     `json:"processedData"` // JSON string with OCR/extraction results
	ExtractedData    string     `json:"extractedData"` // JSON string with structured financial data
	ProcessedAt      *time.Time `json:"processedAt"`
	ProcessingStatus string     `json:"processingStatus"` // pending, processing, completed, failed
}

// Report represents a financial report
type Report struct {
	Base
	UserID      uint      `json:"userId"`
	User        User      `json:"-"`
	ReportType  string    `json:"reportType"`
	StartDate   time.Time `json:"startDate"`
	EndDate     time.Time `json:"endDate"`
	FilePath    string    `json:"filePath"`
	GeneratedAt time.Time `json:"generatedAt"`
}
