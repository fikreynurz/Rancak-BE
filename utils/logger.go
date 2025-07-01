package utils

import (
	"log"
	"os"
)

// Logger defines the standard logger interface
type Logger interface {
	Printf(format string, v ...interface{})
	Println(v ...interface{})
}

var (
	// InfoLogger logs informational messages
	InfoLogger Logger = log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime)

	// ErrorLogger logs error messages
	ErrorLogger Logger = log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile)

	// DebugLogger logs debug messages
	DebugLogger Logger = log.New(os.Stdout, "[DEBUG] ", log.Ldate|log.Ltime)

	// AuditLogger logs audit trail messages
	AuditLogger Logger = log.New(os.Stdout, "[AUDIT] ", log.Ldate|log.Ltime)
)

// LogTransactionActivity logs transaction related activities with a standardized format
func LogTransactionActivity(activity string, transactionID uint, userID uint, details string) {
	AuditLogger.Printf("Activity: %s | Transaction: %d | User: %d | Details: %s",
		activity, transactionID, userID, details)
}

// LogUserActivity logs user related activities
func LogUserActivity(activity string, userID uint, details string) {
	AuditLogger.Printf("Activity: %s | User: %d | Details: %s", activity, userID, details)
}

// LogQuotaActivity logs quota related activities
func LogQuotaActivity(activity string, userID uint, quotaChange int, details string) {
	AuditLogger.Printf("Activity: %s | User: %d | Quota Change: %d | Details: %s",
		activity, userID, quotaChange, details)
}

// LogAPIAccess logs API access in a standard format
func LogAPIAccess(endpoint string, userID uint, userEmail string, userRoles []string, requiredRoles []string) {
	InfoLogger.Printf("===== API ACCESS =====")
	InfoLogger.Printf("Endpoint: %s", endpoint)
	InfoLogger.Printf("User ID: %d", userID)
	InfoLogger.Printf("User Email: %s", userEmail)
	InfoLogger.Printf("User Roles: %v", userRoles)
	InfoLogger.Printf("Required Roles: %v", requiredRoles)
	InfoLogger.Printf("====================")
}

// FormatUserRoles converts user roles to a readable string
func FormatUserRoles(roles []string) string {
	if len(roles) == 0 {
		return "No roles"
	}

	var result string
	for i, role := range roles {
		if i > 0 {
			result += ", "
		}

		// Map role codes to readable names
		switch role {
		case "CEKK_USER":
			result += "Client"
		case "CEK2_RECO":
			result += "Recorder"
		case "CEK2_REVI":
			result += "Reviewer"
		case "CEK2_ADMI":
			result += "Admin"
		default:
			result += role
		}
	}

	return result
}
