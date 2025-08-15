# Test Financial Report API

## 1. Test dengan cURL (Windows PowerShell)

### Test Financial Report untuk PT Expromt Bernada
```powershell
# Ganti YOUR_GTIP_TOKEN dengan token yang valid
$token = "YOUR_GTIP_TOKEN"
$url = "http://localhost:8080/api/reports/financial?from=2025-08-01&to=2025-08-31"

Invoke-RestMethod -Uri $url -Method GET -Headers @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}
```

### Test dengan format JSON response
```powershell
$response = Invoke-RestMethod -Uri $url -Method GET -Headers @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

# Pretty print response
$response | ConvertTo-Json -Depth 10
```

## 2. Test Company Endpoints

### Test Get Current User Company
```powershell
$companyUrl = "http://localhost:8080/api/companies/current"
Invoke-RestMethod -Uri $companyUrl -Method GET -Headers @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}
```

### Test Get Company for ERPNext
```powershell
$erpNextUrl = "http://localhost:8080/api/companies/erp-next"
Invoke-RestMethod -Uri $erpNextUrl -Method GET -Headers @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}
```

## 3. Check Server Logs

Monitor server console output untuk melihat:
- 🔍 P&L Request payload
- 📡 P&L Response status
- 📥 P&L Raw response
- Debugging information

## 4. Expected Response Structure

### Successful Response
```json
{
    "company_info": {
        "business_type": "manufacturing",
        "erp_next_synced": true,
        "id": 2,
        "name": "PT Expromt Bernada",
        "user_gtip_id": "f9a8eed9-45fe-42f2-bbad-a3d7e94ee2bf"
    },
    "financial_data": {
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
    },
    "message": "Financial report retrieved successfully for user's company",
    "report_period": {
        "from": "2025-08-01",
        "to": "2025-08-31"
    }
}
```

## 5. Troubleshooting Steps

### If financial_data is still null:

1. **Check Company Name Match**
   - Verify exact company name in ERPNext
   - Case sensitive match required

2. **Test Manual ERPNext API**
   ```powershell
   # Direct test ke ERPNext server
   $erpNextUrl = "http://192.168.1.14:8000/api/method/frappe.desk.query_report.run"
   $payload = @{
       report_name = "Profit and Loss Statement"
       filters = @{
           company = "PT Expromt Bernada"
           from_date = "2025-08-01"
           to_date = "2025-08-31"
       }
   } | ConvertTo-Json

   Invoke-RestMethod -Uri $erpNextUrl -Method POST -Body $payload -Headers @{
       "Authorization" = "token YOUR_API_KEY:YOUR_SECRET"
       "Content-Type" = "application/json"
   }
   ```

3. **Check ERPNext Permissions**
   - Verify API user has "Accounts User" role
   - Test P&L report access in ERPNext UI

4. **Verify Date Range**
   - Try wider date range: "2025-01-01" to "2025-12-31"
   - Check if there are transactions in the period

## 6. Debug with Test Endpoint

Add a debug endpoint untuk test P&L connection:
```go
// Add this to report_handler.go
func (h *ReportHandler) TestPL(c *gin.Context) {
    company := c.Query("company")
    if company == "" {
        company = "PT Expromt Bernada"
    }
    
    result, err := h.erpNextService.TestProfitAndLossConnection(company)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, result)
}
```

Test URL: `http://localhost:8080/test-pl?company=PT%20Expromt%20Bernada`
