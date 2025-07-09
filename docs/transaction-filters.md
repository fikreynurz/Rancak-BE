# Transaction Filtering API

## Overview

The API now supports filtering transactions by status and date range. These filters can be applied to all transaction endpoints.

## Endpoints

All transaction endpoints now support filtering by status and date range:

- `GET /api/transactions` - Get user's own transactions
- `GET /api/transactions/admin/all` - (Admin only) Get all transactions

## Query Parameters

| Parameter | Type | Description | Example |
|-----------|------|-------------|---------|
| `page` | Number | Page number for pagination | `1` |
| `pageSize` | Number | Number of items per page | `10` |
| `status` | String | Filter by transaction status | `pending`, `assigned`, `recorded`, `rejected`, `revision`, `approved`, `submitted` |
| `startDate` | String | Filter transactions after this date (RFC3339 format) | `2025-04-11T00:00:00.000Z` |
| `endDate` | String | Filter transactions before this date (RFC3339 format) | `2025-07-09T00:00:00.000Z` |

## Example Requests

### Filter by Status

```
GET /api/transactions?status=pending
```

### Filter by Date Range

```
GET /api/transactions?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z
```

### Filter by Status and Date Range

```
GET /api/transactions?status=submitted&startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z
```

## Response Format

The response format remains the same as the standard transaction endpoints, but only returns transactions matching the specified filters.

```json
{
  "code": 200,
  "message": "Transactions retrieved successfully",
  "data": {
    "data": [...],
    "pagination": {
      "page": 1,
      "pageSize": 10,
      "totalRows": 5,
      "totalPages": 1
    }
  }
}
```

## Error Responses

### Invalid Date Format

```json
{
  "code": 400,
  "message": "Invalid startDate",
  "error": "Date format should be RFC3339 (e.g., 2025-04-11T00:00:00.000Z)"
}
```
