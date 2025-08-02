# Invoice Endpoints Documentation

## Overview

This document describes the specialized endpoints for handling Purchase Invoices and Sales Invoices in the ERPNext integration. These endpoints provide dedicated handling for each invoice type to ensure proper account mapping and document submission.

## Motivation

The separation of endpoints for Purchase and Sales invoices addresses a specific issue with expense account mapping in ERPNext. Previously, Purchase Invoice submissions were experiencing problems with expense accounts defaulting to "Stock In Hand" instead of "Cost of Goods Sold" (COGS), which affected financial reporting.

By creating dedicated endpoints, we can:

1. Apply specialized logic for each document type
2. Ensure proper account mapping for Purchase Invoices
3. Improve error handling and debugging
4. Make the codebase more maintainable

## Endpoints

### Purchase Invoice Endpoints

#### Create Purchase Invoice
- **Endpoint**: `POST /api/transactions/purchase-invoice`
- **Description**: Creates and immediately submits a Purchase Invoice to ERPNext
- **Request Body**:
  ```json
  {
    "description": "Purchase Invoice Description",
    "items": [
      {
        "item_code": "ITEM001",
        "item_name": "Test Item",
        "description": "Item description",
        "quantity": 5,
        "price": 100,
        "uom": "Nos"
      }
    ],
    "document_date": "2023-01-01T00:00:00Z" // Optional, defaults to current time
  }
  ```
- **Response**: Transaction object with ERPNext document information

#### Submit Existing Transaction as Purchase Invoice
- **Endpoint**: `POST /api/transactions/:id/submit-purchase`
- **Description**: Submits an existing transaction as a Purchase Invoice to ERPNext
- **Path Parameter**: `id` - The ID of the transaction to submit
- **Response**: Transaction object with ERPNext document information

### Sales Invoice Endpoints

#### Create Sales Invoice
- **Endpoint**: `POST /api/transactions/sales-invoice`
- **Description**: Creates and immediately submits a Sales Invoice to ERPNext
- **Request Body**: Same structure as Purchase Invoice
- **Response**: Transaction object with ERPNext document information

#### Submit Existing Transaction as Sales Invoice
- **Endpoint**: `POST /api/transactions/:id/submit-sales`
- **Description**: Submits an existing transaction as a Sales Invoice to ERPNext
- **Path Parameter**: `id` - The ID of the transaction to submit
- **Response**: Transaction object with ERPNext document information

## Special Handling for Purchase Invoices

The Purchase Invoice endpoints include specialized handling to ensure that expense accounts are properly set to "Cost of Goods Sold" instead of "Stock In Hand". This is achieved through:

1. Setting the `expense_account` explicitly in each line item
2. Ensuring the warehouse is linked to the COGS account
3. Using the proper account formatting with company abbreviation

## Error Handling

Both endpoints provide detailed error reporting and include fallback mechanisms:

1. If item creation fails, appropriate error messages are returned
2. If submission fails due to negative stock, an automatic stock entry is attempted
3. If the document is created but submission fails, the document name is still returned

## Recommendations

- For new development, use these specialized endpoints instead of the general transaction endpoints
- When creating a Purchase Invoice, always use the `/purchase-invoice` endpoint to ensure proper expense account handling
- For existing transactions, use the appropriate `/submit-purchase` or `/submit-sales` endpoint based on the transaction type
