# ERPNext Integration Guide

This guide explains how the finance management backend integrates with ERPNext for automated document submission.

## Overview

When a transaction is approved by a reviewer, it is automatically submitted to ERPNext as the appropriate document type based on the transaction type. The integration:

1. Maps the transaction data to ERPNext document fields
2. Creates the document in ERPNext
3. Submits the document in ERPNext
4. Updates the transaction status in our system

## Required ERPNext Setup

Before using the integration, ensure the following are set up in ERPNext:

### Company

- **PT. GTI** - The main company used for all transactions

### Chart of Accounts

The following accounts must exist in ERPNext:

1. **Creditors - GTI** - For purchase invoice payables
2. **Cost of Goods Sold - GTI** - For expense accounting
3. **Stock Received But Not Billed - GTI** - For inventory accounting
4. **Debtors - GTI** - For sales invoice receivables
5. **Sales - GTI** - For income accounting

### Parties

The following parties must exist in ERPNext:

1. **Customer: PT. Perangkat Lunak Nusantara** - For sales transactions
2. **Supplier: Toko Roni** - For purchase transactions

### Items

It's recommended to have at least one default item in ERPNext, but the system will use "DEFAULT-ITEM-001" if no item code is provided.

## Configuration

The integration is configured through the `.env` file:

```
ERPNEXT_BASE_URL=http://your-erpnext-server
ERPNEXT_API_KEY=your-api-key
ERPNEXT_API_SECRET=your-api-secret
```

## Testing the Integration

1. Run the provided test script:
   ```
   ./test_erpnext_integration.ps1
   ```

2. Use the built-in health check endpoints:
   - `/api/health/erpnext` - Test ERPNext connection
   - `/api/health/erpnext/doctypes` - List available DocTypes
   - `/api/health/erpnext/docfields?doctype=Journal+Entry` - List fields for a specific DocType
   - `/api/health/erpnext/create?doctype=Journal+Entry&submit=true` - Create and optionally submit a test document

3. End-to-end testing:
   1. Create a transaction in the app
   2. Get it assigned to a recorder
   3. Record the transaction
   4. Have a reviewer approve it
   5. Check ERPNext to confirm the document was created and submitted

## Troubleshooting

If you encounter issues:

1. Check the application logs for detailed error messages
2. Verify that all required accounts and parties exist in ERPNext
3. Ensure API credentials are correct
4. Verify that the ERPNext server is accessible from the application server

## Document Type Mapping

The system maps transaction types to ERPNext document types as follows:

- `sales` → Sales Invoice
- `purchase` → Purchase Invoice
- `payment` → Payment Entry
- `expense` → Expense Claim
- `inventory` → Stock Entry
- All others → Journal Entry
