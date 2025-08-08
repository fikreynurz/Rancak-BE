-- Manual migration script for adding company support to transactions
-- Run this manually if the automatic migration fails

-- Check current state
SELECT 'Checking companies table structure...' as status;
DESCRIBE companies;

SELECT 'Checking transactions table structure...' as status;
DESCRIBE transactions;

-- Step 1: Add columns to companies table if they don't exist
SELECT 'Adding columns to companies table...' as status;

-- Add gt_ip_id column
SET @sql = IF((SELECT COUNT(*) FROM information_schema.COLUMNS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'companies' 
               AND COLUMN_NAME = 'gt_ip_id') = 0,
              'ALTER TABLE companies ADD COLUMN gt_ip_id VARCHAR(255)',
              'SELECT "gt_ip_id column already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Add user_id column
SET @sql = IF((SELECT COUNT(*) FROM information_schema.COLUMNS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'companies' 
               AND COLUMN_NAME = 'user_id') = 0,
              'ALTER TABLE companies ADD COLUMN user_id INTEGER',
              'SELECT "user_id column already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 2: Add indexes for companies table
SELECT 'Adding indexes to companies table...' as status;

-- Add index for gt_ip_id
SET @sql = IF((SELECT COUNT(*) FROM information_schema.STATISTICS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'companies' 
               AND INDEX_NAME = 'idx_companies_gt_ip_id') = 0,
              'CREATE INDEX idx_companies_gt_ip_id ON companies(gt_ip_id)',
              'SELECT "idx_companies_gt_ip_id already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Add unique index for name (skip if there are duplicates)
SET @sql = IF((SELECT COUNT(*) FROM information_schema.STATISTICS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'companies' 
               AND INDEX_NAME = 'idx_companies_name_unique') = 0,
              'CREATE UNIQUE INDEX idx_companies_name_unique ON companies(name)',
              'SELECT "idx_companies_name_unique already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Add unique index for erp_next_id (skip if there are duplicates)
SET @sql = IF((SELECT COUNT(*) FROM information_schema.STATISTICS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'companies' 
               AND INDEX_NAME = 'idx_companies_erp_next_id_unique') = 0,
              'CREATE UNIQUE INDEX idx_companies_erp_next_id_unique ON companies(erp_next_id)',
              'SELECT "idx_companies_erp_next_id_unique already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 3: Add foreign key constraint for companies
SELECT 'Adding foreign key constraint for companies...' as status;
SET @sql = IF((SELECT COUNT(*) FROM information_schema.KEY_COLUMN_USAGE 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'companies' 
               AND CONSTRAINT_NAME = 'fk_companies_user') = 0,
              'ALTER TABLE companies ADD CONSTRAINT fk_companies_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE',
              'SELECT "fk_companies_user already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 4: Add company_id column to transactions table
SELECT 'Adding company_id to transactions table...' as status;
SET @sql = IF((SELECT COUNT(*) FROM information_schema.COLUMNS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'transactions' 
               AND COLUMN_NAME = 'company_id') = 0,
              'ALTER TABLE transactions ADD COLUMN company_id INTEGER',
              'SELECT "company_id column already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 5: Add index for transactions.company_id
SELECT 'Adding index for transactions.company_id...' as status;
SET @sql = IF((SELECT COUNT(*) FROM information_schema.STATISTICS 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'transactions' 
               AND INDEX_NAME = 'idx_transactions_company_id') = 0,
              'CREATE INDEX idx_transactions_company_id ON transactions(company_id)',
              'SELECT "idx_transactions_company_id already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Step 6: Add foreign key constraint for transactions
SELECT 'Adding foreign key constraint for transactions...' as status;
SET @sql = IF((SELECT COUNT(*) FROM information_schema.KEY_COLUMN_USAGE 
               WHERE TABLE_SCHEMA = DATABASE() 
               AND TABLE_NAME = 'transactions' 
               AND CONSTRAINT_NAME = 'fk_transactions_company') = 0,
              'ALTER TABLE transactions ADD CONSTRAINT fk_transactions_company FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE RESTRICT',
              'SELECT "fk_transactions_company already exists" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Final check
SELECT 'Migration completed! Checking final state...' as status;
DESCRIBE companies;
DESCRIBE transactions;

-- Show constraints
SELECT 'Foreign key constraints:' as status;
SELECT TABLE_NAME, COLUMN_NAME, CONSTRAINT_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME
FROM information_schema.KEY_COLUMN_USAGE 
WHERE TABLE_SCHEMA = DATABASE() 
AND (TABLE_NAME = 'companies' OR TABLE_NAME = 'transactions')
AND REFERENCED_TABLE_NAME IS NOT NULL;

-- Example: Create a test company for existing users (uncomment and modify as needed)
-- INSERT INTO companies (gt_ip_id, user_id, name, address, phone_number, erp_next_id, created_at, updated_at)
-- SELECT gt_ip_id, id, CONCAT('Company for ', full_name), 'Default Address', phone_number, LOWER(REPLACE(full_name, ' ', '_')), NOW(), NOW()
-- FROM users WHERE role = 'client' AND gt_ip_id IS NOT NULL
-- ON DUPLICATE KEY UPDATE updated_at = NOW();
