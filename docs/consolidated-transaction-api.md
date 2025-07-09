# Consolidated Transaction API Documentation

## Overview

This document describes the consolidated transaction API that includes:

1. User full name information in transaction responses
2. Filtering capabilities for transactions, recorder assignments, and reviewer assignments

## Transaction Endpoints with Name Information

All transaction-related endpoints now include full names for users:

- Transaction owner's full name
- Recorder's full name
- Reviewer's full name
- Document file uploader's name

## Filter Parameters

All transaction list endpoints now support the following query parameters:

### Status Filter

Filter transactions by their current status:

```
GET /api/transactions?status=pending
```

Valid status values:
- `pending`
- `recording`
- `recorded`
- `reviewing`
- `completed`
- `rejected`

### Date Range Filter

Filter transactions by a date range:

```
GET /api/transactions?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z
```

Notes:
- Date format must be RFC3339 (e.g., `2025-04-11T00:00:00.000Z`)
- Both `startDate` and `endDate` are optional
- If only `startDate` is provided, all transactions from that date onwards are returned
- If only `endDate` is provided, all transactions up to that date are returned

### Combined Filters

Filters can be combined:

```
GET /api/transactions?status=pending&startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z
```

## Supported Endpoints

The following endpoints support both status and date range filters:

1. User Transactions:
   ```
   GET /api/transactions
   ```

2. Recorder Assignments:
   ```
   GET /api/transactions/record/assignments
   ```

3. Reviewer Assignments:
   ```
   GET /api/transactions/review/assignments
   ```

4. Admin All Transactions:
   ```
   GET /api/transactions/admin/all
   ```

## Response Format

Successful responses use the standard paginated format:

```json
{
  "code": 200,
  "message": "Transactions retrieved successfully",
  "data": {
    "data": [
      {
        "id": 1,
        "type": "expense",
        "status": "pending",
        "description": "Office supplies",
        "documentDate": "2025-07-01T10:30:00Z",
        "createdAt": "2025-07-01T10:35:22Z",
        "updatedAt": "2025-07-01T10:35:22Z",
        "gtipID": "user123",
        "fullName": "John Doe",
        "recorderGTIPID": "recorder456",
        "recorderFullName": "Jane Smith",
        "reviewerGTIPID": "reviewer789",
        "reviewerFullName": "Robert Johnson",
        "documentFiles": [
          {
            "id": 1,
            "filename": "receipt.pdf",
            "uploadedAt": "2025-07-01T10:35:22Z",
            "uploadedByGTIPID": "user123",
            "uploadedByName": "John Doe",
            "fileSize": 1024,
            "contentType": "application/pdf"
          }
        ]
      }
    ],
    "pagination": {
      "page": 1,
      "pageSize": 10,
      "totalRows": 1,
      "totalPages": 1
    }
  }
}
```
