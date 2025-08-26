# 🐛 Debug: Asset Item Creation Issue

## 🔍 Issue Analysis

Berdasarkan payload yang dikirim frontend, ditemukan masalah:

### ❌ **Payload yang Diterima Backend:**
```json
{
  "item_code": "DISPENSER",
  "item_name": "Dispenser Air Minum", 
  "item_group": "Products",
  "stock_uom": "Unit",
  "custom_company": "pt cahaya light",
  "description": "",
  "include_item_in_manufacturing": 0,
  "is_stock_item": 1,
  "standard_rate": 0
}
```

### 🚨 **Fields Yang Hilang:**
- ❌ `is_fixed_asset` - Field utama untuk menandai asset
- ❌ `asset_category` - Field kategori asset 
- ❌ `company` - Field company untuk ERPNext

### 🔍 **Root Cause:**
1. **Frontend Conditional Logic**: Asset fields hanya dikirim jika `transactionType === 'purchase'` AND `isAsset === true`
2. **Field Name Mismatch**: Frontend mengirim `custom_company` tapi ERPNext butuh `company`
3. **Missing Asset Fields**: Frontend tidak mengirim `is_fixed_asset`, `asset_name`, `useful_life_months`

---

## ✅ **Solutions Implemented**

### 1. **Enhanced Backend Handler**
Updated `setStandardAssetCategory()` di `erpnext_proxy_handler.go`:

```go
// ✅ Check both 'company' and 'custom_company' fields
var companyName string
if company, exists := requestBody["company"]; exists {
    if name, ok := company.(string); ok && name != "" {
        companyName = name
    }
}

// Fallback to custom_company if company is not found
if companyName == "" {
    if customCompany, exists := requestBody["custom_company"]; exists {
        if name, ok := customCompany.(string); ok && name != "" {
            companyName = name
        }
    }
}

// ✅ Ensure company field is set for ERPNext
requestBody["company"] = companyName
```

### 2. **Comprehensive Logging**
Added detailed logging untuk debug:

```go
log.Printf("🔍 CreateItem: Original request body: %+v", requestBody)
log.Printf("🔍 setStandardAssetCategory: is_fixed_asset field - exists: %v, value: %v", exists, isAsset)
log.Printf("✅ Auto-set asset category: %s for company: %s", standardAssetCategory, companyName)
```

### 3. **Robust Field Detection**
Enhanced detection untuk berbagai format data:

```go
switch v := isAsset.(type) {
case bool:
    assetFlag = v
case int:
    assetFlag = v == 1
case float64:
    assetFlag = v == 1
case string:
    assetFlag = v == "1" || v == "true" || v == "True"
default:
    return nil // Cannot determine if it's an asset
}
```

---

## 🔧 **Frontend Issue Analysis**

### **File: `AddItemsDialog.tsx`**

**Issue**: Conditional asset field sending
```typescript
// ❌ MASALAH: Hanya kirim field asset jika purchase
if (transactionType === 'purchase' && isAsset) {
  data.isAsset = true
  data.assetName = assetName
  data.usefulLifeMonths = Number(usefulLifeMonths)
}
```

### **File: `erpNextItemService.ts`**

**Issue**: Field mapping tidak konsisten
```typescript
// ❌ MASALAH: Field asset tidak dimapping dengan benar
const payload = {
  item_code: itemCode,
  item_name: itemName,
  item_group: itemGroup,
  stock_uom: uom,
  description,
  is_stock_item: isStockItem,
  include_item_in_manufacturing: includeInManufacturing,
  standard_rate: standardRate,
  ...(customCompany && { custom_company: customCompany }),
  // ❌ Field asset tidak ter-include di payload
  ...(isAsset && { 
    is_fixed_asset: 1,
    asset_name: assetName,
    useful_life_months: usefulLifeMonths || 0,
   }),
};
```

---

## 📋 **Testing Steps**

### 1. **Create Asset Item Test**
```bash
# Monitor backend logs
tail -f /path/to/backend/logs

# Frontend: Create asset item dengan field berikut:
- Item Code: TEST-ASSET-001
- Item Name: Test Asset Item
- Item Group: Products
- UOM: Unit
- ☑️ Is Asset: TRUE
- Asset Name: Test Asset Instance
- Useful Life: 60 months
- Company: PT Cahaya Light
```

### 2. **Expected Backend Logs**
```
🔍 CreateItem: Original request body: map[custom_company:pt cahaya light is_fixed_asset:1 item_code:TEST-ASSET-001 ...]
🔍 setStandardAssetCategory: is_fixed_asset field - exists: true, value: 1
🔍 setStandardAssetCategory: Found company name from 'custom_company' field: pt cahaya light
🔍 setStandardAssetCategory: Company abbreviation: PCL
✅ Auto-set asset category: Asset Items - PCL for company: pt cahaya light
🔍 CreateItem: Modified request body: map[asset_category:Asset Items - PCL company:pt cahaya light ...]
✅ CreateItem: Successfully created item in ERPNext
```

### 3. **Expected ERPNext Result**
```json
{
  "item_code": "TEST-ASSET-001",
  "item_name": "Test Asset Item",
  "is_fixed_asset": 1,
  "asset_category": "Asset Items - PCL",
  "company": "pt cahaya light"
}
```

---

## 🎯 **Next Steps**

### **For Current Issue:**
1. ✅ **Backend Updated** - Enhanced handler dengan field detection
2. 🔄 **Test Current Implementation** - Check logs saat create asset item
3. 📊 **Verify ERPNext Result** - Pastikan item dibuat sebagai fixed asset

### **For Future Frontend Fix (Optional):**
1. **Fix Field Mapping** di `erpNextItemService.ts`
2. **Fix Conditional Logic** di `AddItemsDialog.tsx`
3. **Add Validation** untuk asset fields

### **Current Status:**
- ✅ Backend sudah handle `custom_company` → `company` mapping
- ✅ Backend sudah auto-set `asset_category` jika `is_fixed_asset` detected
- ✅ Enhanced logging untuk debug
- 🔄 **Testing needed** untuk confirm fix works

---

## 🚨 **Troubleshooting**

### **If Asset Still Not Created:**

1. **Check Backend Logs:**
   ```bash
   # Look for these log patterns:
   grep "setStandardAssetCategory" /path/to/logs
   grep "is_fixed_asset field" /path/to/logs
   ```

2. **Check Request Payload:**
   - Pastikan `is_fixed_asset` field ada di request
   - Pastikan `custom_company` atau `company` field ada

3. **Check ERPNext API Response:**
   - Check return data dari `/resource/Item` endpoint
   - Verify field `is_fixed_asset` terbaca di ERPNext

4. **Manual ERPNext Check:**
   ```
   ERPNext → Item → [Item Code] → Check "Is Fixed Asset" checkbox
   ```

---

**📝 Summary: Backend telah diupdate untuk handle asset category standardization dengan robust field detection dan comprehensive logging. Test implementasi dengan create asset item dan monitor logs untuk validation.**
