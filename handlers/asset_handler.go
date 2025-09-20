package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AssetHandler struct {
	AssetService       *services.AssetService
	TransactionService *services.TransactionService
}

func NewAssetHandler(assetService *services.AssetService, transactionService *services.TransactionService) *AssetHandler {
	return &AssetHandler{
		AssetService:       assetService,
		TransactionService: transactionService,
	}
}

// GetAssets retrieves a list of assets with optional filtering and pagination
// @Summary Get list of assets
// @Description Retrieve assets from ERPNext with optional filtering by company, search term, and pagination
// @Tags assets
// @Accept json
// @Produce json
// @Param limit_start query int false "Offset for pagination (default: 0)"
// @Param limit_page_length query int false "Number of items per page (default: 20, max: 1000)"
// @Param company query string false "Filter by company name"
// @Param search query string false "Search term for asset name, item code, or item name"
// @Param fields query string false "Custom fields to retrieve (JSON array format)"
// @Param filters query string false "Custom filters (ERPNext filter format)"
// @Param summary query bool false "Return simplified asset summary (default: false)"
// @Success 200 {object} models.AssetListResponse "Successfully retrieved assets"
// @Failure 400 {object} utils.ErrorResponse "Invalid request parameters"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /assets [get]
func (h *AssetHandler) GetAssets(c *gin.Context) {
	var req models.AssetListRequest

	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid query parameters",
			err.Error(),
		))
		return
	}

	// Get authenticated user's GTIP ID
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Authentication required to access assets",
		))
		return
	}

	// Get user's company to filter assets
	userCompany, err := h.TransactionService.GetCompanyByUserID(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"No company found for user",
			"User must have a company to access assets",
		))
		return
	}

	// Override any company filter with user's company for security
	req.Company = userCompany.Name

	// Handle search parameter
	searchTerm := c.Query("search")
	summary := c.Query("summary") == "true"

	// If search term is provided, use search function
	if searchTerm != "" {
		response, err := h.AssetService.SearchAssets(searchTerm, req.Company, req.LimitPageLength, req.LimitStart)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
				http.StatusInternalServerError,
				"Failed to search assets",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Assets retrieved successfully"))
		return
	}

	// If summary is requested, return simplified data
	if summary {
		summaries, err := h.AssetService.GetAssetSummaryList(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
				http.StatusInternalServerError,
				"Failed to retrieve asset summaries",
				err.Error(),
			))
			return
		}

		c.JSON(http.StatusOK, models.NewSuccessResponse(map[string]interface{}{
			"data": summaries,
		}, "Asset summaries retrieved successfully"))
		return
	}

	// Standard asset list retrieval
	response, err := h.AssetService.GetAssetList(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve assets",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Assets retrieved successfully"))
}

// GetAssetDetail retrieves detailed information about a specific asset
// @Summary Get asset details
// @Description Retrieve detailed information about a specific asset by its name/ID
// @Tags assets
// @Accept json
// @Produce json
// @Param assetName path string true "Asset name/ID"
// @Success 200 {object} models.AssetDetailResponse "Successfully retrieved asset details"
// @Failure 400 {object} utils.ErrorResponse "Asset name is required"
// @Failure 404 {object} utils.ErrorResponse "Asset not found"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /assets/{assetName} [get]
func (h *AssetHandler) GetAssetDetail(c *gin.Context) {
	assetName := c.Param("assetName")

	if assetName == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Asset name is required",
			"Asset name parameter is missing",
		))
		return
	}

	// Get authenticated user's GTIP ID
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Authentication required to access asset details",
		))
		return
	}

	// Get user's company to validate access
	userCompany, err := h.TransactionService.GetCompanyByUserID(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"No company found for user",
			"User must have a company to access asset details",
		))
		return
	}

	response, err := h.AssetService.GetAssetDetail(assetName)
	if err != nil {
		// Check if it's a not found error
		if err.Error() == "asset not found" {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"Asset not found",
				err.Error(),
			))
			return
		}
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve asset details",
			err.Error(),
		))
		return
	}

	// Verify that the asset belongs to the user's company
	if response.Data.Company != userCompany.Name {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"Asset does not belong to your company",
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Asset details retrieved successfully"))
}

// GetAssetsByCompany retrieves assets filtered by company
// @Summary Get assets by company
// @Description Retrieve assets filtered by a specific company with pagination
// @Tags assets
// @Accept json
// @Produce json
// @Param company path string true "Company name"
// @Param limit query int false "Number of items per page (default: 20, max: 1000)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Success 200 {object} models.AssetListResponse "Successfully retrieved company assets"
// @Failure 400 {object} utils.ErrorResponse "Invalid parameters"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /assets/company/{company} [get]
func (h *AssetHandler) GetAssetsByCompany(c *gin.Context) {
	company := c.Param("company")
	if company == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Company name is required",
			"Company parameter is missing",
		))
		return
	}

	// Get authenticated user's GTIP ID
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Authentication required to access company assets",
		))
		return
	}

	// Get user's company to validate access
	userCompany, err := h.TransactionService.GetCompanyByUserID(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"No company found for user",
			"User must have a company to access assets",
		))
		return
	}

	// Verify that the requested company matches user's company
	if company != userCompany.Name {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You can only access assets from your own company",
		))
		return
	}

	// Parse pagination parameters
	limit := 20 // default
	offset := 0 // default

	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 1000 {
			limit = parsedLimit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	response, err := h.AssetService.GetAssetsByCompany(company, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve company assets",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Company assets retrieved successfully"))
}

// SearchAssets searches for assets based on search criteria
// @Summary Search assets
// @Description Search for assets by name, item code, or item name with optional company filtering
// @Tags assets
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param company query string false "Filter by company name"
// @Param limit query int false "Number of items per page (default: 20, max: 1000)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Success 200 {object} models.AssetListResponse "Successfully retrieved search results"
// @Failure 400 {object} utils.ErrorResponse "Search query is required"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /assets/search [get]
func (h *AssetHandler) SearchAssets(c *gin.Context) {
	searchTerm := c.Query("q")
	if searchTerm == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Search query is required",
			"Query parameter 'q' is missing",
		))
		return
	}

	// Get authenticated user's GTIP ID
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Authentication required to search assets",
		))
		return
	}

	// Get user's company to filter search results
	userCompany, err := h.TransactionService.GetCompanyByUserID(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"No company found for user",
			"User must have a company to search assets",
		))
		return
	}

	// Override any company filter with user's company for security
	company := userCompany.Name

	// Parse pagination parameters
	limit := 20 // default
	offset := 0 // default

	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 1000 {
			limit = parsedLimit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	response, err := h.AssetService.SearchAssets(searchTerm, company, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to search assets",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Asset search completed successfully"))
}

// GetAssetSummaries retrieves simplified asset information
// @Summary Get asset summaries
// @Description Retrieve simplified asset information for listing views
// @Tags assets
// @Accept json
// @Produce json
// @Param limit_start query int false "Offset for pagination (default: 0)"
// @Param limit_page_length query int false "Number of items per page (default: 20, max: 1000)"
// @Param company query string false "Filter by company name"
// @Param filters query string false "Custom filters (ERPNext filter format)"
// @Success 200 {array} models.AssetSummary "Successfully retrieved asset summaries"
// @Failure 400 {object} utils.ErrorResponse "Invalid request parameters"
// @Failure 500 {object} utils.ErrorResponse "Internal server error"
// @Router /assets/summaries [get]
func (h *AssetHandler) GetAssetSummaries(c *gin.Context) {
	var req models.AssetListRequest

	// Bind query parameters
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid query parameters",
			err.Error(),
		))
		return
	}

	// Get authenticated user's GTIP ID
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Authentication required to access asset summaries",
		))
		return
	}

	// Get user's company to filter summaries
	userCompany, err := h.TransactionService.GetCompanyByUserID(gtipID.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"No company found for user",
			"User must have a company to access asset summaries",
		))
		return
	}

	// Override any company filter with user's company for security
	req.Company = userCompany.Name

	summaries, err := h.AssetService.GetAssetSummaryList(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve asset summaries",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(map[string]interface{}{
		"data": summaries,
	}, "Asset summaries retrieved successfully"))
}
