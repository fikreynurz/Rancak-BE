package ocr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// OCRService handles OCR operations
type OCRService struct {
	apiKey string
}

// NewOCRService creates a new OCR service
func NewOCRService(apiKey string) *OCRService {
	return &OCRService{
		apiKey: apiKey,
	}
}

// OCRResponse represents the response from the OCR API
type OCRResponse struct {
	ParsedResults []struct {
		TextOverlay struct {
			Lines []struct {
				Words []struct {
					WordText string  `json:"WordText"`
					Left     float64 `json:"Left"`
					Top      float64 `json:"Top"`
				} `json:"Words"`
				LineText string `json:"LineText"`
			} `json:"Lines"`
		} `json:"TextOverlay"`
		ParsedText string `json:"ParsedText"`
	} `json:"ParsedResults"`
	OCRExitCode  int    `json:"OCRExitCode"`
	ErrorMessage string `json:"ErrorMessage"`
	ErrorDetails string `json:"ErrorDetails"`
}

// ExtractText extracts text from an image using OCR
func (s *OCRService) ExtractText(imagePath string) (string, error) {
	// For a real implementation, we would use an OCR API like OCR.space
	// Here, we're simulating the call to the API

	// Check if the file exists
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		return "", fmt.Errorf("file does not exist: %s", imagePath)
	}

	// Check if the file is an image
	ext := strings.ToLower(filepath.Ext(imagePath))
	if !isImageFile(ext) {
		return "", fmt.Errorf("file is not an image: %s", ext)
	}

	// In a real implementation, you would call the OCR API here
	// For now, we'll use a simple simulation based on the file extension

	// Read the file to get its size (good practice to check before uploading)
	fileInfo, err := os.Stat(imagePath)
	if err != nil {
		return "", err
	}

	if fileInfo.Size() > 10*1024*1024 { // 10MB limit
		return "", fmt.Errorf("file size exceeds the 10MB limit")
	}

	// In production, you would call an actual OCR API like this:
	// return s.callOCRAPI(imagePath)

	// Simulated response for development
	return s.simulateOCR(imagePath)
}

// isImageFile checks if the file extension is an image type
func isImageFile(ext string) bool {
	imageExts := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".bmp":  true,
		".tiff": true,
		".gif":  true,
	}
	return imageExts[ext]
}

// simulateOCR simulates OCR processing based on the file name
// In a real implementation, this would be replaced with an API call
func (s *OCRService) simulateOCR(imagePath string) (string, error) {
	// Extract the filename without path
	fileName := filepath.Base(imagePath)
	fileName = strings.ToLower(fileName)

	// Get current date as reference
	currentTime := time.Now()
	currentYear := currentTime.Format("2006")
	currentMonth := currentTime.Format("01")

	// Create a random invoice/document number pattern
	randomNum := fmt.Sprintf("%03d", currentTime.Unix()%1000)

	// Simulate different results based on filename patterns
	switch {
	case strings.Contains(fileName, "invoice") || strings.Contains(fileName, "faktur"):
		return fmt.Sprintf(`PT. SUPPLIER INDONESIA
Jl. Industri Raya No. 123, Jakarta Selatan
Telp: +62 21 5551234

INVOICE
==============================
Invoice #: INV-%s/%s/%s
Date: %s
Due Date: %s
PO Number: PO-%s/%s

Sold To:
PT. CUSTOMER CORPORATION
Jl. Sudirman No. 45, Jakarta Pusat

Items:
--------------------------------------------
1. Consulting Services         Rp 15,000,000
2. Software Development        Rp 25,000,000
3. Maintenance (1 year)        Rp 10,000,000
--------------------------------------------
Subtotal                       Rp 50,000,000
Tax (11%%)                      Rp  5,500,000
--------------------------------------------
TOTAL                          Rp 55,500,000

Payment Method: Bank Transfer
Bank Account: BCA 123-456789-0
Account Name: PT. SUPPLIER INDONESIA

Terms and Conditions:
1. Payment due within 30 days
2. Please include invoice number in your payment reference`,
			currentYear, currentMonth, randomNum,
			currentTime.Format("2006-01-02"),
			currentTime.AddDate(0, 1, 0).Format("2006-01-02"),
			currentYear, randomNum), nil

	case strings.Contains(fileName, "receipt") || strings.Contains(fileName, "kwitansi"):
		return fmt.Sprintf(`TOKO ELEKTRONIK JAYA
Jl. Mangga Dua Raya No. 88, Jakarta Utara
Telp: +62 21 6991234

RECEIPT / KWITANSI
==============================
Receipt #: REC-%s-%s
Date: %s
Cashier: Budi

Items:
--------------------------------------------
1. Laptop ASUS ZenBook     1x  Rp 15,500,000
2. Mouse Wireless          2x  Rp    250,000
3. Keyboard Mechanical     1x  Rp    850,000
4. USB-C Hub               1x  Rp    350,000
--------------------------------------------
Subtotal                       Rp 16,950,000
Discount (5%%)                  Rp    847,500
Tax (11%%)                      Rp  1,771,275
--------------------------------------------
TOTAL                          Rp 17,873,775

Payment Method: Credit Card
Card: VISA **** 5678
Auth Code: 123456

Thank you for shopping with us!`,
			currentYear, randomNum,
			currentTime.Format("2006-01-02")), nil

	case strings.Contains(fileName, "expense") || strings.Contains(fileName, "biaya"):
		return fmt.Sprintf(`EXPENSE REPORT
==============================
Report #: EXP-%s-%s
Date Submitted: %s
Employee: John Doe
Employee ID: EMP-2021-045
Department: IT Development

Expenses:
--------------------------------------------
1. Business Trip to Jakarta
   Date: %s
   Transportation:
   - Flight tickets      Rp 2,500,000
   - Taxi                Rp   350,000
   Accommodation:
   - Hotel (3 nights)    Rp 3,000,000
   Meals:                Rp   750,000
   
2. Office Supplies
   Date: %s
   - Stationery          Rp   250,000
   - Printer Cartridge   Rp   850,000
--------------------------------------------
TOTAL EXPENSES           Rp 7,700,000

Approved By: Jane Smith (Manager)
Approval Date: %s

Reimbursement Method: Bank Transfer
Account: BCA 987-654321-0
Account Name: John Doe`,
			currentYear, randomNum,
			currentTime.Format("2006-01-02"),
			currentTime.AddDate(0, 0, -5).Format("2006-01-02"),
			currentTime.AddDate(0, 0, -2).Format("2006-01-02"),
			currentTime.AddDate(0, 0, 1).Format("2006-01-02")), nil

	case strings.Contains(fileName, "purchase") || strings.Contains(fileName, "order") || strings.Contains(fileName, "po"):
		return fmt.Sprintf(`PURCHASE ORDER
==============================
PO Number: PO-%s/%s
Date: %s
Requisition #: REQ-%s-%s

Vendor:
PT. SUPPLIER UTAMA
Jl. Industri Raya No. 45
Jakarta Selatan 12560

Ship To:
PT. CUSTOMER CORPORATION
Jl. Sudirman No. 45
Jakarta Pusat 10210

Items:
--------------------------------------------
1. Office Supplies         Rp  5,000,000
2. Computer Equipment      Rp 35,000,000
3. Software Licenses       Rp 15,000,000
--------------------------------------------
Subtotal                   Rp 55,000,000
Tax (11%%)                  Rp  6,050,000
Shipping                   Rp    500,000
--------------------------------------------
TOTAL                      Rp 61,550,000

Payment Terms: Net 45
Expected Delivery: %s

Authorized By: Ahmad Wijaya
Position: Procurement Manager`,
			currentYear, randomNum,
			currentTime.Format("2006-01-02"),
			currentYear, randomNum,
			currentTime.AddDate(0, 0, 14).Format("2006-01-02")), nil

	default:
		return fmt.Sprintf(`DOCUMENT
==============================
Reference: DOC-%s-%s
Date: %s

Amount: Rp 25,500,000
Currency: IDR

Notes: Payment for services rendered according to 
contract dated %s. Please process at your
earliest convenience.

Authorized By: Finance Department
Contact: finance@company.com`,
			currentYear, randomNum,
			currentTime.Format("2006-01-02"),
			currentTime.AddDate(0, -1, 0).Format("2006-01-02")), nil
	}
}

// callOCRAPI calls an actual OCR API (OCR.space in this example)
// This method would be used in production
func (s *OCRService) callOCRAPI(imagePath string) (string, error) {
	// API endpoint
	apiURL := "https://api.ocr.space/parse/image"

	// Open file
	file, err := os.Open(imagePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Create multipart form data
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file
	part, err := writer.CreateFormFile("file", filepath.Base(imagePath))
	if err != nil {
		return "", err
	}
	if _, err = io.Copy(part, file); err != nil {
		return "", err
	}

	// Add other form fields
	if err = writer.WriteField("language", "eng"); err != nil {
		return "", err
	}
	if err = writer.WriteField("isOverlayRequired", "true"); err != nil {
		return "", err
	}

	// Close multipart writer
	if err = writer.Close(); err != nil {
		return "", err
	}

	// Create request
	req, err := http.NewRequest("POST", apiURL, body)
	if err != nil {
		return "", err
	}

	// Set headers
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("apikey", s.apiKey)

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Check response status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OCR API returned status code %d", resp.StatusCode)
	}

	// Parse response
	var ocrResponse OCRResponse
	if err := json.NewDecoder(resp.Body).Decode(&ocrResponse); err != nil {
		return "", err
	}

	// Check OCR exit code
	if ocrResponse.OCRExitCode != 1 {
		return "", fmt.Errorf("OCR failed: %s", ocrResponse.ErrorMessage)
	}

	// Extract text from response
	if len(ocrResponse.ParsedResults) > 0 {
		return ocrResponse.ParsedResults[0].ParsedText, nil
	}

	return "", fmt.Errorf("no text found in the image")
}

// ExtractFinancialData extracts structured financial data from OCR text
func ExtractFinancialData(text string) map[string]interface{} {
	data := make(map[string]interface{})

	// Extract invoice number - multiple patterns
	invoicePatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)invoice\s*#?:?\s*([a-z0-9\-_/]+)`),
		regexp.MustCompile(`(?i)no\.?\s*faktur\s*:?\s*([a-z0-9\-_/]+)`),
		regexp.MustCompile(`(?i)faktur\s*no\.?\s*:?\s*([a-z0-9\-_/]+)`),
		regexp.MustCompile(`(?i)nomor\s*:?\s*([a-z0-9\-_/]+)`),
	}

	for _, pattern := range invoicePatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 1 {
			data["invoice_number"] = match[1]
			break
		}
	}

	// Extract date - multiple patterns and formats
	datePatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)date\s*:?\s*(\d{1,4}[-/.]\d{1,2}[-/.]\d{1,4})`),
		regexp.MustCompile(`(?i)tanggal\s*:?\s*(\d{1,2}[-/.]\d{1,2}[-/.]\d{2,4})`),
		regexp.MustCompile(`(?i)tgl\s*:?\s*(\d{1,2}[-/.]\d{1,2}[-/.]\d{2,4})`),
	}

	for _, pattern := range datePatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 1 {
			data["date"] = match[1]
			break
		}
	}

	// Extract total amount - multiple patterns
	totalPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)total\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
		regexp.MustCompile(`(?i)jumlah\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
		regexp.MustCompile(`(?i)grand\s*total\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
		regexp.MustCompile(`(?i)total\s*pembayaran\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
	}

	for _, pattern := range totalPatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 2 {
			data["total_amount"] = match[2]

			// Set currency based on what was found or default to IDR
			if match[1] != "" {
				if strings.Contains(strings.ToLower(match[1]), "rp") {
					data["currency"] = "IDR"
				} else {
					data["currency"] = match[1]
				}
			} else {
				// Default to IDR for Indonesian context
				data["currency"] = "IDR"
			}
			break
		}
	}

	// Extract tax amount - multiple patterns
	taxPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)tax\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
		regexp.MustCompile(`(?i)pajak\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
		regexp.MustCompile(`(?i)ppn\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
		regexp.MustCompile(`(?i)vat\s*:?\s*(Rp\.?|IDR)?\s*([0-9.,]+)`),
	}

	for _, pattern := range taxPatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 2 {
			data["tax_amount"] = match[2]
			break
		}
	}

	// Extract vendor/supplier - multiple patterns
	vendorPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)from\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)vendor\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)supplier\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)perusahaan\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)PT\.?\s+([A-Za-z0-9\s]+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)CV\.?\s+([A-Za-z0-9\s]+)(?:\r|\n|$)`),
	}

	for _, pattern := range vendorPatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 1 {
			data["vendor"] = strings.TrimSpace(match[1])
			break
		}
	}

	// Extract customer/client - multiple patterns
	customerPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)to\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)customer\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)client\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)pelanggan\s*:?\s*(.+)(?:\r|\n|$)`),
	}

	for _, pattern := range customerPatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 1 {
			data["customer"] = strings.TrimSpace(match[1])
			break
		}
	}

	// Extract payment method if available
	paymentPatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)payment\s*method\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)metode\s*pembayaran\s*:?\s*(.+)(?:\r|\n|$)`),
		regexp.MustCompile(`(?i)cara\s*bayar\s*:?\s*(.+)(?:\r|\n|$)`),
	}

	for _, pattern := range paymentPatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 1 {
			data["payment_method"] = strings.TrimSpace(match[1])
			break
		}
	}

	// Extract due date if available
	dueDatePatterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)due\s*date\s*:?\s*(\d{1,4}[-/.]\d{1,2}[-/.]\d{1,4})`),
		regexp.MustCompile(`(?i)jatuh\s*tempo\s*:?\s*(\d{1,2}[-/.]\d{1,2}[-/.]\d{2,4})`),
	}

	for _, pattern := range dueDatePatterns {
		if match := pattern.FindStringSubmatch(text); len(match) > 1 {
			data["due_date"] = match[1]
			break
		}
	}

	return data
}
