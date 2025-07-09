# GORM Preload Fix

## Issue Description

The application was encountering an error when trying to fetch transactions with the following error message:

```
User: unsupported relations for schema Transaction
```

This error occurred because the code was trying to use `Preload("User")`, `Preload("Recorder")`, and `Preload("Reviewer")` in the transaction service methods, but those relationships were not properly defined in the Transaction model.

## Root Cause

The Transaction model uses `GTIPID`, `RecorderGTIPID`, and `ReviewerGTIPID` fields to store references to users using their GTIP IDs, instead of the traditional GORM foreign key relationships. This means that proper GORM associations were not set up, and attempting to preload these non-existent relationships caused errors.

## Solution

The solution was to remove the problematic preload statements in the following methods:

1. `GetRecorderAssignmentsByGTIPID`
2. `GetReviewerAssignmentsByGTIPID`
3. `GetAllTransactions`
4. `GetTransactionsByStatus`

We removed the following preloads:
- `Preload("User")`
- `Preload("Recorder")`
- `Preload("Reviewer")`

And kept only the valid preloads:
- `Preload("DocumentFiles")`
- `Preload("Items")` (where applicable)

This change doesn't affect functionality because user information is already being correctly retrieved using the `UserInfoService` and injected into the DTOs when needed.

## Notes for Future Development

For future development, consider either:

1. Properly setting up GORM relationships for the User associations in the Transaction model, or
2. Being consistent about not using GORM's preload feature for user information and always using the UserInfoService instead.

The second approach is currently implemented throughout the codebase and works well with the current design.
