package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"log"
	"net/http"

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

func (h *ReportHandler) GetFinancialReport(c *gin.Context) {
	// Get user GTIP ID from authentication token
	gtipID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userGTIPID := gtipID.(string)

	// Get user's company from database using transaction service
	company, err := h.transactionService.GetCompanyByUserID(userGTIPID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Company not found for user: " + err.Error(),
			"code":  "COMPANY_NOT_FOUND",
		})
		return
	}

	// Use company name for ERPNext query
	companyName := company.Name
	start := c.Query("from") // ex: "2025-07-01"
	end := c.Query("to")     // ex: "2025-07-31"

	// Log the company information
	log.Printf("🏢 Getting financial report for company: %s (ID: %d, GTIP: %s)",
		companyName, company.ID, userGTIPID)

	// Validate date parameters
	if start == "" || end == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing required parameters: 'from' and 'to' date are required",
			"code":  "MISSING_DATE_PARAMS",
		})
		return
	}

	// Validate company name is not empty
	if companyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Company name is empty. Please ensure company is properly configured.",
			"code":  "EMPTY_COMPANY_NAME",
		})
		return
	}

	log.Printf("📊 Requesting P&L report from ERPNext for period %s to %s", start, end)

	// Get financial report from ERPNext using company name from user's relationship
	data, err := h.erpNextService.GetProfitAndLossStatement(companyName, start, end)
	if err != nil {
		log.Printf("❌ ERPNext P&L error for company %s: %v", companyName, err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error":        "Failed to fetch financial report: " + err.Error(),
			"code":         "ERPNEXT_ERROR",
			"company_name": companyName,
		})
		return
	}

	// Check if the standard P&L report returned null or empty data
	hasData := false
	if data != nil && data.Result != nil && len(data.Result) > 0 {
		hasData = true
		log.Printf("✅ Standard P&L data retrieved successfully. Results: %d, Columns: %d", len(data.Result), len(data.Columns))
	} else {
		log.Printf("⚠️ Standard P&L returned null/empty data, attempting constructed P&L from GL...")
	}

	// If standard P&L has no data, try constructed P&L from General Ledger
	if !hasData {
		constructedData, constructErr := h.erpNextService.ConstructProfitAndLossFromGL(companyName)
		if constructErr != nil {
			log.Printf("❌ Constructed P&L also failed: %v", constructErr)
			c.JSON(http.StatusBadGateway, gin.H{
				"error":        "Both standard and constructed P&L reports failed: " + constructErr.Error(),
				"code":         "ALL_PL_METHODS_FAILED",
				"company_name": companyName,
			})
			return
		}

		// Check if constructed P&L has data
		if constructedData != nil {
			if message, ok := constructedData["message"].(map[string]interface{}); ok {
				if doc, hasDoc := message["doc"]; hasDoc && doc != nil {
					log.Printf("✅ Constructed P&L data retrieved successfully as fallback")

					// Transform constructed data to match expected format
					if docMap, isMap := doc.(map[string]interface{}); isMap {
						totalIncome := 0.0
						totalExpenses := 0.0

						if income, ok := docMap["total_income"].(float64); ok {
							totalIncome = income
						}
						if expenses, ok := docMap["total_expenses"].(float64); ok {
							totalExpenses = expenses
						}

						// Create compatible data structure
						data = &services.ProfitAndLossData{
							Result: []map[string]interface{}{
								{
									"account": "Total Income",
									"amount":  totalIncome,
									"indent":  0,
								},
								{
									"account": "Total Expenses",
									"amount":  totalExpenses,
									"indent":  0,
								},
								{
									"account": "Net Profit/Loss",
									"amount":  totalIncome - totalExpenses,
									"indent":  0,
								},
							},
							Columns: []map[string]interface{}{
								{"fieldname": "account", "label": "Account", "width": 200},
								{"fieldname": "amount", "label": "Amount (IDR)", "width": 150, "fieldtype": "Currency"},
							},
						}
						hasData = true
					}
				}
			}
		}

		if !hasData {
			log.Printf("❌ Constructed P&L also returned no data")
			c.JSON(http.StatusNotFound, gin.H{
				"error":        "No financial data available for the specified period",
				"code":         "NO_FINANCIAL_DATA",
				"company_name": companyName,
				"period":       start + " to " + end,
			})
			return
		}
	}

	// Enhanced response with company information
	response := gin.H{
		"company_info": gin.H{
			"id":              company.ID,
			"name":            company.Name,
			"business_type":   company.BusinessType,
			"erp_next_synced": company.ERPNextSynced,
			"user_gtip_id":    userGTIPID,
		},
		"report_period": gin.H{
			"from": start,
			"to":   end,
		},
		"financial_data": data,
		"message":        "Financial report retrieved successfully for user's company",
	}

	c.JSON(http.StatusOK, response)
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
