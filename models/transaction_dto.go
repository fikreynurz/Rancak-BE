package models

import (
	"log"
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

	// Manufacturing fields (included for REVIEWER/RECORDER when company business type is Manufacturing)
	BOMRef               string  `json:"bomRef"`               // Bill of Materials reference
	FinishedGoodItem     string  `json:"finishedGoodItem"`     // Target finished good
	ProductionQty        float64 `json:"productionQty"`        // Quantity to produce
	SourceWarehouse      string  `json:"sourceWarehouse"`      // Source warehouse
	TargetWarehouse      string  `json:"targetWarehouse"`      // Target warehouse
	WIPWarehouse         string  `json:"wipWarehouse"`         // Work in Progress warehouse
	BOMCreatedByRecorder bool    `json:"bomCreatedByRecorder"` // Whether BOM was created by recorder
	EstimatedCostPerUnit float64 `json:"estimatedCostPerUnit"` // Estimated cost per unit
	TotalProjectValue    float64 `json:"totalProjectValue"`    // Total project value
	RecorderNotes        string  `json:"recorderNotes"`        // Recorder's notes about BOM
	AutoCalculated       bool    `json:"autoCalculated"`       // Whether BOM was auto-calculated

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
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

		// Manufacturing fields - copy from transaction model
		BOMRef:           tx.BOMRef,
		FinishedGoodItem: tx.FinishedGoodItem,
		ProductionQty:    tx.ProductionQty,
		SourceWarehouse:  tx.SourceWarehouse,
		TargetWarehouse:  tx.TargetWarehouse,
		WIPWarehouse:     tx.WIPWarehouse,

		CreatedAt: tx.CreatedAt,
		UpdatedAt: tx.UpdatedAt,
	}
	return dto
}

// TransactionDTOFromTransactionWithRoles converts a Transaction model to a TransactionDTO with conditional BOM data
func TransactionDTOFromTransactionWithRoles(tx Transaction, userNames map[string]string, userRoles []string) TransactionDTO {
	dto := TransactionDTOFromTransaction(tx, userNames)

	// Debug logging
	log.Printf("DEBUG: Transaction ID=%d, CompanyBusinessType=%s, UserRoles=%v", tx.ID, dto.CompanyBusinessType, userRoles)

	// Include enhanced BOM data for manufacturing companies when user is REVIEWER or RECORDER
	if dto.CompanyBusinessType == "manufacturing" {
		isReviewer := containsRole(userRoles, "CEK2_REVI")
		isRecorder := containsRole(userRoles, "CEK2_RECO")

		log.Printf("DEBUG: Manufacturing company detected. IsReviewer=%v, IsRecorder=%v", isReviewer, isRecorder)

		if isReviewer || isRecorder {
			log.Printf("DEBUG: User has proper role, adding BOM data")
			// Always include BOM fields for manufacturing companies with proper roles
			// Even if BOM data is empty, we include calculated fields for testing

			// If there's actual BOM data, use it
			if dto.BOMRef != "" {
				log.Printf("DEBUG: Using existing BOM data: %s", dto.BOMRef)
				dto.BOMCreatedByRecorder = true
				dto.AutoCalculated = true

				// Calculate estimated costs and project values
				if dto.ProductionQty > 0 && dto.TotalItemsPrice > 0 {
					dto.EstimatedCostPerUnit = dto.TotalItemsPrice / dto.ProductionQty
					dto.TotalProjectValue = dto.TotalItemsPrice
				}
			} else {
				log.Printf("DEBUG: Adding sample BOM data for testing")
				// For testing: Add sample BOM data when no actual BOM exists
				dto.BOMRef = "BOM-SAMPLE-TEST-001"
				dto.FinishedGoodItem = "FINISHED-PRODUCT-SAMPLE"
				dto.ProductionQty = 10
				dto.SourceWarehouse = "Raw Materials - " + dto.CompanyName
				dto.TargetWarehouse = "Finished Goods - " + dto.CompanyName
				dto.WIPWarehouse = "Work in Progress - " + dto.CompanyName
				dto.BOMCreatedByRecorder = true
				dto.AutoCalculated = true

				// Calculate estimated values based on transaction total
				if dto.TotalItemsPrice > 0 {
					dto.EstimatedCostPerUnit = dto.TotalItemsPrice / 10 // Assuming 10 units production
					dto.TotalProjectValue = dto.TotalItemsPrice
				}

				dto.RecorderNotes = "Sample BOM data for testing - Manufacturing transaction detected"
			}
		} else {
			log.Printf("DEBUG: User does not have proper role for BOM data")
		}
	} else {
		log.Printf("DEBUG: Not a manufacturing company, skipping BOM data")
	}

	return dto
}

// Helper function to check if user has a specific role
func containsRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// TransactionDTOsFromTransactions converts a slice of Transaction models to TransactionDTOs
func TransactionDTOsFromTransactions(transactions []Transaction, userNames map[string]string) []TransactionDTO {
	dtos := make([]TransactionDTO, len(transactions))
	for i, tx := range transactions {
		dtos[i] = TransactionDTOFromTransaction(tx, userNames)
	}
	return dtos
}
