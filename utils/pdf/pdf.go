package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"time"

	"github.com/gen2brain/go-fitz"
)

// ConvertPDFToImages converts a PDF file to JPEG images
func ConvertPDFToImages(pdfPath string) ([]string, error) {
	// Create a temporary directory for the images
	tempDir := filepath.Join(os.TempDir(), fmt.Sprintf("pdf_images_%d", time.Now().UnixNano()))
	if err := os.MkdirAll(tempDir, os.ModePerm); err != nil {
		return nil, err
	}

	// Open the PDF document
	doc, err := fitz.New(pdfPath)
	if err != nil {
		return nil, err
	}
	defer doc.Close()

	// Get the number of pages in the document
	numPages := doc.NumPage()

	var imagePaths []string

	// Extract each page as an image
	for pageIndex := 0; pageIndex < numPages; pageIndex++ {
		// Extract page as image
		img, err := doc.Image(pageIndex)
		if err != nil {
			return imagePaths, err
		}

		// Create output image file
		imagePath := filepath.Join(tempDir, fmt.Sprintf("page_%03d.jpg", pageIndex+1))
		imagePaths = append(imagePaths, imagePath)

		// Save the image as JPEG
		if err := saveImageAsJPEG(img, imagePath); err != nil {
			return imagePaths, err
		}
	}

	return imagePaths, nil
}

// saveImageAsJPEG saves an image as JPEG format
func saveImageAsJPEG(img image.Image, path string) error {
	// Create or overwrite the file
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// Encode and save the image
	opts := &jpeg.Options{Quality: 90}
	return jpeg.Encode(f, img, opts)
}

// ExtractTextFromPDF extracts text from a PDF by converting it to images and using OCR
func ExtractTextFromPDF(pdfPath string, ocrFunc func(string) (string, error)) (string, error) {
	// Convert PDF to images
	imagePaths, err := ConvertPDFToImages(pdfPath)
	if err != nil {
		return "", fmt.Errorf("failed to convert PDF to images: %w", err)
	}
	defer cleanupTempImages(imagePaths)

	// Process each image with OCR
	var fullText bytes.Buffer
	for i, imagePath := range imagePaths {
		text, err := ocrFunc(imagePath)
		if err != nil {
			return fullText.String(), fmt.Errorf("OCR failed on page %d: %w", i+1, err)
		}

		fullText.WriteString(fmt.Sprintf("--- Page %d ---\n", i+1))
		fullText.WriteString(text)
		fullText.WriteString("\n\n")
	}

	return fullText.String(), nil
}

// cleanupTempImages removes temporary image files
func cleanupTempImages(imagePaths []string) {
	// If there are no images, return
	if len(imagePaths) == 0 {
		return
	}

	// Delete the temporary directory containing the images
	tempDir := filepath.Dir(imagePaths[0])
	os.RemoveAll(tempDir)
}
