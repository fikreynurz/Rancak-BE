package database

import (
	"finance-manager/config"
	"finance-manager/models"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupDatabase initializes the database connection
func SetupDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	gormConfig := &gorm.Config{}
	if cfg.Environment == "development" {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}

	db, err := gorm.Open(mysql.Open(dsn), gormConfig)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// Set connection pool parameters
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Auto migrate the database
	if err := autoMigrate(db); err != nil {
		return nil, err
	}

	return db, nil
}

// autoMigrate automatically migrates the database schema
func autoMigrate(db *gorm.DB) error {
	// Add models to migrate here
	return db.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Quota{},
		&models.QuotaPackageTemplate{},
		&models.QuotaPackage{},
		&models.Transaction{},
		&models.TransactionItem{},
		&models.DocumentFile{},
		&models.Report{},
		&models.ClientTransactionItem{},
		&models.BOM{},
		&models.BOMItem{},
		&models.BOMRevision{},
		&models.WorkOrder{},
		&models.WorkOrderItem{},
	)
}
