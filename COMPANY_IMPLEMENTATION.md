# Company Management Implementation

## Summary
Implementasi fitur company management dimana client dapat membuat dan mengelola company mereka sendiri. Setiap client harus memiliki company sebelum dapat melakukan transaksi.

## Key Features Implemented

### 1. Company Model Enhancement
- Added `GTIPID` and `UserID` fields to establish ownership
- Added unique constraints for `Name` and `ERPNextID`
- Implemented `BeforeSave` hook to ensure `Name` and `ERPNextID` always have the same value (formatted)
- Added relationships between User and Company models

### 2. Transaction Model Enhancement
- Added required `CompanyID` field to link transactions with companies
- Added foreign key constraint to ensure data integrity
- Updated transaction creation to require valid company association

### 3. Company Handler (`handlers/company_handler.go`)
- `CreateCompany`: Create new company for authenticated user
- `GetUserCompanies`: Get all companies owned by user
- `GetCompanyByID`: Get specific company (with ownership validation)
- `UpdateCompany`: Update company details (with ownership validation)
- `DeleteCompany`: Delete company (only if no transactions exist)
- `ValidateUserCompany`: Utility function for company access validation

### 4. Company Service (`services/company_service.go`)
- Business logic for company operations
- Validation and ownership checks
- ERPNext ID generation from company names
- Company access validation for other services

### 5. API Endpoints
```
POST   /api/companies          - Create company
GET    /api/companies          - Get user companies
GET    /api/companies/:id      - Get company by ID
PUT    /api/companies/:id      - Update company
DELETE /api/companies/:id      - Delete company
```

### 6. Transaction API Changes
- **POST** `/api/transactions` now requires `companyId` in request body
- Validates that user owns the specified company before creating transaction
- Returns company information in transaction response

### 7. Database Migration
- `migration_add_company_to_transaction.go`: Adds company fields and relationships
- Manual SQL migration script provided for testing
- Automatic migration integrated into `RunAllMigrations()`

## Breaking Changes

### Transaction Creation
**Before:**
```json
{
    "type": "sales",
    "description": "Invoice description"
}
```

**After:**
```json
{
    "type": "sales", 
    "description": "Invoice description",
    "companyId": 1
}
```

### Database Schema
- `companies` table: Added `gt_ip_id`, `user_id` columns with indexes and constraints
- `transactions` table: Added `company_id` column with foreign key constraint

## Implementation Notes

### ERPNext ID Generation
Company names are automatically converted to ERPNext-compatible IDs:
- Convert to lowercase
- Replace spaces and special characters with underscores
- Remove multiple consecutive underscores
- Trim leading/trailing underscores

**Examples:**
- "PT Contoh Perusahaan" → "pt_contoh_perusahaan"
- "CV. Maju-Mundur Jaya!" → "cv_maju_mundur_jaya"

### Validation Rules
1. **Company Ownership**: Users can only access companies they own
2. **Unique Names**: Company names must be unique across the system
3. **Transaction Requirements**: All transactions must be associated with a valid company
4. **Deletion Constraints**: Companies with existing transactions cannot be deleted

### Security Considerations
- All company endpoints require authentication
- Company endpoints are restricted to clients only (no admin/recorder/reviewer access)
- Ownership validation prevents cross-user company access
- Foreign key constraints ensure data integrity

## Testing

### Manual Testing Steps
1. **Run Migration:**
   ```bash
   # The migration will run automatically when starting the application
   # Or run manually: database/manual_migration_company.sql
   ```

2. **Create Company:**
   ```bash
   curl -X POST http://localhost:8080/api/companies \
     -H "Authorization: Bearer <client_token>" \
     -H "Content-Type: application/json" \
     -d '{"name": "Test Company", "address": "Test Address", "phoneNumber": "123456789"}'
   ```

3. **Create Transaction:**
   ```bash
   curl -X POST http://localhost:8080/api/transactions \
     -H "Authorization: Bearer <client_token>" \
     -H "Content-Type: application/json" \
     -d '{"type": "sales", "description": "Test transaction", "companyId": 1}'
   ```

### Error Cases to Test
- Create transaction without company → Should fail
- Create transaction with invalid company ID → Should fail
- Access another user's company → Should fail
- Delete company with existing transactions → Should fail

## Files Modified/Created

### New Files:
- `handlers/company_handler.go`
- `services/company_service.go`
- `database/migration_add_company_to_transaction.go`
- `database/manual_migration_company.sql`
- `docs/company-management-api.md`

### Modified Files:
- `models/models.go`: Enhanced Company and Transaction models
- `handlers/transaction_handler.go`: Added company validation
- `database/migrations.go`: Added new migration
- `cmd/app/main.go`: Added company routes and services

## Future Enhancements

1. **Admin Company Management**: Allow admins to view/manage all companies
2. **Company ERPNext Integration**: Sync companies with ERPNext system
3. **Company Settings**: Add configuration options per company
4. **Company Reports**: Generate company-specific financial reports
5. **Multi-Company User Support**: Allow users to be members of multiple companies with different roles
