# Stock Report Optimization - Always Fresh Reports

## Masalah yang Ditemukan

Setelah testing dengan berbagai date range, ditemukan bahwa ERPNext memiliki perilaku khusus untuk Stock Balance Report:

1. **Report yang sudah ada menjadi stale**: Ketika menggunakan date range yang berbeda (contoh: dari "2025-09-01 to 2025-10-01" ke "2025-09-02 to 2025-10-02"), report lama tidak menunjukkan data yang tepat.

2. **Fresh report diperlukan setiap request**: ERPNext memerlukan generate report baru untuk setiap kombinasi date range yang berbeda untuk mendapatkan data yang akurat.

## Solusi Implementasi

### Before (Sebelum Optimisasi)
```go
// Method lama: coba get existing report dulu, baru generate jika gagal
response, err := s.GetStockReport(company, fromDate, toDate)
if err != nil {
    // Generate only if failed
    s.GeneratePreparedReport("Stock Balance", filters)
}
```

### After (Setelah Optimisasi)
```go
// Method baru: SELALU generate fresh report terlebih dahulu
log.Printf("🔄 Always generating fresh prepared report...")
if genErr := s.GeneratePreparedReport("Stock Balance", filters); genErr != nil {
    return nil, fmt.Errorf("failed to generate prepared report: %w", genErr)
}

// Wait for generation, then fetch
finalResponse, waitErr := s.WaitForPreparedReport(company, &from, &to, 30)
```

## Perubahan Detail

### 1. Default Date Range
- **Before**: Default dari "2020-01-01" (terlalu jauh)
- **After**: Default dari "1 bulan kebelakang sampai hari ini"

```go
// Before
from = "2020-01-01" // Default start date

// After
from = time.Now().AddDate(0, -1, 0) // 1 month ago
```

### 2. Always Generate Strategy
- **Before**: Generate hanya jika get existing report gagal
- **After**: SELALU generate fresh report setiap request

### 3. Better Date Handling
- **Before**: Convert ke string langsung
- **After**: Tetap menggunakan time.Time untuk konsistensi

## API Endpoint Behavior

### GET `/api/reports/stock`

**Behavior Baru:**
1. Always generate fresh prepared report
2. Wait up to 30 seconds for report completion
3. Return fresh data atau status "processing"

**Query Parameters:**
- `from_date` (optional): Format YYYY-MM-DD, default = 1 bulan lalu
- `to_date` (optional): Format YYYY-MM-DD, default = hari ini
- Company otomatis diambil dari user context

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "item_code": "ITEM001",
      "item_name": "Product Name", 
      "opening_qty": 100,
      "closing_qty": 95,
      "valuation_rate": 1000,
      "balance_value": 95000
    }
  ],
  "message": "Fresh stock report retrieved successfully"
}
```

## Testing Workflow

### Test Case 1: Default Date Range
```bash
GET /api/reports/stock
# Should return data from 1 month ago to today
```

### Test Case 2: Custom Date Range
```bash
GET /api/reports/stock?from_date=2025-09-01&to_date=2025-09-02
# Should always generate fresh report for this specific range
```

### Test Case 3: Immediate Second Request
```bash
GET /api/reports/stock?from_date=2025-09-03&to_date=2025-09-04
# Should generate fresh report again (not reuse previous)
```

## Performance Considerations

### Pros:
- ✅ Always accurate/fresh data
- ✅ No stale report issues
- ✅ Consistent behavior across date ranges

### Cons:
- ⚠️ Longer response time (5-30 seconds)
- ⚠️ More load on ERPNext server
- ⚠️ Users need to wait for report generation

## Mitigasi Performance

1. **Timeout Handling**: Max wait 30 seconds
2. **Status Response**: Return "processing" status jika timeout
3. **Retry Mechanism**: User bisa retry setelah beberapa menit
4. **Clear Messaging**: Inform user bahwa report sedang di-generate

## ERPNext API Integration

### Generate Report API
```http
POST http://erpnext-url/api/method/frappe.core.doctype.prepared_report.prepared_report.make_prepared_report

Content-Type: application/json
Authorization: token api_key:api_secret

{
  "report_name": "Stock Balance",
  "filters": {
    "company": "Your Company",
    "from_date": "2025-09-01", 
    "to_date": "2025-09-02",
    "item_code": [],
    "warehouse": [],
    "valuation_field_type": "Currency"
  }
}
```

### Get Report API  
```http
POST http://erpnext-url/api/method/frappe.desk.query_report.run

Content-Type: application/json
Authorization: token api_key:api_secret

{
  "report_name": "Stock Balance",
  "filters": {
    "company": "Your Company",
    "from_date": "2025-09-01",
    "to_date": "2025-09-02"
  }
}
```

## Next Steps

1. **Monitor Performance**: Track response times dan success rates
2. **User Feedback**: Collect feedback about wait times
3. **Caching Strategy**: Pertimbangkan caching untuk date ranges yang sering diakses
4. **Background Jobs**: Pertimbangkan background report generation untuk large date ranges

## Deployment Notes

- ✅ Backward compatible (same API endpoint)
- ✅ No database schema changes required
- ✅ Same authentication/authorization
- ⚠️ Response time akan lebih lama, inform users