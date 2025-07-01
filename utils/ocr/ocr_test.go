package ocr

import (
	"testing"
)

func TestExtractFinancialData(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected map[string]string
	}{
		{
			name: "Invoice with complete data",
			text: `Invoice #: INV-2023-001
Date: 2023-07-15
From: ABC Company
To: XYZ Corporation
Amount: Rp 5,000,000
Tax: Rp 500,000
Total: Rp 5,500,000`,
			expected: map[string]string{
				"invoice_number": "INV-2023-001",
				"date":           "2023-07-15",
				"total_amount":   "5,500,000",
				"tax_amount":     "500,000",
				"vendor":         "ABC Company",
				"customer":       "XYZ Corporation",
			},
		},
		{
			name: "Receipt with minimal data",
			text: `Receipt
Date: 2023-08-01
Total: Rp 250,000`,
			expected: map[string]string{
				"date":         "2023-08-01",
				"total_amount": "250,000",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractFinancialData(tt.text)

			// Check that expected fields are present
			for key, expectedValue := range tt.expected {
				if value, exists := result[key].(string); !exists || value != expectedValue {
					t.Errorf("Expected %s = %s, got %v", key, expectedValue, result[key])
				}
			}
		})
	}
}

func TestSimulateOCR(t *testing.T) {
	service := NewOCRService("test-api-key")

	tests := []struct {
		filename      string
		shouldContain string
	}{
		{
			filename:      "/path/to/invoice_123.jpg",
			shouldContain: "Invoice #:",
		},
		{
			filename:      "/path/to/receipt_456.png",
			shouldContain: "Receipt #:",
		},
		{
			filename:      "/path/to/expense_789.jpg",
			shouldContain: "Expense Report",
		},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			text, err := service.simulateOCR(tt.filename)
			if err != nil {
				t.Fatalf("Error running simulateOCR: %v", err)
			}

			if text == "" {
				t.Error("Expected non-empty text")
			}

			if !contains(text, tt.shouldContain) {
				t.Errorf("Expected text to contain %q, got %q", tt.shouldContain, text)
			}
		})
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
