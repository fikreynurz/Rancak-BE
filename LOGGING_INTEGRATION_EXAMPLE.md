# Example Integration: Adding Logging to Existing Handler

Berikut contoh cara mengintegrasikan logging system ke handler yang sudah ada:

## Before (Existing Handler)

```go
package handlers

type TransactionHandler struct {
    service *services.TransactionService
    quotaService *services.QuotaService
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
    var req CreateTransactionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }

    transaction, err := h.service.CreateTransaction(&req)
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to create transaction"})
        return
    }

    c.JSON(200, transaction)
}
```

## After (With Logging)

```go
package handlers

type TransactionHandler struct {
    service     *services.TransactionService
    quotaService *services.QuotaService
    appLogger   *services.ApplicationLogger  // Add logger
}

// Update constructor
func NewTransactionHandler(
    service *services.TransactionService, 
    quotaService *services.QuotaService,
    appLogger *services.ApplicationLogger,  // Add logger parameter
) *TransactionHandler {
    return &TransactionHandler{
        service:     service,
        quotaService: quotaService,
        appLogger:   appLogger,
    }
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
    userID := getUserIDFromContext(c)
    
    var req CreateTransactionRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        // Log validation error
        h.appLogger.LogError("transaction.validation_failed", 
            "Invalid request body for transaction creation", err, userID)
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }

    // Log transaction creation attempt
    h.appLogger.LogTransactionEvent("create_attempt", 
        "User attempting to create new transaction", nil, userID)

    transaction, err := h.service.CreateTransaction(&req)
    if err != nil {
        // Log creation failure
        h.appLogger.LogError("transaction.create_failed", 
            "Failed to create transaction in service layer", err, userID)
        c.JSON(500, gin.H{"error": "Failed to create transaction"})
        return
    }

    // Log successful creation
    h.appLogger.LogTransactionEvent("create_success", 
        fmt.Sprintf("Transaction created successfully with type: %s", req.Type), 
        &transaction.ID, userID)

    c.JSON(200, transaction)
}

// Helper function to extract user ID from context
func getUserIDFromContext(c *gin.Context) *uint32 {
    if gtipUser, exists := c.Get("gtip_user"); exists {
        if userMap, ok := gtipUser.(map[string]interface{}); ok {
            if id, exists := userMap["user_id"]; exists {
                if idFloat, ok := id.(float64); ok {
                    uid := uint32(idFloat)
                    return &uid
                }
            }
        }
    }
    return nil
}
```

## In main.go (Injection)

```go
// Before
transactionHandler := handlers.NewTransactionHandler(transactionService, quotaService)

// After
transactionHandler := handlers.NewTransactionHandler(transactionService, quotaService, appLogger)
```

## Service Layer Integration

```go
package services

type TransactionService struct {
    db        *gorm.DB
    appLogger *services.ApplicationLogger  // Add logger
}

func (s *TransactionService) CreateTransaction(req *CreateTransactionRequest) (*Transaction, error) {
    // Log database operation attempt
    s.appLogger.LogDatabaseEvent("transaction_insert_attempt", 
        "Attempting to insert new transaction", nil)

    tx := &Transaction{
        Type:        req.Type,
        Amount:      req.Amount,
        Description: req.Description,
        UserID:      req.UserID,
    }

    if err := s.db.Create(tx).Error; err != nil {
        // Log database error
        s.appLogger.LogDatabaseEvent("transaction_insert_failed", 
            "Failed to insert transaction", err)
        return nil, err
    }

    // Log successful database operation
    s.appLogger.LogDatabaseEvent("transaction_insert_success", 
        fmt.Sprintf("Transaction %d inserted successfully", tx.ID), nil)

    // Log quota usage if applicable
    if req.UseQuota {
        s.appLogger.LogQuotaEvent("usage", 
            fmt.Sprintf("Quota used for transaction %d", tx.ID), &req.UserID)
    }

    return tx, nil
}

func (s *TransactionService) SubmitToERPNext(tx *Transaction) error {
    // Log ERPNext submission attempt
    s.appLogger.LogERPNextEvent("submit_attempt", 
        fmt.Sprintf("Attempting to submit transaction %d to ERPNext", tx.ID), 
        &tx.UserID, true)

    err := s.erpNextService.CreateDocument("Purchase Invoice", tx)
    if err != nil {
        // Log ERPNext submission failure
        s.appLogger.LogERPNextEvent("submit_failed", 
            fmt.Sprintf("Failed to submit transaction %d: %v", tx.ID, err), 
            &tx.UserID, false)
        return err
    }

    // Log successful submission
    s.appLogger.LogERPNextEvent("submit_success", 
        fmt.Sprintf("Transaction %d submitted to ERPNext successfully", tx.ID), 
        &tx.UserID, true)

    return nil
}
```

## Authentication Events

```go
func (h *AuthHandler) Login(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.appLogger.LogAuthEvent("login_validation_failed", 
            "Invalid login request format", nil, c.GetHeader("GTIP-Client-Id"), false)
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }

    user, token, err := h.service.Authenticate(req.Username, req.Password)
    if err != nil {
        h.appLogger.LogAuthEvent("login_failed", 
            fmt.Sprintf("Login failed for username: %s", req.Username), 
            nil, c.GetHeader("GTIP-Client-Id"), false)
        c.JSON(401, gin.H{"error": "Invalid credentials"})
        return
    }

    h.appLogger.LogAuthEvent("login_success", 
        "User logged in successfully", &user.ID, c.GetHeader("GTIP-Client-Id"), true)

    c.JSON(200, gin.H{"token": token, "user": user})
}
```

## Error Recovery and Logging

```go
func (h *Handler) ProcessPayment(c *gin.Context) {
    userID := getUserIDFromContext(c)
    
    defer func() {
        if r := recover(); r != nil {
            // Log panic events
            h.appLogger.LogCriticalError("payment.panic", 
                fmt.Sprintf("Panic occurred during payment processing: %v", r), 
                fmt.Errorf("%v", r))
            c.JSON(500, gin.H{"error": "Internal server error"})
        }
    }()

    // Your payment processing logic here
}
```

## Key Benefits

1. **Centralized Logging**: All logs go to one external endpoint
2. **Structured Data**: Consistent format across all services
3. **Automatic Sanitization**: Sensitive data automatically masked
4. **Performance**: Asynchronous logging doesn't block requests
5. **Monitoring**: Easy to track application behavior and errors
6. **Debugging**: Detailed context for troubleshooting issues

## Best Practices

1. **Log at appropriate levels**: Don't use ERROR for validation failures
2. **Include context**: User ID, transaction ID, order ID, etc.
3. **Sanitize data**: Never log raw passwords or sensitive information
4. **Be descriptive**: Use clear action names and details
5. **Don't over-log**: Avoid logging every small operation
6. **Handle failures gracefully**: Logging failures shouldn't crash the app
