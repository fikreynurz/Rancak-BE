package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// ReportHandler handles report-related requests
type ReportHandler struct {
	reportService  *services.ReportService
	erpNextService *services.ERPNextService
}

// NewReportHandler creates a new report handler
func NewReportHandler(erpNextService *services.ERPNextService, reportService *services.ReportService) *ReportHandler {
	return &ReportHandler{
		erpNextService: erpNextService,
		reportService:  reportService,
	}
}

// GetFinancialReport generates and retrieves a financial report
func (h *ReportHandler) GetFinancialReport(c *gin.Context) {
	// Parse input parameters
	reportType := c.DefaultQuery("type", "general_ledger")
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"Start date and end date are required",
		))
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"Invalid start date format. Use YYYY-MM-DD",
		))
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"Invalid end date format. Use YYYY-MM-DD",
		))
		return
	}

	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Generate report
	// In a real implementation, this would call the ReportService
	// but for now we'll just return a placeholder

	report := models.Report{
		UserID:      userID,
		ReportType:  reportType,
		StartDate:   startDate,
		EndDate:     endDate,
		FilePath:    "/reports/" + reportType + "_" + startDateStr + "_" + endDateStr + ".pdf",
		GeneratedAt: time.Now(),
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		report,
		"Report generated successfully",
	))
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
