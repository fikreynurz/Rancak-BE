# Testing Guide - Customizable Quota Package

## Overview
Panduan testing untuk memastikan fitur customizable quota package berfungsi dengan baik, termasuk edge cases dan error handling.

## Prerequisites
1. Server berjalan di `http://localhost:8080`
2. Database sudah di-migrate dengan template terbaru
3. Admin user tersedia untuk testing admin endpoints
4. Client user tersedia untuk testing client endpoints

## Test Scenarios

### 1. Setup Test Data

#### A. Login sebagai Admin
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "admin123"
  }'
```

Simpan JWT token dari response untuk request berikutnya.

#### B. Verifikasi Template Tersedia
```bash
curl -X GET http://localhost:8080/api/quota/packages \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

Expected: Response berisi template "Custom Quota" dengan `isCustomizable: true`

### 2. Test Customizable Package Purchase

#### A. Valid Purchase - Minimum Quantity
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 50,
    "paymentReference": "TEST_MIN_QTY"
  }'
```

**Expected Result:**
- Status: 200 OK
- Response contains purchase record
- Total price = 100 × 50 = 5,000
- User quota increased by 50

#### B. Valid Purchase - Maximum Quantity
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 10000,
    "paymentReference": "TEST_MAX_QTY"
  }'
```

**Expected Result:**
- Status: 200 OK
- Total price = 100 × 10,000 = 1,000,000
- User quota increased by 10,000

#### C. Valid Purchase - Mid Range Quantity
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 500,
    "paymentReference": "TEST_MID_QTY"
  }'
```

**Expected Result:**
- Status: 200 OK
- Total price = 100 × 500 = 50,000
- User quota increased by 500

### 3. Error Testing

#### A. Quantity Below Minimum
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 10,
    "paymentReference": "TEST_BELOW_MIN"
  }'
```

**Expected Result:**
- Status: 400 Bad Request
- Error message: "Quantity exceeds template limits"

#### B. Quantity Above Maximum
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 20000,
    "paymentReference": "TEST_ABOVE_MAX"
  }'
```

**Expected Result:**
- Status: 400 Bad Request
- Error message: "Quantity exceeds template limits"

#### C. Non-Existent Template
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 999,
    "quantity": 100,
    "paymentReference": "TEST_NOT_FOUND"
  }'
```

**Expected Result:**
- Status: 404 Not Found
- Error message: "Package template not found or not customizable"

#### D. Fixed Package Template (Not Customizable)
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 2,
    "quantity": 100,
    "paymentReference": "TEST_NOT_CUSTOMIZABLE"
  }'
```

**Expected Result:**
- Status: 404 Not Found
- Error message: "Package template not found or not customizable"

#### E. Invalid Input - Missing Fields
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 100
  }'
```

**Expected Result:**
- Status: 400 Bad Request
- Validation error for missing packageTemplateId

#### F. Invalid Input - Negative Quantity
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": -10,
    "paymentReference": "TEST_NEGATIVE"
  }'
```

**Expected Result:**
- Status: 400 Bad Request
- Validation error for negative quantity

#### G. Unauthorized Access
```bash
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 100,
    "paymentReference": "TEST_UNAUTHORIZED"
  }'
```

**Expected Result:**
- Status: 401 Unauthorized

### 4. Integration Testing

#### A. Check Quota After Purchase
```bash
curl -X GET http://localhost:8080/api/quota/me \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN"
```

**Verification:**
- Total quota = initial + sum of all purchases
- Used quota unchanged
- Purchase count incremented

#### B. Check Purchase History
```bash
curl -X GET http://localhost:8080/api/quota/packages/history \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN"
```

**Verification:**
- All purchases listed
- Correct prices calculated
- Payment references recorded

### 5. Admin Testing

#### A. View All Purchases (Admin Only)
```bash
curl -X GET http://localhost:8080/api/quota/admin/packages \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN"
```

**Verification:**
- All user purchases visible
- Statistics updated

#### B. Modify Custom Quota Template
```bash
curl -X PUT http://localhost:8080/api/quota/admin/templates/1 \
  -H "Authorization: Bearer YOUR_ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "basePrice": 120,
    "minQuantity": 100,
    "maxQuantity": 5000
  }'
```

**Verification:**
- Template updated successfully
- New pricing and limits applied

### 6. Performance Testing

#### A. Concurrent Purchases
Jalankan multiple requests secara bersamaan untuk test race conditions:

```bash
# Terminal 1
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 100,
    "paymentReference": "CONCURRENT_1"
  }' &

# Terminal 2  
curl -X POST http://localhost:8080/api/quota/packages/purchase-custom \
  -H "Authorization: Bearer YOUR_CLIENT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "packageTemplateId": 1,
    "quantity": 100,
    "paymentReference": "CONCURRENT_2"
  }' &
```

**Verification:**
- Both purchases succeed
- No data corruption
- Quota correctly summed

### 7. Database Verification

#### A. Check Database Tables
```sql
-- Verify quota_package_templates
SELECT * FROM quota_package_templates WHERE is_customizable = true;

-- Verify quota_packages purchases
SELECT * FROM quota_packages WHERE package_name = 'Custom Quota';

-- Verify user quotas
SELECT * FROM quotas WHERE gt_ip_id = 'your_user_id';
```

#### B. Data Consistency Check
```sql
-- Total purchased quota should match user quota increases
SELECT 
  qp.gt_ip_id,
  SUM(qp.quantity) as total_purchased,
  q.total as current_quota
FROM quota_packages qp
JOIN quotas q ON qp.quota_id = q.id
WHERE qp.package_name = 'Custom Quota'
GROUP BY qp.gt_ip_id, q.total;
```

## Expected Results Summary

### Success Cases
1. ✅ Valid purchases with quantity within limits succeed
2. ✅ Correct price calculation (basePrice × quantity)
3. ✅ Quota automatically applied to user account
4. ✅ Purchase history recorded correctly
5. ✅ Payment references stored

### Error Cases
1. ✅ Quantity outside limits rejected (400)
2. ✅ Non-existent template rejected (404)
3. ✅ Non-customizable template rejected (404)
4. ✅ Invalid input rejected (400)
5. ✅ Unauthorized access rejected (401)

### Integration
1. ✅ Database transactions maintain consistency
2. ✅ Concurrent purchases handled safely
3. ✅ Admin can view and manage all data
4. ✅ Template updates affect future purchases

## Troubleshooting

### Common Issues
1. **Template not found**: Check if Custom Quota template exists and is_active = true
2. **Quantity limits**: Verify minQuantity = 50, maxQuantity = 10000
3. **Authentication**: Ensure JWT token is valid and user role is correct
4. **Database**: Check if migrations ran successfully

### Debug Commands
```bash
# Check template status
curl -X GET http://localhost:8080/api/quota/packages/available \
  -H "Authorization: Bearer YOUR_TOKEN"

# Check user quota before/after
curl -X GET http://localhost:8080/api/quota/me \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Test Automation

Untuk automated testing, buat script bash yang menjalankan semua test cases dan memverifikasi responses:

```bash
#!/bin/bash
# test-customizable-quota.sh

BASE_URL="http://localhost:8080"
# Add your test automation script here
```
