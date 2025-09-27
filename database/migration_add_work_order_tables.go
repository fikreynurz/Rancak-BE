package database

import (
	"finance-manager/models"
	"log"

	"gorm.io/gorm"
)

// MigrationAddWorkOrderTables adds work order related tables
func MigrationAddWorkOrderTables(db *gorm.DB) error {
	log.Println("🏗️ Running migration: Add Work Order Tables")

	// AutoMigrate work order related models
	return db.AutoMigrate(
		&models.WorkOrder{},
		&models.WorkOrderItem{},
	)
}
