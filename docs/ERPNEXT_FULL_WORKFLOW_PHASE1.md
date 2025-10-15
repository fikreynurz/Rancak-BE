# ERPNext Full Workflow Implementation - Phase 1

## Overview

The ERPNext Full Workflow feature allows the system to use the complete document workflow in ERPNext when processing transactions. This follows the standard accounting practices by creating all relevant documents in sequence.

## Implementation Status

Phase 1 implementation is complete and ready to use. All the necessary code has been implemented in the codebase:

1. Configuration flag: `EnableFullWorkflow` in `config.go`
2. Full workflow logic in `ReviewTransactionWithGTIPID` function
3. Implementation of all helper functions for both purchase and sales workflows

## Workflow Comparison

### Shortcut Workflow (Default)
Review APPROVE → Invoice → Payment

### Full Workflow (New)
Review APPROVE → Order → Receipt/Delivery → Invoice → Payment

## Purchase Workflow
1. Create Purchase Order (PO)
2. Create Purchase Receipt (PR)
3. Create Purchase Invoice (PI)
4. Create Payment Entry

## Sales Workflow
1. Create Sales Order (SO)
2. Create Delivery Note (DN)
3. Create Sales Invoice (SI)
4. Create Payment Entry

## How to Enable

To enable the Full Workflow, set the environment variable:

```
ENABLE_FULL_WORKFLOW=true
```

This can be added to your `.env` file or set in your environment configuration.

## Database Changes

The Transaction model already includes all necessary fields to support full workflow:
- ERPNextStage
- PurchaseOrderName
- PurchaseReceiptName
- SalesOrderName
- DeliveryNoteName
- PaymentEntryName

## Testing

When testing the full workflow feature, ensure:
1. The ERPNext server is properly configured
2. The ENABLE_FULL_WORKFLOW environment variable is set to "true"
3. Test both purchase and sales transactions
4. Verify all documents are created in ERPNext in the correct sequence
5. Verify all document references are correctly saved in the transaction record

## Notes

- If ERPNext document creation fails at any stage, the error will be logged but the transaction will still be marked as approved
- The system will attempt to handle negative stock errors automatically
- Asset handling is supported in the full workflow
