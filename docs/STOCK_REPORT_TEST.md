# Test Stock Report API

## Test Script untuk Stock Report

### 1. Test Stock Report Endpoint
```bash
# Test dengan company pt pengolahan
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer your_token_here" \
  -H "Content-Type: application/json"
```

### 2. Test Stock Ledger Report Endpoint
```bash
# Test dengan company dan item tertentu
curl -X GET "http://localhost:8080/api/reports/stock/ledger?company=pt%20pengolahan&item_code=ITEM-PP-6862" \
  -H "Authorization: Bearer your_token_here" \
  -H "Content-Type: application/json"

# Test dengan date range
curl -X GET "http://localhost:8080/api/reports/stock/ledger?company=pt%20pengolahan&from_date=2025-09-01&to_date=2025-10-01" \
  -H "Authorization: Bearer your_token_here" \
  -H "Content-Type: application/json"
```

### 3. Expected Response Format

#### Stock Report Response:
```json
{
  "code": 200,
  "message": "Stock report retrieved successfully",
  "data": {
    "company": "pt pengolahan",
    "generated_at": "2025-10-01T15:05:24Z",
    "items": [
      {
        "ItemCode": "ITEM-PP-6862",
        "ItemName": "Telur 1 Kg",
        "ItemGroup": "Raw Material",
        "Warehouse": "Stores - PP",
        "StockUOM": "Kg",
        "BalanceQty": 6.0,
        "BalanceValue": 150000.0,
        "ValuationRate": 25000.0
      },
      {
        "ItemCode": "ITEM-PP-9261",
        "ItemName": "Tusuk Sate",
        "ItemGroup": "Raw Material",
        "Warehouse": "Stores - PP",
        "StockUOM": "Set",
        "BalanceQty": 18.0,
        "BalanceValue": 180000.0,
        "ValuationRate": 10000.0
      }
    ],
    "summary": {
      "total_items": 3,
      "total_value": 402000.0,
      "items_with_stock": 3,
      "items_out_of_stock": 0
    }
  }
}
```

### 4. Testing Notes

1. **Authentication Required**: Pastikan menggunakan token yang valid dari user dengan role Admin, Recorder, atau Reviewer

2. **Company Parameter**: Gunakan nama company yang sesuai dengan ERPNext (case sensitive)

3. **URL Encoding**: Company name dengan spasi harus di-encode (contoh: "pt pengolahan" menjadi "pt%20pengolahan")

4. **Error Handling**: API akan memberikan error yang informatif jika:
   - Token tidak valid (401)
   - Role tidak diizinkan (403) 
   - Company parameter missing (400)
   - ERPNext error (500)

### 5. Testing Authorization

#### Test dengan role yang berbeda:

```bash
# Client role (should get 403)
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer client_token" \
  -H "Content-Type: application/json"

# Admin role (should work)
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer admin_token" \
  -H "Content-Type: application/json"

# Recorder role (should work)
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer recorder_token" \
  -H "Content-Type: application/json"

# Reviewer role (should work)
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer reviewer_token" \
  -H "Content-Type: application/json"
```

### 6. Debug Steps

Jika response kosong atau error:

1. **Check ERPNext Connection**:
   ```bash
   curl -X GET "http://localhost:8080/api/health/erpnext" \
     -H "Authorization: Bearer your_token"
   ```

2. **Check Company Exists in ERPNext**:
   ```bash
   curl -X GET "http://localhost:8080/api/erpnext/companies" \
     -H "Authorization: Bearer your_token"
   ```

3. **Check Server Logs**: Lihat log aplikasi untuk error details

4. **Check ERPNext Logs**: Lihat ERPNext logs jika ada database error