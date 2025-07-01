package services

import (
	"finance-manager/utils/pdf"
)

// ProcessPDFToText processes a PDF file and extracts text
func (s *FileService) ProcessPDFToText(filePath string) (string, error) {
	// Use the PDF package to extract text via OCR
	return pdf.ExtractTextFromPDF(filePath, s.ocrService.ExtractText)
}
