# GTIP-PAYMENT Integration Guide

## Overview

This document describes the integration between the Finance Manager backend and GTIP-PAYMENT gateway for processing payment transactions.

## Architecture

```
Frontend (Flutter) → Backend (Golang) → GTIP-PAYMENT API
                   ↓
               Database Storage
                   ↓
              Webhook Updates
```

## Environment Configuration

### Required Environment Variables

```bash
# GTIP Payment Gateway Configuration
GTIP_BASE_URL_DEV=http://192.168.102.10:3105/api
GTIP_BASE_URL_PROD=http://192.168.80.26/api
GTIP_SECURITY_KEY=your-generated-security-key

# Application Environment
GIN_MODE=release
DATABASE_URL=your-database-url
```

### Configuration Loading

The application loads GTIP configuration in `config/config.go`:

```go
type Config struct {
    GtipBaseUrlDev  string `env:"GTIP_BASE_URL_DEV" envDefault:""`
    GtipBaseUrlProd string `env:"GTIP_BASE_URL_PROD" envDefault:""`
    GtipSecurityKey string `env:"GTIP_SECURITY_KEY" envDefault:""`
}

func (c *Config) GetGtipBaseUrl() string {
    if c.GinMode == "release" {
        return c.GtipBaseUrlProd
    }
    return c.GtipBaseUrlDev
}
```

## GTIP Client Implementation

### Client Structure

```go
type Client struct {
    BaseURL string
    APIKey  string
    HTTP    *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
    return &Client{
        BaseURL: baseURL,
        APIKey:  apiKey,
        HTTP:    &http.Client{Timeout: 15 * time.Second},
    }
}
```

### Request Format

GTIP-PAYMENT expects specific request format:

```go
type CreateTransactionDto struct {
    UserPk   int64              `json:"userPk"`   // User's primary key
    TenantPk int64              `json:"tenantPk"` // Tenant's primary key
    Duration int64              `json:"duration"` // Duration in seconds (default: 43200)
    Invoices []CreateInvoiceDto `json:"invoices"` // List of invoices
}

type CreateInvoiceDto struct {
    OrderId    string           `json:"orderId"`
    UserPk     int64            `json:"userPk"`     // Redundant for validation
    TenantPk   int64            `json:"tenantPk"`   // Redundant for validation
    Items      []InvoiceItemDto `json:"items"`
    Fees       []OrderFeeDto    `json:"fees"`
    Deductions []OrderFeeDto    `json:"deductions"`
    Amount     float64          `json:"amount"`
}
```

### Response Format

GTIP-PAYMENT returns responses in specific format:

```go
type ApiResponse[T any] struct {
    IsSuccess bool   `json:"isSuccess"`
    Message   string `json:"message"`
    Data      T      `json:"data"`
    ErrorCode string `json:"errorCode,omitempty"`
}

type CreateTransactionResp struct {
    TransactionId string `json:"transactionId"`
    PaymentUrl    string `json:"paymentUrl"` // Template with {skey}
}
```

## Database Schema

### Payment Tables

```sql
-- Main payment transaction table
CREATE TABLE payment_transactions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    transaction_id VARCHAR(255) NOT NULL UNIQUE,
    user_pk BIGINT NOT NULL,
    tenant_pk BIGINT NOT NULL,
    total_amount DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    status ENUM('PENDING', 'PROCESSING', 'PAID', 'FAILED', 'EXPIRED', 'CANCELLED') NOT NULL DEFAULT 'PENDING',
    payment_url TEXT NULL,
    gtip_transaction_id VARCHAR(255) NULL,
    expires_at TIMESTAMP NULL,
    paid_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- Payment transaction items
CREATE TABLE payment_transaction_items (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    payment_transaction_id BIGINT NOT NULL,
    order_id VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    price DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    amount DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (payment_transaction_id) REFERENCES payment_transactions(id) ON DELETE CASCADE
);

-- Payment transaction fees and deductions
CREATE TABLE payment_transaction_fees (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    payment_transaction_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    type ENUM('FEE', 'DEDUCTION') NOT NULL DEFAULT 'FEE',
    value DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (payment_transaction_id) REFERENCES payment_transactions(id) ON DELETE CASCADE
);
```

### Indexes for Performance

```sql
CREATE INDEX idx_payment_transactions_user_pk ON payment_transactions(user_pk);
CREATE INDEX idx_payment_transactions_tenant_pk ON payment_transactions(tenant_pk);
CREATE INDEX idx_payment_transactions_status ON payment_transactions(status);
CREATE INDEX idx_payment_transactions_expires_at ON payment_transactions(expires_at);
CREATE INDEX idx_payment_transactions_gtip_transaction_id ON payment_transactions(gtip_transaction_id);
CREATE INDEX idx_payment_transaction_items_payment_transaction_id ON payment_transaction_items(payment_transaction_id);
CREATE INDEX idx_payment_transaction_items_order_id ON payment_transaction_items(order_id);
CREATE INDEX idx_payment_transaction_fees_payment_transaction_id ON payment_transaction_fees(payment_transaction_id);
CREATE INDEX idx_payment_transaction_fees_type ON payment_transaction_fees(type(10));
```

## Payment Flow

### 1. Create Payment Transaction

```go
func (s *PaymentService) CreatePaymentTransaction(ctx context.Context, userPk int64, req models.CreatePaymentTransactionRequest) (*models.CreatePaymentTransactionResponse, error) {
    // 1. Validate request data
    // 2. Calculate and verify amounts
    // 3. Convert to GTIP format
    // 4. Call GTIP API
    // 5. Save to database
    // 6. Return response with payment URL template
}
```

### 2. Frontend Payment URL Generation

The frontend must generate the payment URL using this algorithm:

```dart
String buildSkey(String transactionId, String accessToken) {
  final raw = '$transactionId|$accessToken';
  final b64 = base64.encode(utf8.encode(raw));
  return '5bdai1$b64';
}

String buildPaymentUrl(String paymentUrlTemplate, String transactionId, String accessToken) {
  final skey = buildSkey(transactionId, accessToken);
  return paymentUrlTemplate.replaceFirst('{skey}', Uri.encodeComponent(skey));
}
```

### 3. Payment Status Updates

Payment status can be updated via:

1. **Webhook from GTIP-PAYMENT** (recommended)
2. **Polling GTIP status endpoint** (fallback)
3. **Manual status update** (admin only)

## Error Handling

### GTIP API Errors

```go
func (c *Client) CreateTransaction(ctx context.Context, req CreateTransactionDto) (*CreateTransactionResp, error) {
    // ... make HTTP request
    
    var out ApiResponse[CreateTransactionResp]
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
        return nil, err
    }
    
    if !out.IsSuccess {
        return nil, errors.New(out.Message + " (code: " + out.ErrorCode + ")")
    }
    
    return &out.Data, nil
}
```

### Common Error Scenarios

1. **"Forbidden resource"**
   - Invalid or missing GTIP_SECURITY_KEY
   - Wrong API endpoint URL
   - Invalid request headers

2. **"Invalid user information"** 
   - UserPk doesn't exist in GTIP system
   - TenantPk mismatch
   - Authentication issues

3. **"Amount mismatch"**
   - Calculation error in invoice amounts
   - Floating point precision issues
   - Currency conversion problems

## Security Implementation

### API Key Protection

```go
func (c *Client) CreateTransaction(ctx context.Context, req CreateTransactionDto) (*CreateTransactionResp, error) {
    body, _ := json.Marshal(req)
    httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/transactions", bytes.NewReader(body))
    
    // Security headers
    httpReq.Header.Set("Content-Type", "application/json")
    httpReq.Header.Set("security-key", c.APIKey) // Never expose this key to frontend
    
    return c.HTTP.Do(httpReq)
}
```

### Server-Side Validation

```go
func (s *PaymentService) CreatePaymentTransaction(ctx context.Context, userPk int64, req models.CreatePaymentTransactionRequest) (*models.CreatePaymentTransactionResponse, error) {
    // Validate amounts server-side to prevent tampering
    for i, invoice := range req.Invoices {
        calculatedAmount := itemsTotal + feesTotal - deductionsTotal
        if calculatedAmount != invoice.Amount {
            return nil, fmt.Errorf("invoice %d amount mismatch: expected %.2f, got %.2f", i+1, calculatedAmount, invoice.Amount)
        }
        
        // Validate user authorization
        if invoice.UserPk != 0 && invoice.UserPk != userPk {
            return nil, fmt.Errorf("invoice %d userPk mismatch")
        }
    }
}
```

## Monitoring and Logging

### Request Logging

```go
// Log GTIP API calls
log.Printf("GTIP API Request: %s %s", method, url)
log.Printf("Request Body: %s", string(requestBody))
log.Printf("Response Status: %d", resp.StatusCode)
log.Printf("Response Body: %s", string(responseBody))
```

### Error Tracking

```go
// Track payment errors for monitoring
if err != nil {
    log.Printf("Payment Error: UserPk=%d, TenantPk=%d, Error=%s", userPk, req.TenantPk, err.Error())
    
    // Optional: Send to error tracking service
    // errorTracker.CaptureError(err, context)
}
```

### Performance Metrics

```go
// Track payment creation performance
start := time.Now()
resp, err := s.gtipClient.CreateTransaction(ctx, gtipReq)
duration := time.Since(start)

log.Printf("GTIP API Call Duration: %v", duration)
if duration > 5*time.Second {
    log.Printf("SLOW GTIP API CALL: %v", duration)
}
```

## Testing

### Unit Tests

```go
func TestCreatePaymentTransaction(t *testing.T) {
    // Mock GTIP client
    mockClient := &MockGtipClient{}
    service := NewPaymentService(db, mockClient, tenantPK)
    
    // Test successful creation
    req := models.CreatePaymentTransactionRequest{
        TenantPk: 29,
        Invoices: []models.CreatePaymentInvoiceRequest{
            {
                OrderId: "TEST-001",
                Items: []models.PaymentTransactionItemDto{
                    {Name: "Test Item", Quantity: 1, Price: 100},
                },
                Amount: 100,
            },
        },
    }
    
    resp, err := service.CreatePaymentTransaction(context.Background(), 218, req)
    assert.NoError(t, err)
    assert.NotEmpty(t, resp.TransactionId)
}
```

### Integration Tests

```go
func TestGtipIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }
    
    client := gtip.NewClient(testConfig.GtipBaseUrl, testConfig.GtipSecurityKey)
    
    req := gtip.CreateTransactionDto{
        UserPk:   218,
        TenantPk: 29,
        Duration: 43200,
        Invoices: []gtip.CreateInvoiceDto{
            // ... test data
        },
    }
    
    resp, err := client.CreateTransaction(context.Background(), req)
    assert.NoError(t, err)
    assert.NotEmpty(t, resp.TransactionId)
}
```

## Troubleshooting

### Debug Checklist

1. **Environment Variables**
   ```bash
   echo $GTIP_BASE_URL_DEV
   echo $GTIP_SECURITY_KEY
   ```

2. **Network Connectivity**
   ```bash
   curl -X POST $GTIP_BASE_URL_DEV/transactions \
     -H "Content-Type: application/json" \
     -H "security-key: $GTIP_SECURITY_KEY" \
     -d '{"test":"connectivity"}'
   ```

3. **Database Connection**
   ```sql
   SELECT COUNT(*) FROM payment_transactions;
   ```

4. **Application Logs**
   ```bash
   tail -f application.log | grep -i "payment\|gtip"
   ```

### Common Solutions

1. **GTIP API Timeout**
   - Increase HTTP client timeout
   - Check network latency
   - Verify GTIP service status

2. **Database Lock Issues**
   - Use transactions for atomic operations
   - Implement proper connection pooling
   - Monitor database performance

3. **Memory Leaks**
   - Close HTTP response bodies
   - Use context cancellation
   - Monitor goroutine leaks

## Production Considerations

### Load Balancing

- Use Redis for session storage
- Implement proper connection pooling
- Monitor database connection limits

### Scaling

```go
// Use connection pooling
db.DB().SetMaxOpenConns(25)
db.DB().SetMaxIdleConns(5)
db.DB().SetConnMaxLifetime(5 * time.Minute)

// HTTP client pooling
httpClient := &http.Client{
    Timeout: 15 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}
```

### Monitoring

- Set up alerts for payment failures
- Monitor GTIP API response times
- Track payment success rates
- Monitor database performance

---

## Conclusion

This integration provides secure, reliable payment processing through GTIP-PAYMENT gateway with proper error handling, validation, and monitoring. The implementation follows best practices for security and performance while maintaining compatibility with the existing finance manager system.
