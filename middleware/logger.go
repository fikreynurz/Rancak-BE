package middleware

import (
	"finance-manager/models"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	// Logger instances
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
	WarnLogger  *log.Logger
	DebugLogger *log.Logger
)

func init() {
	// Initialize loggers
	InfoLogger = log.New(os.Stdout, "[INFO] ", log.Ldate|log.Ltime)
	ErrorLogger = log.New(os.Stderr, "[ERROR] ", log.Ldate|log.Ltime|log.Lshortfile)
	WarnLogger = log.New(os.Stdout, "[WARN] ", log.Ldate|log.Ltime)
	DebugLogger = log.New(os.Stdout, "[DEBUG] ", log.Ldate|log.Ltime)
}

// RequestLogger adalah middleware untuk mencatat informasi request
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Waktu mulai
		startTime := time.Now()

		// Proses request
		c.Next()

		// Waktu selesai
		endTime := time.Now()
		latency := endTime.Sub(startTime)

		// Ambil data user dari context jika ada
		userID, exists := c.Get(models.GtipUserPkKey)
		userIDStr := "-"
		if exists {
			userIDStr = fmt.Sprintf("%v", userID)
		}

		// Log info request
		InfoLogger.Printf("[REQUEST] %s | User: %s | Status: %d | Latency: %v | Path: %s\n",
			c.Request.Method,
			userIDStr,
			c.Writer.Status(),
			latency,
			c.Request.URL.Path,
		)

		// Log errors separately
		if c.Writer.Status() >= 400 {
			ErrorLogger.Printf("[REQUEST-ERROR] %s | User: %s | Status: %d | Path: %s | Errors: %v\n",
				c.Request.Method,
				userIDStr,
				c.Writer.Status(),
				c.Request.URL.Path,
				c.Errors.String(),
			)
		}
	}
}

// APIAccessLogger adalah middleware yang mencatat akses ke endpoint API tertentu
func APIAccessLogger(endpointName string, requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil data user dari context
		userID, _ := c.Get(models.GtipUserPkKey)
		userEmail, _ := c.Get(models.GtipUserEmailKey)
		userRoles, _ := c.Get(models.GtipUserRoleKey)

		// Format roles untuk display
		var requiredRolesStr string
		if len(requiredRoles) == 0 {
			requiredRolesStr = "Any authenticated user"
		} else {
			requiredRolesStr = fmt.Sprintf("%v", requiredRoles)
		}

		// Log akses
		InfoLogger.Printf("===== API ACCESS LOG =====")
		InfoLogger.Printf("Endpoint: %s %s", c.Request.Method, endpointName)
		InfoLogger.Printf("User ID: %v", userID)
		InfoLogger.Printf("User Email: %v", userEmail)
		InfoLogger.Printf("User Roles: %v", userRoles)
		InfoLogger.Printf("Required Roles: %s", requiredRolesStr)
		InfoLogger.Printf("========================")

		c.Next()
	}
}
