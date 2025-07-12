# Document Files API

This documentation describes the endpoints for managing document files attached to transactions.

## List Transaction Files

Retrieves all document files for a specific transaction.

**URL**: `/api/transactions/:id/files`

**Method**: `GET`

**Auth Required**: Yes

**Permissions**: User must be the transaction owner, assigned recorder, assigned reviewer, or an admin.

**Path Parameters**:
- `id`: Transaction ID

### Success Response

**Code**: `200 OK`

**Content Example**:

```json
{
  "status": "success",
  "message": "Files retrieved successfully",
  "data": [
    {
      "id": 1,
      "createdAt": "2023-07-15T10:30:00Z",
      "updatedAt": "2023-07-15T10:30:00Z",
      "transactionId": 123,
      "uploadedByGtipId": "user-123",
      "uploadedByName": "John Doe",
      "fileName": "invoice_12345.pdf",
      "fileType": "application/pdf",
      "filePath": "/uploads/transaction_123/invoice_12345.pdf",
      "fileSize": 15240,
      "uploadedBy": 456,
      "processedData": "",
      "extractedData": "",
      "processedAt": null,
      "processingStatus": "pending"
    },
    {
      "id": 2,
      "createdAt": "2023-07-15T10:35:00Z",
      "updatedAt": "2023-07-15T10:35:00Z",
      "transactionId": 123,
      "uploadedByGtipId": "user-123",
      "uploadedByName": "John Doe",
      "fileName": "receipt.jpg",
      "fileType": "image/jpeg",
      "filePath": "/uploads/transaction_123/receipt.jpg",
      "fileSize": 2048,
      "uploadedBy": 456,
      "processedData": "",
      "extractedData": "",
      "processedAt": null,
      "processingStatus": "pending"
    }
  ]
}
```

### Error Responses

**Code**: `400 Bad Request`

**Content**:
```json
{
  "status": "error",
  "message": "Invalid transaction ID",
  "error": "Transaction ID must be a number"
}
```

**Code**: `403 Forbidden`

**Content**:
```json
{
  "status": "error",
  "message": "Access denied",
  "error": "You do not have permission to access files for this transaction"
}
```

**Code**: `404 Not Found`

**Content**:
```json
{
  "status": "error",
  "message": "Transaction not found",
  "error": "record not found"
}
```

## Download Document File

Downloads a specific document file.

**URL**: `/api/transactions/files/:id/download`

**Method**: `GET`

**Auth Required**: Yes

**Permissions**: User must be the transaction owner, assigned recorder, assigned reviewer, or an admin.

**Path Parameters**:
- `id`: File ID

### Success Response

**Code**: `200 OK`

**Content**: Binary file content with appropriate headers:
- `Content-Disposition: attachment; filename=example.pdf`
- `Content-Type: application/pdf` (or appropriate MIME type)

### Error Responses

**Code**: `400 Bad Request`

**Content**:
```json
{
  "status": "error",
  "message": "Invalid file ID",
  "error": "File ID must be a number"
}
```

**Code**: `403 Forbidden`

**Content**:
```json
{
  "status": "error",
  "message": "Access denied",
  "error": "You do not have permission to download this file"
}
```

**Code**: `404 Not Found`

**Content**:
```json
{
  "status": "error",
  "message": "Document file not found",
  "error": "record not found"
}
```

## Get Document File Metadata

Retrieves metadata for a specific document file without downloading the file contents.

**URL**: `/api/transactions/files/:id`

**Method**: `GET`

**Auth Required**: Yes

**Permissions**: User must be the transaction owner, assigned recorder, assigned reviewer, or an admin.

**Path Parameters**:
- `id`: File ID

### Success Response

**Code**: `200 OK`

**Content Example**:

```json
{
  "status": "success",
  "message": "File retrieved successfully",
  "data": {
    "id": 1,
    "createdAt": "2023-07-15T10:30:00Z",
    "updatedAt": "2023-07-15T10:30:00Z",
    "transactionId": 123,
    "uploadedByGtipId": "user-123",
    "uploadedByName": "John Doe",
    "fileName": "invoice_12345.pdf",
    "fileType": "application/pdf",
    "filePath": "/uploads/transaction_123/invoice_12345.pdf",
    "fileSize": 15240,
    "uploadedBy": 456,
    "processedData": "",
    "extractedData": "",
    "processedAt": null,
    "processingStatus": "pending"
  }
}
```

### Error Responses

Same as for the Download Document File endpoint.

## Upload Document File

Uploads a document file for a specific transaction.

**URL**: `/api/transactions/:id/files`

**Method**: `POST`

**Auth Required**: Yes

**Permissions**: User must be the transaction owner.

**Path Parameters**:
- `id`: Transaction ID

**Form Parameters**:
- `file`: The file to upload

### Success Response

**Code**: `200 OK`

**Content Example**:

```json
{
  "status": "success",
  "message": "File uploaded successfully",
  "data": {
    "id": 3,
    "createdAt": "2023-07-15T11:15:00Z",
    "updatedAt": "2023-07-15T11:15:00Z",
    "transactionId": 123,
    "uploadedByGtipId": "user-123",
    "fileName": "another_document.xlsx",
    "fileType": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
    "filePath": "/uploads/transaction_123/another_document.xlsx",
    "fileSize": 5120,
    "uploadedBy": 456,
    "processedData": "",
    "extractedData": "",
    "processedAt": null,
    "processingStatus": "pending"
  }
}
```

### Error Responses

**Code**: `400 Bad Request`

**Content**:
```json
{
  "status": "error",
  "message": "Invalid file",
  "error": "File is required"
}
```

**Code**: `403 Forbidden`

**Content**:
```json
{
  "status": "error",
  "message": "Transaction locked",
  "error": "Files cannot be uploaded after a transaction has been assigned or processed"
}
```

## Delete Document File

Deletes a specific document file.

**URL**: `/api/transactions/files/:id`

**Method**: `DELETE`

**Auth Required**: Yes

**Permissions**: User must be the transaction owner.

**Path Parameters**:
- `id`: File ID

### Success Response

**Code**: `200 OK`

**Content Example**:

```json
{
  "status": "success",
  "message": "File deleted successfully",
  "data": {
    "id": 3
  }
}
```

### Error Responses

Same as for the Download Document File endpoint.
