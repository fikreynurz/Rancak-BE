# External Logging System Documentation

Sistem ini terintegrasi dengan external logger endpoint yang mengirim semua logs aplikasi ke server logging terpusat.

## Configuration

Tambahkan konfigurasi berikut ke file `.env`:

```bash
# External Logger Configuration
LOGGER_ENDPOINT=http://192.168.102.10:3121/logger/api/v2/logger
LOGGER_SERVICE_NAME=finance-manager
ENABLE_LOGGING=true
```

## Features

### 1. Automatic HTTP Request/Response Logging
- Semua HTTP requests dan responses otomatis di-log
- Data sensitif (password, token, dll.) otomatis di-mask
- Log level disesuaikan dengan response status:
  - 2xx: INFO level
  - 4xx: NOTICE level  
  - 5xx: ERROR level

### 2. Application-Level Logging
Menggunakan `ApplicationLogger` untuk log events khusus:

#### Transaction Events
```go
appLogger.LogTransactionEvent("create", "New transaction created", &transactionID, &userID)
appLogger.LogTransactionEvent("submit_to_erpnext", "Transaction submitted to ERPNext", &transactionID, &userID)
```

#### User Events
```go
appLogger.LogUserEvent("login", "User logged in successfully", &userID)
appLogger.LogUserEvent("profile_update", "User profile updated", &userID)
```

#### Payment Events
```go
appLogger.LogPaymentEvent("create", "Payment transaction created", &userID, orderID)
appLogger.LogPaymentEvent("status_update", "Payment status updated to paid", &userID, orderID)
```

#### Error Logging
```go
appLogger.LogError("database.connection_error", "Failed to connect to database", err, &userID)
appLogger.LogCriticalError("system.panic", "Application panic occurred", err)
```

#### System Events
```go
appLogger.LogSystemEvent("startup", "Application started successfully")
appLogger.LogSystemEvent("shutdown", "Application shutting down")
```

#### Security Events
```go
appLogger.LogSecurityEvent("unauthorized_access", "Unauthorized API access attempt", &userID, clientID)
appLogger.LogSecurityEvent("invalid_token", "Invalid token provided", &userID, clientID)
```

#### ERPNext Integration Events
```go
appLogger.LogERPNextEvent("document_create", "Document created in ERPNext", &userID, true)
appLogger.LogERPNextEvent("sync_failed", "ERPNext sync failed", &userID, false)
```

## Log Levels

| Level | Value | Description |
|-------|-------|-------------|
| TRACE | 1 | Very detailed debugging information |
| DEBUG | 2 | General debugging information |
| INFO | 3 | Informational messages about normal operations |
| NOTICE | 4 | Significant, non-error conditions |
| WARNING | 5 | Potential problems or unexpected situations |
| ERROR | 6 | Runtime errors that should be investigated |
| CRITICAL | 7 | Severe errors that may cause system failure |
| ALERT | 8 | Immediate action required |
| EMERGENCY | 9 | System is unusable |

## HTTP Methods

| Method | Value |
|--------|-------|
| GET | 1 |
| POST | 2 |
| PUT | 3 |
| PATCH | 4 |
| DELETE | 5 |

## Action Naming Convention

Format: `{serviceName}.{action}`

Examples:
- `finance-manager.transaction.create`
- `finance-manager.user.login`
- `finance-manager.payment.status_update`
- `finance-manager.erpnext.document_submit`

## Data Sanitization

Sistem otomatis menyembunyikan data sensitif:

### Sensitive Fields (di-mask dengan "****")
- password
- token
- secret
- api_key
- authorization
- credit_card
- card_number
- ssn

### Sensitive Headers (di-mask dengan "****")
- Authorization
- Cookie
- Set-Cookie
- X-API-Key
- X-Auth-Token

## Usage Examples

### Menggunakan ApplicationLogger dalam Service

```go
package services

type YourService struct {
    db        *gorm.DB
    appLogger *ApplicationLogger
}

func (s *YourService) CreateTransaction(tx *Transaction) error {
    if err := s.db.Create(tx).Error; err != nil {
        s.appLogger.LogError("transaction.create_failed", 
            "Failed to create transaction in database", err, &tx.UserID)
        return err
    }
    
    s.appLogger.LogTransactionEvent("create", 
        "Transaction created successfully", &tx.ID, &tx.UserID)
    return nil
}
```

### Error Handling dengan Logging

```go
func (h *Handler) CreateItem(c *gin.Context) {
    var request ItemRequest
    if err := c.ShouldBindJSON(&request); err != nil {
        appLogger.LogError("item.validation_failed", 
            "Invalid request body for item creation", err, nil)
        c.JSON(400, gin.H{"error": "Invalid request"})
        return
    }
    
    item, err := h.service.CreateItem(&request)
    if err != nil {
        userID := getUserIDFromContext(c)
        appLogger.LogError("item.create_failed", 
            "Failed to create item", err, userID)
        c.JSON(500, gin.H{"error": "Failed to create item"})
        return
    }
    
    appLogger.LogUserEvent("item_created", 
        fmt.Sprintf("Item %s created", item.Name), getUserIDFromContext(c))
    c.JSON(200, item)
}
```

## Monitoring and Troubleshooting

1. **Check if logging is enabled:**
   ```bash
   # In .env file
   ENABLE_LOGGING=true
   ```

2. **Verify logger endpoint:**
   ```bash
   curl -X POST http://192.168.102.10:3121/logger/api/v2/logger \
   -H "Content-Type: application/json" \
   -d '{"level":3,"action":"test","timestamp":"2025-01-01T00:00:00.000Z"}'
   ```

3. **Check application logs for logger errors:**
   ```
   Failed to send log to external service: connection refused
   ```

## Performance Considerations

- All logging calls are asynchronous (using goroutines)
- Failed log sends don't affect main application flow
- Sensitive data sanitization adds minimal overhead
- Consider disabling logging in production if high throughput is critical

## Security Notes

1. **Data Sanitization**: Sistem otomatis menyembunyikan data sensitif
2. **No Authentication**: Logger endpoint saat ini tidak memerlukan autentikasi
3. **Network Security**: Pastikan komunikasi ke logger endpoint aman
4. **Log Retention**: Atur kebijakan retention di server logging

## Troubleshooting Common Issues

### 1. Logs tidak muncul di logger endpoint
- Periksa `ENABLE_LOGGING=true` di .env
- Periksa koneksi ke `LOGGER_ENDPOINT`
- Periksa logs aplikasi untuk error logging

### 2. Aplikasi lambat
- Logging berjalan asynchronous, seharusnya tidak mempengaruhi performa
- Periksa timeout konfigurasi HTTP client logger

### 3. Data sensitif ter-expose di logs
- Periksa implementasi `SanitizeRequestBody` dan `SanitizeHeaders`
- Tambahkan field sensitif baru ke daftar `sensitiveFields`

## Migration Guide

Untuk menambahkan logging ke handler/service existing:

1. Inject `ApplicationLogger` ke dalam struct service/handler
2. Tambahkan logging calls di tempat yang sesuai
3. Gunakan appropriate log level dan action names
4. Test dengan `ENABLE_LOGGING=false` untuk memastikan aplikasi tetap berfungsi
