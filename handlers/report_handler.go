package handlers

import (
	"finance-manager/middleware"
	"finance-manager/models"
	"finance-manager/services"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ReportHandler handles report-related requests
type ReportHandler struct {
	reportService      *services.ReportService
	erpNextService     *services.ERPNextService
	transactionService *services.TransactionService
}

// NewReportHandler creates a new report handler
func NewReportHandler(erpNextService *services.ERPNextService, reportService *services.ReportService, transactionService *services.TransactionService) *ReportHandler {
	return &ReportHandler{
		erpNextService:     erpNextService,
		reportService:      reportService,
		transactionService: transactionService,
	}
}

// GetFinancialReport is a unified handler for both P&L and Balance Sheet reports.
func (h *ReportHandler) GetFinancialReport(c *gin.Context) {
	// Get user GTIP ID from authentication token
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	userGTIPID := gtipID.(string)

	// Get user's company from database
	company, err := h.transactionService.GetCompanyByUserID(userGTIPID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Company not found for user: " + err.Error(), "code": "COMPANY_NOT_FOUND"})
		return
	}

	// --- LOGIKA BARU DIMULAI DI SINI ---

	// Get query parameters
	reportType := strings.ToUpper(c.Query("type")) // ex: "PL" or "BS"
	start := c.Query("from")                       // ex: "2025-07-01"
	end := c.Query("to")                           // ex: "2025-07-31"
	companyName := company.Name

	// Validate report type
	if reportType != "PL" && reportType != "BS" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or missing 'type' parameter. Use 'PL' for Profit & Loss or 'BS' for Balance Sheet.", "code": "INVALID_REPORT_TYPE"})
		return
	}

	// Validate date parameters based on report type
	if end == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required parameter: 'to' date is required for all reports.", "code": "MISSING_DATE_PARAMS"})
		return
	}
	if reportType == "PL" && start == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required parameter: 'from' date is required for Profit & Loss report.", "code": "MISSING_DATE_PARAMS"})
		return
	}
	if companyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Company name is empty. Please ensure company is properly configured.", "code": "EMPTY_COMPANY_NAME"})
		return
	}

	var financialData interface{}
	var reportErr error

	// Switch logic based on the requested report type
	switch reportType {
	case "PL":
		log.Printf("📊 Requesting P&L report from ERPNext for period %s to %s", start, end)
		plData, plErr := h.erpNextService.GetProfitAndLossStatement(companyName, start, end)
		if plErr != nil {
			reportErr = plErr
			break // Keluar dari switch untuk ditangani oleh error handler umum
		}

		// Logika fallback untuk P&L jika data kosong
		hasData := false
		if plData != nil && plData.Result != nil && len(plData.Result) > 0 {
			hasData = true
			log.Printf("✅ Standard P&L data retrieved successfully.")
		} else {
			log.Printf("⚠️ Standard P&L returned empty, attempting constructed P&L from GL...")
			constructedData, constructErr := h.erpNextService.ConstructProfitAndLossFromGL(companyName)
			if constructErr != nil {
				reportErr = constructErr
				break
			}

			// Transformasi data hasil konstruksi agar formatnya sama
			transformedData, transformedOK := transformConstructedPL(constructedData)
			if transformedOK {
				plData = transformedData
				hasData = true
			}
		}

		if hasData {
			financialData = plData
		}

	case "BS":
		log.Printf("📊 Requesting Balance Sheet report from ERPNext as of %s", end)
		// Memanggil service untuk Balance Sheet, menggunakan 'end' sebagai 'asOfDate'
		bsData, bsErr := h.erpNextService.GetBalanceSheet(companyName, end)
		if bsErr != nil {
			reportErr = bsErr
			break
		}
		financialData = bsData
	}

	// Penanganan Error Umum Setelah Switch
	if reportErr != nil {
		log.Printf("❌ ERPNext %s report error for company %s: %v", reportType, companyName, reportErr)
		c.JSON(http.StatusBadGateway, gin.H{
			"error":        "Failed to fetch financial report: " + reportErr.Error(),
			"code":         "ERPNEXT_ERROR",
			"company_name": companyName,
		})
		return
	}

	// Cek jika data akhir masih kosong
	if financialData == nil {
		log.Printf("❌ No financial data available for the specified criteria")
		c.JSON(http.StatusNotFound, gin.H{
			"error":        "No financial data available for the specified criteria",
			"code":         "NO_FINANCIAL_DATA",
			"company_name": companyName,
		})
		return
	}

	// Enhanced response with company information
	response := gin.H{
		"isSuccess":   true,
		"message":     "Financial report retrieved successfully",
		"report_type": reportType,
		"company_info": gin.H{
			"id":            company.ID,
			"name":          company.Name,
			"business_type": company.BusinessType,
			"user_gtip_id":  userGTIPID,
		},
		"report_period": gin.H{
			"from": start,
			"to":   end,
		},
		"data": financialData,
	}

	c.JSON(http.StatusOK, response)
}

func transformConstructedPL(constructedData map[string]interface{}) (*services.ProfitAndLossData, bool) {
	if constructedData == nil {
		return nil, false
	}
	if message, ok := constructedData["message"].(map[string]interface{}); ok {
		if doc, hasDoc := message["doc"]; hasDoc && doc != nil {
			if docMap, isMap := doc.(map[string]interface{}); isMap {
				totalIncome, _ := docMap["total_income"].(float64)
				totalExpenses, _ := docMap["total_expenses"].(float64)

				data := &services.ProfitAndLossData{
					Result: []map[string]interface{}{
						{"account": "Total Income", "amount": totalIncome, "indent": 0},
						{"account": "Total Expenses", "amount": totalExpenses, "indent": 0},
						{"account": "Net Profit/Loss", "amount": totalIncome - totalExpenses, "indent": 0},
					},
					Columns: []map[string]interface{}{
						{"fieldname": "account", "label": "Account", "width": 200},
						{"fieldname": "amount", "label": "Amount (IDR)", "width": 150, "fieldtype": "Currency"},
					},
				}
				log.Printf("✅ Constructed P&L data transformed successfully as fallback")
				return data, true
			}
		}
	}
	return nil, false
}

// TestPL tests P&L connection for debugging
func (h *ReportHandler) TestPL(c *gin.Context) {
	company := c.Query("company")
	if company == "" {
		company = "PT Expromt Bernada"
	}

	log.Printf("🧪 Testing P&L connection for company: %s", company)

	result, err := h.erpNextService.TestProfitAndLossConnection(company)
	if err != nil {
		log.Printf("❌ P&L test failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"company": company,
		})
		return
	}

	log.Printf("✅ P&L test successful for company: %s", company)
	c.JSON(http.StatusOK, gin.H{
		"company": company,
		"result":  result,
		"message": "P&L test completed",
	})
}

// ListERPNextCompanies lists all companies in ERPNext for debugging
func (h *ReportHandler) ListERPNextCompanies(c *gin.Context) {
	log.Printf("🔍 Listing all companies in ERPNext")

	companies, err := h.erpNextService.ListAllCompanies()
	if err != nil {
		log.Printf("❌ Failed to list companies: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	log.Printf("✅ Found %d companies in ERPNext", len(companies))
	c.JSON(http.StatusOK, gin.H{
		"companies": companies,
		"count":     len(companies),
		"message":   "Companies listed successfully",
	})
}

// ListERPNextReports lists all P&L reports in ERPNext for debugging
func (h *ReportHandler) ListERPNextReports(c *gin.Context) {
	log.Printf("🔍 Listing all P&L reports in ERPNext")

	reports, err := h.erpNextService.ListAllReports()
	if err != nil {
		log.Printf("❌ Failed to list reports: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	log.Printf("✅ Found %d P&L reports in ERPNext", len(reports))
	c.JSON(http.StatusOK, gin.H{
		"reports": reports,
		"count":   len(reports),
		"message": "P&L reports listed successfully",
	})
}

// TestAccountStructure tests account structure for the company for debugging
func (h *ReportHandler) TestAccountStructure(c *gin.Context) {
	company := c.Query("company")
	if company == "" {
		company = "PT Expromt Bernada"
	}

	log.Printf("🔍 Testing account structure for company: %s", company)

	accounts, err := h.erpNextService.TestAccountStructure(company)
	if err != nil {
		log.Printf("❌ Failed to get account structure: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	log.Printf("✅ Found %d accounts for company: %s", len(accounts), company)
	c.JSON(http.StatusOK, gin.H{
		"company":  company,
		"accounts": accounts,
		"count":    len(accounts),
		"message":  "Account structure retrieved successfully",
	})
}

// TestTransactionData tests if there are any transactions for the company
func (h *ReportHandler) TestTransactionData(c *gin.Context) {
	company := c.Query("company")
	if company == "" {
		company = "PT Expromt Bernada"
	}

	log.Printf("🔍 Testing transaction data for company: %s", company)

	transactions, err := h.erpNextService.TestTransactionData(company)
	if err != nil {
		log.Printf("❌ Failed to get transaction data: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"company": company,
		"data":    transactions,
		"message": "Transaction data retrieved successfully",
	})
}

// TestGeneralLedger tests General Ledger report as alternative to P&L
func (h *ReportHandler) TestGeneralLedger(c *gin.Context) {
	company := c.Query("company")
	if company == "" {
		company = "PT Expromt Bernada"
	}

	log.Printf("🔍 Testing General Ledger report for company: %s", company)

	result, err := h.erpNextService.TestGeneralLedgerReport(company)
	if err != nil {
		log.Printf("❌ Failed to get GL report: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"company": company,
		"result":  result,
		"message": "General Ledger report test completed",
	})
}

// TestConstructedPL tests the constructed P&L report from GL data
func (h *ReportHandler) TestConstructedPL(c *gin.Context) {
	company := "PT Expromt Bernada" // hardcoded for testing

	log.Printf("🔨 Testing constructed P&L report for company: %s", company)

	result, err := h.erpNextService.ConstructProfitAndLossFromGL(company)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   err.Error(),
			"company": company,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"company": company,
		"result":  result,
		"message": "Constructed P&L report completed",
	})
}

// GetStatusReport gets a transaction status summary report
func (h *ReportHandler) GetStatusReport(c *gin.Context) {
	// Get user ID from context - we'll use this in the real implementation
	// but for now we'll just return placeholder data
	// The userID is intentionally not used in this placeholder implementation
	// userID := c.GetUint(models.GtipUserPkKey)

	// In a real implementation, this would call the ReportService
	// but for now we'll just return a placeholder

	statusSummary := map[string]int64{
		string(models.TransactionStatusPending):   5,
		string(models.TransactionStatusAssigned):  3,
		string(models.TransactionStatusRecorded):  2,
		string(models.TransactionStatusApproved):  1,
		string(models.TransactionStatusSubmitted): 1,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		statusSummary,
		"Status report generated successfully",
	))
}

// GetStockLedger handles stock ledger report requests
func (h *ReportHandler) GetStockLedger(c *gin.Context) {
	// Get user GTIP ID from authentication token
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"Authentication token is missing or invalid",
		))
		return
	}
	userGTIPID := gtipID.(string)

	// Get user's company from database
	company, err := h.transactionService.GetCompanyByUserID(userGTIPID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Company not found",
			"Company not found for user: "+err.Error(),
		))
		return
	}

	// Get query parameters
	fromDate := c.Query("from_date")
	toDate := c.Query("to_date")
	itemCode := c.Query("item_code")  // Optional
	warehouse := c.Query("warehouse") // Optional

	// Override company if provided in query (for admin/multi-company access)
	companyName := c.Query("company")
	if companyName == "" {
		companyName = company.Name
	}

	// Validate required parameters
	if fromDate == "" || toDate == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Missing required parameters",
			"from_date and to_date are required parameters",
		))
		return
	}

	log.Printf("🔍 Stock Ledger request: Company=%s, From=%s, To=%s, Item=%s, Warehouse=%s",
		companyName, fromDate, toDate, itemCode, warehouse)

	// Get stock ledger data from ERPNext
	stockLedgerData, err := h.erpNextService.GetStockLedger(companyName, fromDate, toDate, itemCode, warehouse)
	if err != nil {
		log.Printf("❌ Stock Ledger error: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve stock ledger",
			err.Error(),
		))
		return
	}

	log.Printf("✅ Stock Ledger retrieved successfully. Records: %d", len(stockLedgerData.Result))

	// Build response with metadata
	response := map[string]interface{}{
		"company":        companyName,
		"from_date":      fromDate,
		"to_date":        toDate,
		"item_code":      itemCode,
		"warehouse":      warehouse,
		"total_records":  len(stockLedgerData.Result),
		"execution_time": stockLedgerData.ExecutionTime,
		"data": map[string]interface{}{
			"result":         stockLedgerData.Result,
			"columns":        stockLedgerData.Columns,
			"chart":          stockLedgerData.Chart,
			"report_summary": stockLedgerData.ReportSummary,
			"message":        stockLedgerData.Message,
			"status":         stockLedgerData.Status,
		},
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		"Stock ledger retrieved successfully",
	))
}

// GetStockReport gets comprehensive stock report for a company
func (h *ReportHandler) GetStockReport(c *gin.Context) {
	// Get user roles to determine access level
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Check if user is a client (has RoleClient role)
	isClient := false
	for _, role := range userRoles {
		if role == middleware.RoleClient {
			isClient = true
			break
		}
	}

	var company string

	if isClient {
		// For clients, automatically detect their company
		gtipID, exists := c.Get(models.GtipUserIDKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
				http.StatusUnauthorized,
				"User not authenticated",
				"UNAUTHORIZED",
			))
			return
		}
		userGTIPID := gtipID.(string)

		// Get user's company from database
		userCompany, err := h.transactionService.GetCompanyByUserID(userGTIPID)
		if err != nil {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"Company not found for user",
				"COMPANY_NOT_FOUND",
			))
			return
		}

		company = userCompany.Name
		log.Printf("Client user %s accessing stock report for their company: %s", userGTIPID, company)
	} else {
		// For admin/recorder/reviewer, require company parameter
		company = c.Query("company")
		if company == "" {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Company parameter is required",
				"MISSING_COMPANY",
			))
			return
		}
		log.Printf("Non-client user accessing stock report for company: %s", company)
	}

	// Get optional date parameters
	var fromDate, toDate *time.Time

	if fromDateStr := c.Query("from_date"); fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			fromDate = &parsed
		} else {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid from_date format. Use YYYY-MM-DD",
				"INVALID_FROM_DATE",
			))
			return
		}
	}

	if toDateStr := c.Query("to_date"); toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			toDate = &parsed
		} else {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(
				http.StatusBadRequest,
				"Invalid to_date format. Use YYYY-MM-DD",
				"INVALID_TO_DATE",
			))
			return
		}
	}

	// Log the date range for debugging
	var fromDateStr, toDateStr string
	if fromDate != nil {
		fromDateStr = fromDate.Format("2006-01-02")
	}
	if toDate != nil {
		toDateStr = toDate.Format("2006-01-02")
	}

	log.Printf("Getting stock report for company: %s (from: %s, to: %s)", company, fromDateStr, toDateStr)

	// Get stock report from service
	stockReport, err := h.reportService.GetStockReport(company, fromDate, toDate)
	if err != nil {
		log.Printf("Error getting stock report: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve stock report",
			err.Error(),
		))
		return
	}

	// If no data found and we have date range, suggest trying with current date or broader range
	if stockReport.Summary.TotalItems == 0 && (fromDate != nil || toDate != nil) {
		log.Printf("⚠️ No data found for date range %s to %s for company %s", fromDateStr, toDateStr, company)

		// Add helpful message about date range
		if stockReport.Message == "" {
			stockReport.Message = fmt.Sprintf("No stock data found for the date range %s to %s. This could mean: 1) No stock transactions occurred in this period, 2) Stock balance is zero on the end date, 3) Try using current date or broader date range for more results.", fromDateStr, toDateStr)
		}
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		stockReport,
		"Stock report retrieved successfully",
	))
}

// GetStockLedgerReport gets stock ledger entries for specific item and company
func (h *ReportHandler) GetStockLedgerReport(c *gin.Context) {
	// Get required parameters
	company := c.Query("company")
	if company == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Company parameter is required",
			"MISSING_COMPANY",
		))
		return
	}

	itemCode := c.Query("item_code") // Optional

	// Parse date parameters
	var fromDate, toDate *time.Time

	if fromDateStr := c.Query("from_date"); fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			fromDate = &parsed
		}
	}

	if toDateStr := c.Query("to_date"); toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			toDate = &parsed
		}
	}

	log.Printf("Getting stock ledger report for company: %s, item: %s", company, itemCode)

	// Get stock ledger report from service
	ledgerEntries, err := h.reportService.GetStockLedgerReport(company, itemCode, fromDate, toDate)
	if err != nil {
		log.Printf("Error getting stock ledger report: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve stock ledger report",
			err.Error(),
		))
		return
	}

	response := map[string]interface{}{
		"company":   company,
		"item_code": itemCode,
		"from_date": fromDate,
		"to_date":   toDate,
		"entries":   ledgerEntries,
		"count":     len(ledgerEntries),
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		"Stock ledger report retrieved successfully",
	))
}

// GetAvailableYears provides available years for financial reports
// This helps frontend to validate date selections and prevent invalid year requests
func (h *ReportHandler) GetAvailableYears(c *gin.Context) {
	// Get user GTIP ID from authentication token
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	userGTIPID := gtipID.(string)

	// Get user's company from database
	company, err := h.transactionService.GetCompanyByUserID(userGTIPID)
	if err != nil {
		log.Printf("❌ Company not found for user %s: %v", userGTIPID, err)
		// Fallback to current year only if company not found
		currentYear := time.Now().Year()
		response := gin.H{
			"available_years": []int{currentYear},
			"current_year":    currentYear,
			"min_year":        currentYear,
			"max_year":        currentYear,
			"note":            "Using current year as fallback due to company lookup error",
		}
		c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Available years retrieved (fallback mode)"))
		return
	}

	// Get available fiscal years from ERPNext
	availableYears, err := h.erpNextService.GetAvailableFiscalYears(company.Name)
	if err != nil {
		log.Printf("❌ Failed to get fiscal years from ERPNext: %v", err)
		// Fallback to reasonable default range
		currentYear := time.Now().Year()
		minYear := currentYear - 2
		maxYear := currentYear

		var fallbackYears []int
		for year := minYear; year <= maxYear; year++ {
			fallbackYears = append(fallbackYears, year)
		}

		response := gin.H{
			"available_years": fallbackYears,
			"current_year":    currentYear,
			"min_year":        minYear,
			"max_year":        maxYear,
			"note":            fmt.Sprintf("Using fallback years (%d-%d) due to ERPNext error", minYear, maxYear),
		}
		c.JSON(http.StatusOK, models.NewSuccessResponse(response, "Available years retrieved (fallback mode)"))
		return
	}

	currentYear := time.Now().Year()
	var minYear, maxYear int

	if len(availableYears) > 0 {
		minYear = availableYears[0]
		maxYear = availableYears[len(availableYears)-1]
	} else {
		// If no years found, use current year as default
		minYear = currentYear
		maxYear = currentYear
		availableYears = []int{currentYear}
	}

	response := gin.H{
		"available_years": availableYears,
		"current_year":    currentYear,
		"min_year":        minYear,
		"max_year":        maxYear,
		"company":         company.Name,
		"note":            fmt.Sprintf("Fiscal years available for %s: %d entries", company.Name, len(availableYears)),
	}

	log.Printf("📅 Available years for company %s: %v (current: %d)", company.Name, availableYears, currentYear)

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		"Available years retrieved successfully from ERPNext",
	))
}
