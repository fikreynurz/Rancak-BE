# GTIP-PAYMENT Get Transaction Status Implementation

## Overview

This document describes the implementation of the `GET /transactions/services-get-transaction/{orderId}` endpoint to match the GTIP-PAYMENT API specification.

## Implementation Details

### 1. GTIP Client Enhancement

**File:** `services/gtip/client.go`

Added new structs and methods:

```go
// GetTransactionStatusResponse represents the detailed transaction status response from GTIP
type GetTransactionStatusResponse struct {
    TransactionId string    `json:"transactionId"`
    Amount        float64   `json:"amount"`
    ExpiredAt     time.Time `json:"expiredAt"`
    CreatedAt     time.Time `json:"createdAt"`
    StatusId      int       `json:"statusId"`
    Status        string    `json:"status"`
    IsPaid        bool      `json:"isPaid"`
    PaymentMethod string    `json:"paymentMethod,omitempty"`
    PaidAt        *time.Time `json:"paidAt,omitempty"`
    PaymentUrl    string    `json:"paymentUrl"`
    Invoices      []InvoiceDetails `json:"invoices"`
    Statement     *StatementDetails `json:"statement,omitempty"`
}

// GetTransactionStatus gets transaction status by order ID from GTIP
func (c *Client) GetTransactionStatus(ctx context.Context, orderId string) (*GetTransactionStatusResponse, error)
```

### 2. Payment Service Enhancement

**File:** `services/payment_service.go`

Added new methods:

```go
// GetPaymentTransactionByOrderId retrieves a payment transaction by order ID
func (s *PaymentService) GetPaymentTransactionByOrderId(ctx context.Context, userPk int64, orderId string) (*models.GetPaymentTransactionResponse, error)

// GetTransactionStatusFromGTIP gets detailed transaction status directly from GTIP API by order ID
func (s *PaymentService) GetTransactionStatusFromGTIP(ctx context.Context, orderId string) (*gtip.GetTransactionStatusResponse, error)
```

### 3. Payment Handler Enhancement

**File:** `handlers/payment_handler.go`

Added new endpoints:

```go
// GetPaymentTransactionByOrderId - Internal endpoint for getting payment transaction by order ID
func (h *PaymentHandler) GetPaymentTransactionByOrderId(c *gin.Context)

// GetTransactionStatusFromGTIP - GTIP-PAYMENT compatible endpoint
func (h *PaymentHandler) GetTransactionStatusFromGTIP(c *gin.Context)
```

### 4. Route Configuration

**File:** `cmd/app/main.go`

Added new routes:

```go
// Internal endpoint (authenticated)
paymentRoutes.GET("/transactions/order/:orderId", paymentHandler.GetPaymentTransactionByOrderId)

// GTIP-PAYMENT compatible endpoint (public, matches external API spec)
api.GET("/transactions/services-get-transaction/:orderId", paymentHandler.GetTransactionStatusFromGTIP)
```

## API Endpoints

### 1. Internal Endpoint (Authenticated)

**Endpoint:** `GET /api/payments/transactions/order/{orderId}`

**Authentication:** Required (JWT Bearer token)

**Response Format:** Standard internal API format

```json
{
  "isSuccess": true,
  "message": "Payment transaction retrieved successfully",
  "data": {
    "transactionId": "20250825D3I2MN105",
    "orderId": "ORD-20250825-79584",
    "amount": 120000,
    // ... standard internal format
  }
}
```

### 2. GTIP-PAYMENT Compatible Endpoint (Public)

**Endpoint:** `GET /api/transactions/services-get-transaction/{orderId}`

**Authentication:** Not required (public endpoint to match GTIP-PAYMENT API spec)

**Response Format:** Exact match with GTIP-PAYMENT documentation

```json
{
    "isSuccess": true,
    "message": "OK",
    "data": {
        "transactionId": "20250825D3I2MN105",
        "amount": 120000,
        "expiredAt": "2025-08-25T15:53:01.000Z",
        "createdAt": "2025-08-25T03:53:00.588Z",
        "statusId": 2,
        "status": "CHECKING",
        "isPaid": false,
        "paymentMethod": "TF_BCA",
        "paidAt": null,
        "paymentUrl": "http://192.168.102.10:8102/?skey={skey}",
        "invoices": [
            {
                "pk": 511,
                "invoiceId": "INV-ORD-20250825-79584",
                "userPk": 218,
                "tenantPk": 29,
                "transactionPk": 494,
                "orderId": "ORD-20250825-79584",
                "amount": 120000,
                "status": 2,
                "createdAt": "2025-08-25T03:53:00.580Z",
                "updatedAt": "2025-08-25T03:53:19.000Z",
                "deletedAt": null,
                "year": 2025,
                "month": 8,
                "day": 25,
                "invoiceItems": [
                    {
                        "id": 570,
                        "invoicePk": 511,
                        "name": "Kuota Rancak",
                        "quantity": 1000,
                        "price": 100000
                    }
                ],
                "invoiceFees": [
                    {
                        "id": 606,
                        "invoicePk": 511,
                        "name": "Biaya Admin",
                        "value": 10000
                    }
                ],
                "invoiceDeductions": []
            }
        ],
        "statement": {
            "id": 263,
            "transactionPk": 494,
            "declaredAt": "2025-08-25T03:53:20.000Z",
            "amount": 119988,
            "paymentMethod": "TF_BCA",
            "deduction": 12,
            "createdAt": "2025-08-25T03:53:14.904Z",
            "updatedAt": "2025-08-25T03:53:19.000Z",
            "deletedAt": null,
            "isDeclared": true
        }
    }
}
```

## Status ID Mapping

The endpoint returns status IDs that match the GTIP-PAYMENT specification:

| Value | Level     | Description                                                |
| ----- | --------- | ---------------------------------------------------------- |
| 1     | PENDING   | Invoice has not been paid                                  |
| 2     | CHECKING  | User declare payment, automatic system checking on process |
| 3     | PAID      | Transaction validated by system                            |
| 4     | SETTLED   |                                                            |
| 7     | EXPIRED   | Transaction expired                                        |
| 8     | CANCELED  | Transaction canceled by user                               |
| 9     | FAILED    | Transaction checking failed after too many attempts        |
| 0     | UNKNOWN   |                                                            |

## Testing

### Example Requests

**Internal endpoint (authenticated):**
```bash
curl -X GET "http://localhost:8080/api/payments/transactions/order/ORD-20250825-79584" \
  -H "Authorization: Bearer <jwt-token>"
```

**GTIP-PAYMENT compatible endpoint (public):**
```bash
curl -X GET "http://localhost:8080/api/transactions/services-get-transaction/ORD-20250825-79584"
```

## Frontend Integration

For frontend integration, you can use the GTIP-PAYMENT compatible endpoint:

```javascript
// Example frontend usage
const getTransactionStatus = async (orderId) => {
  try {
    const response = await fetch(`/api/transactions/services-get-transaction/${orderId}`);
    const result = await response.json();
    
    if (result.isSuccess) {
      // Handle successful response
      console.log('Transaction Status:', result.data);
      return result.data;
    } else {
      // Handle error
      console.error('Error:', result.message);
      throw new Error(result.message);
    }
  } catch (error) {
    console.error('Failed to get transaction status:', error);
    throw error;
  }
};
```

## Notes

1. **Public Endpoint**: The GTIP-PAYMENT compatible endpoint is public (no authentication required) to exactly match the external API specification.

2. **Internal Endpoint**: The internal endpoint requires authentication and returns the standard internal API format.

3. **Data Flow**: The endpoint calls the external GTIP-PAYMENT API to get real-time transaction status, ensuring data consistency.

4. **Error Handling**: Both endpoints handle errors appropriately with proper HTTP status codes and error messages.

5. **Response Format**: The GTIP-PAYMENT compatible endpoint returns exactly the same format as specified in the external API documentation.

## Troubleshooting Payment Redirection Issues

If users are not being redirected to the payment page after creating a transaction, see the comprehensive troubleshooting guide:

**📋 [Payment URL Redirection Troubleshooting Guide](./payment-url-redirection-troubleshooting.md)**

### Quick Fixes

1. **Flutter URL Launcher Issue**: Ensure proper `url_launcher` package configuration
2. **Missing Permissions**: Add INTERNET and QUERY_ALL_PACKAGES permissions on Android
3. **Incorrect skey Encoding**: Use `Uri.encodeComponent()` for the skey parameter
4. **WebView Fallback**: Implement in-app WebView if external browser fails

### Debug Steps

```dart
// Add this debug code to your Flutter app
void debugPaymentUrl(String template, String transactionId, String accessToken) {
  print('🔍 Payment URL Debug:');
  print('Template: $template');
  print('Transaction: $transactionId');
  
  final raw = '$transactionId|$accessToken';
  final b64 = base64.encode(utf8.encode(raw));
  final skey = '5bdai1$b64';
  final finalUrl = template.replaceFirst('{skey}', Uri.encodeComponent(skey));
  
  print('Final URL: $finalUrl');
}
```
