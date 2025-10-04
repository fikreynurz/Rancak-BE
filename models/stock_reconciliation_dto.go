package models

import "time"

// StockReconciliationRequestCreateDTO represents the request payload for creating a stock reconciliation
type StockReconciliationRequestCreateDTO struct {
	Name        string                             `json:"name" binding:"required"`
	PostingDate string                             `json:"postingDate" binding:"required"` // Format: YYYY-MM-DD
	Items       []StockReconciliationItemCreateDTO `json:"items" binding:"required"`
}

// StockReconciliationItemCreateDTO represents an item in the create request
type StockReconciliationItemCreateDTO struct {
	ItemCode string  `json:"itemCode" binding:"required"`
	NewQty   float64 `json:"newQty" binding:"required"`
}

// StockReconciliationRequestResponseDTO represents the response format for stock reconciliation requests
type StockReconciliationRequestResponseDTO struct {
	ID             uint                                 `json:"id"`
	Name           string                               `json:"name"`
	PostingDate    time.Time                            `json:"postingDate"`
	Status         StockReconciliationStatus            `json:"status"`
	CompanyID      uint                                 `json:"companyId"`
	Company        CompanyBasicDTO                      `json:"company"`
	Items          []StockReconciliationItemResponseDTO `json:"items"`
	AdminNotes     string                               `json:"adminNotes,omitempty"`
	ApprovedByName string                               `json:"approvedByName,omitempty"`
	ApprovedAt     *time.Time                           `json:"approvedAt,omitempty"`
	ERPNextDocName string                               `json:"erpNextDocName,omitempty"`
	ERPNextStatus  string                               `json:"erpNextStatus,omitempty"`
	CreatedAt      time.Time                            `json:"createdAt"`
	UpdatedAt      time.Time                            `json:"updatedAt"`
}

// StockReconciliationItemResponseDTO represents an item in the response
type StockReconciliationItemResponseDTO struct {
	ID               uint    `json:"id"`
	ItemCode         string  `json:"itemCode"`
	ItemName         string  `json:"itemName"`
	Warehouse        string  `json:"warehouse"`
	CurrentQty       float64 `json:"currentQty"`
	NewQty           float64 `json:"newQty"`
	DifferenceQty    float64 `json:"differenceQty"`
	ValuationRate    float64 `json:"valuationRate"`
	AmountDifference float64 `json:"amountDifference"`
}

// CompanyBasicDTO represents basic company information
type CompanyBasicDTO struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation,omitempty"`
}

// StockReconciliationAdminActionDTO represents admin action payload
type StockReconciliationAdminActionDTO struct {
	AdminNotes string `json:"adminNotes" binding:"required"`
}

// StockReconciliationListResponseDTO represents the response for listing requests
type StockReconciliationListResponseDTO struct {
	Data []StockReconciliationRequestResponseDTO `json:"data"`
}

// StockReconciliationSingleResponseDTO represents the response for a single request
type StockReconciliationSingleResponseDTO struct {
	Data StockReconciliationRequestResponseDTO `json:"data"`
}

// ValidationErrorResponseDTO represents validation error response
type ValidationErrorResponseDTO struct {
	Error string `json:"error"`
}

// SuccessResponseDTO represents success response
type SuccessResponseDTO struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
