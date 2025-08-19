-- FCM Performance Optimization
-- Add indexes to improve FCM token operations

-- Index untuk FCM token lookup berdasarkan device_id dan gt_ip_id
-- Ini akan mempercepat RegisterToken operation
CREATE INDEX IF NOT EXISTS idx_fcm_tokens_device_user 
ON fcm_tokens(device_id, gt_ip_id);

-- Index untuk lookup active tokens berdasarkan user
-- Ini akan mempercepat SendNotificationToUser operation  
CREATE INDEX IF NOT EXISTS idx_fcm_tokens_user_active 
ON fcm_tokens(gt_ip_id, is_active);

-- Index untuk cleanup expired tokens
-- Ini akan mempercepat CleanupExpiredTokens operation
CREATE INDEX IF NOT EXISTS idx_fcm_tokens_last_used 
ON fcm_tokens(last_used, is_active);

-- Index untuk token uniqueness check
-- Ini akan mempercepat token deactivation
CREATE INDEX IF NOT EXISTS idx_fcm_tokens_token 
ON fcm_tokens(token);

-- Verify indexes
SHOW INDEX FROM fcm_tokens;
