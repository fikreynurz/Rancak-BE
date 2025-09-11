package models

import (
	"time"
)

// TransactionDTO adalah Data Transfer Object untuk transaksi yang menyertakan nama lengkap pengguna
type TransactionDTO struct {
	ID                  uint                    `json:"id"`
	GTIPID              string                  `json:"gtipId"`
	UserFullName        string                  `json:"userFullName"` // Nama lengkap pemilik transaksi
	CompanyID           *uint                   `json:"companyId"`
	CompanyName         string                  `json:"companyName"` // Nama company
	CompanyAbbr         string                  `json:"companyAbbr,omitempty"`
	CompanyBusinessType string                  `json:"companyBusinessType"` // Business type company
	Type                TransactionType         `json:"type"`
	Status              TransactionStatus       `json:"status"`
	Description         string                  `json:"description"`
	DocumentDate        time.Time               `json:"documentDate"`
	DocumentFiles       []DocumentFileDTO       `json:"documentFiles"`
	Items               []TransactionItem       `json:"items"`
	ClientItems         []ClientTransactionItem `gorm:"foreignKey:TransactionID" json:"clientItems"` // Client items for the transaction
	TotalItemsPrice     float64                 `json:"totalItemsPrice"`                             // Total price of all items
	RecorderGTIPID      string                  `json:"recorderGtipId"`
	RecorderID          *uint                   `json:"recorderId"`
	RecorderFullName    string                  `json:"recorderFullName"` // Nama lengkap recorder
	ReviewerGTIPID      string                  `json:"reviewerGtipId"`
	ReviewerID          *uint                   `json:"reviewerId"`
	ReviewerFullName    string                  `json:"reviewerFullName"` // Nama lengkap reviewer
	AssignedAt          *time.Time              `json:"assignedAt"`
	RecordedAt          *time.Time              `json:"recordedAt"`
	ReviewedAt          *time.Time              `json:"reviewedAt"`
	SubmittedAt         *time.Time              `json:"submittedAt"`
	ReviewNotes         string                  `json:"reviewNotes"`
	ClarificationNotes  string                  `json:"clarificationNotes"`
	TransactionNotes    []TransactionNote       `json:"transactionNotes,omitempty"` // Notes from transaction_notes table
	ERPNextDocType      string                  `json:"erpNextDocType"`
	ERPNextDocName      string                  `json:"erpNextDocName"`
	QuotaUsed           int                     `json:"quotaUsed"`
	CreatedAt           time.Time               `json:"createdAt"`
	UpdatedAt           time.Time               `json:"updatedAt"`
}

// TransactionDTOFromTransaction converts a Transaction model to a TransactionDTO
func TransactionDTOFromTransaction(tx Transaction, userNames map[string]string) TransactionDTO {
	// Convert DocumentFiles to DocumentFileDTOs
	documentFileDTOs := DocumentFileDTOsFromDocumentFiles(tx.DocumentFiles, userNames)

	// Calculate total price of all items
	var totalItemsPrice float64 = 0
	for _, item := range tx.Items {
		totalItemsPrice += item.Total
	}

	// Get company information safely
	var companyName, companyBusinessType string
	if tx.CompanyID != nil && tx.Company.ID != 0 {
		companyName = tx.Company.Name
		companyBusinessType = tx.Company.BusinessType
	}

	dto := TransactionDTO{
		ID:                  tx.ID,
		GTIPID:              tx.GTIPID,
		UserFullName:        userNames[tx.GTIPID],
		CompanyID:           tx.CompanyID,
		CompanyName:         companyName,
		CompanyBusinessType: companyBusinessType,
		Type:                tx.Type,
		Status:              tx.Status,
		Description:         tx.Description,
		DocumentDate:        tx.DocumentDate,
		DocumentFiles:       documentFileDTOs,
		Items:               tx.Items,
		ClientItems:         tx.ClientItems,
		TotalItemsPrice:     totalItemsPrice,
		RecorderGTIPID:      tx.RecorderGTIPID,
		RecorderID:          tx.RecorderID,
		RecorderFullName:    userNames[tx.RecorderGTIPID],
		ReviewerGTIPID:      tx.ReviewerGTIPID,
		ReviewerID:          tx.ReviewerID,
		ReviewerFullName:    userNames[tx.ReviewerGTIPID],
		AssignedAt:          tx.AssignedAt,
		RecordedAt:          tx.RecordedAt,
		ReviewedAt:          tx.ReviewedAt,
		SubmittedAt:         tx.SubmittedAt,
		ReviewNotes:         tx.ReviewNotes,
		ClarificationNotes:  tx.ClarificationNotes,
		TransactionNotes:    tx.Notes, // Copy notes from transaction
		ERPNextDocType:      tx.ERPNextDocType,
		ERPNextDocName:      tx.ERPNextDocName,
		QuotaUsed:           tx.QuotaUsed,
		CreatedAt:           tx.CreatedAt,
		UpdatedAt:           tx.UpdatedAt,
	}
	return dto
}

// TransactionDTOsFromTransactions converts a slice of Transaction models to TransactionDTOs
func TransactionDTOsFromTransactions(transactions []Transaction, userNames map[string]string) []TransactionDTO {
	dtos := make([]TransactionDTO, len(transactions))
	for i, tx := range transactions {
		dtos[i] = TransactionDTOFromTransaction(tx, userNames)
	}
	return dtos
}
