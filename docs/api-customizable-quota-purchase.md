# API Purchase Customizable Quota Package

## Overview
Endpoint untuk pembelian paket quota yang dapat dikustomisasi dengan quantity sesuai kebutuhan user. Berbeda dengan fixed package, customizable package memungkinkan user memilih quantity quota yang diinginkan dalam batasan minimum dan maksimum.

## Endpoint Details

### POST /api/quota/packages/purchase-custom
Membeli paket quota dengan quantity yang dapat dikustomisasi.

**Authentication Required:** Yes (Client Role)

**Request Body:**
```json
{
  "packageTemplateId": 1,
  "quantity": 500,
  "paymentReference": "PAY_20240101_001"
}
```

**Request Fields:**
- `packageTemplateId` (uint, required): ID template paket yang akan dibeli (harus customizable)
- `quantity` (int, required): Jumlah quota yang diinginkan (min: 1)
- `paymentReference` (string, optional): Referensi pembayaran dari payment gateway

**Success Response (200):**
```json
{
  "success": true,
  "message": "Customizable package purchased successfully",
  "data": {
    "id": 15,
    "quotaId": 5,
    "packageTemplateId": 1,
    "packageName": "Custom Quota",
    "basePrice": 50000,
    "discount": 0,
    "finalPrice": 50000,
    "quantity": 500,
    "purchasedAt": "2024-01-01T10:00:00Z",
    "paymentStatus": "paid",
    "paymentReference": "PAY_20240101_001",
    "quotaApplied": true,
    "packageTemplate": {
      "id": 1,
      "name": "Custom Quota",
      "description": "Flexible quota purchase - choose your own quantity",
      "basePrice": 100,
      "discount": 0,
      "finalPrice": 100,
      "quotaAmount": 0,
      "isActive": true,
      "isCustomizable": true,
      "minQuantity": 50,
      "maxQuantity": 10000
    }
  }
}
```

**Error Responses:**

**400 Bad Request - Invalid Input:**
```json
{
  "error": true,
  "code": 400,
  "message": "Invalid input",
  "details": "validation error details"
}
```

**400 Bad Request - Quantity Exceeds Limits:**
```json
{
  "error": true,
  "code": 400,
  "message": "Quantity exceeds template limits",
  "details": "quantity exceeds limits"
}
```

**401 Unauthorized:**
```json
{
  "error": true,
  "code": 401,
  "message": "Unauthorized",
  "details": "authentication required"
}
```

**404 Not Found - Template Not Found:**
```json
{
  "error": true,
  "code": 404,
  "message": "Package template not found or not customizable",
  "details": "template not found"
}
```

**500 Internal Server Error:**
```json
{
  "error": true,
  "code": 500,
  "message": "Could not purchase customizable package",
  "details": "internal server error"
}
```

## Business Logic

### Customizable Package Features
1. **Template-Based Pricing**: Harga per unit ditentukan dari template
2. **Quantity Validation**: Quantity harus dalam rentang minQuantity - maxQuantity
3. **Dynamic Pricing**: Total harga = basePrice × quantity
4. **Automatic Quota Application**: Quota langsung diterapkan ke akun user

### Price Calculation
- Template dengan `isCustomizable = true` memiliki `basePrice` sebagai harga per unit
- Total harga = `basePrice` × `quantity`
- Contoh: Template "Custom Quota" dengan basePrice Rp 100/quota
  - User beli 500 quota = Rp 100 × 500 = Rp 50,000

### Validation Rules
1. Template harus exist, active, dan customizable
2. Quantity harus ≥ minQuantity dan ≤ maxQuantity
3. User harus terautentikasi
4. Payment reference optional untuk integrasi payment gateway

## Usage Examples

### Example 1: Purchase Custom Quota
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 500,
    "paymentReference": "PAY_20240101_001"
  }'
```

### Example 2: Purchase with Minimum Quantity
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 50
  }'
```

### Example 3: Purchase with Maximum Quantity
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 10000,
    "paymentReference": "PAY_BULK_20240101"
  }'
```

## Integration Notes

### Payment Gateway Integration
- `paymentReference` field dapat digunakan untuk tracking pembayaran
- Status pembayaran default "paid" (untuk simplifikasi)
- Untuk integrasi real payment gateway, tambahkan webhook handler

### Frontend Implementation Tips
1. **Get Template Info**: Panggil GET /api/quota/packages untuk mendapatkan template info
2. **Validate Quantity**: Cek minQuantity dan maxQuantity sebelum submit
3. **Calculate Price**: Show price preview = basePrice × quantity
4. **Handle Errors**: Implement proper error handling untuk setiap error response

### Database Impact
- Record tersimpan di table `quota_packages`
- Quota otomatis bertambah di table `quotas`
- Transaction safety dengan database transaction

## Related Endpoints
- `GET /api/quota/packages` - Get all package templates (admin only)
- `GET /api/quota/packages/available` - Get available packages for clients
- `POST /api/quota/packages/purchase` - Purchase fixed packages
- `POST /api/quota/custom/purchase` - Purchase custom quota (deprecated)
- `GET /api/quota/packages/history` - Get purchase history

## Migration Path
Endpoint ini merupakan evolusi dari:
1. Fixed packages (Basic, Standard, Premium, Business)
2. Custom quota purchase (Rp 100/quota)

Sekarang unified dalam satu sistem template yang fleksibel.
