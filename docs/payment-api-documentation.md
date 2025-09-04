# Payment API Documentation

## Overview
Payment API menyediakan sistem pembayaran terintegrasi dengan GTIP Payment Gateway. API ini memungkinkan pembuatan transaksi pembayaran, pemantauan status, dan rekonsiliasi pembayaran.

## Base URL
```
http://localhost:8080/api
```

## Authentication
Semua endpoint payment (kecuali webhook) memerlukan authentication dengan Bearer token.

**Headers Required:**
```
Authorization: Bearer <your_jwt_token>
Content-Type: application/json
```

---

## 📋 **Payment Endpoints**

### 1. Create Payment Transaction
**POST** `/payments/transactions`

Membuat transaksi pembayaran baru di GTIP Payment Gateway.

**Request Body:**
```json
{
  "orderType": "PRODUCT_PURCHASE",
  "productName": "Paket Quota Premium",
  "description": "Pembelian paket quota 1000 transaksi",
  "amount": 50000,
  "items": [
    {
      "name": "Quota Premium Package",
      "quantity": 1,
      "price": 50000
    }
  ],
  "fees": [
    {
      "name": "Admin Fee",
      "value": 2500
    }
  ],
  "customerInfo": {
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "081234567890"
  }
}
```

**Request Fields:**
- `orderType` (string, required): Jenis order (contoh: "PRODUCT_PURCHASE", "SERVICE_PAYMENT")
- `productName` (string, required): Nama produk/layanan
- `description` (string, required): Deskripsi pembayaran
- `amount` (float, required): Jumlah pembayaran (harus > 0)
- `items` (array, required): List item yang dibeli
- `fees` (array, optional): List biaya tambahan
- `customerInfo` (object, optional): Informasi customer

**Success Response (201):**
```json
{
  "success": true,
  "message": "Payment transaction created successfully",
  "data": {
    "transactionId": "TXN_20240101_001",
    "orderId": "ORD_20240101_001",
    "paymentUrl": "https://payment.gtip.co.id/pay?skey=abc123",
    "skey": "abc123",
    "amount": 52500,
    "status": "PENDING",
    "expiresAt": "2024-01-01T11:00:00Z",
    "createdAt": "2024-01-01T10:00:00Z"
  }
}
```

**Error Responses:**
```json
// 400 Bad Request
{
  "error": true,
  "code": 400,
  "message": "Invalid request data",
  "details": "amount must be greater than 0"
}

// 500 Internal Server Error
{
  "error": true,
  "code": 500,
  "message": "Failed to create payment transaction",
  "details": "GTIP service unavailable"
}
```

---

### 2. List Payment Transactions
**GET** `/payments/transactions`

Mengambil daftar transaksi pembayaran user dengan pagination.

**Query Parameters:**
- `page` (int, optional, default: 1): Nomor halaman
- `pageSize` (int, optional, default: 10): Jumlah data per halaman
- `status` (string, optional): Filter berdasarkan status ("PENDING", "PAID", "FAILED", "EXPIRED")
- `startDate` (string, optional): Filter tanggal mulai (format: YYYY-MM-DD)
- `endDate` (string, optional): Filter tanggal akhir (format: YYYY-MM-DD)

**Example Request:**
```
GET /api/payments/transactions?page=1&pageSize=10&status=PAID
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Payment transactions retrieved successfully",
  "data": {
    "transactions": [
      {
        "transactionId": "TXN_20240101_001",
        "orderId": "ORD_20240101_001",
        "productName": "Paket Quota Premium",
        "amount": 52500,
        "status": "PAID",
        "paymentMethod": "BANK_TRANSFER",
        "createdAt": "2024-01-01T10:00:00Z",
        "paidAt": "2024-01-01T10:15:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "pageSize": 10,
      "totalRows": 25,
      "totalPages": 3
    }
  }
}
```

---

### 3. Get Payment Transaction by ID
**GET** `/payments/transactions/:transactionId`

Mengambil detail transaksi pembayaran berdasarkan transaction ID.

**Path Parameters:**
- `transactionId` (string, required): ID transaksi pembayaran

**Example Request:**
```
GET /api/payments/transactions/TXN_20240101_001
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Payment transaction retrieved successfully",
  "data": {
    "transactionId": "TXN_20240101_001",
    "orderId": "ORD_20240101_001",
    "orderType": "PRODUCT_PURCHASE",
    "productName": "Paket Quota Premium",
    "description": "Pembelian paket quota 1000 transaksi",
    "amount": 50000,
    "totalAmount": 52500,
    "status": "PAID",
    "paymentMethod": "BANK_TRANSFER",
    "paymentUrl": "https://payment.gtip.co.id/pay?skey=abc123",
    "items": [
      {
        "name": "Quota Premium Package",
        "quantity": 1,
        "price": 50000
      }
    ],
    "fees": [
      {
        "name": "Admin Fee",
        "value": 2500
      }
    ],
    "customerInfo": {
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "081234567890"
    },
    "createdAt": "2024-01-01T10:00:00Z",
    "paidAt": "2024-01-01T10:15:00Z",
    "expiresAt": "2024-01-01T11:00:00Z"
  }
}
```

**Error Response (404):**
```json
{
  "error": true,
  "code": 404,
  "message": "Payment transaction not found",
  "details": "Transaction TXN_20240101_999 not found"
}
```

---

### 4. Get Payment Transaction by Order ID
**GET** `/payments/transactions/order/:orderId`

Mengambil detail transaksi pembayaran berdasarkan order ID.

**Path Parameters:**
- `orderId` (string, required): ID order pembayaran

**Example Request:**
```
GET /api/payments/transactions/order/ORD_20240101_001
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Payment transaction retrieved successfully",
  "data": {
    // Same structure as Get by Transaction ID
  }
}
```

---

### 5. Manual Payment Reconciliation
**POST** `/payments/reconcile/:orderId`

Melakukan rekonsiliasi manual status pembayaran dari GTIP Payment Gateway.

**Path Parameters:**
- `orderId` (string, required): ID order yang akan direkonsiliasi

**Example Request:**
```
POST /api/payments/reconcile/ORD_20240101_001
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Payment reconciliation completed successfully",
  "data": {
    "orderId": "ORD_20240101_001",
    "previousStatus": "PENDING",
    "currentStatus": "PAID",
    "reconciledAt": "2024-01-01T10:30:00Z",
    "paymentDetails": {
      "paymentMethod": "BANK_TRANSFER",
      "paidAmount": 52500,
      "paidAt": "2024-01-01T10:15:00Z",
      "referenceNumber": "REF123456789"
    }
  }
}
```

**Error Response (409):**
```json
{
  "error": true,
  "code": 409,
  "message": "Payment already reconciled",
  "details": "Order ORD_20240101_001 is already in PAID status"
}
```

---

## 🔗 **GTIP Integration Endpoints**

### 6. Get Transaction Status from GTIP
**GET** `/transactions/services-get-transaction/:orderId`

Endpoint khusus yang kompatibel dengan GTIP Payment API untuk mengambil status transaksi.

**Path Parameters:**
- `orderId` (string, required): ID order

**Example Request:**
```
GET /api/transactions/services-get-transaction/ORD_20240101_001
```

**Success Response (200):**
```json
{
  "status": "success",
  "data": {
    "orderId": "ORD_20240101_001",
    "status": "PAID",
    "amount": 52500,
    "paymentMethod": "BANK_TRANSFER",
    "transactionTime": "2024-01-01T10:15:00Z"
  }
}
```

---

## 🔔 **Webhook Endpoints (Public)**

### 7. Payment Status Webhook
**POST** `/payments/webhook/status`

Webhook endpoint untuk menerima update status pembayaran dari GTIP Payment Gateway.

**⚠️ Note:** Endpoint ini tidak memerlukan authentication karena dipanggil oleh sistem external.

**Request Body:**
```json
{
  "orderId": "ORD_20240101_001",
  "status": "PAID",
  "amount": 52500,
  "paymentMethod": "BANK_TRANSFER",
  "transactionTime": "2024-01-01T10:15:00Z",
  "referenceNumber": "REF123456789",
  "signature": "webhook_signature_hash"
}
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Webhook processed successfully"
}
```

---

## 💡 **Usage Examples**

### Complete Payment Flow Example

#### 1. Create Payment Transaction
```bash
curl -X POST http://localhost:8080/api/payments/transactions \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "orderType": "QUOTA_PURCHASE",
    "productName": "Paket Quota Business",
    "description": "Pembelian paket quota 2000 transaksi",
    "amount": 100000,
    "items": [
      {
        "name": "Business Quota Package",
        "quantity": 1,
        "price": 100000
      }
    ],
    "fees": [
      {
        "name": "Platform Fee",
        "value": 5000
      }
    ],
    "customerInfo": {
      "name": "PT Contoh Perusahaan",
      "email": "admin@contoh.com",
      "phone": "021-12345678"
    }
  }'
```

#### 2. Monitor Payment Status
```bash
curl -X GET http://localhost:8080/api/payments/transactions/TXN_20240101_001 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### 3. Manual Reconciliation (if needed)
```bash
curl -X POST http://localhost:8080/api/payments/reconcile/ORD_20240101_001 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### List Transactions with Filters
```bash
# Get paid transactions from last month
curl -X GET "http://localhost:8080/api/payments/transactions?status=PAID&startDate=2024-01-01&endDate=2024-01-31&page=1&pageSize=20" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## 🔒 **Security Considerations**

### Authentication & Authorization
- All payment endpoints require valid JWT token
- User can only access their own payment transactions
- Admin roles may have additional access (depending on implementation)

### Webhook Security
- Webhook endpoints validate signature from GTIP
- IP whitelist may be implemented for webhook calls
- Always verify webhook authenticity before processing

### Data Privacy
- Payment data is encrypted in transit (HTTPS)
- Sensitive payment information is not stored locally
- Compliance with payment industry standards

---

## 📊 **Error Codes Reference**

| Code | Status | Description |
|------|--------|-------------|
| 200 | Success | Request processed successfully |
| 201 | Created | Payment transaction created |
| 400 | Bad Request | Invalid request parameters |
| 401 | Unauthorized | Authentication required |
| 403 | Forbidden | Insufficient permissions |
| 404 | Not Found | Transaction not found |
| 409 | Conflict | Transaction already processed |
| 500 | Internal Error | Server error or GTIP service unavailable |

---

## 🔧 **Integration Notes**

### Payment Flow Integration
1. **Create Transaction**: Use POST `/payments/transactions` to initiate payment
2. **Redirect User**: Direct user to returned `paymentUrl`
3. **Handle Webhook**: Process status updates via webhook
4. **Verify Status**: Optionally verify with GET endpoints
5. **Reconcile**: Use manual reconciliation for troubleshooting

### Recommended Implementation
```javascript
// Frontend example
const createPayment = async (paymentData) => {
  const response = await fetch('/api/payments/transactions', {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(paymentData)
  });
  
  const result = await response.json();
  
  if (result.success) {
    // Redirect to payment URL
    window.location.href = result.data.paymentUrl;
  }
};

// Check payment status
const checkPaymentStatus = async (transactionId) => {
  const response = await fetch(`/api/payments/transactions/${transactionId}`, {
    headers: {
      'Authorization': `Bearer ${token}`
    }
  });
  
  return response.json();
};
```

### Environment Configuration
```env
# GTIP Payment Configuration
GTIP_BASE_URL=https://api.gtip.co.id
GTIP_SECURITY_KEY=your_security_key
GTIP_TENANT_MAP={"tenant1":"mapping1"}

# Webhook Configuration
WEBHOOK_SECRET=your_webhook_secret
```

---

## 🚀 **Testing Guide**

### Test Payment Creation
```bash
# Test with minimal data
curl -X POST http://localhost:8080/api/payments/transactions \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "orderType": "TEST",
    "productName": "Test Product",
    "description": "Test payment",
    "amount": 10000,
    "items": [{"name": "Test Item", "quantity": 1, "price": 10000}]
  }'
```

### Test Status Check
```bash
# Check all transactions
curl -H "Authorization: Bearer YOUR_TOKEN" \
  http://localhost:8080/api/payments/transactions

# Check specific transaction
curl -H "Authorization: Bearer YOUR_TOKEN" \
  http://localhost:8080/api/payments/transactions/TXN_ID
```

### Webhook Testing
```bash
# Simulate webhook call (for testing)
curl -X POST http://localhost:8080/api/payments/webhook/status \
  -H "Content-Type: application/json" \
  -d '{
    "orderId": "ORD_TEST",
    "status": "PAID",
    "amount": 10000,
    "paymentMethod": "BANK_TRANSFER",
    "transactionTime": "2024-01-01T10:00:00Z"
  }'
```
