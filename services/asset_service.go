package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"
)

type AssetService struct {
	ERPNextService *ERPNextProxyService
}

func NewAssetService(erpNextService *ERPNextProxyService) *AssetService {
	return &AssetService{
		ERPNextService: erpNextService,
	}
}

// GetAssetList retrieves a list of assets from ERPNext
func (s *AssetService) GetAssetList(req models.AssetListRequest) (*models.AssetListResponse, error) {
	// Build query parameters
	params := url.Values{}

	// Set default values if not provided
	if req.LimitStart == 0 && req.LimitPageLength == 0 {
		params.Set("limit_start", "0")
		params.Set("limit_page_length", "20")
	} else {
		if req.LimitStart > 0 {
			params.Set("limit_start", fmt.Sprintf("%d", req.LimitStart))
		}
		if req.LimitPageLength > 0 {
			params.Set("limit_page_length", fmt.Sprintf("%d", req.LimitPageLength))
		}
	}

	// Add fields if specified
	if req.Fields != "" {
		params.Set("fields", req.Fields)
	} else {
		// Default fields for asset list - include finance_books for depreciation calculation
		defaultFields := `["name","asset_name","item_code","item_name","company","asset_category","location","status","total_asset_cost","value_after_depreciation","purchase_date","finance_books"]`
		params.Set("fields", defaultFields)
	}

	// Add filters if specified
	if req.Filters != "" {
		params.Set("filters", req.Filters)
	}

	// Add company filter if specified
	if req.Company != "" {
		companyFilter := fmt.Sprintf(`[["company","=","%s"]]`, req.Company)
		if req.Filters != "" {
			// Combine with existing filters
			params.Set("filters", req.Filters+","+companyFilter)
		} else {
			params.Set("filters", companyFilter)
		}
	}

	log.Printf("[DEBUG] AssetService.GetAssetList: Making request with params: %s", params.Encode())

	// Make request to ERPNext
	data, err := s.ERPNextService.ProxyRequest("/resource/Asset", params.Encode())
	if err != nil {
		log.Printf("[ERROR] AssetService.GetAssetList: Failed to fetch assets: %v", err)
		return nil, fmt.Errorf("failed to fetch assets from ERPNext: %w", err)
	}

	// First, try to parse as full asset data to get finance_books information
	var fullAssetResponse struct {
		Data []models.Asset `json:"data"`
	}

	if err := json.Unmarshal(data, &fullAssetResponse); err == nil && len(fullAssetResponse.Data) > 0 {
		// If we have finance_books data, calculate depreciation properly
		response := &models.AssetListResponse{
			Data: make([]models.AssetListItem, len(fullAssetResponse.Data)),
		}

		for i, asset := range fullAssetResponse.Data {
			// Calculate accumulated depreciation
			accumulatedDepreciation := s.calculateAccumulatedDepreciation(asset)

			// Calculate current value after depreciation
			currentValueAfterDepreciation := s.calculateCurrentValueAfterDepreciation(asset, accumulatedDepreciation)

			response.Data[i] = models.AssetListItem{
				Name:                    asset.Name,
				AssetName:               asset.AssetName,
				ItemCode:                asset.ItemCode,
				ItemName:                asset.ItemName,
				Company:                 asset.Company,
				AssetCategory:           asset.AssetCategory,
				Location:                asset.Location,
				Status:                  asset.Status,
				TotalAssetCost:          asset.TotalAssetCost,
				ValueAfterDepreciation:  currentValueAfterDepreciation, // Use calculated value
				AccumulatedDepreciation: accumulatedDepreciation,       // Add calculated accumulated depreciation
				PurchaseDate:            asset.PurchaseDate,
			}
		}

		log.Printf("[DEBUG] AssetService.GetAssetList: Successfully retrieved %d assets with calculated depreciation", len(response.Data))
		return response, nil
	}

	// Fallback to original parsing if finance_books data is not available
	var response models.AssetListResponse
	if err := json.Unmarshal(data, &response); err != nil {
		log.Printf("[ERROR] AssetService.GetAssetList: Failed to parse response: %v", err)
		return nil, fmt.Errorf("failed to parse asset list response: %w", err)
	}

	log.Printf("[DEBUG] AssetService.GetAssetList: Successfully retrieved %d assets", len(response.Data))
	return &response, nil
}

// GetAssetDetail retrieves detailed information about a specific asset from ERPNext
func (s *AssetService) GetAssetDetail(assetName string) (*models.AssetDetailResponse, error) {
	if assetName == "" {
		return nil, fmt.Errorf("asset name is required")
	}

	// Sanitize asset name for URL
	sanitizedName := url.QueryEscape(assetName)

	// Request with explicit fields to ensure we get finance_books
	params := url.Values{}
	fields := `["*"]` // Request all fields to ensure we get finance_books
	params.Set("fields", fields)

	path := fmt.Sprintf("/resource/Asset/%s", sanitizedName)

	log.Printf("[DEBUG] AssetService.GetAssetDetail: Making request for asset: %s with fields: %s", assetName, fields)

	// Make request to ERPNext
	data, err := s.ERPNextService.ProxyRequest(path, params.Encode())
	if err != nil {
		log.Printf("[ERROR] AssetService.GetAssetDetail: Failed to fetch asset detail: %v", err)
		return nil, fmt.Errorf("failed to fetch asset detail from ERPNext: %w", err)
	}

	log.Printf("[DEBUG] AssetService.GetAssetDetail: Raw response: %s", string(data)[:min(1000, len(data))])

	// Parse response
	var response models.AssetDetailResponse
	if err := json.Unmarshal(data, &response); err != nil {
		log.Printf("[ERROR] AssetService.GetAssetDetail: Failed to parse response: %v", err)
		return nil, fmt.Errorf("failed to parse asset detail response: %w", err)
	}

	log.Printf("[DEBUG] AssetService.GetAssetDetail: Successfully retrieved asset: %s with %d finance books",
		response.Data.Name, len(response.Data.FinanceBooks))

	// Log finance book details if available
	if len(response.Data.FinanceBooks) > 0 {
		fb := response.Data.FinanceBooks[0]
		log.Printf("[DEBUG] Finance Book - Total Depreciations: %d, Booked: %d, Value After Depreciation: %.2f",
			fb.TotalNumberOfDepreciations, fb.TotalNumberOfBookedDepreciations, fb.ValueAfterDepreciation)
	}

	return &response, nil
}

// GetAssetSummaryList retrieves a simplified list of assets with essential information
func (s *AssetService) GetAssetSummaryList(req models.AssetListRequest) ([]models.AssetSummary, error) {
	// First, get the list of asset names
	params := url.Values{}
	if req.LimitStart == 0 && req.LimitPageLength == 0 {
		params.Set("limit_start", "0")
		params.Set("limit_page_length", "20")
	} else {
		if req.LimitStart > 0 {
			params.Set("limit_start", fmt.Sprintf("%d", req.LimitStart))
		}
		if req.LimitPageLength > 0 {
			params.Set("limit_page_length", fmt.Sprintf("%d", req.LimitPageLength))
		}
	}

	// Get basic fields first
	basicFields := `["name","asset_name","item_code","item_name","company","asset_category","location","status","total_asset_cost","purchase_date"]`
	params.Set("fields", basicFields)

	if req.Filters != "" {
		params.Set("filters", req.Filters)
	}

	if req.Company != "" {
		companyFilter := fmt.Sprintf(`[["company","=","%s"]]`, req.Company)
		if req.Filters != "" {
			params.Set("filters", req.Filters+","+companyFilter)
		} else {
			params.Set("filters", companyFilter)
		}
	}

	log.Printf("[DEBUG] AssetService.GetAssetSummaryList: Getting asset list with params: %s", params.Encode())

	data, err := s.ERPNextService.ProxyRequest("/resource/Asset", params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to fetch asset list: %w", err)
	}

	// Parse basic asset list
	var basicAssetResponse struct {
		Data []models.AssetListItem `json:"data"`
	}

	if err := json.Unmarshal(data, &basicAssetResponse); err != nil {
		log.Printf("[ERROR] AssetService.GetAssetSummaryList: Failed to parse basic asset response: %v", err)
		return nil, fmt.Errorf("failed to parse asset list response: %w", err)
	}

	log.Printf("[DEBUG] AssetService.GetAssetSummaryList: Got %d assets, now fetching detailed data", len(basicAssetResponse.Data))

	// Now get detailed data for each asset to get finance_books
	summaries := make([]models.AssetSummary, len(basicAssetResponse.Data))
	for i, basicAsset := range basicAssetResponse.Data {
		// Get detailed asset data including finance_books
		detailResponse, err := s.GetAssetDetail(basicAsset.Name)
		if err != nil {
			log.Printf("[WARNING] Failed to get detail for asset %s: %v", basicAsset.Name, err)
			// Use basic data as fallback
			summaries[i] = models.AssetSummary{
				Name:                    basicAsset.Name,
				AssetName:               basicAsset.AssetName,
				ItemCode:                basicAsset.ItemCode,
				ItemName:                basicAsset.ItemName,
				Company:                 basicAsset.Company,
				AssetCategory:           basicAsset.AssetCategory,
				Location:                basicAsset.Location,
				Status:                  basicAsset.Status,
				TotalAssetCost:          basicAsset.TotalAssetCost,
				ValueAfterDepreciation:  basicAsset.ValueAfterDepreciation,
				AccumulatedDepreciation: 0.0, // Default to 0 if we can't get detail
				PurchaseDate:            basicAsset.PurchaseDate,
			}
			continue
		}

		asset := detailResponse.Data

		// Calculate accumulated depreciation using detailed data
		accumulatedDepreciation := s.calculateAccumulatedDepreciation(asset)

		// Calculate current value after depreciation
		currentValueAfterDepreciation := s.calculateCurrentValueAfterDepreciation(asset, accumulatedDepreciation)

		summaries[i] = models.AssetSummary{
			Name:                    asset.Name,
			AssetName:               asset.AssetName,
			ItemCode:                asset.ItemCode,
			ItemName:                asset.ItemName,
			Company:                 asset.Company,
			AssetCategory:           asset.AssetCategory,
			Location:                asset.Location,
			Status:                  asset.Status,
			TotalAssetCost:          asset.TotalAssetCost,
			ValueAfterDepreciation:  currentValueAfterDepreciation, // Use calculated value
			AccumulatedDepreciation: accumulatedDepreciation,       // Add calculated accumulated depreciation
			PurchaseDate:            asset.PurchaseDate,
		}

		log.Printf("[DEBUG] Asset %s: Total Cost: %.2f, Accumulated Depreciation: %.2f, Current Value: %.2f",
			asset.Name, asset.TotalAssetCost, accumulatedDepreciation, currentValueAfterDepreciation)

		// Add small delay to avoid overwhelming ERPNext
		time.Sleep(50 * time.Millisecond)
	}

	return summaries, nil
}

// GetAssetsByCompany retrieves assets filtered by company
func (s *AssetService) GetAssetsByCompany(company string, limit int, offset int) (*models.AssetListResponse, error) {
	req := models.AssetListRequest{
		Company:         company,
		LimitStart:      offset,
		LimitPageLength: limit,
	}

	return s.GetAssetList(req)
}

// SearchAssets searches for assets based on a search term
func (s *AssetService) SearchAssets(searchTerm string, company string, limit int, offset int) (*models.AssetListResponse, error) {
	// Build search filters
	var filters []string

	if company != "" {
		filters = append(filters, fmt.Sprintf(`["company","=","%s"]`, company))
	}

	// For now, let's search only in asset_name to match the working ERPNext example
	// Later we can implement proper OR logic if needed
	if searchTerm != "" {
		searchFilter := fmt.Sprintf(`["asset_name","like","%%%s%%"]`, searchTerm)
		filters = append(filters, searchFilter)
	}

	req := models.AssetListRequest{
		LimitStart:      offset,
		LimitPageLength: limit,
	}

	if len(filters) > 0 {
		req.Filters = "[" + strings.Join(filters, ",") + "]"
	}

	return s.GetAssetList(req)
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// calculateAccumulatedDepreciation calculates the accumulated depreciation based on finance_books
func (s *AssetService) calculateAccumulatedDepreciation(asset models.Asset) float64 {
	// Method 1: Use finance_books if available (most accurate)
	if len(asset.FinanceBooks) > 0 {
		financeBook := asset.FinanceBooks[0] // Use the first finance book

		log.Printf("[DEBUG] Asset %s: Finance book found - Total Depreciations: %d, Booked Depreciations: %d, Value After Depreciation: %.2f",
			asset.Name, financeBook.TotalNumberOfDepreciations, financeBook.TotalNumberOfBookedDepreciations, financeBook.ValueAfterDepreciation)

		// Calculate accumulated depreciation from finance book data
		// This is the correct value as finance_books contains real-time depreciation data
		accumulatedFromFinanceBook := asset.TotalAssetCost - financeBook.ValueAfterDepreciation

		// Add opening accumulated depreciation if any
		finalAccumulated := accumulatedFromFinanceBook + asset.OpeningAccumulatedDepreciation

		log.Printf("[DEBUG] Asset %s: Calculated accumulated depreciation: %.2f (total: %.2f - finance_book_current: %.2f + opening: %.2f)",
			asset.Name, finalAccumulated, asset.TotalAssetCost, financeBook.ValueAfterDepreciation, asset.OpeningAccumulatedDepreciation)

		return finalAccumulated
	}

	// Method 2: Fallback - but this might be inaccurate if ERPNext doesn't update main asset value
	// The main asset.ValueAfterDepreciation field sometimes doesn't get updated in real-time
	accumulatedFromValue := asset.TotalAssetCost - asset.ValueAfterDepreciation
	finalAccumulated := accumulatedFromValue + asset.OpeningAccumulatedDepreciation

	log.Printf("[DEBUG] Asset %s: No finance books, using fallback calculation: %.2f (total: %.2f - main_asset_current: %.2f + opening: %.2f)",
		asset.Name, finalAccumulated, asset.TotalAssetCost, asset.ValueAfterDepreciation, asset.OpeningAccumulatedDepreciation)

	log.Printf("[WARNING] Asset %s: No finance_books found, depreciation calculation may be inaccurate", asset.Name)

	return finalAccumulated
} // calculateCurrentValueAfterDepreciation calculates the current value after depreciation
func (s *AssetService) calculateCurrentValueAfterDepreciation(asset models.Asset, accumulatedDepreciation float64) float64 {
	// If we have finance books, use the calculated value from ERPNext which is more accurate
	if len(asset.FinanceBooks) > 0 {
		financeBook := asset.FinanceBooks[0]

		// ERPNext's calculated value is usually more accurate than our manual calculation
		// because it takes into account the actual depreciation schedule and dates
		currentValue := financeBook.ValueAfterDepreciation

		log.Printf("[DEBUG] Asset %s: Using finance book value after depreciation: %.2f",
			asset.Name, currentValue)

		return currentValue
	}

	// Fallback: Use ERPNext's calculated value_after_depreciation field
	// This field is calculated by ERPNext based on depreciation schedule
	currentValue := asset.ValueAfterDepreciation

	log.Printf("[DEBUG] Asset %s: Using ERPNext calculated value after depreciation: %.2f",
		asset.Name, currentValue)

	return currentValue
}
