-- Emergency cleanup script for company migration
-- Run this script manually if you still get foreign key constraint errors

-- Disable foreign key checks temporarily
SET FOREIGN_KEY_CHECKS = 0;

-- Drop ALL foreign key constraints on companies table
SET @sql = NULL;
SELECT GROUP_CONCAT(
    CONCAT('ALTER TABLE companies DROP FOREIGN KEY ', CONSTRAINT_NAME)
    SEPARATOR '; '
) INTO @sql
FROM information_schema.TABLE_CONSTRAINTS 
WHERE TABLE_SCHEMA = DATABASE() 
AND TABLE_NAME = 'companies' 
AND CONSTRAINT_TYPE = 'FOREIGN KEY';

-- Execute the drop statements if any exist
SET @sql = IFNULL(@sql, 'SELECT "No foreign keys to drop" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Drop ALL indexes on companies table except PRIMARY
SET @sql = NULL;
SELECT GROUP_CONCAT(
    CONCAT('DROP INDEX ', INDEX_NAME, ' ON companies')
    SEPARATOR '; '
) INTO @sql
FROM information_schema.STATISTICS 
WHERE TABLE_SCHEMA = DATABASE() 
AND TABLE_NAME = 'companies' 
AND INDEX_NAME != 'PRIMARY';

-- Execute the drop index statements if any exist
SET @sql = IFNULL(@sql, 'SELECT "No indexes to drop" as message');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Re-enable foreign key checks
SET FOREIGN_KEY_CHECKS = 1;

-- Show current state
SELECT 'Current companies table structure:' as info;
DESCRIBE companies;

SELECT 'Current constraints on companies:' as info;
SELECT TABLE_NAME, COLUMN_NAME, CONSTRAINT_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME
FROM information_schema.KEY_COLUMN_USAGE 
WHERE TABLE_SCHEMA = DATABASE() 
AND TABLE_NAME = 'companies'
AND REFERENCED_TABLE_NAME IS NOT NULL;

SELECT 'Current indexes on companies:' as info;
SHOW INDEX FROM companies;

SELECT 'Cleanup completed! You can now restart your application.' as result;
