package main

import (
	"bufio"
	"finance-manager/config"
	"finance-manager/database"
	"finance-manager/models"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize configuration
	cfg := config.LoadConfig()

	// Setup database connection
	db, err := database.SetupDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	fmt.Println("🚨 DATA CLEANUP UTILITY 🚨")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println()
	fmt.Println("This utility will help you clean up transaction-related data.")
	fmt.Println("⚠️  WARNING: This action cannot be undone!")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("1. Clean ALL data (transactions, items, files, companies, quota)")
	fmt.Println("2. Clean transaction data only (preserve companies)")
	fmt.Println("3. Clean quota data only (packages, purchased packages)")
	fmt.Println("4. Reset user quotas to default (preserve packages)")
	fmt.Println("5. Cancel")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Select option (1/2/3/4/5): ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	switch choice {
	case "1":
		if confirmAction("Clean ALL data including companies and quota") {
			if err := database.CleanupAllTransactionData_20250812(db); err != nil {
				log.Fatalf("❌ Cleanup failed: %v", err)
			}
			if err := cleanupAllQuotaData(db); err != nil {
				log.Fatalf("❌ Quota cleanup failed: %v", err)
			}
			fmt.Println("🎉 ALL data cleanup completed successfully!")
		}

	case "2":
		if confirmAction("Clean transaction data (preserve companies)") {
			if err := database.CleanupSafeTransactionData_20250812(db); err != nil {
				log.Fatalf("❌ Cleanup failed: %v", err)
			}
			fmt.Println("🎉 Safe cleanup completed successfully!")
		}

	case "3":
		if confirmAction("Clean ALL quota data (packages, purchased packages)") {
			if err := cleanupAllQuotaData(db); err != nil {
				log.Fatalf("❌ Quota cleanup failed: %v", err)
			}
			fmt.Println("🎉 Quota cleanup completed successfully!")
		}

	case "4":
		if confirmAction("Reset user quotas to default values") {
			if err := resetUserQuotasToDefault(db); err != nil {
				log.Fatalf("❌ Quota reset failed: %v", err)
			}
			fmt.Println("🎉 User quotas reset completed successfully!")
		}

	case "5":
		fmt.Println("✅ Operation cancelled.")
		return

	default:
		fmt.Println("❌ Invalid option. Operation cancelled.")
		return
	}
}

func confirmAction(action string) bool {
	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("\n🚨 FINAL CONFIRMATION 🚨\n")
	fmt.Printf("You are about to: %s\n", action)
	fmt.Printf("⚠️  This action CANNOT be undone!\n")
	fmt.Printf("⚠️  All selected data will be PERMANENTLY deleted!\n\n")

	fmt.Print("Type 'YES DELETE' to confirm (case sensitive): ")
	confirmation, _ := reader.ReadString('\n')
	confirmation = strings.TrimSpace(confirmation)

	if confirmation == "YES DELETE" {
		fmt.Println("✅ Confirmation received. Proceeding with cleanup...")
		return true
	}

	fmt.Println("❌ Confirmation not received. Operation cancelled.")
	return false
}

// cleanupAllQuotaData removes all quota-related data
func cleanupAllQuotaData(db *gorm.DB) error {
	fmt.Println("🧹 Starting quota data cleanup...")

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Delete all quota packages (purchased packages)
	fmt.Println("  📦 Deleting purchased quota packages...")
	if err := tx.Unscoped().Where("1 = 1").Delete(&models.QuotaPackage{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete quota packages: %v", err)
	}

	// 2. Delete all quota package templates
	fmt.Println("  📋 Deleting quota package templates...")
	if err := tx.Unscoped().Where("1 = 1").Delete(&models.QuotaPackageTemplate{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete quota package templates: %v", err)
	}

	// 3. Delete all quota records
	fmt.Println("  📊 Deleting all quota records...")
	if err := tx.Unscoped().Where("1 = 1").Delete(&models.Quota{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete quota records: %v", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit quota cleanup transaction: %v", err)
	}

	fmt.Println("  ✅ Quota data cleanup completed!")
	return nil
}

// resetUserQuotasToDefault resets all user quotas to default values
func resetUserQuotasToDefault(db *gorm.DB) error {
	fmt.Println("🔄 Starting quota reset to default values...")

	// Start transaction
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Delete all purchased packages first
	fmt.Println("  📦 Removing purchased quota packages...")
	if err := tx.Unscoped().Where("1 = 1").Delete(&models.QuotaPackage{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to delete quota packages: %v", err)
	}

	// 2. Reset all quota records to default values
	fmt.Println("  📊 Resetting quota values to default...")
	result := tx.Model(&models.Quota{}).Where("1 = 1").Updates(map[string]interface{}{
		"total": 50, // Default quota
		"used":  0,  // Reset usage
		"limit": 0,  // No limit by default
	})

	if result.Error != nil {
		tx.Rollback()
		return fmt.Errorf("failed to reset quota values: %v", result.Error)
	}

	fmt.Printf("  ✅ Reset %d quota records to default values\n", result.RowsAffected)

	// 3. Ensure all users have a quota record
	fmt.Println("  👥 Ensuring all users have quota records...")

	// Get users without quota
	var usersWithoutQuota []models.User
	if err := tx.Where("id NOT IN (SELECT user_id FROM quota WHERE user_id IS NOT NULL)").Find(&usersWithoutQuota).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to find users without quota: %v", err)
	}

	// Create default quota for users without quota
	for _, user := range usersWithoutQuota {
		quota := models.Quota{
			GTIPID: user.GTIPID,
			UserID: user.ID,
			Total:  50, // Default quota
			Used:   0,
			Limit:  0,
		}

		if err := tx.Create(&quota).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to create quota for user %s: %v", user.GTIPID, err)
		}
	}

	fmt.Printf("  ✅ Created quota records for %d users\n", len(usersWithoutQuota))

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit quota reset transaction: %v", err)
	}

	fmt.Println("  ✅ Quota reset completed!")
	return nil
}
