# Payment API Documentation

## Overview

The Payment API provides endpoints for creating and managing payment transactions integrated with GTIP-PAYMENT gateway. This API handles payment processing for quota purchases and other transactions within the finance manager system.

## Authentication

All payment endpoints require JWT authentication. Include the JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Base URL

```
Production: https://your-domain/api/payments
Development: http://localhost:8080/api/payments
```

## Response Format

### Success Response

```json
{
  "isSuccess": true,
  "message": "OK",
  "data": {
    // Response data here
  }
}
```

### Error Response

```json
{
  "isSuccess": false,
  "message": "Error description",
  "errorCode": "0001"
}
```

## Error Codes

| Code | Description |
|------|-------------|
| 0001 | User not authenticated |
| 0002 | Invalid user information |
| 0003 | Invalid request body |
| 0004 | Payment transaction creation failed |
| 0005 | Payment transaction not found |
| 0006 | Payment status update failed |

---

## Endpoints

### 1. Create Payment Transaction

Creates a new payment transaction with GTIP payment gateway.

**Endpoint:** `POST /transactions`

**Request Headers:**
```
Content-Type: application/json
Authorization: Bearer <jwt-token>
```

**Request Body:**
```json
{
  "tenantPk": 29,
  "duration": 43200,
  "invoices": [
    {
      "orderId": "ORD-20250823-001",
      "userPk": 218,
      "tenantPk": 29,
      "items": [
        {
          "name": "Kuota Rancak",
          "quantity": 1000,
          "price": 100000.0
        }
      ],
      "fees": [
        {
          "name": "Biaya Admin",
          "value": 10000.0
        }
      ],
      "deductions": [
        {
          "name": "Diskon Kemerdekaan",
          "value": 5000.0
        }
      ],
      "amount": 105000.0
    }
  ]
}
```

**Request Body Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| tenantPk | number | Yes | Tenant's primary key (internal ID) |
| duration | number | No | Duration in seconds (default: 43200 = 12 hours) |
| invoices | array | Yes | List of invoices (minimum 1 required) |

**Invoice Object Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| orderId | string | Yes | External or internal order reference |
| userPk | number | Yes | User's primary key (redundant for validation) |
| tenantPk | number | Yes | Tenant's primary key (redundant for validation) |
| items | array | Yes | List of invoice items (minimum 1 required) |
| fees | array | No | List of fees applied to the invoice |
| deductions | array | No | List of deductions/discounts |
| amount | number | Yes | Total invoice amount after fees and deductions |

**Item Object Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | Yes | Item name or description |
| quantity | number | Yes | Quantity of the item |
| price | number | Yes | Total price for the item |

**Fee/Deduction Object Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | Yes | Fee or deduction name |
| value | number | Yes | Amount of fee or deduction |

**Success Response (200):**
```json
{
  "isSuccess": true,
  "message": "OK",
  "data": {
    "transactionId": "20250823XXXXX01",
    "paymentUrl": "http://192.168.102.10:8102/?skey={skey}",
    "redirectUrl": "http://192.168.102.10:8102/?skey=5bdai1MjAyNTA4...",
    "expiresAt": "2025-08-24T10:00:00Z",
    "amount": 105000.0,
    "status": "pending"
  }
}
```

**Error Response (400):**
```json
{
  "isSuccess": false,
  "message": "Invalid request body: invoice amount mismatch",
  "errorCode": "0003"
}
```

**cURL Example:**
```bash
curl -X POST http://localhost:8080/api/payments/transactions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..." \
  -d '{
    "tenantPk": 29,
    "invoices": [
      {
        "orderId": "ORD-TEST-001",
        "userPk": 218,
        "tenantPk": 29,
        "items": [
          {
            "name": "Kuota Rancak",
            "quantity": 1000,
            "price": 100000
          }
        ],
        "fees": [
          {
            "name": "Biaya Admin",
            "value": 10000
          }
        ],
        "deductions": [],
        "amount": 110000
      }
    ]
  }'
```

---

### 2. Get Payment Transaction

Retrieves payment transaction details by transaction ID.

**Endpoint:** `GET /transactions/{transactionId}`

**Request Headers:**
```
Authorization: Bearer <jwt-token>
```

**Path Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| transactionId | string | Yes | Payment transaction ID |

**Success Response (200):**
```json
{
  "isSuccess": true,
  "message": "OK",
  "data": {
    "transactionId": "20250823XXXXX01",
    "orderId": "ORD-20250823-001",
    "amount": 105000.0,
    "status": "paid",
    "paymentUrl": "http://192.168.102.10:8102/?skey={skey}",
    "expiresAt": "2025-08-24T10:00:00Z",
    "createdAt": "2025-08-23T22:00:00Z",
    "paidAt": "2025-08-23T22:15:00Z",
    "items": [
      {
        "name": "Kuota Rancak",
        "quantity": 1000,
        "price": 100000.0
      }
    ],
    "fees": [
      {
        "name": "Biaya Admin",
        "value": 10000.0,
        "type": "fee"
      }
    ],
    "deductions": []
  }
}
```

**cURL Example:**
```bash
curl -X GET http://localhost:8080/api/payments/transactions/20250823XXXXX01 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```

---

### 3. List Payment Transactions

Retrieves paginated list of payment transactions for the authenticated user.

**Endpoint:** `GET /transactions`

**Request Headers:**
```
Authorization: Bearer <jwt-token>
```

**Query Parameters:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| page | number | No | 1 | Page number for pagination |
| pageSize | number | No | 10 | Number of items per page (max: 100) |
| status | string | No | - | Filter by status: pending, paid, failed, expired, cancelled |

**Success Response (200):**
```json
{
  "isSuccess": true,
  "message": "OK",
  "data": {
    "transactions": [
      {
        "transactionId": "20250823XXXXX01",
        "orderId": "ORD-20250823-001",
        "amount": 105000.0,
        "status": "paid",
        "createdAt": "2025-08-23T22:00:00Z",
        "expiresAt": "2025-08-24T10:00:00Z",
        "paidAt": "2025-08-23T22:15:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "pageSize": 10,
      "total": 25,
      "totalPages": 3
    }
  }
}
```

**cURL Example:**
```bash
curl -X GET "http://localhost:8080/api/payments/transactions?page=1&pageSize=20&status=paid" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```

---

### 4. Update Payment Status (Webhook)

Updates payment transaction status. This endpoint is typically called by the payment gateway webhook.

**Endpoint:** `POST /webhook/status`

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "transactionId": "20250823XXXXX01",
  "status": "paid",
  "paidAt": "2025-08-23T22:15:00Z",
  "signature": "webhook-signature-hash"
}
```

**Request Body Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| transactionId | string | Yes | Payment transaction ID |
| status | string | Yes | New status: pending, paid, failed, expired, cancelled |
| paidAt | string | No | Payment completion timestamp (ISO 8601) |
| signature | string | No | Webhook signature for verification |

**Success Response (200):**
```json
{
  "isSuccess": true,
  "message": "Payment status updated successfully",
  "data": null
}
```

---

## Payment URL Usage

After creating a payment transaction, the frontend needs to construct the payment URL:

### Frontend Implementation (Flutter/Dart)

```dart
String buildPaymentUrl(String paymentUrlTemplate, String transactionId, String accessToken) {
  // Generate skey: "5bdai1" + base64(transactionId|accessToken)
  final raw = '$transactionId|$accessToken';
  final b64 = base64.encode(utf8.encode(raw));
  final skey = '5bdai1$b64';
  
  // Replace {skey} in payment URL template
  return paymentUrlTemplate.replaceFirst('{skey}', Uri.encodeComponent(skey));
}

// Usage
final paymentUrl = buildPaymentUrl(
  response.data['paymentUrl'], 
  response.data['transactionId'], 
  userAccessToken
);

// Open payment page
await launchUrl(Uri.parse(paymentUrl));
```

### Example Payment URL

Template: `http://192.168.102.10:8102/?skey={skey}`

Final URL: `http://192.168.102.10:8102/?skey=5bdai1MjAyNTA4MjFYWFhYMDF8ZXlqc2Fsa2NsYWtz...`

---

## Payment Status Flow

```
PENDING → PAID (success)
       → FAILED (payment failed)
       → EXPIRED (timeout)
       → CANCELLED (user cancelled)
```

### Status Descriptions

- **PENDING**: Payment transaction created, waiting for payment
- **PAID**: Payment completed successfully
- **FAILED**: Payment processing failed
- **EXPIRED**: Payment expired due to timeout
- **CANCELLED**: Payment cancelled by user or system

---

## Integration Notes

### Server-Side Validation

The backend performs several validations:

1. **Amount Calculation**: Validates that invoice amount = items total + fees - deductions
2. **User Authorization**: Ensures userPk in invoice matches authenticated user
3. **Tenant Validation**: Validates tenantPk consistency across request
4. **Duration Limits**: Enforces reasonable payment duration limits

### Database Storage

Payment transactions are stored with full audit trail:
- Transaction details and status
- Individual items, fees, and deductions
- Timestamps for creation, expiry, and payment
- Integration with user and tenant data

### Error Handling

- **Network Errors**: Retry with exponential backoff
- **Validation Errors**: Return specific error messages
- **Gateway Errors**: Log and return formatted error responses
- **Database Errors**: Rollback transactions on failure

---

## Testing

### Test Environment

```bash
# Set environment variables
export GTIP_BASE_URL_DEV="http://192.168.102.10:3105/api"
export GTIP_SECURITY_KEY="your-test-security-key"

# Run application
./main
```

### Sample Test Request

```bash
# Test payment creation
curl -X POST http://localhost:8080/api/payments/transactions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d @test-payment-request.json
```

### Test Data (test-payment-request.json)

```json
{
  "tenantPk": 29,
  "invoices": [
    {
      "orderId": "TEST-ORD-001",
      "userPk": 218,
      "tenantPk": 29,
      "items": [
        {
          "name": "Test Quota",
          "quantity": 100,
          "price": 50000
        }
      ],
      "fees": [
        {
          "name": "Admin Fee",
          "value": 5000
        }
      ],
      "deductions": [],
      "amount": 55000
    }
  ]
}
```

---

## Troubleshooting

### Common Issues

1. **"Forbidden resource" error**
   - Check GTIP_SECURITY_KEY environment variable
   - Verify GTIP base URL configuration
   - Ensure proper request headers

2. **"Invalid user information" error**
   - Verify JWT token is valid and not expired
   - Check user authentication middleware

3. **"Amount mismatch" error**
   - Verify calculation: amount = items total + fees - deductions
   - Check for floating point precision issues

4. **Payment URL not working**
   - Verify skey generation algorithm
   - Check base64 encoding and URL encoding
   - Ensure payment URL template is correct

### Debug Logging

Enable debug logging to troubleshoot issues:

```bash
# Enable debug mode
export GIN_MODE=debug
export LOG_LEVEL=debug

# Check logs
tail -f application.log | grep -i payment
```

---

## Security Considerations

1. **API Key Protection**: Never expose GTIP_SECURITY_KEY in frontend
2. **JWT Validation**: Always validate JWT tokens on server side
3. **Amount Validation**: Server-side calculation prevents tampering
4. **Webhook Security**: Implement signature verification for webhooks
5. **Rate Limiting**: Implement rate limiting for payment endpoints
6. **Audit Logging**: Log all payment operations for audit trail

---

## Changelog

| Version | Date | Changes |
|---------|------|---------|
| 1.0.0 | 2025-08-23 | Initial payment API implementation |
| | | - Create payment transaction |
| | | - Get payment transaction details |
| | | - List payment transactions |
| | | - Webhook status updates |
| | | - GTIP-PAYMENT integration |

---

## Support

For technical support or questions regarding the Payment API:

- **Documentation**: Check this document and related docs in `/docs` folder
- **Logs**: Check application logs for detailed error messages
- **Environment**: Verify all environment variables are properly set
- **Testing**: Use the provided test examples to validate implementation
