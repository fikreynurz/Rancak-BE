# Document Management

This document describes the document management capabilities of the Financial Record Management system.

## Overview

The document management module handles various types of financial documents such as invoices, receipts, and spreadsheets. Documents are uploaded by clients and then manually processed by recorders, who enter the financial data into the system.

## Supported Document Types

The system can handle the following document types:

1. **Images** (.jpg, .jpeg, .png, .bmp, .tiff)
   - Stored for viewing by recorders
   - Financial data is manually entered by recorders

2. **Spreadsheets** (.xlsx, .xls, .csv)
   - Automatically detects financial data columns
   - Maps columns to standard financial fields
   - Complex data still requires recorder verification

3. **PDFs** (full support)
   - Stored for viewing by recorders
   - Financial data is manually entered by recorders

## How It Works

### Image and PDF Processing

1. User uploads a document (e.g., an invoice image or PDF)
2. The system stores the document and makes it available to recorders
3. Recorders view the document and manually enter the financial data
4. Structured data is reviewed by reviewers before submission to ERPNext

### Spreadsheet Processing

1. User uploads a spreadsheet file
2. The system parses the file and extracts tabular data
3. Column headers are analyzed to detect financial data fields
4. Data is structured according to detected columns
5. Recorders verify and complete any missing information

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
2. System stores documents and makes them available to recorders
3. Recorder views the documents and manually enters financial data
4. Recorder submits the processed transaction for review

## Advantages of Manual Processing

1. Higher accuracy compared to automated OCR
2. Better handling of complex document layouts
3. Ability to process handwritten documents
4. Support for custom or non-standard invoice formats
5. Human judgment for ambiguous or unclear information

## Future Enhancements

1. Machine learning-based document classification
2. Support for more document types
3. Enhanced PDF text extraction for searchable PDFs
4. Training capabilities to improve recognition for specific document layouts
5. Integration with bank statement processing
6. Template matching for common invoice formats
7. Layout analysis for better structural understanding of documents
8. Multi-language support for international documents
