# Payment API Quick Start Guide

## 🚀 **Getting Started**

### Prerequisites
1. **Running Application**: Ensure the backend application is running on `http://localhost:8080`
2. **Valid Authentication**: You need a valid JWT token from login
3. **GTIP Configuration**: Ensure GTIP payment service is properly configured

### Environment Setup
```env
# Required environment variables
GTIP_BASE_URL=https://api.gtip.co.id
GTIP_SECURITY_KEY=your_security_key
GTIP_TENANT_MAP={"tenant1":"mapping1"}
```

---

## 📖 **Quick Start Steps**

### Step 1: Authentication
First, get your authentication token:

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "your_email@example.com",
    "password": "your_password"
  }'
```

Save the returned `token` for subsequent requests.

### Step 2: Create Payment Transaction
Create a new payment transaction:

```bash
curl -X POST http://localhost:8080/api/payments/transactions \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "orderType": "QUOTA_PURCHASE",
    "productName": "Paket Quota Premium",
    "description": "Pembelian paket quota 1000 transaksi",
    "amount": 50000,
    "items": [
      {
        "name": "Premium Quota Package",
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
  }'
```

**Response:**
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
    "status": "PENDING"
  }
}
```

### Step 3: Redirect User to Payment
Direct the user to the `paymentUrl` returned in step 2 to complete the payment.

### Step 4: Monitor Payment Status
Check payment status periodically:

```bash
curl -X GET http://localhost:8080/api/payments/transactions/TXN_20240101_001 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

## 💼 **Common Use Cases**

### 1. Quota Package Purchase Flow
```javascript
// Frontend example
const purchaseQuotaPackage = async (packageDetails) => {
  try {
    // Create payment transaction
    const response = await fetch('/api/payments/transactions', {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        orderType: 'QUOTA_PACKAGE',
        productName: packageDetails.name,
        description: `Purchase of ${packageDetails.name}`,
        amount: packageDetails.price,
        items: [{
          name: packageDetails.name,
          quantity: 1,
          price: packageDetails.price
        }],
        customerInfo: {
          name: user.name,
          email: user.email,
          phone: user.phone
        }
      })
    });

    const result = await response.json();
    
    if (result.success) {
      // Store transaction info
      localStorage.setItem('pendingPayment', JSON.stringify({
        transactionId: result.data.transactionId,
        orderId: result.data.orderId
      }));
      
      // Redirect to payment page
      window.location.href = result.data.paymentUrl;
    }
  } catch (error) {
    console.error('Payment creation failed:', error);
  }
};
```

### 2. Payment Status Verification
```javascript
const verifyPaymentStatus = async (transactionId) => {
  try {
    const response = await fetch(`/api/payments/transactions/${transactionId}`, {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    });
    
    const result = await response.json();
    
    return {
      status: result.data.status,
      paidAt: result.data.paidAt,
      amount: result.data.amount
    };
  } catch (error) {
    console.error('Status check failed:', error);
    return null;
  }
};
```

### 3. Payment Return Page Handler
```javascript
// Handle user return from payment gateway
const handlePaymentReturn = async () => {
  const pendingPayment = JSON.parse(localStorage.getItem('pendingPayment'));
  
  if (pendingPayment) {
    const status = await verifyPaymentStatus(pendingPayment.transactionId);
    
    if (status.status === 'PAID') {
      // Payment successful
      showSuccessMessage('Payment successful!');
      // Update UI, refresh quota, etc.
    } else if (status.status === 'FAILED') {
      // Payment failed
      showErrorMessage('Payment failed. Please try again.');
    } else {
      // Still pending
      showInfoMessage('Payment is being processed...');
    }
    
    localStorage.removeItem('pendingPayment');
  }
};
```

---

## 🔧 **Testing with Postman**

### Import Collection
1. Download `payment-api-postman-collection.json`
2. Import into Postman
3. Set environment variables:
   - `baseUrl`: `http://localhost:8080`
   - `authToken`: (will be set automatically after login)

### Test Sequence
1. **Authentication → Login**: Get auth token
2. **Payment Transactions → Create Payment Transaction**: Create new payment
3. **Payment Transactions → Get Payment Transaction by ID**: Check status
4. **Webhooks → Payment Status Webhook (PAID)**: Simulate payment completion

---

## 🐛 **Troubleshooting**

### Common Issues

#### 1. Authentication Failed
```json
{
  "error": true,
  "code": 401,
  "message": "Unauthorized"
}
```
**Solution**: Ensure valid JWT token in Authorization header.

#### 2. Payment Creation Failed
```json
{
  "error": true,
  "code": 400,
  "message": "Invalid request data"
}
```
**Solution**: Check request body format and required fields.

#### 3. GTIP Service Unavailable
```json
{
  "error": true,
  "code": 500,
  "message": "GTIP service unavailable"
}
```
**Solution**: Check GTIP configuration and network connectivity.

#### 4. Transaction Not Found
```json
{
  "error": true,
  "code": 404,
  "message": "Payment transaction not found"
}
```
**Solution**: Verify transaction ID and user ownership.

### Debug Mode
Enable debug logging by setting:
```env
LOG_LEVEL=debug
PAYMENT_DEBUG=true
```

---

## 🔍 **API Response Patterns**

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response data
  }
}
```

### Error Response
```json
{
  "error": true,
  "code": 400,
  "message": "Error description",
  "details": "Detailed error information"
}
```

### Paginated Response
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": {
    "transactions": [...],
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

## 📋 **Payment Status Flow**

```
PENDING → PAID ✅
       → FAILED ❌
       → EXPIRED ⏰
```

### Status Descriptions
- **PENDING**: Payment transaction created, waiting for payment
- **PAID**: Payment completed successfully
- **FAILED**: Payment failed (insufficient funds, card declined, etc.)
- **EXPIRED**: Payment link expired without completion

---

## 🔐 **Security Best Practices**

### API Usage
1. **Always use HTTPS** in production
2. **Validate JWT tokens** on every request
3. **Don't store sensitive payment data** on client-side
4. **Implement proper error handling**

### Webhook Security
1. **Verify webhook signatures** before processing
2. **Use IP whitelisting** for webhook endpoints
3. **Implement idempotency** for webhook processing
4. **Log all webhook activities** for audit trail

---

## 📞 **Support & Resources**

### Documentation Links
- [Full Payment API Documentation](./payment-api-documentation.md)
- [Postman Collection](./payment-api-postman-collection.json)
- [GTIP Payment Gateway Docs](https://docs.gtip.co.id/payment)

### Development Resources
```bash
# Test endpoints
GET /api/health                    # Application health
GET /api/health/erpnext            # ERPNext connectivity
POST /api/payments/webhook/status  # Test webhook processing
```

### Getting Help
- Check server logs for detailed error information
- Use Postman collection for API testing
- Verify environment configuration
- Test with minimal payment amounts first

---

## 🚦 **Production Checklist**

Before deploying to production:

- [ ] **Environment Variables**: All GTIP credentials configured
- [ ] **HTTPS**: SSL certificate installed and configured  
- [ ] **Webhook URL**: Public webhook endpoint accessible
- [ ] **Error Handling**: Proper error logging and monitoring
- [ ] **Testing**: All payment flows tested thoroughly
- [ ] **Security**: IP whitelisting and signature verification enabled
- [ ] **Monitoring**: Payment transaction monitoring setup
- [ ] **Backup**: Payment data backup strategy implemented
