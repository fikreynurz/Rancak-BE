package database

import (
	"gorm.io/gorm"
)

// Migration: Add required_by column to transaction_items
func migrationAddRequiredByToTransactionItems(db *gorm.DB) error {
	return db.Exec(`ALTER TABLE transaction_items MODIFY required_by DATETIME NULL;`).Error
}

// Register this migration in migrations.go
