# Document Recognition Implementation

## Overview

The document recognition system automatically extracts financial data from uploaded documents such as invoices, receipts, and spreadsheets. This document details the implementation approach and usage in the financial record management system.

## Components

1. **OCR Module** (`utils/ocr`)
   - Extracts text from images
   - Processes extracted text to identify financial data
   - Uses pattern matching to find dates, amounts, invoice numbers, etc.

2. **Excel Processing** (`utils/excel`)
   - Parses Excel and CSV files
   - Detects column mappings and table structures
   - Identifies financial data patterns in spreadsheets

3. **PDF Processing** (`utils/pdf`)
   - Converts PDF pages to images for OCR processing
   - Note: Currently using a simulated implementation due to library compatibility issues

4. **File Service** (`services/file_service.go`)
   - Coordinates document processing workflows
   - Routes files to appropriate processors based on file type
   - Converts processed data to structured JSON

## Implementation Details

### OCR Implementation

The OCR system uses a two-step approach:

1. **Text Extraction**: Images are processed to extract raw text
   - In production, integrates with OCR.space API
   - Currently uses a simulation for development testing

2. **Financial Data Extraction**: The extracted text is analyzed using regex patterns to identify:
   - Invoice numbers
   - Dates
   - Amounts and currency
   - Tax information
   - Vendor and customer details

### Spreadsheet Processing

For spreadsheets, the system:

1. Parses the file using the `excelize` library
2. Detects financial data columns based on headers
3. Analyzes table structures to identify:
   - Header rows
   - Data rows
   - Total/summary rows
4. Maps columns to standard financial fields

### Data Storage

Processed document data is stored in the database:

- `DocumentFile.ProcessedData`: Contains the full JSON output from the document processing
- `DocumentFile.ExtractedData`: Contains only the structured financial data in JSON format
- `DocumentFile.ProcessingStatus`: Tracks the status of document processing (pending, processing, completed, failed)
- `DocumentFile.ProcessedAt`: Records when the document was processed

## Limitations and Future Improvements

1. **Current Limitations**
   - PDF processing requires better library integration
   - Limited language support (currently optimized for English and Indonesian)
   - Basic pattern matching may miss complex document layouts

2. **Future Improvements**
   - Integrate with a dedicated PDF text extraction library
   - Implement machine learning for better document classification
   - Add support for bank statement processing
   - Create a training system to improve recognition for specific document types
   - Implement multi-page document handling

## Usage

### Processing a Document

```go
// Get the document file from storage
docFile := GetDocumentFile(fileID)

// Process the file based on type
jsonData, err := fileService.ConvertFileToJSON(docFile.FilePath)
if err != nil {
    // Handle error
}

// Update the document with processed data
UpdateDocumentWithProcessedData(docFile.ID, jsonData)
```

### Accessing Extracted Data

```go
// Get the document file with processed data
docFile := GetDocumentFile(fileID)

// Parse the extracted data
var extractedData map[string]interface{}
json.Unmarshal([]byte(docFile.ExtractedData), &extractedData)

// Use the extracted data
invoiceNumber := extractedData["invoice_number"]
date := extractedData["date"]
amount := extractedData["total_amount"]
```
