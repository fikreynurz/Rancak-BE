# Logging Implementation Guide

This document describes the implementation of logging in the Financial Record Manager application.

## Overview

We've implemented two types of logs:
1. **Request Logging**: General HTTP request logging that captures basic information about each request
2. **API Access Logging**: Detailed logging for specific API endpoints to track user access and permissions

## Middleware Components

### RequestLogger

This middleware logs basic information about every HTTP request:
- Timestamp
- HTTP method
- User ID (if available)
- HTTP status code
- Response time
- Request path

### APIAccessLogger

This middleware provides detailed logging for specific endpoints:
- Endpoint name
- Timestamp
- User ID
- User email
- User roles

## Usage Examples

To add logging to an endpoint, use the middleware in your router setup:

```go
// For global request logging
router.Use(middleware.RequestLogger())

// For specific API endpoint logging
clientTx.GET("", middleware.APIAccessLogger("GET /api/transactions"), transactionHandler.GetUserTransactions)
```

## Example Log Output

### Request Log
```
[REQUEST] 2025-07-01 10:15:32 | GET | User: 42 | Status: 200 | Latency: 124.532ms | Path: /api/transactions
```

### API Access Log
```
===== API ACCESS LOG =====
[INFO] Endpoint: GET /api/transactions
[INFO] Time: 2025-07-01 10:15:32
[INFO] User ID: 42
[INFO] User Email: user@example.com
[INFO] User Roles: [CEKK_USER]
========================
```

## Implementation Instructions

1. Add the request logger middleware to your main.go:
   ```go
   router.Use(middleware.RequestLogger())
   ```

2. Add API access loggers to important endpoints:
   ```go
   clientTx.GET("", middleware.APIAccessLogger("GET /api/transactions"), transactionHandler.GetUserTransactions)
   ```

3. Update GetUserTransactions in transaction_handler.go to include detailed logging.

## Recommended Endpoints for Logging

- All transaction endpoints
- File processing endpoints
- Report generation endpoints
- Quota management endpoints
