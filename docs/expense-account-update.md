# Expense Account Update Feature

## Overview

This document describes the expense account update feature in the Finance Manager application, specifically for Purchase Invoices. The feature ensures that expense accounts are properly set to affect General Ledger (GL) entries and financial reports like the Profit and Loss statement.

## Background

In ERPNext, when a document is submitted (docstatus=1), it generates GL entries that affect financial reports. If you want to change fields that impact GL entries (like expense accounts), you need to follow the proper document lifecycle:

1. Cancel the original document
2. Create an amended copy
3. Update the fields in the amended copy
4. Submit the amended copy

This process ensures that GL entries are properly updated and financial reports reflect the changes.

## Implementation

The Finance Manager app now provides two ways to update expense accounts:

### 1. Standard Update (No GL Impact)

This method directly updates the expense account field in the Purchase Invoice Items table, but doesn't regenerate GL entries. It's suitable for:
- Draft documents (not yet submitted)
- Non-financial field changes
- When GL impact isn't required

### 2. GL-Impacting Update

This method follows the proper ERPNext document lifecycle to ensure GL entries are updated:
- Cancels the original document
- Creates an amended copy
- Updates expense accounts to use "Cost of Goods Sold" instead of "Stock In Hand"
- Submits the amended document

This ensures all financial reports (like Profit & Loss) correctly reflect the expense account changes.

**Note:** As of August 1, 2025, all new purchase invoice submissions automatically use the GL-impacting method to ensure proper expense account handling from the start.

## API Endpoints

### 1. Submit Purchase Invoice (Automatic GL Impact)

```
POST /api/transactions/:id/submit-purchase
```

This endpoint takes a transaction ID and submits it as a Purchase Invoice with automatic GL impact.

**Parameters:**
- `id`: Transaction ID (required)

**Response:**
```json
{
  "data": {
    "transaction": {...},
    "erp_doc_type": "Purchase Invoice",
    "erp_doc_name": "ACC-PINV-2023-00001"
  },
  "message": "Purchase invoice submitted successfully with GL impact (proper expense accounts for financial reports)"
}
```

### 2. Update Expense Account with GL Impact

```
POST /api/transactions/:id/update-expense-account
```

This endpoint takes a transaction ID and updates the expense accounts in the associated Purchase Invoice with GL impact.

**Parameters:**
- `id`: Transaction ID (required)

**Response:**
```json
{
  "data": {
    "transaction": {...},
    "erp_doc_type": "Purchase Invoice",
    "erp_doc_name": "ACC-PINV-2023-00001-1"
  },
  "message": "Purchase invoice expense accounts updated successfully with GL impact (affects financial reports)"
}
```

### 3. Direct ERPNext Document Update (New)

```
POST /api/erpnext/update-expense-account
```

This endpoint provides a direct way to update the expense accounts of any submitted ERPNext document, especially useful for documents that were created outside of the Finance Manager application.

**Request Body:**
```json
{
  "docType": "Purchase Invoice",
  "docName": "PINV-GTI-2023-00001"
}
```

**Parameters:**
- `docType`: The document type (e.g., "Purchase Invoice")
- `docName`: The document name in ERPNext

**Response:**
```json
{
  "success": true,
  "message": "Document expense accounts updated successfully. The original document was cancelled and a new one with COGS accounts was created and submitted."
}
```

This endpoint implements the complete workflow:
1. Cancel the existing document (docstatus=2)
2. Create an amendment (copy) with docstatus=0
3. Update expense_account to COGS in the draft
4. Submit the document again to generate new GL entries

## Technical Details

The implementation involves:

1. **Transaction Handler**: Provides an endpoint to update expense accounts with GL impact
2. **ERPNext Service**: Implements the document lifecycle process (cancel → amend → update → submit)
3. **GL Impact**: Ensures all expense accounts use "Cost of Goods Sold" instead of "Stock In Hand"

The process is carefully managed to ensure proper GL entries are generated, maintaining data integrity in financial reports.

### Workflow Sequence

The process for updating expense accounts with GL impact follows this sequence:

```mermaid
sequenceDiagram
    participant Client as API Client
    participant API as Finance Manager API
    participant ERPNext as ERPNext API
    
    Client->>API: POST /api/erpnext/update-expense-account
    Note over Client,API: Send docType, docName
    
    API->>ERPNext: GET Document Details
    ERPNext-->>API: Return Document (docstatus=1)
    Note over API: Extract company info from document
    
    API->>ERPNext: POST frappe.client.cancel
    Note over API,ERPNext: Cancel original document
    ERPNext-->>API: Document cancelled (docstatus=2)
    
    API->>ERPNext: POST frappe.model.make_copy.make_copy
    Note over API,ERPNext: Create amendment
    ERPNext-->>API: Return new document name (docstatus=0)
    
    API->>ERPNext: GET New Document Details
    ERPNext-->>API: Return Draft Document
    
    API->>API: Update expense_account to COGS
    
    API->>ERPNext: PUT Update Document Items
    Note over API,ERPNext: Change expense_account to COGS
    ERPNext-->>API: Items updated
    
    API->>ERPNext: POST frappe.client.submit
    Note over API,ERPNext: Submit amended document
    ERPNext-->>API: Document submitted (docstatus=1)
    
    API-->>Client: Return success response
```

This ensures that the expense accounts are properly updated and GL entries are regenerated.

## Best Practices

1. **Document Selection**: Only apply this to submitted documents (docstatus=1) that need their expense accounts updated.

2. **Impact Awareness**: Be aware that this process will:
   - Cancel the original document
   - Create a new document with "-1" suffix
   - Update expense accounts
   - Submit the new document

3. **Financial Reports**: After this process, financial reports like the Profit & Loss Statement will show the correct expense categorization under "Cost of Goods Sold".

4. **Batch Processing**: For multiple documents, process them sequentially rather than in parallel to avoid conflicts.

5. **Logging**: Monitor the logs to ensure the process completes successfully for all documents.

## Troubleshooting

If you encounter issues:

1. **Document Status**: Ensure the document is already submitted (docstatus=1) before attempting the update.

2. **Permissions**: Verify the ERPNext API user has permissions to cancel and submit documents.

3. **Company Abbreviation**: Make sure the company name is correct, as it's used to format the COGS account name.

4. **Amendment Naming**: If there are issues with amendment naming, check ERPNext's naming series configuration.

5. **GL Entry Verification**: After updating, verify that GL entries have been properly recreated by checking the Accounting Ledger in ERPNext.

- Use GL-impacting updates when changes need to affect financial reports
- Use standard updates for draft documents or when GL impact isn't needed
- Always ensure documents are in the submitted state before attempting GL-impacting updates
