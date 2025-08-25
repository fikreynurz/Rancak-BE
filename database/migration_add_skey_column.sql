-- Add skey column to payment_transactions table
-- This allows storing the actual skey used in payment URLs for reuse

ALTER TABLE payment_transactions 
ADD COLUMN skey VARCHAR(255) NOT NULL DEFAULT '' AFTER payment_url;

-- Index for faster skey lookups if needed
CREATE INDEX idx_payment_transactions_skey ON payment_transactions(skey);

-- Update comment for clarity
ALTER TABLE payment_transactions 
MODIFY COLUMN payment_url TEXT COMMENT 'Actual payment URL with skey replaced';

-- Add comment for new skey column  
ALTER TABLE payment_transactions 
MODIFY COLUMN skey VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'Unique skey for payment URL generation';
