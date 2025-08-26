# API Create Item dengan Standardized Asset Category

## Overview

API `/api/erpnext/items` (POST) sekarang otomatis mengatur **Asset Category** untuk item yang ditandai sebagai asset dengan format standar: `Asset Items - {CompanyAbbr}`.

## 🎯 Key Features

### Auto Asset Category Setting
- ✅ **Otomatis** mengatur asset category ketika `is_fixed_asset: true`
- ✅ **Konsisten** menggunakan format `Asset Items - {CompanyAbbr}`
- ✅ **Transparan** - Frontend tidak perlu input asset category lagi
- ✅ **Error-free** - Tidak ada lagi error "Asset Category not found"

### Algoritma
1. 🔍 **Cek** apakah item adalah asset (`is_fixed_asset: true`)
2. 🏢 **Ambil** company name dari request body
3. 📋 **Generate** company abbreviation menggunakan ERPNext API atau fallback
4. 🎯 **Set** asset category ke `Asset Items - {CompanyAbbr}`
5. ✅ **Proceed** dengan item creation di ERPNext

---

## 📋 Request Body Format

### Item Biasa (Non-Asset)
```json
{
    "item_code": "PAPER-A4-001",
    "item_name": "Kertas A4",
    "item_group": "Raw Material",
    "stock_uom": "Rim",
    "company": "PT Expromt Bernada",
    "is_fixed_asset": false
}
```

### Item Asset (Auto Asset Category)
```json
{
    "item_code": "LAPTOP-DELL-001", 
    "item_name": "Laptop Dell Inspiron",
    "item_group": "All Item Groups",
    "stock_uom": "Unit",
    "company": "PT Expromt Bernada",
    "is_fixed_asset": true,
    "asset_category": "Electronic Equipments"  // ⚠️ AKAN DIGANTI otomatis menjadi "Asset Items - PEB"
}
```

**Hasil Akhir di ERPNext:**
```json
{
    "item_code": "LAPTOP-DELL-001",
    "item_name": "Laptop Dell Inspiron", 
    "item_group": "All Item Groups",
    "stock_uom": "Unit",
    "company": "PT Expromt Bernada",
    "is_fixed_asset": true,
    "asset_category": "Asset Items - PEB"  // ✅ Otomatis di-set oleh sistem
}
```

---

## 🔄 Mapping Company → Asset Category

| Company Name | Abbreviation | Asset Category |
|--------------|--------------|----------------|
| PT Expromt Bernada | PEB | `Asset Items - PEB` |
| PT Teknologi Indonesia | PTI | `Asset Items - PTI` |
| CV Maju Jaya | CMJ | `Asset Items - CMJ` |
| PT Rancak Digital | PRD | `Asset Items - PRD` |

---

## 🛠️ Implementation Details

### Backend Flow
```go
// 1. Handler receives request
func (h *ERPNextProxyHandler) CreateItem(c *gin.Context) {
    var requestBody map[string]interface{}
    // ...bind request...
    
    // 2. Auto-set asset category
    if err := h.setStandardAssetCategory(requestBody); err != nil {
        log.Printf("Warning: Failed to set standard asset category: %v", err)
        // Continue anyway
    }
    
    // 3. Forward to ERPNext
    data, err := h.ProxyService.ProxyPostRequest("/resource/Item", requestBody)
    // ...
}

// 4. Asset category logic
func (h *ERPNextProxyHandler) setStandardAssetCategory(requestBody map[string]interface{}) error {
    // Check if is_fixed_asset = true
    if !isAssetItem(requestBody) {
        return nil
    }
    
    // Get company name
    companyName := getCompanyFromRequest(requestBody)
    
    // Get abbreviation
    abbr := h.TransactionService.GetCompanyAbbrWithFallback(companyName)
    
    // Set standardized category
    requestBody["asset_category"] = fmt.Sprintf("Asset Items - %s", abbr)
    
    return nil
}
```

### Validation Rules
- ✅ `company` field **wajib** untuk asset items
- ✅ Company name **tidak boleh kosong**
- ✅ `is_fixed_asset` harus bernilai `true`, `1`, atau `"1"`
- ⚠️ Asset category input dari user **akan diabaikan**

---

## 📄 Example API Calls

### 1. Create Regular Item
```bash
POST /api/erpnext/items
Content-Type: application/json

{
    "item_code": "SUPPLIES-001",
    "item_name": "Office Supplies",
    "item_group": "Raw Material", 
    "stock_uom": "Pcs",
    "company": "PT Expromt Bernada",
    "is_fixed_asset": false
}
```
**Result**: Item dibuat tanpa asset category

### 2. Create Asset Item (Auto Category)
```bash
POST /api/erpnext/items
Content-Type: application/json

{
    "item_code": "COMPUTER-001",
    "item_name": "Desktop Computer",
    "item_group": "All Item Groups",
    "stock_uom": "Unit", 
    "company": "PT Expromt Bernada",
    "is_fixed_asset": true,
    "asset_category": "Computer Hardware"  // Will be ignored
}
```
**Result**: Item dibuat dengan `asset_category: "Asset Items - PEB"`

---

## 🚨 Error Handling

### Common Scenarios

| Error | Cause | Solution |
|-------|-------|----------|
| `company field is required for asset items` | Missing company field | Add company name |
| `company field must be a string` | Invalid company type | Use string value |
| `company name cannot be empty for asset items` | Empty company | Provide valid company name |

### Warning Logs
```
⚠️ Warning: Failed to set standard asset category: company field is required for asset items
✅ Auto-set asset category: Asset Items - PEB for company: PT Expromt Bernada
```

---

## 🎯 Benefits

### For Frontend Developers
- ❌ **No need** to handle asset category selection
- ❌ **No need** to maintain asset category mappings
- ✅ **Simply** set `is_fixed_asset: true` and provide company
- ✅ **Consistent** asset category across all companies

### For System Administrators  
- ✅ **Standardized** asset categories per company
- ✅ **No confusion** with multiple asset category names
- ✅ **Easy maintenance** - one category per company
- ✅ **Consistent accounting** setup per company

### For Asset Management
- ✅ **Easy filtering** - all assets in one category per company
- ✅ **Consistent depreciation** settings
- ✅ **Simplified reporting** per company
- ✅ **Clear organization** of fixed assets

---

## 🔄 Migration from Old System

### Before (Manual Input)
```json
{
    "is_fixed_asset": true,
    "asset_category": "Electronic Equipments"  // User input
}
```

### After (Auto-Generated)
```json
{
    "is_fixed_asset": true,
    "company": "PT Expromt Bernada",
    "asset_category": "Asset Items - PEB"  // Auto-generated
}
```

### Breaking Changes
- ⚠️ **Asset category input akan diabaikan** untuk asset items
- ✅ **Company field wajib** untuk asset items
- ✅ **Backward compatible** untuk non-asset items

---

## ✅ Testing

### Test Cases
1. **Regular Item Creation** - Pastikan asset category tidak di-set
2. **Asset Item Creation** - Verify asset category auto-generated
3. **Missing Company** - Verify error handling
4. **Invalid Company** - Verify fallback abbreviation
5. **Multiple Companies** - Verify different abbreviations

### Sample Test
```bash
# Test 1: Asset item with auto category
curl -X POST http://localhost:8080/api/erpnext/items \
  -H "Content-Type: application/json" \
  -d '{
    "item_code": "TEST-ASSET-001",
    "item_name": "Test Asset",
    "company": "PT Expromt Bernada", 
    "is_fixed_asset": true
  }'

# Expected: asset_category = "Asset Items - PEB"
```

---

*Dokumentasi ini menjelaskan implementasi standardized asset category untuk API Create Item. Frontend developers tidak perlu lagi mengatur asset category secara manual.*
