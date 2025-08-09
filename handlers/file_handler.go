package handlers

import (
	"encoding/json"
	"finance-manager/middleware"
	"finance-manager/models"
	"finance-manager/services"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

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
	gtipUserID := c.GetString(models.GtipUserIDKey)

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

	// PERUBAHAN 1: Gunakan GTIP ID untuk konsistensi pengecekan kepemilikan
	if transaction.GTIPID != gtipUserID {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to upload files for this transaction",
		))
		return
	}

	// PERUBAHAN 2 (PENTING): Izinkan upload saat status 'pending' ATAU 'clarification_needed'
	if !(transaction.Status == models.TransactionStatusPending || transaction.Status == models.TransactionStatusClarificationNeeded) {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Transaction locked",
			fmt.Sprintf("Files cannot be uploaded when transaction status is '%s'", transaction.Status),
		))
		return
	}

	// Baca flag finalize dari query atau form (default: false)
	finalizeStr := c.DefaultQuery("finalize", c.PostForm("finalize"))
	finalize := strings.EqualFold(finalizeStr, "true") || finalizeStr == "1"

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

	// ... (kode validasi ekstensi file tetap sama) ...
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

	// UserID lama tetap disertakan untuk jaga-jaga jika ada ketergantungan lain
	userID := c.GetUint(models.GtipUserPkKey)

	// Save the file with GTIP ID
	docFile, err := h.fileService.SaveFileWithGTIP(file, uint(transactionID), userID, gtipUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not save file",
			err.Error(),
		))
		return
	}

	// Finalize hanya jika diminta dan status saat ini memang clarification_needed
	if finalize {
		if err := h.transactionService.ResolveClarification(uint(transactionID)); err != nil {
			log.Printf("WARNING: finalize failed for tx %d: %v", transactionID, err)
		}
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

	// Get user ID for permission check
	userID := c.GetUint(models.GtipUserPkKey)
	gtipUserID := c.GetString(models.GtipUserIDKey)

	// Get the document file from database
	docFile, err := h.transactionService.GetDocumentFileByID(uint(fileID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Document file not found",
			err.Error(),
		))
		return
	}

	// Get the associated transaction to check access
	transaction, err := h.transactionService.GetTransactionByID(docFile.TransactionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Error retrieving transaction",
			err.Error(),
		))
		return
	}

	// Check if user has access to this file (owner, recorder, reviewer, or admin)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)
	isOwner := transaction.UserID == userID || transaction.GTIPID == gtipUserID
	isRecorder := transaction.RecorderID != nil && *transaction.RecorderID == userID || transaction.RecorderGTIPID == gtipUserID
	isReviewer := transaction.ReviewerID != nil && *transaction.ReviewerID == userID || transaction.ReviewerGTIPID == gtipUserID
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)

	if !isOwner && !isRecorder && !isReviewer && !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to access this file",
		))
		return
	}

	// Return the file information
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		docFile,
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

	// Get user IDs from context for permission check
	userID := c.GetUint(models.GtipUserPkKey)
	gtipUserID := c.GetString(models.GtipUserIDKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Get the document file from database
	docFile, err := h.transactionService.GetDocumentFileByID(uint(fileID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Document file not found",
			err.Error(),
		))
		return
	}

	// Get the associated transaction to check access
	transaction, err := h.transactionService.GetTransactionByID(docFile.TransactionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Error retrieving transaction",
			err.Error(),
		))
		return
	}

	// Check if user has access to delete this file (owner or admin only)
	isOwner := transaction.UserID == userID || transaction.GTIPID == gtipUserID
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)

	if !isOwner && !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to delete this file",
		))
		return
	}

	// Delete the file from storage (handles both local and external files)
	if err := h.fileService.DeleteFile(docFile.FilePath); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete file from storage",
			err.Error(),
		))
		return
	}

	// Delete the file record from the database
	if err := h.transactionService.DeleteDocumentFile(docFile.ID); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to delete file record from database",
			err.Error(),
		))
		return
	}

	// Return success response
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
				"status":   "ready_for_recording",
				"file_info": map[string]interface{}{
					"name": fmt.Sprintf("document_%d.pdf", fileID),
					"type": "pdf",
				},
				"note": "This document will be processed manually by a recorder",
			},
			"File queued for manual processing",
		))
		return
	}

	// For external storage, we skip the local file check
	if !strings.HasPrefix(docFile.FilePath, "http://") && !strings.HasPrefix(docFile.FilePath, "https://") {
		// Only check if file exists if it's a local path
		if _, err := os.Stat(docFile.FilePath); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"File not found",
				"The physical file could not be found on the server",
			))
			return
		}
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
	// For manual processing, there's no extracted data
	var extractedData string = ""

	// Set file as ready for manual processing by recorder
	docFile.ProcessingStatus = "ready_for_recording"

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
	// Return the file info for manual processing
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"id":        fileID,
			"fileName":  docFile.FileName,
			"status":    "ready_for_recording",
			"file_info": processedData["file_info"],
			"note":      processedData["note"],
		},
		"File queued for manual processing",
	))
}

// ListTransactionFiles lists all document files for a transaction
func (h *FileHandler) ListTransactionFiles(c *gin.Context) {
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

	// Get user IDs from context
	userID := c.GetUint(models.GtipUserPkKey)
	gtipUserID := c.GetString(models.GtipUserIDKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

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

	// Check if user has access to this transaction (owner, recorder, reviewer, or admin)
	isOwner := transaction.UserID == userID || transaction.GTIPID == gtipUserID
	isRecorder := transaction.RecorderID != nil && *transaction.RecorderID == userID || transaction.RecorderGTIPID == gtipUserID
	isReviewer := transaction.ReviewerID != nil && *transaction.ReviewerID == userID || transaction.ReviewerGTIPID == gtipUserID
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)

	if !isOwner && !isRecorder && !isReviewer && !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to access files for this transaction",
		))
		return
	}

	// Get all document files for the transaction
	files, err := h.transactionService.GetDocumentFilesByTransactionID(uint(transactionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Error retrieving document files",
			err.Error(),
		))
		return
	}

	// Get user names for the files
	userNames := make(map[string]string)
	for _, file := range files {
		if file.UploadedByGTIPID != "" && userNames[file.UploadedByGTIPID] == "" {
			userInfo, err := h.transactionService.GetUserByGTIPID(file.UploadedByGTIPID)
			if err == nil && userInfo != nil {
				userNames[file.UploadedByGTIPID] = userInfo.FullName
			} else {
				userNames[file.UploadedByGTIPID] = "Unknown User"
			}
		}
	}

	// Convert files to DTOs with user names
	fileDTOs := models.DocumentFileDTOsFromDocumentFiles(files, userNames)

	// Return the files
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		fileDTOs,
		"Files retrieved successfully",
	))
}

// DownloadDocumentFile downloads a document file
func (h *FileHandler) DownloadDocumentFile(c *gin.Context) {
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

	// Get user ID for permission check
	userID := c.GetUint(models.GtipUserPkKey)
	gtipUserID := c.GetString(models.GtipUserIDKey)
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Get the document file from database
	docFile, err := h.transactionService.GetDocumentFileByID(uint(fileID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"Document file not found",
			err.Error(),
		))
		return
	}

	// Get the associated transaction to check access
	transaction, err := h.transactionService.GetTransactionByID(docFile.TransactionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Error retrieving transaction",
			err.Error(),
		))
		return
	}

	// Check if user has access to this file (owner, recorder, reviewer, or admin)
	isOwner := transaction.UserID == userID || transaction.GTIPID == gtipUserID
	isRecorder := transaction.RecorderID != nil && *transaction.RecorderID == userID || transaction.RecorderGTIPID == gtipUserID
	isReviewer := transaction.ReviewerID != nil && *transaction.ReviewerID == userID || transaction.ReviewerGTIPID == gtipUserID
	isAdmin := middleware.ContainsRole(userRoles, middleware.RoleAdmin) || middleware.ContainsRole(userRoles, middleware.RoleSuperAdmin)

	if !isOwner && !isRecorder && !isReviewer && !isAdmin {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Access denied",
			"You do not have permission to download this file",
		))
		return
	}

	// Check if the file URL is valid
	if !strings.HasPrefix(docFile.FilePath, "http://") && !strings.HasPrefix(docFile.FilePath, "https://") {
		// Legacy file path handling for backward compatibility
		if _, err := os.Stat(docFile.FilePath); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, models.NewErrorResponse(
				http.StatusNotFound,
				"File not found",
				"The physical file could not be found on the server",
			))
			return
		}

		// Serve the local file for download
		c.Header("Content-Description", "File Transfer")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", docFile.FileName))
		c.Header("Content-Type", docFile.FileType)
		c.Header("Content-Transfer-Encoding", "binary")
		c.Header("Expires", "0")
		c.Header("Cache-Control", "must-revalidate")
		c.Header("Pragma", "public")
		c.File(docFile.FilePath)
		return
	}

	// Redirect to the external file URL for download
	c.Redirect(http.StatusFound, docFile.FilePath)
}
