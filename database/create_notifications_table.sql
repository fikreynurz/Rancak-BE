-- Migration SQL untuk membuat table notifications
-- Jalankan script ini jika auto-migration tidak bekerja

CREATE TABLE notifications (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_gtip_id VARCHAR(255) NOT NULL,
    transaction_id BIGINT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type ENUM('success', 'warning', 'error', 'info') DEFAULT 'info',
    is_read BOOLEAN DEFAULT FALSE,
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_user_gtip_id (user_gtip_id),
    INDEX idx_transaction_id (transaction_id),
    INDEX idx_is_read (is_read),
    INDEX idx_deleted_at (deleted_at),
    
    FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE SET NULL
);
