# Quota Payment API Documentation

## Overview
This API allows users to purchase quota packages through the GTIP Payment Gateway. The system integrates quota management with payment processing, automatically activating quota packages when payments are completed.

## Endpoints

### 1. Prepare Quota Payment

**POST** `/api/quota/payment/prepare`

Creates a payment request for purchasing quota packages. This endpoint converts user-friendly quota purchase requests into GTIP payment format.

**Authentication:** Required (Bearer token)

**Request Body:**
```json
{
  "packageTemplateId": 1,
  "packageName": "Paket Quota Premium",
  "description": "Pembelian paket quota 1000 transaksi",
  "amount": 50000,
  "isCustomizable": false,
  "quantity": 1000,
  "items": [
    {
      "name": "Quota Premium Package",
      "quantity": 1,
      "price": 50000,
      "quotaType": "transaction",
      "quotaAmount": 1000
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
- `packageTemplateId` (optional): ID of the quota package template
- `packageName` (required): Name of the quota package
- `description` (required): Description of the purchase
- `amount` (required): Total amount to be paid
- `isCustomizable` (optional): Whether this is a custom quantity purchase
- `quantity` (optional): Custom quantity for customizable packages
- `items` (required): Array of items being purchased
  - `name`: Item name
  - `quantity`: Item quantity
  - `price`: Item price
  - `quotaType`: Type of quota (e.g., "transaction", "storage")
  - `quotaAmount`: Amount of quota this item provides
- `fees` (optional): Additional fees
- `customerInfo` (required): Customer information

**Response:**
```json
{
  "isSuccess": true,
  "message": "Quota payment request prepared successfully",
  "data": {
    "gtipPaymentRequest": {
      "tenantPk": 12345,
      "duration": 43200,
      "invoices": [
        {
          "orderId": "quota_john_doe_1693750400",
          "userPk": 67890,
          "tenantPk": 12345,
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
          "amount": 50000
        }
      ]
    },
    "quotaPackageInfo": {
      "quotaId": 1,
      "packageTemplateId": 1,
      "packageName": "Paket Quota Premium",
      "basePrice": 50000,
      "discount": 0,
      "finalPrice": 50000,
      "quantity": 1000,
      "paymentStatus": "pending",
      "paymentReference": "quota_john_doe_1693750400",
      "quotaApplied": false
    },
    "description": "Use this GTIP payment request to create payment transaction"
  }
}
```

### 2. Create Payment Transaction

**POST** `/api/payments/transactions`

Creates the actual payment transaction using the GTIP request from the quota payment preparation.

**Authentication:** Required (Bearer token)

**Request Body:**
Use the `gtipPaymentRequest` from the quota payment preparation response:

```json
{
  "tenantPk": 12345,
  "duration": 43200,
  "invoices": [
    {
      "orderId": "quota_john_doe_1693750400",
      "userPk": 67890,
      "tenantPk": 12345,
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
      "amount": 50000
    }
  ]
}
```

**Response:**
```json
{
  "isSuccess": true,
  "message": "OK",
  "data": {
    "transactionId": "TXN123456789",
    "orderId": "quota_john_doe_1693750400",
    "paymentUrl": "https://payment.gtip.com/pay?skey=abc123",
    "skey": "abc123",
    "expiresAt": "2024-09-03T15:00:00Z",
    "amount": 50000,
    "status": "pending"
  }
}
```

## Payment Flow

1. **Prepare Payment**: Call `/api/quota/payment/prepare` with quota package details
2. **Create Transaction**: Use the returned `gtipPaymentRequest` to call `/api/payments/transactions`
3. **User Payment**: Direct user to the `paymentUrl` from the transaction response
4. **Webhook Processing**: When payment is completed, GTIP will call our webhook
5. **Quota Activation**: Our system automatically activates the quota package when payment status becomes "paid"

## Webhook Integration

The system automatically handles payment confirmations through webhooks. When a payment is completed:

1. GTIP calls `/api/payments/webhook/status` with payment status update
2. If status is "paid", the system automatically activates the quota package
3. The purchased quota is added to the user's account
4. The quota package status is updated to "paid" and "quotaApplied" becomes true

## Error Handling

### Common Error Responses

**Authentication Error (401):**
```json
{
  "isSuccess": false,
  "message": "User not authenticated",
  "errorCode": "0001"
}
```

**Validation Error (400):**
```json
{
  "isSuccess": false,
  "message": "Invalid request body: Key: 'QuotaPaymentRequest.PackageName' Error:Field validation for 'PackageName' failed on the 'required' tag",
  "errorCode": "0003"
}
```

**Internal Server Error (500):**
```json
{
  "isSuccess": false,
  "message": "Failed to store pending quota package: database connection error",
  "errorCode": "0004"
}
```

## Integration Example

Here's a complete example of purchasing a quota package:

```javascript
// Step 1: Prepare quota payment
const quotaPaymentRequest = {
  packageTemplateId: 1,
  packageName: "Paket Quota Premium",
  description: "Pembelian paket quota 1000 transaksi",
  amount: 50000,
  items: [
    {
      name: "Quota Premium Package",
      quantity: 1,
      price: 50000,
      quotaType: "transaction",
      quotaAmount: 1000
    }
  ],
  fees: [
    {
      name: "Admin Fee",
      value: 2500
    }
  ],
  customerInfo: {
    name: "John Doe",
    email: "john@example.com",
    phone: "081234567890"
  }
};

// Prepare payment
const prepareResponse = await fetch('/api/quota/payment/prepare', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer ' + accessToken
  },
  body: JSON.stringify(quotaPaymentRequest)
});

const prepareData = await prepareResponse.json();

// Step 2: Create payment transaction
const paymentResponse = await fetch('/api/payments/transactions', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer ' + accessToken
  },
  body: JSON.stringify(prepareData.data.gtipPaymentRequest)
});

const paymentData = await paymentResponse.json();

// Step 3: Redirect user to payment URL
if (paymentData.isSuccess) {
  window.location.href = paymentData.data.paymentUrl;
}
```

## Notes

- The `tenantPk` field is automatically filled from the authenticated user's context for security
- Order IDs are automatically generated with format: `quota_{gtipId}_{timestamp}`
- Payment transactions expire after 12 hours (43200 seconds) by default
- Quota packages are automatically activated when payment status becomes "paid"
- Failed payments do not activate quota packages
- The system maintains a complete audit trail of all payment and quota operations
