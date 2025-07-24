// models/transaction_revision.go
package models

import "time"

// TransactionRevision represents a revision entry for a transaction item
// that can be edited by the recorder/reviewer without affecting the original transaction data

type TransactionRevision struct {
	Base
	TransactionID uint       `gorm:"index" json:"transactionId"`
	Name          string     `json:"name"`
	Quantity      float64    `json:"quantity"`
	Unit          string     `json:"unit"`
	Price         float64    `json:"price"`
	Discount      float64    `json:"discount"`
	Tax           float64    `json:"tax"`
	Total         float64    `json:"total"`
	Description   string     `json:"description"`
	ItemCode      string     `json:"itemCode"`
	RequiredBy    *time.Time `json:"requiredBy"`
}
