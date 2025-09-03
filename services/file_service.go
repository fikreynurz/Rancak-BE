package services

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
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
	apiURLUploadFile   string
	securityKey        string
	transactionService *TransactionService
}

// generateSecurityKey creates a cryptographically secure random key
func generateSecurityKey() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

// processFileURL processes a file URL to ensure it has the correct format
// - Replaces {API_URL_OPEN_FILE} placeholder with the actual URL from environment
// - Adds the base URL for relative paths
func (s *FileService) processFileURL(fileURL string) string {
	if strings.Contains(fileURL, "{API_URL_OPEN_FILE}") {
		// Replace placeholder with actual URL from environment
		return strings.ReplaceAll(fileURL, "{API_URL_OPEN_FILE}", s.apiURLOpenFile)
	} else if !strings.HasPrefix(fileURL, "http://") && !strings.HasPrefix(fileURL, "https://") {
		// If it's just a relative path, add the base URL
		return s.apiURLOpenFile + "/" + fileURL
	}
	return fileURL
}

// NewFileService creates a new file service
func NewFileService(uploadDir, apiURLOpenFile, _ string, transactionService *TransactionService) *FileService {
	// Ensure upload directory exists (for legacy purposes and potential fallback)
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		os.MkdirAll(uploadDir, os.ModePerm)
	}

	// First check for a security key in environment variables (recommended for production)
	securityKey := os.Getenv("EXTERNAL_API_SECURITY_KEY")

	// If not found in environment, generate a secure random key
	if securityKey == "" {
		generatedKey, err := generateSecurityKey()
		if err != nil {
			// Fallback to a default key if generation fails - this should only be for development
			securityKey = "security-key"
			fmt.Println("Warning: Using default security key. This is not secure for production!")
		} else {
			securityKey = generatedKey
			fmt.Println("Generated a random security key. For production, set EXTERNAL_API_SECURITY_KEY environment variable.")
		}
	}

	return &FileService{
		uploadDir:          uploadDir,
		apiURLOpenFile:     apiURLOpenFile,
		apiURLUploadFile:   "http://192.168.102.10:3106/api/files",
		securityKey:        securityKey,
		transactionService: transactionService,
	}
}

// SaveFile saves an uploaded file and returns the file info
// Now uploads to external storage API instead of saving locally
func (s *FileService) SaveFile(file *multipart.FileHeader, transactionID uint, userID uint) (*models.DocumentFile, error) {
	// Generate a unique filename
	ext := filepath.Ext(file.Filename)
	origName := strings.TrimSuffix(filepath.Base(file.Filename), ext)
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%s_%d%s", origName, timestamp, ext)

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Read the file content into a buffer
	fileBuffer := bytes.Buffer{}
	if _, err = io.Copy(&fileBuffer, src); err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}

	// Encode file content as base64
	fileBase64 := base64.StdEncoding.EncodeToString(fileBuffer.Bytes())

	// Extract file type (extension without the dot)
	fileType := strings.TrimPrefix(ext, ".")

	// Use userID (userPk) as creatorPk - it should be a number, not a string

	// Prepare the request to the external storage API according to specifications
	requestBody, err := json.Marshal(map[string]interface{}{
		"bytes":     fileBase64,
		"appCode":   "RANC",
		"folder":    "rancak/dev",
		"fileType":  fileType,
		"creatorPk": userID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Send the request to the external storage API
	req, err := http.NewRequest("POST", s.apiURLUploadFile, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("security-key", s.securityKey) // Use generated security key

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request to storage API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("storage API returned error status: %d", resp.StatusCode)
	}

	// Parse the response according to the API specification
	var apiResponse struct {
		IsSuccess bool `json:"isSuccess"`
		Data      struct {
			ImageUrl string `json:"imageUrl"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %w", err)
	}

	if !apiResponse.IsSuccess {
		return nil, fmt.Errorf("storage API reported failure")
	}

	// Process the file URL to ensure it has the correct format
	filePath := s.processFileURL(apiResponse.Data.ImageUrl)

	// Create file record with the URL returned from the API
	docFile := &models.DocumentFile{
		TransactionID: transactionID,
		FileName:      filename,
		FileType:      file.Header.Get("Content-Type"),
		FilePath:      filePath,                // Store the complete URL
		FileSize:      int64(fileBuffer.Len()), // Use actual file buffer size instead of file.Size
		UploadedBy:    userID,
	}

	return docFile, nil
}

// DeleteFile deletes a file
func (s *FileService) DeleteFile(filePath string) error {
	// If it's an external URL, we can't delete it directly through the file system
	// Ideally, we would make an API call to the external storage to delete the file
	if strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://") {
		// For now, just return nil as if deletion was successful
		// In a real implementation, you would call the external API to delete the file
		return nil
	}

	// For local files (legacy support)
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
	// Check if the file is stored externally
	if strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://") {
		// For externally stored files, we can't process them directly
		// Instead, return information for manual processing

		// Try to determine the file type from the URL
		var fileType string
		if strings.Contains(filePath, ".pdf") {
			fileType = "pdf"
		} else if strings.Contains(filePath, ".xlsx") || strings.Contains(filePath, ".xls") || strings.Contains(filePath, ".csv") {
			fileType = "spreadsheet"
		} else if strings.Contains(filePath, ".jpg") || strings.Contains(filePath, ".jpeg") ||
			strings.Contains(filePath, ".png") || strings.Contains(filePath, ".tiff") || strings.Contains(filePath, ".bmp") {
			fileType = "image"
		} else {
			fileType = "unknown"
		}

		data := map[string]interface{}{
			"text": fmt.Sprintf("Externally stored file: %s", filePath),
			"note": "This file will be processed manually by recorder",
			"file_info": map[string]string{
				"name": filepath.Base(filePath),
				"type": fileType,
				"url":  filePath,
			},
		}

		jsonBytes, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return "", err
		}

		return string(jsonBytes), nil
	}

	// Process local files (legacy support)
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
// Now uploads to external storage API instead of saving locally
func (s *FileService) SaveFileWithGTIP(file *multipart.FileHeader, transactionID uint, userID uint, gtipUserID string) (*models.DocumentFile, error) {
	// Generate a unique filename
	ext := filepath.Ext(file.Filename)
	origName := strings.TrimSuffix(filepath.Base(file.Filename), ext)
	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%s_%d%s", origName, timestamp, ext)

	// Open the uploaded file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Read the file content into a buffer
	fileBuffer := bytes.Buffer{}
	if _, err = io.Copy(&fileBuffer, src); err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}

	// Debug: Log the actual file size
	actualFileSize := int64(fileBuffer.Len())
	fmt.Printf("📁 [SaveFileWithGTIP] File: %s, Buffer size: %d bytes, Header size: %d\n", filename, actualFileSize, file.Size)

	// Encode file content as base64
	fileBase64 := base64.StdEncoding.EncodeToString(fileBuffer.Bytes())

	// Extract file type (extension without the dot)
	fileType := strings.TrimPrefix(ext, ".")

	// Prepare the request to the external storage API according to specifications
	requestBody, err := json.Marshal(map[string]interface{}{
		"bytes":     fileBase64,
		"appCode":   "RANC",
		"folder":    "dev",
		"fileType":  fileType,
		"creatorPk": userID, // Use userID (numeric userPk) instead of gtipUserID
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Send the request to the external storage API
	req, err := http.NewRequest("POST", s.apiURLUploadFile, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("security-key", s.securityKey) // Use the generated security key

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request to storage API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("storage API returned error status: %d", resp.StatusCode)
	}

	// Parse the response according to the API specification
	var apiResponse struct {
		IsSuccess bool `json:"isSuccess"`
		Data      struct {
			ImageUrl string `json:"imageUrl"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, fmt.Errorf("failed to decode API response: %w", err)
	}

	if !apiResponse.IsSuccess {
		return nil, fmt.Errorf("storage API reported failure")
	}

	// Process the file URL to ensure it has the correct format
	filePath := s.processFileURL(apiResponse.Data.ImageUrl)

	// Create file record with the URL returned from the API
	docFile := &models.DocumentFile{
		TransactionID:    transactionID,
		FileName:         filename,
		FileType:         file.Header.Get("Content-Type"),
		FilePath:         filePath,                // Store the complete URL
		FileSize:         int64(fileBuffer.Len()), // Use actual file buffer size instead of file.Size
		UploadedBy:       userID,
		UploadedByGTIPID: gtipUserID,
	}

	// Debug: Log before saving to database
	fmt.Printf("📁 [SaveFileWithGTIP] About to save to DB - File: %s, Size: %d\n", docFile.FileName, docFile.FileSize)

	// Save document to database using TransactionService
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
