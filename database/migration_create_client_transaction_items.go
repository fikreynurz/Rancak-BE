package database

import (
	"time"

	"gorm.io/gorm"
)

type ClientTransactionItem struct {
	ID            uint `gorm:"primaryKey"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
	TransactionID uint
	Name          string
	Quantity      float64
	Unit          string
	Price         float64
	Discount      float64
	Tax           float64
	Total         float64
	Description   string
	ItemCode      string
	RequiredBy    *time.Time
}

func MigrateCreateClientTransactionItemsTable(db *gorm.DB) error {
	return db.AutoMigrate(&ClientTransactionItem{})
}
