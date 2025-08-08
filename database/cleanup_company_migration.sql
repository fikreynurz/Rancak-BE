-- Cleanup script for company migration issues
-- Run this if you encounter foreign key constraint errors

-- Step 1: Drop foreign key constraints that might be causing issues
SET FOREIGN_KEY_CHECKS = 0;

-- Drop existing foreign key constraints if they exist
ALTER TABLE companies DROP FOREIGN KEY IF EXISTS fk_companies_user;
ALTER TABLE transactions DROP FOREIGN KEY IF EXISTS fk_transactions_company;

-- Step 2: Drop problematic indexes if they exist
DROP INDEX IF EXISTS idx_companies_user_id ON companies;
DROP INDEX IF EXISTS idx_companies_gt_ip_id ON companies;
DROP INDEX IF EXISTS idx_companies_name_unique ON companies;
DROP INDEX IF EXISTS idx_companies_erp_next_id_unique ON companies;
DROP INDEX IF EXISTS idx_transactions_company_id ON transactions;

-- Step 3: Drop columns if they exist (to reset migration state)
ALTER TABLE companies DROP COLUMN IF EXISTS gt_ip_id;
ALTER TABLE companies DROP COLUMN IF EXISTS user_id;
ALTER TABLE transactions DROP COLUMN IF EXISTS company_id;

-- Step 4: Re-enable foreign key checks
SET FOREIGN_KEY_CHECKS = 1;

-- After running this script, restart your application to run the migration again
