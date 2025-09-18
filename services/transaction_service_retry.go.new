package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"
	"strings"
	"time"
)

// retryOperation executes a function with retry logic
func (s *TransactionService) retryOperation(
	operation func() (string, error),
	operationName string,
	maxRetries int,
	retryInterval time.Duration) (string, error) {

	var result string
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		result, err = operation()
		if err == nil {
			return result, nil
		}

		// Log retry attempt
		log.Printf("⚠️ %s failed (attempt %d/%d): %v",
			operationName, attempt, maxRetries, err)

		// Check if error is retriable
		if !s.isRetriableError(err) {
			log.Printf("❌ Non-retriable error in %s: %v", operationName, err)
			return result, err
		}

		// Wait before retrying
		if attempt < maxRetries {
			time.Sleep(retryInterval)
		}
	}

	return result, fmt.Errorf("max retries exceeded for %s: %w", operationName, err)
}

// isRetriableError determines if an error can be retried
func (s *TransactionService) isRetriableError(err error) bool {
	// Consider network errors, timeouts, and certain ERPNext errors as retriable
	errString := err.Error()

	// Check for network errors
	if strings.Contains(errString, "connection refused") ||
		strings.Contains(errString, "timeout") ||
		strings.Contains(errString, "temporary failure") {
		return true
	}

	// Check for ERPNext specific errors that can be retried
	if strings.Contains(errString, "server is busy") ||
		strings.Contains(errString, "try again") ||
		strings.Contains(errString, "resource temporarily unavailable") {
		return true
	}

	return false
}

// logWorkflowEvent logs a structured workflow event
func (s *TransactionService) logWorkflowEvent(tx *models.Transaction, stage string, status string, details interface{}) {
	// Create structured log entry
	logEntry := map[string]interface{}{
		"timestamp":      time.Now().Format(time.RFC3339),
		"transaction_id": tx.ID,
		"company_id":     tx.CompanyID,
		"gtip_id":        tx.GTIPID,
		"workflow_type":  tx.Type,
		"stage":          stage,
		"status":         status,
		"details":        details,
	}

	// Convert to JSON for structured logging
	logJSON, _ := json.Marshal(logEntry)
	log.Printf("WORKFLOW_EVENT: %s", string(logJSON))

	// If external logger is configured, send there too
	if s.externalLogger != nil {
		if err := s.externalLogger.Log(logEntry); err != nil {
			log.Printf("⚠️ Failed to send log to external logger: %v", err)
		}
	}
}

// rollbackWorkflow attempts to reverse the already created documents
func (s *TransactionService) rollbackWorkflow(tx *models.Transaction, stage string) error {
	log.Printf("🔄 Attempting rollback for transaction %d at stage %s", tx.ID, stage)

	// Rollback logic would normally go here, but for now we just log the attempt
	log.Printf("⚠️ Rollback not implemented for stage %s. Manual cleanup may be required.", stage)

	return nil
}
