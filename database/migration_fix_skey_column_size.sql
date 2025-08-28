-- Fix skey column size to accommodate longer JWT tokens
-- The generated skey can be much longer than 255 characters due to JWT tokens

ALTER TABLE payment_transactions 
MODIFY COLUMN skey TEXT COMMENT 'Unique skey for payment URL generation (supports long JWT tokens)';
