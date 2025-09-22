package models

// AssetFinanceBook represents the finance book data for an asset
type AssetFinanceBook struct {
	Name                             string  `json:"name"`
	Owner                            string  `json:"owner"`
	Creation                         string  `json:"creation"`
	Modified                         string  `json:"modified"`
	ModifiedBy                       string  `json:"modified_by"`
	Docstatus                        int     `json:"docstatus"`
	Idx                              int     `json:"idx"`
	DepreciationMethod               string  `json:"depreciation_method"`
	TotalNumberOfDepreciations       int     `json:"total_number_of_depreciations"`
	TotalNumberOfBookedDepreciations int     `json:"total_number_of_booked_depreciations"`
	DailyProrataB                    int     `json:"daily_prorata_based"`
	ShiftBased                       int     `json:"shift_based"`
	FrequencyOfDepreciation          int     `json:"frequency_of_depreciation"`
	DepreciationStartDate            string  `json:"depreciation_start_date"`
	SalvageValuePercentage           float64 `json:"salvage_value_percentage"`
	ExpectedValueAfterUsefulLife     float64 `json:"expected_value_after_useful_life"`
	ValueAfterDepreciation           float64 `json:"value_after_depreciation"`
	RateOfDepreciation               float64 `json:"rate_of_depreciation"`
	Parent                           string  `json:"parent"`
	Parentfield                      string  `json:"parentfield"`
	Parenttype                       string  `json:"parenttype"`
	Doctype                          string  `json:"doctype"`
}

// Asset represents an asset from ERPNext
type Asset struct {
	Name                               string             `json:"name"`
	Owner                              string             `json:"owner"`
	Creation                           string             `json:"creation"`
	Modified                           string             `json:"modified"`
	ModifiedBy                         string             `json:"modified_by"`
	Docstatus                          int                `json:"docstatus"`
	Idx                                int                `json:"idx"`
	Company                            string             `json:"company"`
	ItemCode                           string             `json:"item_code"`
	ItemName                           string             `json:"item_name"`
	AssetOwner                         string             `json:"asset_owner"`
	IsExistingAsset                    int                `json:"is_existing_asset"`
	IsCompositeAsset                   int                `json:"is_composite_asset"`
	NamingSeries                       string             `json:"naming_series"`
	AssetName                          string             `json:"asset_name"`
	AssetCategory                      string             `json:"asset_category"`
	Location                           string             `json:"location"`
	PurchaseInvoice                    string             `json:"purchase_invoice"`
	PurchaseInvoiceItem                string             `json:"purchase_invoice_item"`
	PurchaseDate                       string             `json:"purchase_date"`
	AvailableForUseDate                string             `json:"available_for_use_date"`
	GrossPurchaseAmount                float64            `json:"gross_purchase_amount"`
	AssetQuantity                      int                `json:"asset_quantity"`
	AdditionalAssetCost                float64            `json:"additional_asset_cost"`
	TotalAssetCost                     float64            `json:"total_asset_cost"`
	CalculateDepreciation              int                `json:"calculate_depreciation"`
	OpeningAccumulatedDepreciation     float64            `json:"opening_accumulated_depreciation"`
	OpeningNumberOfBookedDepreciations int                `json:"opening_number_of_booked_depreciations"`
	IsFullyDepreciated                 int                `json:"is_fully_depreciated"`
	DepreciationMethod                 string             `json:"depreciation_method"`
	ValueAfterDepreciation             float64            `json:"value_after_depreciation"`
	TotalNumberOfDepreciations         int                `json:"total_number_of_depreciations"`
	FrequencyOfDepreciation            int                `json:"frequency_of_depreciation"`
	MaintenanceRequired                int                `json:"maintenance_required"`
	Status                             string             `json:"status"`
	BookedFixedAsset                   int                `json:"booked_fixed_asset"`
	PurchaseAmount                     float64            `json:"purchase_amount"`
	DeprEntryPostingStatus             string             `json:"depr_entry_posting_status"`
	Doctype                            string             `json:"doctype"`
	FinanceBooks                       []AssetFinanceBook `json:"finance_books"`
}

// AssetListResponse represents the response structure for asset list from ERPNext
type AssetListResponse struct {
	Data []AssetListItem `json:"data"`
}

// AssetListItem represents a single asset in the list response
type AssetListItem struct {
	Name                    string  `json:"name"`
	AssetName               string  `json:"asset_name"`
	ItemCode                string  `json:"item_code"`
	ItemName                string  `json:"item_name"`
	Company                 string  `json:"company"`
	AssetCategory           string  `json:"asset_category"`
	Location                string  `json:"location"`
	Status                  string  `json:"status"`
	TotalAssetCost          float64 `json:"total_asset_cost"`
	ValueAfterDepreciation  float64 `json:"value_after_depreciation"`
	AccumulatedDepreciation float64 `json:"accumulated_depreciation"`
	PurchaseDate            string  `json:"purchase_date"`
}

// AssetDetailResponse represents the response structure for asset detail from ERPNext
type AssetDetailResponse struct {
	Data Asset `json:"data"`
}

// AssetListRequest represents the request parameters for listing assets
type AssetListRequest struct {
	LimitStart      int    `form:"limit_start" binding:"omitempty,min=0"`
	LimitPageLength int    `form:"limit_page_length" binding:"omitempty,min=1,max=1000"`
	Fields          string `form:"fields" binding:"omitempty"`
	Filters         string `form:"filters" binding:"omitempty"`
	Company         string `form:"company" binding:"omitempty"`
}

// AssetSummary represents a simplified asset structure for listing
type AssetSummary struct {
	Name                    string  `json:"name"`
	AssetName               string  `json:"asset_name"`
	ItemCode                string  `json:"item_code"`
	ItemName                string  `json:"item_name"`
	Company                 string  `json:"company"`
	AssetCategory           string  `json:"asset_category"`
	Location                string  `json:"location"`
	Status                  string  `json:"status"`
	TotalAssetCost          float64 `json:"total_asset_cost"`
	ValueAfterDepreciation  float64 `json:"value_after_depreciation"`
	AccumulatedDepreciation float64 `json:"accumulated_depreciation"`
	PurchaseDate            string  `json:"purchase_date"`
}
