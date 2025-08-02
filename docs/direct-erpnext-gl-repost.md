# Direct ERPNext Document GL Reposting

## Overview

This document describes the direct ERPNext document GL reposting feature that allows updating expense accounts and regenerating General Ledger (GL) entries without requiring a transaction ID from our system.

## API Endpoint

### Update Expense Account and Repost GL

```
POST /api/transactions/review/update-expense-account-repost
```

This endpoint allows updating a Purchase Invoice's expense account and reposting GL entries by cancelling, amending, and submitting a new document.

**Request:**
```json
{
  "purchase_invoice": "ACC-PINV-2025-00036",
  "new_expense_account": "Cost of Goods Sold - F-F"
}
```

**Response:**
```json
{
  "success": true,
  "new_invoice": "ACC-PINV-2025-00037"
}
```

**Error Responses:**

- Invalid request (400):
```json
{
  "code": 400,
  "title": "Invalid request",
  "detail": "Key: 'UpdateExpenseAccountRequest.PurchaseInvoice' Error:Field validation for 'PurchaseInvoice' failed on the 'required' tag"
}
```

- Document not in submitted state (400):
```json
{
  "code": 400,
  "title": "Invalid document status",
  "detail": "Document must be in submitted state (docstatus=1)"
}
```

- ERPNext operation failure (500):
```json
{
  "code": 500,
  "title": "Failed to cancel original invoice",
  "detail": "ERPNext API returned: Document cannot be cancelled"
}
```

## Implementation Details

The implementation follows these steps:

1. Fetch the original Purchase Invoice document (docstatus=1)
2. Cancel the original Purchase Invoice via ERPNext API
3. Create an amended copy with:
   - `amended_from` set to original name
   - All items' `expense_account` updated to the new value
4. Submit the amended document
5. Return the new document name

This process ensures proper GL impact and maintains the financial history and audit trail in ERPNext.

## Troubleshooting

### Common Errors and Solutions

1. **Supplier Not Found Error**

   ```json
   {
     "code": 500,
     "message": "Failed to create amended invoice",
     "error": "ERPNext API error (404): {\"exc_type\":\"DoesNotExistError\",\"_server_messages\":\"[\\\"{\\\\\\\"message\\\\\\\": \\\\\\\"Supplier None not found\\\\\\\", \\\\\\\"title\\\\\\\": \\\\\\\"Message\\\\\\\", \\\\\\\"indicator\\\\\\\": \\\\\\\"red\\\\\\\", \\\\\\\"raise_exception\\\\\\\": 1, \\\\\\\"__frappe_exc_id\\\\\\\": \\\\\\\"e3112bb25d06d975ecea685b7184e12fe948e238ce5b09739f4011c8\\\\\\\"}\\\"]\"}"
   }
   ```

   **Solution:**
   - Ensure the original document has a valid supplier
   - The system will now automatically use "PT Rancak Supplier" as a fallback

2. **Document Not Submitted**

   ```json
   {
     "code": 400,
     "message": "Invalid document status",
     "error": "Document must be in submitted state (docstatus=1)"
   }
   ```

   **Solution:**
   - Verify the document is submitted in ERPNext (docstatus=1)
   - This endpoint cannot be used on draft documents

3. **Missing Required Fields**

   ```json
   {
     "code": 400,
     "message": "Invalid document data",
     "error": "Original invoice is missing required company field"
   }
   ```

   **Solution:**
   - Ensure the original document in ERPNext has all required fields (company, supplier, etc.)
   - Check the document in ERPNext UI before attempting the update

### Testing Steps

1. Create a Purchase Invoice in ERPNext with Stock In Hand expense account
2. Submit the document and note the document name (e.g., ACC-PINV-2025-00036)
3. Verify in General Ledger that entries use the Stock In Hand account
4. Call this API to update to COGS account:

   ```bash
   curl -X POST {{base_url}}/api/transactions/review/update-expense-account-repost \
     -H "Content-Type: application/json" \
     -d '{
           "purchase_invoice": "ACC-PINV-2025-00036",
           "new_expense_account": "Cost of Goods Sold - F-F"
         }'
   ```

5. Check the response for the new document name
6. Verify in General Ledger that new entries use the COGS account

## Security

This endpoint is restricted to users with the Reviewer role only.
