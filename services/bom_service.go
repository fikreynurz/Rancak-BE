package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"finance-manager/models"

	"gorm.io/gorm"
)

// BOMService handles BOM business logic
type BOMService struct {
	db             *gorm.DB
	erpnextService *ERPNextService
}

// NewBOMService creates a new BOM service
func NewBOMService(db *gorm.DB, erpnextService *ERPNextService) *BOMService {
	return &BOMService{
		db:             db,
		erpnextService: erpnextService,
	}
}

// BOMCreateRequest represents BOM creation request
type BOMCreateRequest struct {
	FinishedGoodItem     string                 `json:"finishedGoodItem" validate:"required"`
	FinishedGoodItemName string                 `json:"finishedGoodItemName"` // Fixed field name to match JSON
	CompanyID            uint                   `json:"companyId" validate:"required"`
	Quantity             float64                `json:"quantity" validate:"gt=0"`
	UOM                  string                 `json:"uom"`
	Description          string                 `json:"description"`
	IsDefault            bool                   `json:"isDefault"` // Changed to bool
	IsActive             bool                   `json:"isActive"`  // Changed to bool
	Notes                string                 `json:"notes"`
	Items                []BOMItemCreateRequest `json:"items" validate:"required,min=1"`
	CreatedBy            uint                   `json:"createdBy" validate:"required"`
}

// BOMItemCreateRequest represents BOM item creation request
type BOMItemCreateRequest struct {
	ItemCode                string  `json:"itemCode" validate:"required"` // Map to RawMaterialItem
	ItemName                string  `json:"itemName"`                     // Map to RawMaterialName
	Quantity                float64 `json:"quantity" validate:"gt=0"`     // Map to QtyPerUnit
	UOM                     string  `json:"uom" validate:"required"`
	Rate                    float64 `json:"rate" validate:"gte=0"`
	Description             string  `json:"description"`
	SourceTransactionID     *uint   `json:"sourceTransactionId"`
	SourceTransactionItemID *uint   `json:"sourceTransactionItemId"`
}

// BOMResponse represents BOM response with calculated values
type BOMResponse struct {
	*models.BOM
	ItemCount      int     `json:"itemCount"`
	EstimatedCost  float64 `json:"estimatedCost"`
	CanManufacture bool    `json:"canManufacture"`
	SyncStatus     string  `json:"syncStatus"`
}

// CreateBOM creates a new BOM with validation and ERPNext sync
func (s *BOMService) CreateBOM(ctx context.Context, req *BOMCreateRequest) (*BOMResponse, error) {
	// Validate request
	if err := s.validateBOMRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check if BOM already exists for this item
	if exists, err := s.bomExistsForItem(req.FinishedGoodItem, req.CompanyID); err != nil {
		return nil, err
	} else if exists {
		return nil, errors.New("BOM already exists for this finished good item")
	}

	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", tx.Error)
	}
	defer tx.Rollback()

	// Get company info
	var company models.Company
	if err := tx.First(&company, req.CompanyID).Error; err != nil {
		return nil, fmt.Errorf("company not found: %w", err)
	}

	// Create BOM entity
	bom := &models.BOM{
		FinishedGoodItem: req.FinishedGoodItem,
		FinishedGoodName: req.FinishedGoodItemName, // Use correct field name
		CompanyID:        req.CompanyID,
		Quantity:         req.Quantity,
		Description:      req.Description,
		IsActive:         req.IsActive,  // Use boolean value from request
		IsDefault:        req.IsDefault, // Use boolean value from request
		CreatedBy:        req.CreatedBy,
		CreatedAt:        time.Now(),
	}

	// Generate BOM reference
	bom.GenerateBOMRef(&company)

	// Create BOM in database
	if err := tx.Create(bom).Error; err != nil {
		return nil, fmt.Errorf("failed to create BOM: %w", err)
	}

	// Create BOM items
	var bomItems []models.BOMItem
	for _, itemReq := range req.Items {
		bomItem := models.BOMItem{
			BOMID:                   bom.ID,
			RawMaterialItem:         itemReq.ItemCode, // Map from ItemCode
			RawMaterialName:         itemReq.ItemName, // Map from ItemName
			QtyPerUnit:              itemReq.Quantity, // Map from Quantity
			UOM:                     itemReq.UOM,
			Rate:                    itemReq.Rate,
			TotalCost:               itemReq.Quantity * itemReq.Rate, // Use Quantity instead of QtyPerUnit
			SourceTransactionID:     itemReq.SourceTransactionID,
			SourceTransactionItemID: itemReq.SourceTransactionItemID,
			CreatedAt:               time.Now(),
		}
		bomItems = append(bomItems, bomItem)
	}

	if err := tx.Create(&bomItems).Error; err != nil {
		return nil, fmt.Errorf("failed to create BOM items: %w", err)
	}

	// Update BOM with items and calculate cost
	bom.BOMItems = bomItems
	bom.CalculateTotalCost()
	if err := tx.Save(bom).Error; err != nil {
		return nil, fmt.Errorf("failed to update BOM cost: %w", err)
	}

	// Sync with ERPNext
	if err := s.syncBOMToERPNext(ctx, bom, &company); err != nil {
		// Log error but don't fail the transaction
		fmt.Printf("ERPNext sync failed for BOM %s: %v\n", bom.BOMRef, err)
	}

	// Create revision record
	revision := &models.BOMRevision{
		BOMID:             bom.ID,
		RevisionNumber:    1,
		ChangeDescription: "Initial BOM creation",
		NewTotalCost:      bom.TotalCost,
		ChangedBy:         req.CreatedBy,
		ChangedAt:         time.Now(),
	}
	if err := tx.Create(revision).Error; err != nil {
		return nil, fmt.Errorf("failed to create BOM revision: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Load complete BOM with relationships
	if err := s.db.Preload("BOMItems").Preload("Company").Preload("CreatedByUser").First(bom, bom.ID).Error; err != nil {
		return nil, fmt.Errorf("failed to load complete BOM: %w", err)
	}

	return s.toBOMResponse(bom), nil
}

// GetBOM retrieves BOM by ID with all relationships
func (s *BOMService) GetBOM(ctx context.Context, bomID uint) (*BOMResponse, error) {
	var bom models.BOM
	if err := s.db.Preload("BOMItems").Preload("Company").Preload("CreatedByUser").First(&bom, bomID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("BOM not found")
		}
		return nil, fmt.Errorf("failed to get BOM: %w", err)
	}

	return s.toBOMResponse(&bom), nil
}

// GetBOMsByCompany retrieves all BOMs for a company
func (s *BOMService) GetBOMsByCompany(ctx context.Context, companyID uint, activeOnly bool) ([]*BOMResponse, error) {
	var boms []models.BOM
	query := s.db.Preload("BOMItems").Preload("Company").Where("company_id = ?", companyID)

	if activeOnly {
		query = query.Where("is_active = ?", true)
	}

	if err := query.Find(&boms).Error; err != nil {
		return nil, fmt.Errorf("failed to get BOMs: %w", err)
	}

	var responses []*BOMResponse
	for _, bom := range boms {
		responses = append(responses, s.toBOMResponse(&bom))
	}

	return responses, nil
}

// GetBOMByFinishedGood retrieves BOM for a finished good item
func (s *BOMService) GetBOMByFinishedGood(ctx context.Context, finishedGoodItem string, companyID uint) (*BOMResponse, error) {
	var bom models.BOM
	if err := s.db.Preload("BOMItems").Preload("Company").
		Where("finished_good_item = ? AND company_id = ? AND is_active = ?", finishedGoodItem, companyID, true).
		First(&bom).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("BOM not found for finished good item")
		}
		return nil, fmt.Errorf("failed to get BOM: %w", err)
	}

	return s.toBOMResponse(&bom), nil
}

// UpdateBOM updates BOM and creates revision
func (s *BOMService) UpdateBOM(ctx context.Context, bomID uint, updates map[string]interface{}, updatedBy uint) (*BOMResponse, error) {
	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", tx.Error)
	}
	defer tx.Rollback()

	// Get current BOM
	var bom models.BOM
	if err := tx.Preload("BOMItems").First(&bom, bomID).Error; err != nil {
		return nil, fmt.Errorf("BOM not found: %w", err)
	}

	previousCost := bom.TotalCost

	// Update BOM
	if err := tx.Model(&bom).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update BOM: %w", err)
	}

	// Recalculate if items were updated
	if _, hasItems := updates["items"]; hasItems {
		bom.CalculateTotalCost()
		if err := tx.Save(&bom).Error; err != nil {
			return nil, fmt.Errorf("failed to save BOM cost: %w", err)
		}
	}

	// Create revision
	revision := &models.BOMRevision{
		BOMID:             bomID,
		RevisionNumber:    s.getNextRevisionNumber(tx, bomID),
		ChangeDescription: "BOM updated",
		PreviousTotalCost: previousCost,
		NewTotalCost:      bom.TotalCost,
		ChangedBy:         updatedBy,
		ChangedAt:         time.Now(),
	}
	if err := tx.Create(revision).Error; err != nil {
		return nil, fmt.Errorf("failed to create revision: %w", err)
	}

	// Mark for ERPNext sync
	if err := tx.Model(&bom).Update("erpnext_synced", false).Error; err != nil {
		return nil, fmt.Errorf("failed to mark for sync: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Return updated BOM
	return s.GetBOM(ctx, bomID)
}

// DeleteBOM deletes BOM from both database and ERPNext
func (s *BOMService) DeleteBOM(ctx context.Context, bomID uint, deletedBy uint) error {
	// First, get the BOM to check ERPNext document name
	bom, err := s.GetBOM(ctx, bomID)
	if err != nil {
		return fmt.Errorf("failed to get BOM: %w", err)
	}

	// If BOM has ERPNext document name, cancel and delete from ERPNext first
	if bom.BOM.ERPNextBOMName != "" && s.erpnextService != nil {
		log.Printf("🗑️ Deleting BOM %s from ERPNext...", bom.BOM.ERPNextBOMName)

		// Cancel and delete document from ERPNext
		if err := s.erpnextService.CancelAndDeleteDocument("BOM", bom.BOM.ERPNextBOMName); err != nil {
			// Log error but don't fail - we still want to delete from database
			log.Printf("⚠️ Failed to cancel/delete BOM from ERPNext: %v", err)
			// Could be that document is already cancelled/deleted or doesn't exist
		} else {
			log.Printf("✅ Successfully deleted BOM %s from ERPNext", bom.BOM.ERPNextBOMName)
		}
	}

	// Soft delete in database (mark as inactive)
	updates := map[string]interface{}{
		"is_active":      false,
		"deleted_at":     time.Now(),
		"deleted_by":     deletedBy,
		"deletion_notes": "BOM deleted and cancelled in ERPNext",
	}

	_, err = s.UpdateBOM(ctx, bomID, updates, deletedBy)
	if err != nil {
		return fmt.Errorf("failed to update BOM in database: %w", err)
	}

	log.Printf("🗑️ Successfully deleted BOM ID %d (ERPNext: %s)", bomID, bom.BOM.ERPNextBOMName)
	return nil
}

// DeleteBOMByDocName deletes BOM by ERPNext document name
func (s *BOMService) DeleteBOMByDocName(ctx context.Context, docName string, deletedBy uint) error {
	// First, find the BOM by ERPNext document name
	bom, err := s.GetBOMByDocName(ctx, docName)
	if err != nil {
		return fmt.Errorf("failed to find BOM with document name %s: %w", docName, err)
	}

	// Use existing DeleteBOM method
	return s.DeleteBOM(ctx, bom.BOM.ID, deletedBy)
}

// GetBOMByDocName gets BOM by ERPNext document name
func (s *BOMService) GetBOMByDocName(ctx context.Context, docName string) (*BOMResponse, error) {
	var bom models.BOM

	// Find BOM by ERPNext document name
	if err := s.db.Where("erp_next_bom_name = ? AND is_active = ?", docName, true).
		Preload("BOMItems").
		Preload("Company").
		Preload("CreatedByUser").
		First(&bom).Error; err != nil {
		return nil, fmt.Errorf("BOM with document name %s not found: %w", docName, err)
	}

	// Calculate additional fields like other GetBOM methods
	response := &BOMResponse{
		BOM:       &bom,
		ItemCount: len(bom.BOMItems),
	}

	// Calculate estimated cost
	var totalCost float64
	for _, item := range bom.BOMItems {
		totalCost += item.TotalCost
	}
	response.EstimatedCost = totalCost

	// Determine sync status
	if bom.ERPNextSynced {
		response.SyncStatus = "synced"
	} else {
		response.SyncStatus = "pending"
	}

	// Check if can manufacture (simplified check)
	response.CanManufacture = bom.IsActive && len(bom.BOMItems) > 0

	return response, nil
}

// ValidateBOMForManufacturing checks if BOM is ready for manufacturing
func (s *BOMService) ValidateBOMForManufacturing(ctx context.Context, bomID uint) error {
	bom, err := s.GetBOM(ctx, bomID)
	if err != nil {
		return err
	}

	if !bom.BOM.IsValidForManufacturing() {
		return errors.New("BOM is not valid for manufacturing")
	}

	return nil
}

// syncBOMToERPNext syncs BOM to ERPNext
func (s *BOMService) syncBOMToERPNext(ctx context.Context, bom *models.BOM, company *models.Company) error {
	if s.erpnextService == nil {
		return errors.New("ERPNext service not available")
	}

	// Prepare BOM data for ERPNext
	bomData := map[string]interface{}{
		"item":     bom.FinishedGoodItem,
		"quantity": bom.Quantity,
		"company":  company.Name, // Use company name as ERPNext company name
		"currency": "IDR",        // Default currency, can be made configurable later
		"items":    make([]map[string]interface{}, 0),
	}

	// Add BOM items
	items := make([]map[string]interface{}, 0)
	for _, item := range bom.BOMItems {
		itemData := map[string]interface{}{
			"item_code": item.RawMaterialItem,
			"qty":       item.QtyPerUnit,
			"uom":       item.UOM,
			"rate":      item.Rate,
		}
		items = append(items, itemData)
	}
	bomData["items"] = items

	// Create BOM in ERPNext using generic CreateDocument method
	bomName, err := s.erpnextService.CreateDocument("BOM", bomData)
	if err != nil {
		return fmt.Errorf("ERPNext BOM creation failed: %w", err)
	}

	// Update BOM with ERPNext info
	updates := map[string]interface{}{
		"erpnext_bom_name": bomName,
		"erpnext_synced":   true,
		"erpnext_sync_at":  time.Now(),
	}

	if err := s.db.Model(bom).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update BOM sync status: %w", err)
	}

	return nil
}

// Helper functions
func (s *BOMService) validateBOMRequest(req *BOMCreateRequest) error {
	if req.FinishedGoodItem == "" {
		return errors.New("finished good item is required")
	}
	if req.CompanyID == 0 {
		return errors.New("company ID is required")
	}
	if req.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}
	if len(req.Items) == 0 {
		return errors.New("at least one BOM item is required")
	}
	if req.CreatedBy == 0 {
		return errors.New("created by is required")
	}

	// Validate BOM items
	for i, item := range req.Items {
		if item.ItemCode == "" {
			return fmt.Errorf("item code is required for item %d", i+1)
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be greater than 0 for item %d", i+1)
		}
		if item.UOM == "" {
			return fmt.Errorf("UOM is required for item %d", i+1)
		}
	}

	return nil
}

func (s *BOMService) bomExistsForItem(finishedGoodItem string, companyID uint) (bool, error) {
	var count int64
	err := s.db.Model(&models.BOM{}).
		Where("finished_good_item = ? AND company_id = ? AND is_active = ?", finishedGoodItem, companyID, true).
		Count(&count).Error
	return count > 0, err
}

func (s *BOMService) getNextRevisionNumber(tx *gorm.DB, bomID uint) int {
	var maxRevision int
	tx.Model(&models.BOMRevision{}).Where("bom_id = ?", bomID).Select("COALESCE(MAX(revision_number), 0)").Scan(&maxRevision)
	return maxRevision + 1
}

func (s *BOMService) toBOMResponse(bom *models.BOM) *BOMResponse {
	syncStatus := "Not Synced"
	if bom.ERPNextSynced {
		syncStatus = "Synced"
	}

	return &BOMResponse{
		BOM:            bom,
		ItemCount:      len(bom.BOMItems),
		EstimatedCost:  bom.TotalCost,
		CanManufacture: bom.IsValidForManufacturing(),
		SyncStatus:     syncStatus,
	}
}
