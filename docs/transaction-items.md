# Manual Transaction Item Input

This document describes how to manually add transaction items to a pending transaction.

## Overview

In addition to uploading document files, users can now manually input transaction items with details such as:
- Item name
- Quantity
- Unit (pcs, kg, etc.)
- Price per unit
- Discount (optional)
- Tax (optional)
- Total price (calculated automatically if not provided)
- Description (optional)
- Item code (optional)

## API Endpoints

### Add Items to a Transaction

**Endpoint:** `POST /api/transactions/{id}/items`

**Request Body:**
```json
{
  "items": [
    {
      "name": "Office Chair",
      "quantity": 2,
      "unit": "pcs",
      "price": 1500000,
      "discount": 100000,
      "tax": 330000,
      "total": 3230000,
      "description": "Ergonomic office chair",
      "itemCode": "FUR-001"
    },
    {
      "name": "Desk Lamp",
      "quantity": 5,
      "unit": "pcs",
      "price": 250000,
      "discount": 0,
      "tax": 137500,
      "total": 1387500,
      "description": "LED desk lamp",
      "itemCode": "LIT-005"
    }
  ]
}
```

**Response:**
```json
{
  "status": "success",
  "message": "Transaction items added successfully",
  "data": {
    "id": 123,
    "gtipId": "user-123",
    "userId": 45,
    "type": "purchase",
    "status": "pending",
    "description": "Office supplies purchase",
    "documentDate": "2025-07-08T10:15:30Z",
    "documentFiles": [],
    "items": [
      {
        "id": 1,
        "transactionId": 123,
        "name": "Office Chair",
        "quantity": 2,
        "unit": "pcs",
        "price": 1500000,
        "discount": 100000,
        "tax": 330000,
        "total": 3230000,
        "description": "Ergonomic office chair",
        "itemCode": "FUR-001"
      },
      {
        "id": 2,
        "transactionId": 123,
        "name": "Desk Lamp",
        "quantity": 5,
        "unit": "pcs",
        "price": 250000,
        "discount": 0,
        "tax": 137500,
        "total": 1387500,
        "description": "LED desk lamp",
        "itemCode": "LIT-005"
      }
    ],
    "createdAt": "2025-07-08T10:15:30Z",
    "updatedAt": "2025-07-08T10:20:15Z"
  }
}
```

### Update Items in a Transaction

**Endpoint:** `PUT /api/transactions/{id}/items`

This endpoint replaces all existing items with the new list provided.

**Request Body:**
Same format as the Add Items endpoint.

### Delete a Transaction Item

**Endpoint:** `DELETE /api/transactions/{id}/items/{itemId}`

**Response:**
```json
{
  "status": "success",
  "message": "Transaction item deleted successfully"
}
```

## Business Rules

1. Items can only be added, updated, or deleted when the transaction is in `pending` status.
2. Once a transaction is assigned to a recorder/reviewer, items cannot be modified.
3. Users can only modify transactions they own.
4. At least one item must be provided when adding or updating items.
5. If the total price is not provided, it will be calculated automatically as: `quantity * price - discount + tax`

## Sample Usage

```javascript
// Example: Add items to a transaction
async function addItemsToTransaction(transactionId, items) {
  const response = await fetch(`/api/transactions/${transactionId}/items`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer your-auth-token'
    },
    body: JSON.stringify({ items })
  });
  
  const result = await response.json();
  return result;
}
```
