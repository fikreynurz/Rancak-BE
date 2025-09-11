# Testing BOM Data Inclusion in Transaction API

## Current Status
The BOM data enhancement has been implemented with debug logging. Here's what should happen:

### For Manufacturing Companies + REVIEWER/RECORDER roles:
1. **Debug logs** will show role detection
2. **BOM fields** will be included in response
3. **Sample data** will be provided if no actual BOM exists

## Test Steps

### 1. Check Server Logs
After making the API call to `GET /api/transactions/21`, check the logs for debug messages:

```
DEBUG: Transaction ID=21, CompanyBusinessType=manufacturing, UserRoles=[...]
DEBUG: Manufacturing company detected. IsReviewer=true, IsRecorder=false
DEBUG: User has proper role, adding BOM data
DEBUG: Adding sample BOM data for testing
```

### 2. Expected Response Structure
The response should now include BOM fields:

```json
{
  "code": 200,
  "message": "Transaction retrieved successfully", 
  "data": {
    "id": 21,
    "companyBusinessType": "manufacturing",
    "bomRef": "BOM-SAMPLE-TEST-001",
    "finishedGoodItem": "FINISHED-PRODUCT-SAMPLE",
    "productionQty": 10,
    "sourceWarehouse": "Raw Materials - RM Djati Seroetz",
    "targetWarehouse": "Finished Goods - RM Djati Seroetz",
    "wipWarehouse": "Work in Progress - RM Djati Seroetz",
    "bomCreatedByRecorder": true,
    "estimatedCostPerUnit": 17000,
    "totalProjectValue": 170000,
    "recorderNotes": "Sample BOM data for testing - Manufacturing transaction detected",
    "autoCalculated": true,
    // ... other fields
  }
}
```

### 3. Role Testing

#### Test with REVIEWER role (should include BOM):
- User: `"reviewerGtipId": "365600bd-73a4-4012-bc55-f31c2ea48f0b"`
- Expected: BOM data included

#### Test with RECORDER role (should include BOM):
- User: `"recorderGtipId": "3c38c00a-5982-4447-8d0c-b76db387cec6"`
- Expected: BOM data included

#### Test with CLIENT role (should exclude BOM):
- User: Owner of transaction
- Expected: BOM fields empty or missing

### 4. Business Type Testing

#### Manufacturing Company (should include BOM for proper roles):
- Company: "RM Djati Seroetz" with `businessType: "manufacturing"`
- Expected: BOM data for REVIEWER/RECORDER

#### Non-Manufacturing Company (should exclude BOM):
- Company with `businessType: "service"` or `"trading"`
- Expected: No BOM data regardless of role

## Debug Commands

### Check Server Logs
```bash
tail -f logs/app.log | grep "DEBUG"
```

### Test API Call
```bash
curl -X GET "{{base_url}}/api/transactions/21" \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json"
```

### Restart Server (if needed)
```bash
go run cmd/app/main.go
```

## Troubleshooting

### If BOM fields still don't appear:
1. **Check debug logs** - Are roles being detected correctly?
2. **Verify user token** - Is the JWT token valid and containing proper roles?
3. **Check business type** - Is company correctly marked as "manufacturing"?
4. **Service method** - Is `GetTransactionDTOByIDWithRoles` being called?

### If you see empty BOM fields:
1. **Check sample data logic** - Debug logs should show "Adding sample BOM data"
2. **Remove omitempty** - BOM fields should appear even if empty (we removed omitempty)
3. **Role detection** - Verify user roles in JWT token

## Production Readiness

Once testing is complete:

1. **Remove debug logging** - Clean up log statements
2. **Add omitempty back** - Restore `omitempty` JSON tags for clean responses
3. **Real BOM data** - Integrate with actual transaction BOM data
4. **Error handling** - Add proper error handling for edge cases

The implementation is now ready for testing with debug output to verify the role-based BOM data inclusion works correctly.
