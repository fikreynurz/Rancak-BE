package services

import (
	"finance-manager/models"
	"time"

	"gorm.io/gorm"
)

// ReportService handles report operations
type ReportService struct {
	db             *gorm.DB
	erpNextService *ERPNextService
}

// NewReportService creates a new report service
func NewReportService(db *gorm.DB, erpNextService *ERPNextService) *ReportService {
	return &ReportService{db: db, erpNextService: erpNextService}
}

// GenerateFinancialReport generates a financial report for a user
func (s *ReportService) GenerateFinancialReport(userID uint, reportType string, startDate, endDate time.Time) (*models.Report, error) {
	// Create the report record
	report := &models.Report{
		UserID:      userID,
		ReportType:  reportType,
		StartDate:   startDate,
		EndDate:     endDate,
		GeneratedAt: time.Now(),
	}
	// Get user information for filtering
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	// Format dates for ERPNext
	fromDate := startDate.Format("2006-01-02")
	toDate := endDate.Format("2006-01-02")

	// Get fiscal year (assuming calendar year)
	fiscalYear := startDate.Format("2006")

	var err error

	// Generate the actual report based on type
	switch reportType {
	case "general_ledger":
		// Build filters based on user's tenant
		filters := map[string]interface{}{
			"company": user.TenantName, // Gunakan tenant name sebagai pengganti company
		}

		// Call ERPNext service
		_, err = s.erpNextService.GetGeneralLedger(fromDate, toDate, filters)

	case "balance_sheet":
		_, err = s.erpNextService.GetFinancialStatements("balance_sheet", fromDate, fiscalYear)

	case "profit_loss":
		_, err = s.erpNextService.GetFinancialStatements("profit_loss", fromDate, fiscalYear)

	case "cash_flow":
		_, err = s.erpNextService.GetFinancialStatements("cash_flow", fromDate, fiscalYear)

	default:
		// For other report types, you might implement custom logic here
	}

	if err != nil {
		return nil, err
	}

	// In a real implementation, you would:
	// 1. Format the data into a nice report
	// 2. Save it as a file (PDF, Excel, etc.)
	// 3. Store the file path in the report record

	// For now, we'll just store a placeholder path
	report.FilePath = "/reports/" + reportType + "_" + fromDate + "_" + toDate + ".pdf"

	// Save the report in the database
	if err := s.db.Create(report).Error; err != nil {
		return nil, err
	}

	return report, nil
}

// GetUserReports gets reports for a user
func (s *ReportService) GetUserReports(userID uint, page, pageSize int) ([]models.Report, int64, error) {
	var reports []models.Report
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.Report{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated reports
	err := s.db.Where("user_id = ?", userID).
		Order("generated_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&reports).Error

	return reports, total, err
}

// GetReportByID gets a report by ID
func (s *ReportService) GetReportByID(id uint) (*models.Report, error) {
	var report models.Report
	err := s.db.First(&report, id).Error
	return &report, err
}

// GetTransactionStatusSummary gets a summary of transaction statuses
func (s *ReportService) GetTransactionStatusSummary(userID uint) (map[string]int64, error) {
	var results []struct {
		Status string
		Count  int64
	}

	err := s.db.Model(&models.Transaction{}).
		Select("status, count(*) as count").
		Where("user_id = ?", userID).
		Group("status").
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	// Convert to map
	summary := make(map[string]int64)
	for _, result := range results {
		summary[result.Status] = result.Count
	}

	return summary, nil
}
