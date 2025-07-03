package services

import (
	"fmt"
	"path/filepath"
)

// ProcessPDFToText returns file info for manual input (OCR removed)
func (s *FileService) ProcessPDFToText(filePath string) (string, error) {
	// Simply return a message that this is a PDF file for manual processing
	return fmt.Sprintf("PDF file: %s (will be processed manually by recorder)", filepath.Base(filePath)), nil
}
