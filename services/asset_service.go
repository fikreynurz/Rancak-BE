package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"
	"net/url"
	"strings"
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
		// Default fields for asset list
		defaultFields := `["name","asset_name","item_code","item_name","company","asset_category","location","status","total_asset_cost","value_after_depreciation","purchase_date"]`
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

	// Parse response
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
	path := fmt.Sprintf("/resource/Asset/%s", sanitizedName)

	log.Printf("[DEBUG] AssetService.GetAssetDetail: Making request for asset: %s", assetName)

	// Make request to ERPNext
	data, err := s.ERPNextService.ProxyRequest(path, "")
	if err != nil {
		log.Printf("[ERROR] AssetService.GetAssetDetail: Failed to fetch asset detail: %v", err)
		return nil, fmt.Errorf("failed to fetch asset detail from ERPNext: %w", err)
	}

	// Parse response
	var response models.AssetDetailResponse
	if err := json.Unmarshal(data, &response); err != nil {
		log.Printf("[ERROR] AssetService.GetAssetDetail: Failed to parse response: %v", err)
		return nil, fmt.Errorf("failed to parse asset detail response: %w", err)
	}

	log.Printf("[DEBUG] AssetService.GetAssetDetail: Successfully retrieved asset: %s", response.Data.Name)
	return &response, nil
}

// GetAssetSummaryList retrieves a simplified list of assets with essential information
func (s *AssetService) GetAssetSummaryList(req models.AssetListRequest) ([]models.AssetSummary, error) {
	// Override fields to get only summary information
	req.Fields = `["name","asset_name","item_code","item_name","company","asset_category","location","status","total_asset_cost","value_after_depreciation","purchase_date"]`

	// Re-fetch with proper parsing for summary data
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

	params.Set("fields", req.Fields)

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

	data, err := s.ERPNextService.ProxyRequest("/resource/Asset", params.Encode())
	if err != nil {
		return nil, fmt.Errorf("failed to fetch asset summaries: %w", err)
	}

	// Parse as asset summaries
	var summaryResponse struct {
		Data []models.AssetSummary `json:"data"`
	}

	if err := json.Unmarshal(data, &summaryResponse); err != nil {
		log.Printf("[ERROR] AssetService.GetAssetSummaryList: Failed to parse summary response: %v", err)
		return nil, fmt.Errorf("failed to parse asset summary response: %w", err)
	}

	return summaryResponse.Data, nil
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
