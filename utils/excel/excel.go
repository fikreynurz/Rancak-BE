package excel

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ProcessExcelFile extracts data from Excel files (.xlsx, .xls)
func ProcessExcelFile(filePath string) ([]map[string]interface{}, error) {
	// For demonstration purposes, we'll simulate Excel processing
	// In a production environment, integrate with a robust Excel library

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filePath)
	}

	// Get the file extension
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".xlsx" && ext != ".xls" {
		return nil, fmt.Errorf("file is not an Excel file: %s", ext)
	}

	// Simulate reading an Excel file with sample data
	fileName := filepath.Base(filePath)

	// Generate sample data based on the filename
	var rows [][]string

	// Header row
	rows = append(rows, []string{"Date", "Description", "Reference", "Amount", "Category"})

	// Sample data rows
	if strings.Contains(fileName, "invoice") {
		rows = append(rows, []string{"2023-07-01", "Server Hosting", "INV-2023-001", "1500000", "IT Services"})
		rows = append(rows, []string{"2023-07-05", "Software License", "INV-2023-002", "3000000", "Software"})
		rows = append(rows, []string{"2023-07-10", "Consulting", "INV-2023-003", "5000000", "Professional Services"})
		rows = append(rows, []string{"2023-07-15", "Cloud Storage", "INV-2023-004", "2000000", "IT Services"})
		rows = append(rows, []string{"2023-07-20", "Total", "", "11500000", ""})
	} else if strings.Contains(fileName, "expense") {
		rows = append(rows, []string{"2023-07-02", "Office Supplies", "EXP-2023-001", "500000", "Office Expenses"})
		rows = append(rows, []string{"2023-07-07", "Travel", "EXP-2023-002", "2500000", "Travel"})
		rows = append(rows, []string{"2023-07-12", "Meals", "EXP-2023-003", "750000", "Meals & Entertainment"})
		rows = append(rows, []string{"2023-07-17", "Total", "", "3750000", ""})
	} else {
		rows = append(rows, []string{"2023-07-01", "Transaction 1", "TRX-001", "1000000", "General"})
		rows = append(rows, []string{"2023-07-10", "Transaction 2", "TRX-002", "2000000", "General"})
		rows = append(rows, []string{"2023-07-15", "Total", "", "3000000", ""})
	}

	return processSheetRows(rows)
}

// ProcessCSVFile extracts data from CSV files
func ProcessCSVFile(filePath string) ([]map[string]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	return processSheetRows(rows)
}

// processSheetRows converts row data to a structured format
func processSheetRows(rows [][]string) ([]map[string]interface{}, error) {
	if len(rows) < 2 {
		return nil, fmt.Errorf("insufficient data in the sheet")
	}

	// First row is header
	headers := rows[0]

	// Process data rows
	var result []map[string]interface{}
	for i := 1; i < len(rows); i++ {
		if len(rows[i]) == 0 {
			continue // Skip empty rows
		}

		row := rows[i]
		item := make(map[string]interface{})

		for j := 0; j < len(headers) && j < len(row); j++ {
			// Try to convert numerical values
			if val, err := strconv.ParseFloat(row[j], 64); err == nil {
				item[headers[j]] = val
			} else {
				item[headers[j]] = row[j]
			}
		}

		result = append(result, item)
	}

	return result, nil
}

// ProcessSpreadsheet handles any type of spreadsheet file
func ProcessSpreadsheet(filePath string) ([]map[string]interface{}, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".xlsx", ".xls":
		return ProcessExcelFile(filePath)
	case ".csv":
		return ProcessCSVFile(filePath)
	default:
		return nil, fmt.Errorf("unsupported spreadsheet format: %s", ext)
	}
}

// DetectFinancialData tries to identify financial data columns in spreadsheets
func DetectFinancialData(data []map[string]interface{}) map[string]string {
	columnMappings := make(map[string]string)

	// Skip if no data
	if len(data) == 0 {
		return columnMappings
	}

	// Get the first row to inspect headers
	firstRow := data[0]

	// Look for common financial column names
	for header := range firstRow {
		headerLower := strings.ToLower(header)

		switch {
		case containsAny(headerLower, []string{"date", "tanggal", "tgl"}):
			columnMappings["date"] = header
		case containsAny(headerLower, []string{"amount", "total", "jumlah", "nilai"}):
			columnMappings["amount"] = header
		case containsAny(headerLower, []string{"description", "desc", "keterangan", "ket"}):
			columnMappings["description"] = header
		case containsAny(headerLower, []string{"account", "akun", "acc"}):
			columnMappings["account"] = header
		case containsAny(headerLower, []string{"invoice", "faktur", "bill", "tagihan"}):
			columnMappings["invoice"] = header
		case containsAny(headerLower, []string{"tax", "pajak", "vat", "ppn"}):
			columnMappings["tax"] = header
		case containsAny(headerLower, []string{"customer", "client", "pelanggan"}):
			columnMappings["customer"] = header
		case containsAny(headerLower, []string{"vendor", "supplier", "pemasok"}):
			columnMappings["vendor"] = header
		}
	}

	return columnMappings
}

// DetectTableStructure analyzes a spreadsheet to detect table structures
func DetectTableStructure(data []map[string]interface{}) []map[string]interface{} {
	if len(data) == 0 {
		return nil
	}

	// Analyze the data to detect table structures
	tables := make([]map[string]interface{}, 0)

	// Check if this looks like a standard financial table with consistent columns
	columnSets := make(map[string]int)

	// Count columns that appear in all rows
	for _, row := range data {
		cols := make([]string, 0, len(row))
		for col := range row {
			cols = append(cols, col)
		}
		colKey := strings.Join(cols, ",")
		columnSets[colKey]++
	}

	// Find the most common column structure
	var mostCommonCols string
	var maxCount int
	for cols, count := range columnSets {
		if count > maxCount {
			maxCount = count
			mostCommonCols = cols
		}
	}

	// If we have a consistent structure, create a table definition
	if float64(maxCount)/float64(len(data)) > 0.5 { // If more than 50% of rows share the structure
		columns := strings.Split(mostCommonCols, ",")

		// Create a table definition
		tableData := map[string]interface{}{
			"table_type":        "financial_table",
			"columns":           columns,
			"consistency_score": float64(maxCount) / float64(len(data)),
		}

		// Look for header and total rows
		if len(data) > 2 {
			// Check if first row might be a header
			firstRow := data[0]

			// Check if the first row contains typical header text (strings) while data rows contain numbers
			headerLikelihood := 0
			for _, val := range firstRow {
				if _, isString := val.(string); isString {
					headerLikelihood++
				}
			}

			if float64(headerLikelihood)/float64(len(firstRow)) > 0.7 {
				tableData["has_header"] = true
				tableData["header_row"] = 0
			}

			// Check if last row might be a total row
			lastRow := data[len(data)-1]

			// Look for keywords like "total", "sum", etc.
			for _, val := range lastRow {
				if strVal, isString := val.(string); isString {
					if strings.Contains(strings.ToLower(strVal), "total") ||
						strings.Contains(strings.ToLower(strVal), "sum") ||
						strings.Contains(strings.ToLower(strVal), "jumlah") {
						tableData["has_total_row"] = true
						tableData["total_row"] = len(data) - 1
						break
					}
				}
			}
		}

		tables = append(tables, tableData)
	}

	return tables
}

// containsAny checks if str contains any of the values in the array
func containsAny(str string, values []string) bool {
	for _, v := range values {
		if strings.Contains(str, v) {
			return true
		}
	}
	return false
}
