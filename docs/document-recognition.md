# Document Recognition

This document describes the document recognition capabilities of the Financial Record Management system.

## Overview

The document recognition module automatically extracts financial data from uploaded documents such as invoices, receipts, and spreadsheets. This feature helps reduce manual data entry work and speeds up the financial recording process.

## Supported Document Types

The system can process the following document types:

1. **Images** (.jpg, .jpeg, .png, .bmp, .tiff)
   - Uses Optical Character Recognition (OCR) to extract text
   - Identifies key financial data such as dates, amounts, invoice numbers, etc.

2. **Spreadsheets** (.xlsx, .xls, .csv)
   - Automatically detects financial data columns
   - Maps columns to standard financial fields

3. **PDFs** (full support)
   - Converts PDF pages to images
   - Uses OCR to extract text from each page
   - Combines and processes text to identify financial data
   - Works with both text-based and scanned PDFs

## How It Works

### OCR Processing

1. User uploads a document (e.g., an invoice image)
2. The system analyzes the image using OCR technology
3. Text is extracted and processed to identify key financial data
4. Structured data is returned to be reviewed by the user

### PDF Processing

1. User uploads a PDF document
2. The system converts each page of the PDF to an image
3. OCR is applied to each image to extract text
4. Text from all pages is combined and processed
5. Financial data patterns are identified and extracted
6. Structured data is returned for user review

### Spreadsheet Processing

1. User uploads a spreadsheet file
2. The system parses the file and extracts tabular data
3. Column headers are analyzed to detect financial data fields
4. Data is structured according to detected columns

## Using the API

### Process a Document

**Endpoint:** `POST /api/transactions/:id/files`

Upload a document file for processing.

**Parameters:**
- `file`: The file to upload (multipart/form-data)

**Response:**
```json
{
  "success": true,
  "message": "File uploaded successfully",
  "data": {
    "id": 123,
    "fileName": "invoice_123456.jpg",
    "fileType": "image/jpeg",
    "filePath": "/uploads/transaction_42/invoice_123456.jpg",
    "fileSize": 156789,
    "uploadedBy": 1
  }
}
```

### Process Document Content

**Endpoint:** `POST /api/transactions/files/:id/process`

Process an already uploaded document to extract financial data.

**Response:**
```json
{
  "success": true,
  "message": "File processed successfully",
  "data": {
    "id": 123,
    "fileName": "invoice_123456.jpg",
    "processed_data": {
      "text": "Invoice #: INV-2023-001\nDate: 2023-07-15\nFrom: ABC Company\nTo: XYZ Corporation\nAmount: Rp 5,000,000...",
      "extracted_data": {
        "invoice_number": "INV-2023-001",
        "date": "2023-07-15",
        "total_amount": "5,000,000",
        "currency": "IDR",
        "vendor": "ABC Company",
        "customer": "XYZ Corporation"
      }
    }
  }
}
```

## Recorder Workflow Integration

1. Client uploads financial documents
2. System pre-processes documents and extracts key data
3. Recorder reviews the extracted data and makes necessary adjustments
4. Recorder submits the processed transaction for review

## Limitations

1. OCR accuracy depends on image quality
2. Complex document layouts may result in lower extraction accuracy
3. Handwritten documents are not well supported
4. Custom or non-standard invoice formats may have reduced recognition rates

## Future Enhancements

1. Machine learning-based document classification
2. Support for more document types
3. Enhanced PDF text extraction for searchable PDFs
4. Training capabilities to improve recognition for specific document layouts
5. Integration with bank statement processing
6. Template matching for common invoice formats
7. Layout analysis for better structural understanding of documents
8. Multi-language support for international documents
