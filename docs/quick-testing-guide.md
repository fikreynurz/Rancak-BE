# Quick Testing Guide - Quota Package API

## Setup Postman

### 1. Import Collection dan Environment
1. Buka Postman
2. Klik **Import** 
3. Import file `Quota_Package_API.postman_collection.json`
4. Import file `Quota_Package_Environment.postman_environment.json`

### 2. Set Environment Variables
1. Pilih environment "Quota Package API Environment"
2. Update variable `auth_token` dengan JWT token valid Anda
3. Update `base_url` jika server tidak berjalan di localhost:8080

## Quick Test Sequence

### Test 1: Lihat Paket Yang Tersedia
```
GET /api/quota/packages/available
```
**Expected:** 4 paket quota (Basic, Standard, Premium, Business)

### Test 2: Cek Quota Awal
```
GET /api/quota/me
```
**Expected:** Total quota = 50 (default), used = sesuai penggunaan

### Test 3: Beli Paket Premium
```
POST /api/quota/packages/purchase
Body:
{
  "packageTemplateId": 3,
  "paymentReference": "TEST-001"
}
```
**Expected:** Response success dengan detail pembelian

### Test 4: Verifikasi Quota Bertambah
```
GET /api/quota/me
```
**Expected:** Total quota = 50 + 2000 = 2050

### Test 5: Lihat History Pembelian
```
GET /api/quota/packages/history
```
**Expected:** List pembelian termasuk yang baru saja dibeli

### Test 6: Beli Custom Quota
```
POST /api/quota/custom/purchase
Body:
{
  "quantity": 750,
  "paymentReference": "CUSTOM-TEST-001"
}
```
**Expected:** Response success, total price = 750 * 100 = Rp 75.000

### Test 7: Verifikasi Quota Bertambah dari Custom Purchase
```
GET /api/quota/me
```
**Expected:** Total quota bertambah 750

## Testing Different Packages

### Paket Basic (ID: 1)
- Quantity: 500 quota
- Price: Rp 50.000
- No discount

### Paket Standard (ID: 2)
- Quantity: 1000 quota  
- Price: Rp 100.000
- No discount

### Paket Premium (ID: 3)
- Quantity: 2000 quota
- Base Price: Rp 200.000
- Discount: Rp 20.000
- Final Price: Rp 180.000

### Paket Business (ID: 4)
- Quantity: 5000 quota
- Base Price: Rp 500.000
- Discount: Rp 100.000
- Final Price: Rp 400.000

## Admin Testing (Jika Role Admin)

### List All Purchases
```
GET /api/quota/admin/packages
```
**Expected:** Semua pembelian dari semua user

### Add Quota Manually
```
POST /api/quota/admin/add
Body:
{
  "gtipId": "user123",
  "quantity": 100
}
```

### Create New Package Template
```
POST /api/quota/admin/templates
Body:
{
  "name": "Paket Testing",
  "description": "Paket untuk testing",
  "basePrice": 800000,
  "discount": 50000,
  "quantity": 8000,
  "isActive": true,
  "sortOrder": 10
}
```

### Update Package Template
```
PUT /api/quota/admin/templates/{template_id}
Body:
{
  "basePrice": 900000,
  "discount": 100000
}
```

### Deactivate Package Template
```
DELETE /api/quota/admin/templates/{template_id}
```

### Get All Package Templates (Admin)
```
GET /api/quota/packages
```
**Expected:** Semua template termasuk yang inactive, dengan summary statistics

## Expected Behaviors

1. **Setelah pembelian paket:**
   - Quota user langsung bertambah
   - Payment status = "paid"
   - QuotaApplied = true

2. **Purchase history:**
   - Diurutkan berdasarkan tanggal pembelian (terbaru dulu)
   - Menampilkan detail paket yang dibeli

3. **Available packages:**
   - Hanya menampilkan paket yang aktif (isActive = true)
   - Diurutkan berdasarkan sortOrder

## Troubleshooting

### Error 401 Unauthorized
- Pastikan JWT token valid dan tidak expired
- Pastikan header Authorization: Bearer {token}

### Error 403 Forbidden (Admin endpoints)
- Pastikan user memiliki role admin
- Cek endpoint admin yang memerlukan role admin

### Error 500 Internal Server Error
- Cek log server untuk detail error
- Pastikan database terhubung dengan baik
- Pastikan migration sudah dijalankan

### Package Template Not Found
- Pastikan server sudah dijalankan minimal sekali untuk inisialisasi template
- Cek database apakah table quota_package_templates ada dan berisi data

## Database Verification

Untuk memverifikasi data di database:

```sql
-- Cek template paket
SELECT * FROM quota_package_templates;

-- Cek pembelian paket
SELECT * FROM quota_packages;

-- Cek quota user
SELECT * FROM quotas;
```

## Files Created

1. `docs/quota-package-api.md` - Dokumentasi lengkap API
2. `docs/Quota_Package_API.postman_collection.json` - Postman collection
3. `docs/Quota_Package_Environment.postman_environment.json` - Postman environment
4. `docs/quick-testing-guide.md` - Panduan testing ini

## Next Steps

1. Import collection dan environment ke Postman
2. Update auth_token dengan token valid
3. Jalankan server (`go run .` atau `./main.exe`)
4. Test sequence di atas
5. Verifikasi behavior sesuai expected results
