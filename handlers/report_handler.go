package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"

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

func (h *ReportHandler) GetFinancialReport(c *gin.Context) {
	company := c.Query("company")
	start := c.Query("from") // ex: "2025-07-01"
	end := c.Query("to")     // ex: "2025-07-31"

	data, err := h.erpNextService.GetProfitAndLossStatement(company, start, end)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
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
