# Troubleshooting P&L Statement ERPNext Integration

## Problem
Financial data returns null meskipun di ERPNext platform ada data untuk "PT Expromt Bernada".

## Response Current
```json
{
    "financial_data": {
        "result": null,
        "columns": null,
        "chart": null,
        "report_summary": null,
        "execution_time": 0
    }
}
```

## Potential Issues & Solutions

### 1. Request Format
**Original Format (Yang mungkin salah):**
```json
{
    "report_name": "Profit and Loss Statement",
    "filters": {
        "company": "PT Expromt Bernada",
        "period_start_date": "2025-08-01",
        "period_end_date": "2025-08-31"
    }
}
```

**Fixed Format (ERPNext Standard):**
```json
{
    "report_name": "Profit and Loss Statement",
    "filters": {
        "company": "PT Expromt Bernada",
        "from_date": "2025-08-01",
        "to_date": "2025-08-31"
    }
}
```

### 2. Endpoint Variations
Mencoba beberapa endpoint ERPNext:
- `/api/method/frappe.desk.query_report.run` ✅ (Primary)
- `/method/frappe.desk.query_report.run` (Fallback)
- `/api/method/frappe.desk.reportview.run` (Alternative)

### 3. Authentication Issues
Pastikan:
- API Key dan Secret benar
- User memiliki akses ke report P&L
- Company name exact match di ERPNext

### 4. Company Name Matching
ERPNext sangat sensitif terhadap nama company. Pastikan:
- Nama company di database: "PT Expromt Bernada"
- Nama company di ERPNext: harus exact match
- Case sensitive
- Tidak ada space tambahan

### 5. Response Structure Debugging
Added multiple parsing attempts:
```go
// Try wrapper format
var wrapper struct {
    Message ProfitAndLossData `json:"message"`
}

// Try direct format  
var direct ProfitAndLossData

// Try generic format for debugging
var generic map[string]interface{}
```

## Debugging Steps

### Step 1: Test Manual ERPNext API
```bash
curl -X POST "http://your-erpnext-url/api/method/frappe.desk.query_report.run" \
  -H "Content-Type: application/json" \
  -H "Authorization: token your_api_key:your_secret" \
  -d '{
    "report_name": "Profit and Loss Statement",
    "filters": {
      "company": "PT Expromt Bernada",
      "from_date": "2025-08-01",
      "to_date": "2025-08-31"
    }
  }'
```

### Step 2: Check ERPNext Logs
1. Login ke ERPNext
2. Go to "Error Log" or "Activity Log"
3. Check for API access attempts
4. Look for permission or data errors

### Step 3: Verify Company Data
1. Go to ERPNext → Accounting → Company
2. Search for "PT Expromt Bernada"
3. Verify company exists and is active
4. Check default currency and fiscal year

### Step 4: Check P&L Report Access
1. Go to ERPNext → Reports → Financial Statements → Profit and Loss Statement
2. Select company "PT Expromt Bernada"
3. Set date range: 2025-08-01 to 2025-08-31
4. Verify data shows up in UI

### Step 5: API User Permissions
1. Check if API user has role "Accounts User" or "Accounts Manager"
2. Verify user can access financial reports
3. Test with System Manager role if needed

## Enhanced Logging
Added detailed logging untuk debug:
```go
log.Printf("📤 P&L Request payload: %+v", payload)
log.Printf("📡 P&L Request endpoint: %s", endpoint)
log.Printf("📡 P&L Response status: %d", resp.StatusCode)
log.Printf("📥 P&L Raw response: %s", string(respBody))
```

## Common ERPNext P&L Issues

### Issue 1: No Data for Period
- ERPNext returns empty result if no transactions in period
- Try wider date range: "2025-01-01" to "2025-12-31"

### Issue 2: Company Inactive
- Company might be disabled in ERPNext
- Check company status in Company master

### Issue 3: No Chart of Accounts
- Company might not have proper Chart of Accounts
- Check if accounts exist for the company

### Issue 4: Currency Mismatch
- P&L calculation might fail if currency issues
- Verify default currency in company settings

## Quick Test
Add this endpoint to test P&L connectivity:
```go
// GET /test-pl?company=PT%20Expromt%20Bernada
func (h *ReportHandler) TestPL(c *gin.Context) {
    company := c.Query("company")
    result, err := h.erpNextService.TestProfitAndLossConnection(company)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, result)
}
```

## Expected ERPNext Response Structure
```json
{
  "message": {
    "result": [
      ["Income", "", "1000000", ""],
      ["Expenses", "", "600000", ""],
      ["Net Profit", "", "400000", ""]
    ],
    "columns": [
      {"fieldname": "account", "label": "Account"},
      {"fieldname": "amount", "label": "Amount"}
    ],
    "chart": {...},
    "report_summary": [...],
    "execution_time": 0.45
  }
}
```

## Next Steps
1. Test manual cURL request to ERPNext
2. Check server logs untuk detailed error
3. Verify company name exact match
4. Test dengan date range yang lebih luas
5. Check user permissions di ERPNext
