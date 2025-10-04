package models

import (
	"strings"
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
	GTIPID      string    `gorm:"column:gt_ip_id;unique;index" json:"gtipId"`
	Email       string    `gorm:"unique" json:"email"`
	FullName    string    `gorm:"column:full_name" json:"fullName"`
	PhoneNumber string    `gorm:"column:phone_number" json:"phoneNumber"`
	Role        string    `json:"role"`
	TenantName  string    `gorm:"column:tenant_name" json:"tenantName"` // Tenant name from GTIP
	TenantID    string    `gorm:"column:tenant_id" json:"tenantId"`     // Tenant ID from GTIP
	Quota       Quota     `gorm:"foreignKey:UserID" json:"quota,omitempty"`
	Companies   []Company `gorm:"foreignKey:UserID" json:"companies,omitempty"` // User's companies
}

// Company represents a client company
type Company struct {
	Base
	GTIPID                        string     `gorm:"column:gt_ip_id;index" json:"gtipId"` // Owner GTIP ID with index
	UserID                        uint       `gorm:"column:user_id" json:"userId"`        // Kept for backwards compatibility
	Name                          string     `gorm:"unique" json:"name"`                  // Company name, same as ERPNextID
	Address                       string     `json:"address"`
	PhoneNumber                   string     `json:"phoneNumber"`
	ERPNextID                     string     `gorm:"unique" json:"erpNextId"`                                                     // ID in ERPNext system, same as Name
	ERPNextSynced                 bool       `gorm:"default:false" json:"erpNextSynced"`                                          // Status sinkronisasi dengan ERPNext
	ERPNextSyncError              string     `gorm:"type:text" json:"erpNextSyncError"`                                           // Pesan error jika sinkronisasi gagal
	ERPNextSyncAttempts           int        `gorm:"default:0" json:"erpNextSyncAttempts"`                                        // Jumlah percobaan sinkronisasi
	MaintainStock                 bool       `gorm:"column:maintain_stock;default:false;not null" json:"maintainStock"`           // Stock tracking setting (immutable)
	BusinessType                  string     `gorm:"column:business_type;default:'service'" json:"businessType"`                  // service, trading, manufacturing, mixed
	EnableManufacturing           bool       `gorm:"column:enable_manufacturing;default:false" json:"enableManufacturing"`        // Manufacturing capability
	DefaultWarehouse              string     `gorm:"column:default_warehouse" json:"defaultWarehouse"`                            // Default warehouse for stock
	DefaultManufacturingWarehouse string     `gorm:"column:default_manufacturing_warehouse" json:"defaultManufacturingWarehouse"` // WIP warehouse for manufacturing
	Abbreviation                  string     `gorm:"column:abbreviation" json:"abbreviation"`                                     // Cached company abbreviation from ERPNext
	AbbreviationCachedAt          *time.Time `gorm:"column:abbreviation_cached_at" json:"abbreviationCachedAt"`                   // When abbreviation was last cached
	User                          User       `gorm:"foreignKey:UserID" json:"user,omitempty"`                                     // Company owner
}

// Quota tracks the quota available to a client
type Quota struct {
	Base
	GTIPID    string         `gorm:"column:gt_ip_id;index" json:"gtipId"` // ID from GTIP with index for faster lookups
	UserID    uint           `gorm:"column:user_id" json:"userId"`        // Kept for backwards compatibility
	Total     int            `json:"total"`
	Used      int            `json:"used"`
	Limit     int            `json:"limit"` // Maximum quota allowed for this user
	Remaining int            `gorm:"-" json:"remaining"`
	Packages  []QuotaPackage `gorm:"foreignKey:QuotaID" json:"packages,omitempty"`
}

// QuotaPackageTemplate represents available quota packages for purchase
type QuotaPackageTemplate struct {
	Base
	Name           string  `gorm:"unique;not null" json:"name"`         // e.g., "Paket Basic"
	Description    string  `json:"description"`                         // Package description
	BasePrice      float64 `gorm:"not null" json:"basePrice"`           // Original price
	Discount       float64 `gorm:"default:0" json:"discount"`           // Discount amount
	FinalPrice     float64 `gorm:"not null" json:"finalPrice"`          // Final price after discount
	Quantity       int     `gorm:"not null" json:"quantity"`            // Quota amount
	IsActive       bool    `gorm:"default:true" json:"isActive"`        // Whether package is available for purchase
	IsCustomizable bool    `gorm:"default:false" json:"isCustomizable"` // Whether client can choose custom quantity
	MinQuantity    int     `gorm:"default:1" json:"minQuantity"`        // Minimum quantity for customizable packages
	MaxQuantity    int     `gorm:"default:10000" json:"maxQuantity"`    // Maximum quantity for customizable packages
	SortOrder      int     `gorm:"default:0" json:"sortOrder"`          // Display order
}

// QuotaPackage represents a purchased quota package
type QuotaPackage struct {
	Base
	QuotaID           uint                 `gorm:"column:quota_id" json:"quotaId"`
	PackageTemplateID uint                 `gorm:"column:package_template_id" json:"packageTemplateId"`
	PackageTemplate   QuotaPackageTemplate `gorm:"foreignKey:PackageTemplateID" json:"packageTemplate,omitempty"`
	PackageName       string               `gorm:"column:package_name" json:"packageName"` // Snapshot of package name at purchase
	BasePrice         float64              `gorm:"column:base_price" json:"basePrice"`     // Snapshot of original price at purchase
	Discount          float64              `gorm:"column:discount" json:"discount"`        // Snapshot of discount at purchase
	FinalPrice        float64              `gorm:"column:final_price" json:"finalPrice"`   // Snapshot of final price at purchase
	Quantity          int                  `json:"quantity"`                               // Snapshot of quota amount at purchase
	PurchasedAt       time.Time            `gorm:"column:purchased_at" json:"purchasedAt"`
	PaymentStatus     string               `gorm:"column:payment_status;default:'pending'" json:"paymentStatus"` // pending, paid, failed
	PaymentReference  string               `gorm:"column:payment_reference" json:"paymentReference"`             // Payment gateway reference
	QuotaApplied      bool                 `gorm:"column:quota_applied;default:false" json:"quotaApplied"`       // Whether quota has been added to user's account
}

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending             TransactionStatus = "pending"
	TransactionStatusAssigned            TransactionStatus = "assigned"
	TransactionStatusRecorded            TransactionStatus = "recorded"
	TransactionStatusClarificationNeeded TransactionStatus = "clarification_needed"
	TransactionStatusRejected            TransactionStatus = "rejected"
	TransactionStatusRevision            TransactionStatus = "revision"
	TransactionStatusApproved            TransactionStatus = "approved"
	TransactionStatusSubmitted           TransactionStatus = "submitted"
	TransactionStatusNeedCorrection      TransactionStatus = "need_correction"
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
	// Stock and Manufacturing transaction types
	TransactionTypePurchaseReceipt   TransactionType = "purchase_receipt"
	TransactionTypeDeliveryNote      TransactionType = "delivery_note"
	TransactionTypeStockEntry        TransactionType = "stock_entry"
	TransactionTypeStockAdjustment   TransactionType = "stock_adjustment"
	TransactionTypeManufacturing     TransactionType = "manufacturing"
	TransactionTypeMaterialRequest   TransactionType = "material_request"
	TransactionTypeMaterialIssue     TransactionType = "material_issue"
	TransactionTypeMaterialReceipt   TransactionType = "material_receipt"
	TransactionTypeJobWork           TransactionType = "job_work"
	TransactionTypeQualityInspection TransactionType = "quality_inspection"
)

// NoteType represents the type of note
type NoteType string

const (
	NoteTypeFeedback      NoteType = "feedback"
	NoteTypeClarification NoteType = "clarification"
	NoteTypeCorrection    NoteType = "correction"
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
	GTIPID             string                  `gorm:"column:gt_ip_id;index" json:"gtipId"` // GTIP ID with index for faster lookups
	UserID             uint                    `gorm:"column:user_id" json:"userId"`        // Kept for backwards compatibility
	CompanyID          *uint                   `gorm:"column:company_id" json:"companyId"`  // Company association (nullable during migration)
	Company            Company                 `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Type               TransactionType         `json:"type"`
	Status             TransactionStatus       `json:"status"`
	Description        string                  `json:"description"`
	DocumentDate       time.Time               `gorm:"column:document_date" json:"documentDate"`
	DocumentFiles      []DocumentFile          `gorm:"foreignKey:TransactionID" json:"documentFiles"`
	Items              []TransactionItem       `gorm:"foreignKey:TransactionID" json:"items"` // Item-item dalam transaksi
	ClientItems        []ClientTransactionItem `gorm:"foreignKey:TransactionID" json:"clientItems"`
	Notes              []TransactionNote       `gorm:"foreignKey:TransactionID" json:"notes,omitempty"` // Transaction notes/feedback
	RecorderGTIPID     string                  `gorm:"column:recorder_gt_ip_id" json:"recorderGtipId"`  // Use GTIP ID for recorder
	RecorderID         *uint                   `gorm:"column:recorder_id" json:"recorderId"`            // Kept for backwards compatibility
	ReviewerGTIPID     string                  `gorm:"column:reviewer_gt_ip_id" json:"reviewerGtipId"`  // Use GTIP ID for reviewer
	ReviewerID         *uint                   `gorm:"column:reviewer_id" json:"reviewerId"`            // Kept for backwards compatibility
	AssignedAt         *time.Time              `gorm:"column:assigned_at" json:"assignedAt"`
	RecordedAt         *time.Time              `gorm:"column:recorded_at" json:"recordedAt"`
	ReviewedAt         *time.Time              `gorm:"column:reviewed_at" json:"reviewedAt"`
	SubmittedAt        *time.Time              `gorm:"column:submitted_at" json:"submittedAt"`
	ReviewNotes        string                  `gorm:"column:review_notes" json:"reviewNotes"`
	ClarificationNotes string                  `gorm:"column:clarification_notes" json:"clarificationNotes"`
	ERPNextDocType     string                  `gorm:"column:erp_next_doc_type" json:"erpNextDocType"`
	ERPNextDocName     string                  `gorm:"column:erp_next_doc_name" json:"erpNextDocName"`
	QuotaUsed          int                     `gorm:"column:quota_used" json:"quotaUsed"`
	// Manufacturing and Stock specific fields
	WorkOrderRef     string  `gorm:"column:work_order_ref" json:"workOrderRef"`         // Reference to Work Order
	BOMRef           string  `gorm:"column:bom_ref" json:"bomRef"`                      // Bill of Materials reference
	FinishedGoodItem string  `gorm:"column:finished_good_item" json:"finishedGoodItem"` // Target finished good
	ProductionQty    float64 `gorm:"column:production_qty" json:"productionQty"`        // Quantity to produce
	SourceWarehouse  string  `gorm:"column:source_warehouse" json:"sourceWarehouse"`    // Source warehouse
	TargetWarehouse  string  `gorm:"column:target_warehouse" json:"targetWarehouse"`    // Target warehouse
	WIPWarehouse     string  `gorm:"column:wip_warehouse" json:"wipWarehouse"`          // Work in Progress warehouse
}

// DocumentFile represents a file attached to a transaction
type DocumentFile struct {
	Base
	TransactionID    uint       `gorm:"column:transaction_id" json:"transactionId"`
	UploadedByGTIPID string     `gorm:"column:uploaded_by_gt_ip_id;index" json:"uploadedByGtipId"` // Use GTIP ID with index
	FileName         string     `gorm:"column:file_name" json:"fileName"`
	FileType         string     `gorm:"column:file_type" json:"fileType"`
	FilePath         string     `gorm:"column:file_path" json:"filePath"`
	FileSize         int64      `gorm:"column:file_size" json:"fileSize"`
	UploadedBy       uint       `gorm:"column:uploaded_by" json:"uploadedBy"`       // Kept for backwards compatibility
	ProcessedData    string     `gorm:"column:processed_data" json:"processedData"` // JSON string with OCR/extraction results
	ExtractedData    string     `gorm:"column:extracted_data" json:"extractedData"` // JSON string with structured financial data
	ProcessedAt      *time.Time `gorm:"column:processed_at" json:"processedAt"`
	ProcessingStatus string     `gorm:"column:processing_status" json:"processingStatus"` // pending, processing, completed, failed
}

// TransactionItem represents an item in a transaction
type TransactionItem struct {
	Base
	TransactionID uint       `gorm:"column:transaction_id" json:"transactionId"`
	Name          string     `json:"name"`                                  // Nama barang/jasa
	ItemName      string     `gorm:"column:item_name" json:"itemName"`      // Nama lengkap item dari ERPNext
	Quantity      float64    `json:"quantity"`                              // Jumlah barang
	Unit          string     `json:"unit"`                                  // Satuan (pcs, kg, dll)
	Price         float64    `json:"price"`                                 // Harga per unit
	Discount      float64    `json:"discount"`                              // Diskon (jika ada)
	Tax           float64    `json:"tax"`                                   // Pajak (jika ada)
	Total         float64    `json:"total"`                                 // Total harga (setelah diskon dan pajak)
	Description   string     `json:"description"`                           // Deskripsi tambahan
	ItemCode      string     `json:"itemCode"`                              // Kode barang di ERPNext (opsional)
	RequiredBy    *time.Time `gorm:"column:required_by" json:"required_by"` // Tanggal item diperlukan

	// Asset-specific fields
	IsAsset            bool    `gorm:"column:is_asset;default:false" json:"isAsset"`
	AssetName          string  `gorm:"column:asset_name" json:"assetName,omitempty"`                   // Specific name for the asset instance, e.g., "Laptop Dell Kantor"
	AssetCategory      string  `gorm:"column:asset_category" json:"assetCategory,omitempty"`           // ERPNext Asset Category, e.g., "Electronic Equipments"
	AssetQuantity      float64 `gorm:"column:asset_quantity" json:"assetQuantity,omitempty"`           // Same as quantity for asset items
	UsefulLifeMonths   int     `gorm:"column:useful_life_months" json:"usefulLifeMonths,omitempty"`    // Depreciation period in months, e.g., 48 for 4 years
	DepreciationMethod string  `gorm:"column:depreciation_method" json:"depreciationMethod,omitempty"` // e.g., "Straight Line"
}

// models.go

type ClientTransactionItem struct {
	Base
	TransactionID uint       `gorm:"column:transaction_id" json:"transactionId"`
	Name          string     `json:"name"`
	ItemName      string     `gorm:"column:item_name" json:"itemName"` // Nama lengkap item dari ERPNext
	Quantity      float64    `json:"quantity"`
	Unit          string     `json:"unit"`
	Price         float64    `json:"price"`
	Discount      float64    `json:"discount"`
	Tax           float64    `json:"tax"`
	Total         float64    `json:"total"`
	Description   string     `json:"description"`
	ItemCode      string     `json:"itemCode"`
	RequiredBy    *time.Time `gorm:"column:required_by" json:"requiredBy"`

	// Asset-specific fields (same as TransactionItem)
	IsAsset            bool    `gorm:"column:is_asset;default:false" json:"isAsset"`
	AssetName          string  `gorm:"column:asset_name" json:"assetName,omitempty"`
	AssetCategory      string  `gorm:"column:asset_category" json:"assetCategory,omitempty"`
	AssetQuantity      float64 `gorm:"column:asset_quantity" json:"assetQuantity,omitempty"` // Same as quantity for asset items
	UsefulLifeMonths   int     `gorm:"column:useful_life_months" json:"usefulLifeMonths,omitempty"`
	DepreciationMethod string  `gorm:"column:depreciation_method" json:"depreciationMethod,omitempty"`
}

// Report represents a financial report
type Report struct {
	Base
	UserID      uint      `gorm:"column:user_id" json:"userId"`        // Kept for backwards compatibility
	GTIPID      string    `gorm:"column:gt_ip_id;index" json:"gtipId"` // Added GTIP ID with index
	User        User      `json:"-"`
	ReportType  string    `gorm:"column:report_type" json:"reportType"`
	StartDate   time.Time `gorm:"column:start_date" json:"startDate"`
	EndDate     time.Time `gorm:"column:end_date" json:"endDate"`
	FilePath    string    `gorm:"column:file_path" json:"filePath"`
	GeneratedAt time.Time `gorm:"column:generated_at" json:"generatedAt"`
}

// TransactionNote represents a feedback note on a transaction
type TransactionNote struct {
	Base
	TransactionID uint     `gorm:"column:transaction_id;not null;index" json:"transactionId"`
	UserGTIPID    string   `gorm:"column:user_gt_ip_id;not null;index" json:"userGtipId"`
	UserName      string   `gorm:"column:user_name;not null" json:"userName"`
	Note          string   `gorm:"type:text;not null" json:"note"`
	NoteType      NoteType `gorm:"column:note_type;default:'feedback'" json:"noteType"` // 'feedback', 'correction', 'clarification'
}

// StockReconciliationStatus represents the status of a stock reconciliation request
type StockReconciliationStatus string

const (
	StockReconciliationStatusPending  StockReconciliationStatus = "pending"  // Submitted by client, waiting for admin review
	StockReconciliationStatusApproved StockReconciliationStatus = "approved" // Admin approved, document created and submitted in ERPNext
	StockReconciliationStatusRejected StockReconciliationStatus = "rejected" // Admin rejected the request
)

// StockReconciliationRequest represents a stock reconciliation request from client
type StockReconciliationRequest struct {
	Base
	GTIPID               string                    `gorm:"column:gt_ip_id;index" json:"gtipId"`         // Client GTIP ID
	UserID               uint                      `gorm:"column:user_id" json:"userId"`                // Kept for backwards compatibility
	CompanyID            uint                      `gorm:"column:company_id;not null" json:"companyId"` // Client's company
	Company              Company                   `gorm:"foreignKey:CompanyID" json:"company,omitempty"`
	Name                 string                    `gorm:"not null" json:"name"`                            // Request name/title
	PostingDate          time.Time                 `gorm:"column:posting_date;not null" json:"postingDate"` // Date of reconciliation
	Status               StockReconciliationStatus `gorm:"default:'pending'" json:"status"`
	Items                []StockReconciliationItem `gorm:"foreignKey:RequestID" json:"items"`
	AdminNotes           string                    `gorm:"column:admin_notes;type:text" json:"adminNotes"`                       // Admin's review notes
	ApprovedByGTIPID     string                    `gorm:"column:approved_by_gt_ip_id" json:"approvedByGtipId"`                  // Admin who approved/rejected
	ApprovedByName       string                    `gorm:"column:approved_by_name" json:"approvedByName"`                        // Admin's name
	ApprovedAt           *time.Time                `gorm:"column:approved_at" json:"approvedAt"`                                 // When approved/rejected
	ERPNextDocName       string                    `gorm:"column:erp_next_doc_name" json:"erpNextDocName"`                       // ERPNext Stock Reconciliation document name
	ERPNextStatus        string                    `gorm:"column:erp_next_status" json:"erpNextStatus"`                          // ERPNext document status (Draft, Submitted, Cancelled)
	ERPNextSubmissionLog string                    `gorm:"column:erp_next_submission_log;type:text" json:"erpNextSubmissionLog"` // Log of ERPNext operations
}

// StockReconciliationItem represents individual items in a stock reconciliation request
type StockReconciliationItem struct {
	Base
	RequestID        uint    `gorm:"column:request_id;not null" json:"requestId"`
	ItemCode         string  `gorm:"column:item_code;not null" json:"itemCode"`        // ERPNext item code
	ItemName         string  `gorm:"column:item_name" json:"itemName"`                 // Item name from ERPNext
	Warehouse        string  `gorm:"column:warehouse;not null" json:"warehouse"`       // Warehouse code
	CurrentQty       float64 `gorm:"column:current_qty" json:"currentQty"`             // Current quantity in ERPNext
	NewQty           float64 `gorm:"column:new_qty" json:"newQty"`                     // New quantity after reconciliation
	DifferenceQty    float64 `gorm:"column:difference_qty" json:"differenceQty"`       // Difference (new - current)
	ValuationRate    float64 `gorm:"column:valuation_rate" json:"valuationRate"`       // Item valuation rate
	AmountDifference float64 `gorm:"column:amount_difference" json:"amountDifference"` // Value difference
}

// BeforeSave hook for Company to ensure Name and ERPNextID are the same
func (c *Company) BeforeSave(tx *gorm.DB) error {
	// Generate ERPNext ID from company name
	c.ERPNextID = c.generateERPNextID(c.Name)
	return nil
}

// generateERPNextID generates an ERPNext-compatible ID from company name
func (c *Company) generateERPNextID(name string) string {
	// Convert to lowercase and replace spaces/special chars with underscores
	erpNextID := strings.ToLower(name)
	erpNextID = strings.ReplaceAll(erpNextID, " ", "_")
	erpNextID = strings.ReplaceAll(erpNextID, "-", "_")
	erpNextID = strings.ReplaceAll(erpNextID, ".", "_")
	erpNextID = strings.ReplaceAll(erpNextID, ",", "_")
	erpNextID = strings.ReplaceAll(erpNextID, "'", "")
	erpNextID = strings.ReplaceAll(erpNextID, "\"", "")

	// Remove any multiple underscores
	for strings.Contains(erpNextID, "__") {
		erpNextID = strings.ReplaceAll(erpNextID, "__", "_")
	}

	// Trim underscores from start and end
	erpNextID = strings.Trim(erpNextID, "_")

	return erpNextID
}
