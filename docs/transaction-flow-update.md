# Transaction Flow Update

## Summary
The transaction flow has been updated to remove the `isReady` logic, as we now assume that when clients upload transactions they are already committed to proceeding with the transaction.

## Changes
1. Removed the `IsReady` field from the Transaction model
2. Removed the `MarkTransactionReady` endpoint (`PUT /api/transactions/:id/ready`)
3. Removed the check for `isReady` in the `AssignTransaction` handler
4. Removed the `MigrateIsReadyColumn` function and added a `MigrateDropIsReadyColumn` function
5. Updated test scripts to reflect the new flow

## Impact
- Transactions can now be directly assigned without needing to be marked as ready first
- The transaction creation process is simplified for clients
- The API surface is reduced and more streamlined

## Workflow
The new workflow for transactions is:

1. Client creates a transaction
2. Client uploads files and/or adds transaction items
3. Admin can immediately assign the transaction to a recorder and reviewer
4. Transaction proceeds as normal through the recording and review process

This change simplifies the workflow and reduces an unnecessary step in the process.
