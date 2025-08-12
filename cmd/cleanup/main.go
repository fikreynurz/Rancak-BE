package main

import (
	"bufio"
	"finance-manager/config"
	"finance-manager/database"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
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
	fmt.Println("1. Clean ALL data (transactions, items, files, companies)")
	fmt.Println("2. Clean transaction data only (preserve companies)")
	fmt.Println("3. Cancel")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Select option (1/2/3): ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)

	switch choice {
	case "1":
		if confirmAction("Clean ALL data including companies") {
			if err := database.CleanupAllTransactionData_20250812(db); err != nil {
				log.Fatalf("❌ Cleanup failed: %v", err)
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
