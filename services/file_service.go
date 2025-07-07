package services

import (
	"encoding/json"
	"finance-manager/models"
	"finance-manager/utils/excel"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileService handles file operations
type FileService struct {
	uploadDir          string
	apiURLOpenFile     string
	transactionService *TransactionService
}

// NewFileService creates a new file service
func NewFileService(uploadDir, apiURLOpenFile, _ string, transactionService *TransactionService) *FileService {
	// Ensure upload directory exists
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, os.ModePerm)
	}

	return &FileService{
		uploadDir:          uploadDir,
		apiURLOpenFile:     apiURLOpenFile,
		transactionService: transactionService,
	}
}

// SaveFile saves an uploaded file and returns the file info
func (s *FileService) SaveFile(file *multipart.FileHeader, transactionID uint, userID uint) (*models.DocumentFile, error) {
	// Generate a unique filename
	ext := filepath.Ext(file.Filename)
	origName := strings.TrimSuffix(filepath.Base(file.Filename), ext)
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%s_%d%s", origName, timestamp, ext)

	// Create the directory if it doesn't exist
	dirPath := filepath.Join(s.uploadDir, fmt.Sprintf("transaction_%d", transactionID))
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		os.MkdirAll(dirPath, os.ModePerm)
	}

	// Save the file
	filePath := filepath.Join(dirPath, filename)
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return nil, err
	}

	// Create file record
	docFile := &models.DocumentFile{
		TransactionID: transactionID,
		FileName:      filename,
		FileType:      file.Header.Get("Content-Type"),
		FilePath:      filePath,
		FileSize:      file.Size,
		UploadedBy:    userID,
	}

	return docFile, nil
}

// DeleteFile deletes a file
func (s *FileService) DeleteFile(filePath string) error {
	return os.Remove(filePath)
}

// OpenExternalFile opens a file from external storage API
func (s *FileService) OpenExternalFile(fileID string) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", s.apiURLOpenFile, fileID)

	// Make HTTP request to the external API
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to open file: status %d", resp.StatusCode)
	}

	// Read response body
	return io.ReadAll(resp.Body)
}

// ProcessImageToText returns file info for manual input (OCR removed)
func (s *FileService) ProcessImageToText(filePath string) (string, error) {
	// Simply return a message that this is an image file for manual processing
	return fmt.Sprintf("Image file: %s (will be processed manually by recorder)", filepath.Base(filePath)), nil
}

// ProcessSpreadsheet processes a spreadsheet file and extracts data
func (s *FileService) ProcessSpreadsheet(filePath string) ([]map[string]interface{}, error) {
	// Use the Excel utility to process the file
	data, err := excel.ProcessSpreadsheet(filePath)
	if err != nil {
		return nil, err
	}

	// Detect financial data columns
	columnMappings := excel.DetectFinancialData(data)

	// Detect table structures in the data
	tables := excel.DetectTableStructure(data)

	// Enhance the result with column mappings and table structure information
	result := map[string]interface{}{
		"data":           data,
		"column_mapping": columnMappings,
		"tables":         tables,
		"row_count":      len(data),
	}

	// Determine data type based on detected columns
	if _, hasDate := columnMappings["date"]; hasDate {
		if _, hasInvoice := columnMappings["invoice"]; hasInvoice {
			result["likely_type"] = "invoice_list"
		} else if _, hasAmount := columnMappings["amount"]; hasAmount {
			result["likely_type"] = "transaction_list"
		}
	}

	// Convert back to the expected format
	return []map[string]interface{}{result}, nil
}

// ConvertFileToJSON converts common file formats to JSON data
func (s *FileService) ConvertFileToJSON(filePath string) (string, error) {
	// Get file extension
	ext := strings.ToLower(filepath.Ext(filePath))

	var data interface{}
	var err error
	switch ext {
	case ".xlsx", ".xls", ".csv":
		data, err = s.ProcessSpreadsheet(filePath)
		if err != nil {
			return "", err
		}
	case ".jpg", ".jpeg", ".png", ".tiff", ".bmp":
		text, err := s.ProcessImageToText(filePath)
		if err != nil {
			return "", err
		}

		// Include file info for manual processing
		data = map[string]interface{}{
			"text": text,
			"note": "This image will be processed manually by recorder",
			"file_info": map[string]string{
				"name": filepath.Base(filePath),
				"type": "image",
			},
		}
	case ".pdf":
		// Get PDF info for manual processing
		pdfText, err := s.ProcessPDFToText(filePath)
		if err != nil {
			return "", err
		}

		// Include file info for manual processing
		data = map[string]interface{}{
			"text": pdfText,
			"note": "This PDF will be processed manually by recorder",
			"file_info": map[string]string{
				"name": filepath.Base(filePath),
				"type": "pdf",
			},
		}
	default:
		return "", fmt.Errorf("unsupported file format: %s", ext)
	}

	// Convert to JSON
	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

// SaveFileWithGTIP saves an uploaded file and returns the file info, using GTIP ID
func (s *FileService) SaveFileWithGTIP(file *multipart.FileHeader, transactionID uint, userID uint, gtipUserID string) (*models.DocumentFile, error) {
	// Generate a unique filename
	ext := filepath.Ext(file.Filename)
	origName := strings.TrimSuffix(filepath.Base(file.Filename), ext)
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%s_%d%s", origName, timestamp, ext)

	// Create the directory if it doesn't exist
	dirPath := filepath.Join(s.uploadDir, fmt.Sprintf("transaction_%d", transactionID))
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		os.MkdirAll(dirPath, os.ModePerm)
	}

	// Save the file
	filePath := filepath.Join(dirPath, filename)
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return nil, err
	}
	// Create file record
	docFile := &models.DocumentFile{
		TransactionID:    transactionID,
		FileName:         filename,
		FileType:         file.Header.Get("Content-Type"),
		FilePath:         filePath,
		FileSize:         file.Size,
		UploadedBy:       userID,
		UploadedByGTIPID: gtipUserID,
	}

	// Simpan dokumen ke database menggunakan TransactionService
	err = s.transactionService.SaveDocumentFile(docFile)
	if err != nil {
		return nil, fmt.Errorf("failed to save document file to database: %w", err)
	}

	return docFile, nil
}

// GetUploadDir returns the upload directory
func (s *FileService) GetUploadDir() string {
	return s.uploadDir
}
