package pdf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertPDFToImages(t *testing.T) {
	// Skip if not in test environment
	if os.Getenv("RUN_PDF_TESTS") != "true" {
		t.Skip("Skipping PDF tests. Set RUN_PDF_TESTS=true to run")
	}

	// Create a test PDF file path
	testPDFPath := filepath.Join(os.TempDir(), "test_invoice.pdf")

	// Check if test file exists
	if _, err := os.Stat(testPDFPath); os.IsNotExist(err) {
		t.Skipf("Test PDF file not found at %s. Skipping test", testPDFPath)
		return
	}

	// Run the conversion
	imagePaths, err := ConvertPDFToImages(testPDFPath)
	if err != nil {
		t.Fatalf("Failed to convert PDF to images: %v", err)
	}

	// Check if images were created
	if len(imagePaths) == 0 {
		t.Error("No images were created from PDF")
	}

	// Clean up images
	for _, path := range imagePaths {
		os.Remove(path)
	}
}

func TestExtractTextFromPDF(t *testing.T) {
	// Skip if not in test environment
	if os.Getenv("RUN_PDF_TESTS") != "true" {
		t.Skip("Skipping PDF tests. Set RUN_PDF_TESTS=true to run")
	}

	// Create a test PDF file path
	testPDFPath := filepath.Join(os.TempDir(), "test_invoice.pdf")

	// Check if test file exists
	if _, err := os.Stat(testPDFPath); os.IsNotExist(err) {
		t.Skipf("Test PDF file not found at %s. Skipping test", testPDFPath)
		return
	}

	// Mock OCR function
	mockOCR := func(imagePath string) (string, error) {
		// Simple mock that returns a predefined text based on image filename
		filename := filepath.Base(imagePath)
		if strings.Contains(filename, "page_001") {
			return "This is page 1 of the invoice\nInvoice #: INV-2025-123\nDate: 2025-06-30", nil
		}
		return "This is another page with some text", nil
	}

	// Run the text extraction
	text, err := ExtractTextFromPDF(testPDFPath, mockOCR)
	if err != nil {
		t.Fatalf("Failed to extract text from PDF: %v", err)
	}

	// Check if we got some text
	if text == "" {
		t.Error("No text was extracted from the PDF")
	}

	// Check if we got the expected content
	if !strings.Contains(text, "Invoice #") {
		t.Error("Expected to find 'Invoice #' in extracted text")
	}
}

// TestPDFProcessingIntegration tests the full PDF processing pipeline
func TestPDFProcessingIntegration(t *testing.T) {
	// Skip if not in integration test environment
	if os.Getenv("RUN_INTEGRATION_TESTS") != "true" {
		t.Skip("Skipping integration tests. Set RUN_INTEGRATION_TESTS=true to run")
	}

	// This would be a more comprehensive test that would:
	// 1. Create or use a real PDF file
	// 2. Convert it to images
	// 3. Extract text using a real OCR function
	// 4. Parse the financial data
	// 5. Verify the extracted data against known values

	// Implementation would depend on having actual test files and possibly
	// external OCR services available during testing

	t.Skip("Integration test not implemented yet")
}
