package services

import (
	"fmt"
	"runtime"
	"strings"
)

// ApplicationLogger provides helper methods for application-level logging
type ApplicationLogger struct {
	loggerService *LoggerService
}

// NewApplicationLogger creates a new application logger
func NewApplicationLogger(loggerService *LoggerService) *ApplicationLogger {
	return &ApplicationLogger{
		loggerService: loggerService,
	}
}

// LogTransactionEvent logs transaction-related events
func (a *ApplicationLogger) LogTransactionEvent(action, details string, transactionID *uint32, userID *uint32) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:   INFO,
		Action:  fmt.Sprintf("transaction.%s", action),
		Details: details,
		UserID:  userID,
	}

	// Add transaction ID to details if provided
	if transactionID != nil {
		logReq.Details = fmt.Sprintf("Transaction %d: %s", *transactionID, details)
	}

	go a.loggerService.SendLog(logReq)
}

// LogUserEvent logs user-related events
func (a *ApplicationLogger) LogUserEvent(action, details string, userID *uint32) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:   INFO,
		Action:  fmt.Sprintf("user.%s", action),
		Details: details,
		UserID:  userID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogPaymentEvent logs payment-related events
func (a *ApplicationLogger) LogPaymentEvent(action, details string, userID *uint32, orderID string) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:   INFO,
		Action:  fmt.Sprintf("payment.%s", action),
		Details: fmt.Sprintf("Order %s: %s", orderID, details),
		UserID:  userID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogError logs application errors with stack trace
func (a *ApplicationLogger) LogError(action, details string, err error, userID *uint32) {
	if a.loggerService == nil {
		return
	}

	var stackTrace string
	if err != nil {
		// Get stack trace
		buf := make([]byte, 1024)
		n := runtime.Stack(buf, false)
		stackTrace = string(buf[:n])
	}

	logReq := &LogRequest{
		Level:        ERROR,
		Action:       action,
		Details:      details,
		ErrorMessage: err.Error(),
		StackTrace:   stackTrace,
		UserID:       userID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogCriticalError logs critical errors that require immediate attention
func (a *ApplicationLogger) LogCriticalError(action, details string, err error) {
	if a.loggerService == nil {
		return
	}

	var stackTrace string
	if err != nil {
		// Get stack trace
		buf := make([]byte, 1024)
		n := runtime.Stack(buf, false)
		stackTrace = string(buf[:n])
	}

	logReq := &LogRequest{
		Level:        CRITICAL,
		Action:       action,
		Details:      details,
		ErrorMessage: err.Error(),
		StackTrace:   stackTrace,
	}

	go a.loggerService.SendLog(logReq)
}

// LogSystemEvent logs system-level events
func (a *ApplicationLogger) LogSystemEvent(action, details string) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:   INFO,
		Action:  fmt.Sprintf("system.%s", action),
		Details: details,
	}

	go a.loggerService.SendLog(logReq)
}

// LogSecurityEvent logs security-related events
func (a *ApplicationLogger) LogSecurityEvent(action, details string, userID *uint32, clientID string) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:    WARNING,
		Action:   fmt.Sprintf("security.%s", action),
		Details:  details,
		UserID:   userID,
		ClientID: clientID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogERPNextEvent logs ERP Next integration events
func (a *ApplicationLogger) LogERPNextEvent(action, details string, userID *uint32, success bool) {
	if a.loggerService == nil {
		return
	}

	level := INFO
	if !success {
		level = ERROR
	}

	logReq := &LogRequest{
		Level:   level,
		Action:  fmt.Sprintf("erpnext.%s", action),
		Details: details,
		UserID:  userID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogDatabaseEvent logs database-related events
func (a *ApplicationLogger) LogDatabaseEvent(action, details string, err error) {
	if a.loggerService == nil {
		return
	}

	level := INFO
	var errorMessage string
	var stackTrace string

	if err != nil {
		level = ERROR
		errorMessage = err.Error()

		// Get stack trace for database errors
		buf := make([]byte, 1024)
		n := runtime.Stack(buf, false)
		stackTrace = string(buf[:n])
	}

	logReq := &LogRequest{
		Level:        level,
		Action:       fmt.Sprintf("database.%s", action),
		Details:      details,
		ErrorMessage: errorMessage,
		StackTrace:   stackTrace,
	}

	go a.loggerService.SendLog(logReq)
}

// LogQuotaEvent logs quota-related events
func (a *ApplicationLogger) LogQuotaEvent(action, details string, userID *uint32) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:   INFO,
		Action:  fmt.Sprintf("quota.%s", action),
		Details: details,
		UserID:  userID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogFileEvent logs file-related events
func (a *ApplicationLogger) LogFileEvent(action, details string, userID *uint32, fileName string) {
	if a.loggerService == nil {
		return
	}

	logReq := &LogRequest{
		Level:   INFO,
		Action:  fmt.Sprintf("file.%s", action),
		Details: fmt.Sprintf("File %s: %s", fileName, details),
		UserID:  userID,
	}

	go a.loggerService.SendLog(logReq)
}

// LogAuthEvent logs authentication and authorization events
func (a *ApplicationLogger) LogAuthEvent(action, details string, userID *uint32, clientID string, success bool) {
	if a.loggerService == nil {
		return
	}

	level := INFO
	if !success {
		level = WARNING
	}

	logReq := &LogRequest{
		Level:    level,
		Action:   fmt.Sprintf("auth.%s", action),
		Details:  details,
		UserID:   userID,
		ClientID: clientID,
	}

	go a.loggerService.SendLog(logReq)
}

// Helper function to sanitize user input in log details
func SanitizeLogDetails(details string) string {
	// Remove potential sensitive information from log details
	sensitiveWords := []string{"password", "token", "secret", "key", "auth"}

	lowerDetails := strings.ToLower(details)
	for _, word := range sensitiveWords {
		if strings.Contains(lowerDetails, word) {
			// If sensitive word found, replace with generic message
			return "Sensitive data operation"
		}
	}

	return details
}
