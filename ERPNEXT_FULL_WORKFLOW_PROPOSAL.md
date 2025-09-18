# 📋 IMPLEMENTASI FULL ERPNEXT WORKFLOW PROPOSAL

## 🎯 PERUBAHAN YANG DIPERLUKAN

### Current State vs Desired State

**CURRENT (Shortcut):**
```
Purchase: Review APPROVE → Purchase Invoice → Payment Entry
Sales:    Review APPROVE → Sales Invoice → Payment Entry
```

**DESIRED (Full Workflow):**
```
Purchase: Review APPROVE → Purchase Order → Purchase Receipt → Purchase Invoice → Payment Entry
Sales:    Review APPROVE → Sales Order → Delivery Note → Sales Invoice → Payment Entry
```

## 🔧 IMPLEMENTASI PROPOSAL

### 1. Modifikasi `getERPNextDocType()` Function

```go
func getERPNextDocType(txType models.TransactionType, stage string) string {
    switch txType {
    case models.TransactionTypePurchase:
        switch stage {
        case "order":
            return "Purchase Order"
        case "receipt":
            return "Purchase Receipt" 
        case "invoice":
            return "Purchase Invoice"
        default:
            return "Purchase Order" // Start with order
        }
    case models.TransactionTypeSales:
        switch stage {
        case "order":
            return "Sales Order"
        case "delivery":
            return "Delivery Note"
        case "invoice": 
            return "Sales Invoice"
        default:
            return "Sales Order" // Start with order
        }
    default:
        return "Journal Entry"
    }
}
```

### 2. Tambahkan Field ke Transaction Model

```go
// Add to models/transaction.go
type Transaction struct {
    // ... existing fields ...
    
    // ERPNext Workflow Stage Tracking
    ERPNextStage            string    `json:"erp_next_stage" gorm:"default:'pending'"`
    PurchaseOrderName       string    `json:"purchase_order_name,omitempty"`
    PurchaseReceiptName     string    `json:"purchase_receipt_name,omitempty"`  
    SalesOrderName          string    `json:"sales_order_name,omitempty"`
    DeliveryNoteName        string    `json:"delivery_note_name,omitempty"`
    PaymentEntryName        string    `json:"payment_entry_name,omitempty"`
}
```

### 3. Buat Service untuk Sequential Workflow

```go
// New function in transaction_service.go
func (s *TransactionService) submitToERPNextWithFullWorkflow(tx *models.Transaction) error {
    switch tx.Type {
    case models.TransactionTypePurchase:
        return s.processPurchaseWorkflow(tx)
    case models.TransactionTypeSales:
        return s.processSalesWorkflow(tx)
    default:
        return s.submitToERPNext(tx) // Fallback to current method
    }
}

func (s *TransactionService) processPurchaseWorkflow(tx *models.Transaction) error {
    companyName := tx.Company.Name
    abbr := s.getCompanyAbbrWithFallback(companyName)
    
    // Stage 1: Create Purchase Order
    poName, err := s.createPurchaseOrder(tx, companyName, abbr)
    if err != nil {
        return fmt.Errorf("failed to create Purchase Order: %w", err)
    }
    
    // Update transaction record
    s.db.Model(tx).Updates(map[string]interface{}{
        "purchase_order_name": poName,
        "erp_next_stage": "order_created",
    })
    
    // Stage 2: Create Purchase Receipt
    prName, err := s.createPurchaseReceipt(tx, poName, companyName, abbr)
    if err != nil {
        return fmt.Errorf("failed to create Purchase Receipt: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "purchase_receipt_name": prName,
        "erp_next_stage": "receipt_created",
    })
    
    // Stage 3: Create Purchase Invoice (referencing PO and PR)
    piName, err := s.createPurchaseInvoiceFromReceipt(tx, poName, prName, companyName, abbr)
    if err != nil {
        return fmt.Errorf("failed to create Purchase Invoice: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "erp_next_doc_name": piName,
        "erp_next_doc_type": "Purchase Invoice",
        "erp_next_stage": "invoice_created",
    })
    
    // Stage 4: Create Payment Entry
    paymentName, err := s.createAutomaticPaymentEntry("Purchase Invoice", piName, companyName, abbr, calculateTotal(tx.Items))
    if err != nil {
        return fmt.Errorf("failed to create Payment Entry: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "payment_entry_name": paymentName,
        "erp_next_stage": "completed",
        "status": models.TransactionStatusSubmitted,
        "submitted_at": time.Now(),
    })
    
    return nil
}

func (s *TransactionService) processSalesWorkflow(tx *models.Transaction) error {
    companyName := tx.Company.Name
    abbr := s.getCompanyAbbrWithFallback(companyName)
    
    // Stage 1: Create Sales Order
    soName, err := s.createSalesOrder(tx, companyName, abbr)
    if err != nil {
        return fmt.Errorf("failed to create Sales Order: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "sales_order_name": soName,
        "erp_next_stage": "order_created",
    })
    
    // Stage 2: Create Delivery Note
    dnName, err := s.createDeliveryNote(tx, soName, companyName, abbr)
    if err != nil {
        return fmt.Errorf("failed to create Delivery Note: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "delivery_note_name": dnName,
        "erp_next_stage": "delivered",
    })
    
    // Stage 3: Create Sales Invoice
    siName, err := s.createSalesInvoiceFromDelivery(tx, soName, dnName, companyName, abbr)
    if err != nil {
        return fmt.Errorf("failed to create Sales Invoice: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "erp_next_doc_name": siName,
        "erp_next_doc_type": "Sales Invoice", 
        "erp_next_stage": "invoice_created",
    })
    
    // Stage 4: Create Payment Entry
    paymentName, err := s.createAutomaticPaymentEntry("Sales Invoice", siName, companyName, abbr, calculateTotal(tx.Items))
    if err != nil {
        return fmt.Errorf("failed to create Payment Entry: %w", err)
    }
    
    s.db.Model(tx).Updates(map[string]interface{}{
        "payment_entry_name": paymentName,
        "erp_next_stage": "completed",
        "status": models.TransactionStatusSubmitted,
        "submitted_at": time.Now(),
    })
    
    return nil
}

// Helper functions for each document type
func (s *TransactionService) createPurchaseOrder(tx *models.Transaction, company, abbr string) (string, error) {
    // Prepare PO data
    poData := s.preparePurchaseOrderDoc(tx, company, abbr)
    
    // Create and submit PO
    poName, err := s.erpNextService.CreateDocument("Purchase Order", poData)
    if err != nil {
        return "", err
    }
    
    err = s.erpNextService.SubmitDocument("Purchase Order", poName)
    return poName, err
}

func (s *TransactionService) createPurchaseReceipt(tx *models.Transaction, poName, company, abbr string) (string, error) {
    // Prepare PR data with reference to PO
    prData := s.preparePurchaseReceiptDoc(tx, poName, company, abbr)
    
    // Create and submit PR
    prName, err := s.erpNextService.CreateDocument("Purchase Receipt", prData)
    if err != nil {
        return "", err
    }
    
    err = s.erpNextService.SubmitDocument("Purchase Receipt", prName)
    return prName, err
}

func (s *TransactionService) createPurchaseInvoiceFromReceipt(tx *models.Transaction, poName, prName, company, abbr string) (string, error) {
    // Prepare PI data with references to PO and PR
    piData := s.preparePurchaseInvoiceFromReceiptDoc(tx, poName, prName, company, abbr)
    
    // Create and submit PI
    piName, err := s.erpNextService.CreateDocument("Purchase Invoice", piData)
    if err != nil {
        return "", err
    }
    
    err = s.erpNextService.SubmitDocument("Purchase Invoice", piName)
    return piName, err
}

// Similar functions for Sales workflow...
```

### 4. Modifikasi ReviewTransactionWithGTIPID

```go
// Update in ReviewTransactionWithGTIPID function
if status == models.TransactionStatusApproved {
    // ... existing quota logic ...
    
    // Submit to ERPNext with full workflow
    log.Printf("Attempting to submit transaction %d to ERPNext with full workflow...", txID)
    err := s.submitToERPNextWithFullWorkflow(&fullTx)
    
    // ... rest of the logic ...
}
```

## 🎯 BENEFITS OF FULL WORKFLOW

### ✅ Advantages:
1. **Complete Audit Trail**: Track setiap stage dokumen
2. **Proper Inventory Management**: PR/DN handle stock movements correctly
3. **Better Financial Control**: Separate ordering, receiving, and invoicing
4. **ERPNext Best Practices**: Follow standard ERPNext workflow
5. **Compliance Ready**: Better for audit dan regulatory requirements

### ⚠️ Considerations:
1. **Complexity**: Lebih banyak steps yang bisa fail
2. **Performance**: Multiple API calls ke ERPNext
3. **Error Handling**: Need robust rollback mechanism
4. **Storage**: More fields di database
5. **UI Updates**: Frontend perlu show workflow status

## 🚀 IMPLEMENTATION STRATEGY

### Phase 1: Add Fields & Basic Workflow
- Add new database fields
- Implement basic sequential creation
- Keep current method as fallback

### Phase 2: Enhanced Error Handling
- Implement rollback mechanism
- Add retry logic for failed stages
- Comprehensive logging

### Phase 3: UI & API Updates  
- Update frontend to show workflow status
- Add API endpoints for workflow tracking
- Implement manual workflow controls

### Phase 4: Advanced Features
- Partial delivery/receipt support
- Workflow customization per company
- Integration with ERPNext workflow states

## 💭 RECOMMENDATION

**Untuk implementasi tahap awal, saya rekomendasikan:**

1. **Keep current shortcut method** sebagai default
2. **Add configuration flag** `ENABLE_FULL_WORKFLOW=true/false`
3. **Implement gradually** starting with Purchase workflow
4. **Add comprehensive logging** untuk troubleshooting
5. **Implement proper rollback** mechanism

Apakah Anda ingin saya implementasikan full workflow ini, atau tetap dengan sistem shortcut yang ada?
