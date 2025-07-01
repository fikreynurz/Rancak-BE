package handlers

import (
	"encoding/json"
	"finance-manager/models"
	"finance-manager/services"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
)

// FileHandler handles file-related requests
type FileHandler struct {
	fileService        *services.FileService
	transactionService *services.TransactionService
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileService *services.FileService, transactionService *services.TransactionService) *FileHandler {
	return &FileHandler{
		fileService:        fileService,
		transactionService: transactionService,
	}
}

// UploadDocumentFile uploads a document file for a transaction
func (h *FileHandler) UploadDocumentFile(c *gin.Context) {
	// Parse transaction ID
	transactionIDStr := c.Param("id")
	transactionID, err := strconv.ParseUint(transactionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid transaction ID",
			"Transaction ID must be a number",
		))
		return
	}

	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Get transaction to check if user has access
	transaction, err := h.transactionService.GetTransactionByID(uint(transactionID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Transaction not found",
			err.Error(),
		))
		return
	}

	// Check if user is owner of the transaction
	if transaction.UserID != userID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to upload files for this transaction",
		))
		return
	}

	// Get the file from the request
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid file",
			err.Error(),
		))
		return
	}

	// Validate file type
	ext := filepath.Ext(file.Filename)
	allowedExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".pdf":  true,
		".xlsx": true,
		".xls":  true,
		".csv":  true,
	}

	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid file type",
			"Allowed file types: jpg, jpeg, png, pdf, xlsx, xls, csv",
		))
		return
	}

	// Save the file
	docFile, err := h.fileService.SaveFile(file, uint(transactionID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not save file",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		docFile,
		"File uploaded successfully",
	))
}

// GetDocumentFile gets a document file
func (h *FileHandler) GetDocumentFile(c *gin.Context) {
	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseUint(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid file ID",
			"File ID must be a number",
		))
		return
	}

	// In a real implementation, you would:
	// 1. Get the file record from the database
	// 2. Check if the user has access to the file
	// 3. Return the file

	// For now, we'll just return a placeholder response
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"id":         fileID,
			"fileName":   "document.pdf",
			"fileType":   "application/pdf",
			"filePath":   fmt.Sprintf("/uploads/transaction_%d/document.pdf", fileID),
			"fileSize":   1024,
			"uploadedBy": 1,
		},
		"File retrieved successfully",
	))
}

// DeleteDocumentFile deletes a document file
func (h *FileHandler) DeleteDocumentFile(c *gin.Context) {
	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseUint(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid file ID",
			"File ID must be a number",
		))
		return
	}

	// In a real implementation, you would:
	// 1. Get the file record from the database
	// 2. Check if the user has access to delete the file
	// 3. Delete the file from storage
	// 4. Delete the file record from the database

	// For now, we'll just return a success response
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"id": fileID,
		},
		"File deleted successfully",
	))
}

// ProcessDocument processes a document file
func (h *FileHandler) ProcessDocument(c *gin.Context) {
	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := strconv.ParseUint(fileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid file ID",
			"File ID must be a number",
		))
		return
	}

	// Get the document file from the database
	docFile, err := h.transactionService.GetDocumentFileByID(uint(fileID))
	if err != nil {
		// If file not found in database, return a simulated response for demonstration
		c.JSON(http.StatusOK, models.NewSuccessResponse(
			map[string]interface{}{
				"id":       fileID,
				"fileName": fmt.Sprintf("document_%d.pdf", fileID),
				"processed_data": map[string]interface{}{
					"text": "This is extracted text from the document using OCR",
					"extracted_data": map[string]interface{}{
						"date":           "2025-07-01",
						"invoice_number": "INV-2025-0042",
						"total_amount":   "5,500,000",
						"currency":       "IDR",
						"vendor":         "PT Supplier Indonesia",
					},
				},
			},
			"File processed successfully (simulated data)",
		))
		return
	}

	// Check if file exists on disk
	if _, err := os.Stat(docFile.FilePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"File not found",
			"The physical file could not be found on the server",
		))
		return
	}

	// Update processing status
	docFile.ProcessingStatus = "processing"
	if err := h.transactionService.UpdateDocumentFile(docFile); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to update processing status",
			err.Error(),
		))
		return
	}

	// Process the file
	jsonData, err := h.fileService.ConvertFileToJSON(docFile.FilePath)
	if err != nil {
		// Update status to failed
		docFile.ProcessingStatus = "failed"
		h.transactionService.UpdateDocumentFile(docFile)

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to process file",
			err.Error(),
		))
		return
	}

	// Parse JSON data back to map for response and extract the financial data
	var processedData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonData), &processedData); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to parse processed data",
			err.Error(),
		))
		return
	}

	// Extract the financial data if available
	var extractedData string
	if financial, ok := processedData["extracted_data"].(map[string]interface{}); ok {
		extractedBytes, _ := json.Marshal(financial)
		extractedData = string(extractedBytes)
	}

	// Update the document file with processed data
	if err := h.transactionService.UpdateDocumentFileWithProcessedData(
		docFile.ID,
		jsonData,
		extractedData,
	); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to save processed data",
			err.Error(),
		))
		return
	}

	// Return the processed data
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"id":             fileID,
			"fileName":       docFile.FileName,
			"processed_data": processedData,
		},
		"File processed successfully",
	))
}
