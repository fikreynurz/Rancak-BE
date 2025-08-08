# Company Migration Troubleshooting Guide

## Error: "Cannot drop index 'idx_companies_user_id': needed in a foreign key constraint"

Ini terjadi karena ada konflik dengan foreign key constraint yang sudah ada. Berikut adalah langkah-langkah untuk mengatasinya:

### Option 1: Run Cleanup Script (Recommended)
1. Stop your application
2. Run the cleanup script:
   ```bash
   mysql -u your_username -p your_database < database/cleanup_company_migration.sql
   ```
3. Restart your application (migration akan berjalan otomatis)

### Option 2: Manual Migration
1. Stop your application
2. Run manual migration:
   ```bash
   mysql -u your_username -p your_database < database/manual_migration_company.sql
   ```
3. Restart your application

### Option 3: Manual Database Commands
```sql
-- Check current foreign keys
SELECT TABLE_NAME, COLUMN_NAME, CONSTRAINT_NAME, REFERENCED_TABLE_NAME 
FROM information_schema.KEY_COLUMN_USAGE 
WHERE TABLE_SCHEMA = 'your_database_name' 
AND TABLE_NAME = 'companies';

-- Drop existing foreign key constraints
ALTER TABLE companies DROP FOREIGN KEY constraint_name_here;

-- Drop problematic index
DROP INDEX idx_companies_user_id ON companies;

-- Then restart application
```

### Option 4: Reset Companies Table (Nuclear Option)
**⚠️ WARNING: This will delete all company data!**
```sql
-- Backup first!
CREATE TABLE companies_backup AS SELECT * FROM companies;

-- Drop and recreate table
DROP TABLE companies;
CREATE TABLE companies (
    id bigint unsigned NOT NULL AUTO_INCREMENT,
    created_at datetime(3) DEFAULT NULL,
    updated_at datetime(3) DEFAULT NULL,
    deleted_at datetime(3) DEFAULT NULL,
    name longtext,
    address longtext,
    phone_number longtext,
    erp_next_id longtext,
    PRIMARY KEY (id),
    KEY idx_companies_deleted_at (deleted_at)
);

-- Restart application
```

## Verification Steps

After running any fix, verify the migration worked:

```sql
-- Check table structure
DESCRIBE companies;
DESCRIBE transactions;

-- Check foreign keys
SELECT TABLE_NAME, COLUMN_NAME, CONSTRAINT_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME
FROM information_schema.KEY_COLUMN_USAGE 
WHERE TABLE_SCHEMA = DATABASE() 
AND (TABLE_NAME = 'companies' OR TABLE_NAME = 'transactions')
AND REFERENCED_TABLE_NAME IS NOT NULL;

-- Check indexes
SHOW INDEX FROM companies;
SHOW INDEX FROM transactions;
```

Expected results:
- `companies` table should have: `gt_ip_id`, `user_id` columns
- `transactions` table should have: `company_id` column
- Foreign key: `companies.user_id` → `users.id`
- Foreign key: `transactions.company_id` → `companies.id`

## Testing the Implementation

Once migration is successful, test the API:

1. **Create a company:**
   ```bash
   curl -X POST http://localhost:8080/api/companies \
     -H "Authorization: Bearer <token>" \
     -H "Content-Type: application/json" \
     -d '{"name": "Test Company", "address": "Test Address"}'
   ```

2. **Create a transaction with company:**
   ```bash
   curl -X POST http://localhost:8080/api/transactions \
     -H "Authorization: Bearer <token>" \
     -H "Content-Type: application/json" \
     -d '{"type": "sales", "description": "Test", "companyId": 1}'
   ```

## Common Issues

### Issue: "Duplicate entry for key 'idx_companies_name_unique'"
**Solution:** There are existing companies with duplicate names
```sql
-- Find duplicates
SELECT name, COUNT(*) FROM companies GROUP BY name HAVING COUNT(*) > 1;

-- Update duplicates
UPDATE companies SET name = CONCAT(name, '_', id) WHERE id IN (
    SELECT id FROM (
        SELECT id, ROW_NUMBER() OVER (PARTITION BY name ORDER BY id) as rn 
        FROM companies
    ) t WHERE t.rn > 1
);
```

### Issue: "Column 'company_id' cannot be null"
**Solution:** Existing transactions need company_id
```sql
-- Create default company for existing transactions
INSERT INTO companies (name, erp_next_id, gt_ip_id, user_id, created_at, updated_at)
VALUES ('Default Company', 'default_company', 'system', 1, NOW(), NOW());

-- Update existing transactions
UPDATE transactions SET company_id = 1 WHERE company_id IS NULL;
```

### Issue: Migration fails during application startup
**Solution:** Set migration skip flag temporarily
```go
// In database/migrations.go, temporarily add this check at the start of MigrationAddCompanyToTransaction:
if os.Getenv("SKIP_COMPANY_MIGRATION") == "true" {
    fmt.Println("Skipping company migration due to SKIP_COMPANY_MIGRATION=true")
    return nil
}
```

Then run with: `SKIP_COMPANY_MIGRATION=true ./your-app`

## Contact Information

If you continue to have issues:
1. Check the application logs for detailed error messages
2. Verify your MySQL version supports the SQL syntax being used
3. Check that your user has sufficient privileges (ALTER, CREATE, DROP)
