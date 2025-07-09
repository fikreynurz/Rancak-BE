package models

import (
	"time"
)

// DocumentFileDTO adalah Data Transfer Object untuk dokumen file yang menyertakan nama lengkap uploader
type DocumentFileDTO struct {
	ID               uint       `json:"id"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	TransactionID    uint       `json:"transactionId"`
	UploadedByGTIPID string     `json:"uploadedByGtipId"`
	UploadedByName   string     `json:"uploadedByName"` // Nama lengkap pengguna yang mengupload
	FileName         string     `json:"fileName"`
	FileType         string     `json:"fileType"`
	FilePath         string     `json:"filePath"`
	FileSize         int64      `json:"fileSize"`
	UploadedBy       uint       `json:"uploadedBy"`
	ProcessedData    string     `json:"processedData"`
	ExtractedData    string     `json:"extractedData"`
	ProcessedAt      *time.Time `json:"processedAt"`
	ProcessingStatus string     `json:"processingStatus"`
}

// DocumentFileDTOFromDocumentFile mengkonversi DocumentFile menjadi DocumentFileDTO
func DocumentFileDTOFromDocumentFile(file DocumentFile, userNames map[string]string) DocumentFileDTO {
	return DocumentFileDTO{
		ID:               file.ID,
		CreatedAt:        file.CreatedAt,
		UpdatedAt:        file.UpdatedAt,
		TransactionID:    file.TransactionID,
		UploadedByGTIPID: file.UploadedByGTIPID,
		UploadedByName:   userNames[file.UploadedByGTIPID],
		FileName:         file.FileName,
		FileType:         file.FileType,
		FilePath:         file.FilePath,
		FileSize:         file.FileSize,
		UploadedBy:       file.UploadedBy,
		ProcessedData:    file.ProcessedData,
		ExtractedData:    file.ExtractedData,
		ProcessedAt:      file.ProcessedAt,
		ProcessingStatus: file.ProcessingStatus,
	}
}

// DocumentFileDTOsFromDocumentFiles mengkonversi slice DocumentFile menjadi slice DocumentFileDTO
func DocumentFileDTOsFromDocumentFiles(files []DocumentFile, userNames map[string]string) []DocumentFileDTO {
	dtos := make([]DocumentFileDTO, len(files))
	for i, file := range files {
		dtos[i] = DocumentFileDTOFromDocumentFile(file, userNames)
	}
	return dtos
}
