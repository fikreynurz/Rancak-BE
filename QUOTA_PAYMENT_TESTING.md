# Quota Payment Integration - Postman Testing Guide

## Overview
This guide covers testing the new GTIP Payment Hub integrated quota purchase endpoints. These endpoints replace the old direct quota addition flow with a proper payment gateway integration.

## Authentication Setup

### 1. Login and Get Access Token
```
POST {{base_url}}/api/login
Content-Type: application/json

{
    "username": "your_username",
    "password": "your_password"
}
```

**Response:**
```json
{
    "isSuccess": true,
    "message": "Login successful",
    "data": {
        "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
        "refreshToken": "...",
        "user": { ... }
    }
}
```

### 2. Set Authorization Header
For all protected endpoints, add:
```
Authorization: Bearer {{accessToken}}
```

## Environment Variables
Set these variables in your Postman environment:
- `base_url`: `http://localhost:8080` (or your server URL)
- `accessToken`: (from login response)
- `orderId`: (from payment creation response)

---

## New Quota Payment Endpoints

### 1. Get Available Quota Packages

**Purpose:** Check available quota packages before purchasing

```
GET {{base_url}}/api/quota/packages/available
Authorization: Bearer {{accessToken}}
```

**Expected Response:**
```json
{
    "isSuccess": true,
    "message": "Package templates retrieved successfully",
    "data": [
        {
            "id": 1,
            "name": "Basic Package",
            "description": "Basic quota package for small businesses",
            "quantity": 100,
            "basePrice": 50000,
            "finalPrice": 45000,
            "isActive": true,
            "isCustomizable": false
        },
        {
            "id": 5,
            "name": "Custom Package",
            "description": "Customizable quota package",
            "quantity": 1,
            "basePrice": 500,
            "finalPrice": 450,
            "isActive": true,
            "isCustomizable": true,
            "minQuantity": 10,
            "maxQuantity": 1000
        }
    ]
}
```

### 2. Purchase Fixed Quota Package

**Purpose:** Create payment transaction for predefined quota packages (Basic, Standard, Premium, Business)

```
POST {{base_url}}/api/quota/packages/buy
Authorization: Bearer {{accessToken}}
Content-Type: application/json

{
    "packageTemplateId": 1
}
```

**Expected Response:**
```json
{
    "isSuccess": true,
    "message": "Payment transaction created successfully",
    "data": {
        "transactionId": "TXN_20250908_001234",
        "orderId": "ORD_20250908_ABCD1234",
        "paymentUrl": "https://payment.gtip.co.id/checkout?skey=abc123def456",
        "skey": "abc123def456",
        "redirectUrl": "https://payment.gtip.co.id/checkout?skey=abc123def456",
        "expiresAt": "2025-09-09T12:00:00Z",
        "amount": 45000.0,
        "status": "PENDING"
    }
}
```

**Error Cases:**
- **400 Bad Request** - Invalid package template ID
- **400 Bad Request** - Package is customizable (use buy-custom endpoint)
- **401 Unauthorized** - Invalid/expired token
- **500 Internal Server Error** - Payment service error

### 3. Purchase Custom Quota Package

**Purpose:** Create payment transaction for customizable quota packages with user-specified quantity

```
POST {{base_url}}/api/quota/packages/buy-custom
Authorization: Bearer {{accessToken}}
Content-Type: application/json

{
    "packageTemplateId": 5,
    "quantity": 250
}
```

**Expected Response:**
```json
{
    "isSuccess": true,
    "message": "Payment transaction created successfully",
    "data": {
        "transactionId": "TXN_20250908_001235",
        "orderId": "ORD_20250908_EFGH5678",
        "paymentUrl": "https://payment.gtip.co.id/checkout?skey=xyz789abc123",
        "skey": "xyz789abc123",
        "redirectUrl": "https://payment.gtip.co.id/checkout?skey=xyz789abc123",
        "expiresAt": "2025-09-09T12:00:00Z",
        "amount": 112500.0,
        "status": "PENDING"
    }
}
```

**Error Cases:**
- **400 Bad Request** - Invalid package template ID
- **400 Bad Request** - Package is not customizable
- **400 Bad Request** - Quantity outside min/max limits
- **401 Unauthorized** - Invalid/expired token

### 4. Get Purchase Status

**Purpose:** Check payment status and transaction details

```
GET {{base_url}}/api/quota/purchases/{{orderId}}/status
Authorization: Bearer {{accessToken}}
```

**Expected Response:**
```json
{
    "isSuccess": true,
    "message": "Purchase status retrieved successfully",
    "data": {
        "transactionId": "TXN_20250908_001234",
        "orderId": "ORD_20250908_ABCD1234",
        "amount": 45000.0,
        "status": "PAID",
        "createdAt": "2025-09-08T10:30:00Z",
        "updatedAt": "2025-09-08T10:45:00Z",
        "expiresAt": "2025-09-09T12:00:00Z",
        "paymentMethod": "BANK_TRANSFER",
        "paymentDetails": {
            "bankName": "BCA",
            "accountNumber": "1234567890"
        }
    }
}
```

**Error Cases:**
- **404 Not Found** - Order ID not found
- **401 Unauthorized** - Invalid/expired token

---

## Payment Status Flow

### Status Values:
- `PENDING` - Payment transaction created, waiting for payment
- `PAID` - Payment completed successfully
- `EXPIRED` - Payment window expired (after 12 hours)
- `CANCELLED` - Payment cancelled by user
- `FAILED` - Payment failed

### Testing Payment Flow:

1. **Create Payment Transaction** → Status: `PENDING`
2. **Visit Payment URL** → Complete payment on GTIP Payment Hub
3. **Check Status** → Status should change to `PAID`
4. **Quota Addition** → Quota should be automatically added to user account

---

## Testing Scenarios

### Scenario 1: Fixed Package Purchase
1. Get available packages
2. Choose a non-customizable package (isCustomizable: false)
3. Create payment with `POST /packages/buy`
4. Visit payment URL
5. Complete payment
6. Check status until PAID
7. Verify quota added to account

### Scenario 2: Custom Package Purchase
1. Get available packages
2. Choose a customizable package (isCustomizable: true)
3. Create payment with `POST /packages/buy-custom`
4. Specify quantity within min/max limits
5. Visit payment URL
6. Complete payment
7. Check status until PAID
8. Verify correct quantity added to account

### Scenario 3: Error Handling
1. **Invalid Package ID:**
   ```json
   {
       "packageTemplateId": 999
   }
   ```
   Expected: 400 Bad Request

2. **Wrong Endpoint for Package Type:**
   - Use fixed package ID with `/buy-custom`
   - Use customizable package ID with `/buy`
   Expected: 400 Bad Request

3. **Quantity Out of Range:**
   ```json
   {
       "packageTemplateId": 5,
       "quantity": 5000
   }
   ```
   Expected: 400 Bad Request with min/max limits message

4. **Invalid Order ID:**
   ```
   GET /purchases/INVALID_ORDER/status
   ```
   Expected: 404 Not Found

---

## Comparison with Old Endpoints

### ❌ Old Direct Purchase (Deprecated)
```
POST /api/quota/packages/purchase
POST /api/quota/packages/purchase-custom
POST /api/quota/custom/purchase
```
These endpoints directly add quota without payment gateway integration.

### ✅ New Payment-Integrated Purchase
```
POST /api/quota/packages/buy
POST /api/quota/packages/buy-custom
GET /api/quota/purchases/:orderId/status
```
These endpoints create payment transactions through GTIP Payment Hub.

---

## Additional Testing Endpoints

### Check Current Quota
```
GET {{base_url}}/api/quota/me
Authorization: Bearer {{accessToken}}
```

### Get Purchase History
```
GET {{base_url}}/api/quota/packages/history
Authorization: Bearer {{accessToken}}
```

### Payment Service Status
```
GET {{base_url}}/api/payments/transactions
Authorization: Bearer {{accessToken}}
```

---

## Webhook Testing (Development)

For webhook testing, you can manually trigger payment status updates:

```
POST {{base_url}}/api/payments/webhook/status
Content-Type: application/json

{
    "orderId": "ORD_20250908_ABCD1234",
    "status": "PAID",
    "paymentMethod": "BANK_TRANSFER",
    "paidAt": "2025-09-08T10:45:00Z",
    "amount": 45000.0
}
```

---

## Environment Setup

### Development Environment
```
base_url=http://localhost:8080
```

### Staging Environment
```
base_url=https://staging-api.rancak.com
```

### Production Environment
```
base_url=https://api.rancak.com
```

---

## Troubleshooting

### Common Issues:

1. **401 Unauthorized**
   - Check if token is expired
   - Verify Authorization header format
   - Re-login to get fresh token

2. **Payment URL Not Working**
   - Check if GTIP Payment Hub is accessible
   - Verify payment hasn't expired (12 hours)
   - Contact GTIP support if URL is malformed

3. **Quota Not Added After Payment**
   - Check webhook endpoint is reachable
   - Verify payment status is "PAID"
   - Check application logs for webhook processing errors

4. **Package Template Not Found**
   - Verify package ID exists in `/packages/available`
   - Check if package is active
   - Ensure using correct endpoint for package type

---

## Success Criteria

✅ **Payment Integration Test Passed When:**
1. Payment transaction created successfully
2. Payment URL redirects to GTIP Payment Hub
3. Payment completion updates status to "PAID"
4. Quota automatically added to user account
5. Purchase appears in user's history
6. Error cases handled gracefully

---

*Last Updated: September 8, 2025*
*Version: 1.0*
