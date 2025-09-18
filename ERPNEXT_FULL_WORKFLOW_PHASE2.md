# ERPNext Full Workflow Implementation - Phase 2

## Overview

Phase 2 dari implementasi ERPNext Full Workflow fokus pada perbaikan error handling, mekanisme retry, dan comprehensive logging untuk meningkatkan kehandalan sistem.

## Fitur Utama Phase 2

### 1. Enhanced Error Handling
- Implementasi mekanisme rollback untuk mengatasi kegagalan di tengah workflow
- Handling khusus untuk berbagai jenis error dari ERPNext API
- Persistensi status error untuk memungkinkan recovery

### 2. Retry Mechanism
- Automatic retry untuk temporary errors
- Configurable retry attempts dan interval
- Circuit breaker pattern untuk mencegah overloading ERPNext

### 3. Comprehensive Logging
- Detailed transaction logs di setiap tahap workflow
- Structured logging format untuk analisis
- Centralized error tracking

## Implementasi

### 1. Penambahan Config untuk Retry

Tambahkan konfigurasi retry ke `config.go`:

```go
// ERPNext Full Workflow
EnableFullWorkflow bool
MaxRetryAttempts   int    // Jumlah maksimum percobaan retry
RetryInterval      int    // Interval antara retry dalam detik
EnableRollback     bool   // Enable rollback mechanism
```

### 2. Implementasi Retry Helper

Buat helper function untuk retry logic:

```go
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
```

### 3. Implementasi Mekanisme Rollback

Buat fungsi untuk rollback jika terjadi error di tengah workflow:

```go
// rollbackWorkflow attempts to reverse the already created documents
func (s *TransactionService) rollbackWorkflow(tx *models.Transaction, stage string) error {
    log.Printf("🔄 Attempting rollback for transaction %d at stage %s", tx.ID, stage)
    
    // Only attempt rollback if enabled in config
    if !s.config.EnableRollback {
        log.Printf("⚠️ Rollback disabled in config, skipping for transaction %d", tx.ID)
        return nil
    }
    
    // Update transaction status to indicate rollback
    s.db.Model(tx).Updates(map[string]interface{}{
        "erp_next_stage": fmt.Sprintf("rollback_%s", stage),
    })
    
    // Rollback depends on current stage and transaction type
    switch tx.Type {
    case models.TransactionTypePurchase:
        return s.rollbackPurchaseWorkflow(tx, stage)
    case models.TransactionTypeSales:
        return s.rollbackSalesWorkflow(tx, stage)
    default:
        return nil
    }
}

// rollbackPurchaseWorkflow handles rollback for purchase workflow
func (s *TransactionService) rollbackPurchaseWorkflow(tx *models.Transaction, stage string) error {
    // Determine which documents need to be cancelled based on current stage
    switch stage {
    case "invoice_created":
        // Cancel the invoice
        if tx.ERPNextDocName != "" {
            if err := s.cancelERPNextDocument("Purchase Invoice", tx.ERPNextDocName); err != nil {
                log.Printf("⚠️ Failed to cancel Purchase Invoice %s: %v", tx.ERPNextDocName, err)
            }
        }
        fallthrough
        
    case "receipt_created":
        // Cancel the receipt
        if tx.PurchaseReceiptName != "" {
            if err := s.cancelERPNextDocument("Purchase Receipt", tx.PurchaseReceiptName); err != nil {
                log.Printf("⚠️ Failed to cancel Purchase Receipt %s: %v", tx.PurchaseReceiptName, err)
            }
        }
        fallthrough
        
    case "order_created":
        // Cancel the order
        if tx.PurchaseOrderName != "" {
            if err := s.cancelERPNextDocument("Purchase Order", tx.PurchaseOrderName); err != nil {
                log.Printf("⚠️ Failed to cancel Purchase Order %s: %v", tx.PurchaseOrderName, err)
            }
        }
    }
    
    // Update final status after rollback attempt
    return s.db.Model(tx).Updates(map[string]interface{}{
        "erp_next_stage": "rollback_completed",
    }).Error
}

// Similar implementation for rollbackSalesWorkflow
func (s *TransactionService) rollbackSalesWorkflow(tx *models.Transaction, stage string) error {
    // Implementation similar to rollbackPurchaseWorkflow
    // ...
}

// cancelERPNextDocument attempts to cancel a document in ERPNext
func (s *TransactionService) cancelERPNextDocument(docType, docName string) error {
    log.Printf("❌ Cancelling %s: %s", docType, docName)
    
    // First, cancel the document
    err := s.erpNextService.CancelDocument(docType, docName)
    if err != nil {
        return fmt.Errorf("failed to cancel %s %s: %w", docType, docName, err)
    }
    
    return nil
}
```

### 4. Pengembangan Structured Logging

Implementasi structured logging untuk tracking workflow:

```go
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
        s.externalLogger.Log(logEntry)
    }
}
```

### 5. Perbarui Fungsi processPurchaseWorkflow

Update implementasi `processPurchaseWorkflow` untuk menggunakan retry dan rollback:

```go
func (s *TransactionService) processPurchaseWorkflow(tx *models.Transaction) error {
    companyName := tx.Company.Name
    abbr := s.getCompanyAbbrWithFallback(companyName)
    totalAmount := calculateTotal(tx.Items)
    
    s.logWorkflowEvent(tx, "start", "processing", map[string]string{
        "company": companyName,
        "abbr":    abbr,
    })
    
    // Ensure prerequisites exist
    if err := s.ensureERPItemsExist(s.prepareERPNextItems(tx.Items, abbr, fmt.Sprintf("Stores - %s", abbr), tx.Company.BusinessType, "Purchase Order"), abbr); err != nil {
        s.logWorkflowEvent(tx, "prerequisites", "failed", map[string]string{
            "error": err.Error(),
        })
        return fmt.Errorf("failed to ensure items exist: %w", err)
    }
    
    if err := s.ensureSupplierCustomerExists(tx.Type, companyName); err != nil {
        s.logWorkflowEvent(tx, "prerequisites", "failed", map[string]string{
            "error": err.Error(),
        })
        return fmt.Errorf("failed to ensure supplier exists: %w", err)
    }
    
    // Stage 1: Create Purchase Order with retry
    s.logWorkflowEvent(tx, "purchase_order", "creating", nil)
    createPOOperation := func() (string, error) {
        return s.createPurchaseOrder(tx, companyName, abbr)
    }
    
    poName, err := s.retryOperation(
        createPOOperation,
        "Create Purchase Order",
        s.config.MaxRetryAttempts,
        time.Duration(s.config.RetryInterval)*time.Second,
    )
    
    if err != nil {
        s.logWorkflowEvent(tx, "purchase_order", "failed", map[string]string{
            "error": err.Error(),
        })
        return fmt.Errorf("failed to create Purchase Order after retries: %w", err)
    }
    
    // Update transaction record
    err = s.db.Model(tx).Updates(map[string]interface{}{
        "purchase_order_name": poName,
        "erp_next_stage":      "order_created",
    }).Error
    
    if err != nil {
        s.logWorkflowEvent(tx, "database_update", "failed", map[string]string{
            "error": err.Error(),
            "stage": "purchase_order",
        })
        return fmt.Errorf("failed to update transaction with PO details: %w", err)
    }
    
    s.logWorkflowEvent(tx, "purchase_order", "created", map[string]string{
        "document_name": poName,
    })
    
    // Continue with other stages using similar retry pattern...
    // Stage 2: Create Purchase Receipt with retry
    // Stage 3: Create Purchase Invoice with retry
    // Stage 4: Create Payment Entry with retry
    
    // Final status update
    err = s.db.Model(tx).Updates(map[string]interface{}{
        "erp_next_stage": "completed",
        "status":         models.TransactionStatusSubmitted,
        "submitted_at":   time.Now(),
    }).Error
    
    if err != nil {
        s.logWorkflowEvent(tx, "database_update", "failed", map[string]string{
            "error": err.Error(),
            "stage": "final_update",
        })
        return fmt.Errorf("failed to update final transaction status: %w", err)
    }
    
    s.logWorkflowEvent(tx, "workflow", "completed", nil)
    return nil
}
```

## Konfigurasi

Tambahkan konfigurasi berikut ke `.env.example`:

```
# ERPNext Full Workflow
ENABLE_FULL_WORKFLOW=true
MAX_RETRY_ATTEMPTS=3
RETRY_INTERVAL=5
ENABLE_ROLLBACK=true
```

## Langkah Pengujian

1. Pastikan environment variables diatur dengan benar:
   - `ENABLE_FULL_WORKFLOW=true`
   - `MAX_RETRY_ATTEMPTS=3` (atau nilai yang diinginkan)
   - `RETRY_INTERVAL=5` (dalam detik)
   - `ENABLE_ROLLBACK=true`

2. Test dengan scenario error yang berbeda:
   - Disconnect ERPNext server saat proses berjalan
   - Simulate error responses dari ERPNext
   - Cek logs untuk memastikan retry berjalan dengan benar
   - Verifikasi rollback ketika workflow gagal

## Langkah Selanjutnya (Phase 3)

Setelah Phase 2 diimplementasikan, langkah selanjutnya adalah:
- Update frontend untuk menampilkan workflow status
- Tambahkan API endpoints untuk workflow tracking
- Implementasi manual workflow controls
