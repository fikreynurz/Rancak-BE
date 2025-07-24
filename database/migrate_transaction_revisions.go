// database/migrate_transaction_revisions.go
package database

import (
	"fmt"
	"finance-manager/models"
	"gorm.io/gorm"
)

func MigrateTransactionRevisionsTable(db *gorm.DB) error {
	fmt.Println("Migrating: transaction_revisions table")
	return db.AutoMigrate(&models.TransactionRevision{})
}
