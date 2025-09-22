package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// BOM represents a Bill of Materials (recipe for manufacturing)
type BOM struct {
	ID               uint    `json:"id" gorm:"primaryKey"`
	BOMRef           string  `json:"bomRef" gorm:"uniqueIndex;not null;size:100"`     // BOM-ITEM-ABC-001
	FinishedGoodItem string  `json:"finishedGoodItem" gorm:"not null;size:100;index"` // Item code
	FinishedGoodName string  `json:"finishedGoodName" gorm:"size:255"`                // Item name
	CompanyID        uint    `json:"companyId" gorm:"not null;index"`                 // Company reference
	Quantity         float64 `json:"quantity" gorm:"default:1"`                       // Base quantity to produce
	Description      string  `json:"description" gorm:"type:text"`                    // BOM description
	IsActive         bool    `json:"isActive" gorm:"default:true;index"`              // Is this BOM active
	IsDefault        bool    `json:"isDefault" gorm:"default:true"`                   // Is this the default BOM for item
	TotalCost        float64 `json:"totalCost" gorm:"default:0"`                      // Total cost of raw materials
	CostPerUnit      float64 `json:"costPerUnit" gorm:"default:0"`                    // Cost per unit to produce

	// ERPNext sync fields
	ERPNextBOMName string     `json:"erpnextBomName" gorm:"size:100"`     // BOM name in ERPNext
	ERPNextSynced  bool       `json:"erpnextSynced" gorm:"default:false"` // Is synced with ERPNext
	ERPNextSyncAt  *time.Time `json:"erpnextSyncAt"`                      // Last sync timestamp

	// Relationships
	Company  Company   `json:"company" gorm:"foreignKey:CompanyID"`
	BOMItems []BOMItem `json:"bomItems" gorm:"foreignKey:BOMID;constraint:OnDelete:CASCADE"`

	// Audit fields
	CreatedBy     uint      `json:"createdBy" gorm:"index"`
	CreatedByUser User      `json:"createdByUser" gorm:"foreignKey:CreatedBy"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// BOMItem represents raw materials needed for BOM
type BOMItem struct {
	ID              uint    `json:"id" gorm:"primaryKey"`
	BOMID           uint    `json:"bomId" gorm:"not null;index"`                    // Parent BOM
	RawMaterialItem string  `json:"rawMaterialItem" gorm:"not null;size:100;index"` // Raw material item code
	RawMaterialName string  `json:"rawMaterialName" gorm:"size:255"`                // Raw material name
	QtyPerUnit      float64 `json:"qtyPerUnit" gorm:"not null"`                     // Quantity needed per unit
	UOM             string  `json:"uom" gorm:"not null;size:50"`                    // Unit of measure
	Rate            float64 `json:"rate" gorm:"default:0"`                          // Cost per unit
	TotalCost       float64 `json:"totalCost" gorm:"default:0"`                     // qty_per_unit * rate

	// Source transaction reference (traceability)
	SourceTransactionID     *uint `json:"sourceTransactionId" gorm:"index"`     // Where this item came from
	SourceTransactionItemID *uint `json:"sourceTransactionItemId" gorm:"index"` // Specific transaction item

	// Relationships
	BOM                   BOM              `json:"bom" gorm:"foreignKey:BOMID"`
	SourceTransaction     *Transaction     `json:"sourceTransaction" gorm:"foreignKey:SourceTransactionID"`
	SourceTransactionItem *TransactionItem `json:"sourceTransactionItem" gorm:"foreignKey:SourceTransactionItemID"`

	CreatedAt time.Time `json:"createdAt"`
}

// BOMRevision tracks changes to BOM
type BOMRevision struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	BOMID             uint      `json:"bomId" gorm:"not null;index"`
	RevisionNumber    int       `json:"revisionNumber" gorm:"not null"`
	ChangeDescription string    `json:"changeDescription" gorm:"type:text"`
	PreviousTotalCost float64   `json:"previousTotalCost"`
	NewTotalCost      float64   `json:"newTotalCost"`
	ChangedBy         uint      `json:"changedBy" gorm:"index"`
	ChangedByUser     User      `json:"changedByUser" gorm:"foreignKey:ChangedBy"`
	ChangedAt         time.Time `json:"changedAt" gorm:"index"`

	// Relationships
	BOM BOM `json:"bom" gorm:"foreignKey:BOMID"`
}

// TableName overrides the table name for BOM
func (BOM) TableName() string {
	return "boms"
}

// TableName overrides the table name for BOMItem
func (BOMItem) TableName() string {
	return "bom_items"
}

// TableName overrides the table name for BOMRevision
func (BOMRevision) TableName() string {
	return "bom_revisions"
}

// BeforeCreate hooks to set default values
func (b *BOM) BeforeCreate(tx *gorm.DB) error {
	if b.CreatedAt.IsZero() {
		b.CreatedAt = time.Now()
	}
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate hooks to update timestamp
func (b *BOM) BeforeUpdate(tx *gorm.DB) error {
	b.UpdatedAt = time.Now()
	return nil
}

// CalculateTotalCost calculates and updates the total cost of BOM
func (b *BOM) CalculateTotalCost() {
	var total float64
	for _, item := range b.BOMItems {
		total += item.QtyPerUnit * item.Rate
	}
	b.TotalCost = total
	if b.Quantity > 0 {
		b.CostPerUnit = total / b.Quantity
	}
}

// GenerateBOMRef generates BOM reference based on finished good item
func (b *BOM) GenerateBOMRef(company *Company) {
	if b.BOMRef == "" && company != nil {
		// BOM-ITEM-ABC-001 format
		b.BOMRef = fmt.Sprintf("BOM-%s-001", b.FinishedGoodItem)
	}
}

// IsValidForManufacturing checks if BOM is ready for manufacturing
func (b *BOM) IsValidForManufacturing() bool {
	return b.IsActive &&
		len(b.BOMItems) > 0 &&
		b.ERPNextSynced &&
		b.FinishedGoodItem != ""
}
