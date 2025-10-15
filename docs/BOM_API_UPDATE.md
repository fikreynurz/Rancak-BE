# BOM API Update - Rate Field Made Optional

## Overview
Field `rate` pada BOM items sekarang sudah **opsional**. Anda tidak perlu menyertakan field `rate` dalam request body ketika membuat BOM.

## Updated Request Format

### Before (Required Rate):
```json
{
  "custom_company": "RM Djati Seroetz",
  "finishedGoodItem": "ITEM-RDS-9063",
  "finishedGoodItemName": "Risol Bihun",
  "quantity": 50.0,
  "uom": "Pcs",
  "description": "BOM untuk produksi Risol Bihun",
  "isDefault": 1,
  "isActive": 1,
  "items": [
    {
      "itemCode": "ITEM-RDS-6938",
      "itemName": "Lumpia",
      "quantity": 5,
      "uom": "Set",
      "rate": 10000,  // ← REQUIRED BEFORE
      "description": "Lumpia Mang Oleh"
    }
  ]
}
```

### After (Optional Rate):
```json
{
  "custom_company": "RM Djati Seroetz",
  "finishedGoodItem": "ITEM-RDS-9063",
  "finishedGoodItemName": "Risol Bihun",
  "quantity": 50.0,
  "uom": "Pcs",
  "description": "BOM untuk produksi Risol Bihun",
  "isDefault": 1,
  "isActive": 1,
  "items": [
    {
      "itemCode": "ITEM-RDS-6938",
      "itemName": "Lumpia",
      "quantity": 5,
      "uom": "Set",
      "description": "Lumpia Mang Oleh"
      // rate field can be omitted
    },
    {
      "itemCode": "ITEM-RDS-7553",
      "itemName": "Bihun 500g", 
      "quantity": 2.0,
      "uom": "Pcs",
      "rate": 15000,  // ← STILL OPTIONAL IF YOU WANT TO INCLUDE IT
      "description": "Bihun 500g"
    }
  ]
}
```

## Implementation Details

### Field Changes:
- **Field**: `items[].rate`
- **Type**: `float64`
- **Required**: ❌ **NO** (was ✅ YES before)
- **JSON Tag**: `json:"rate,omitempty"`
- **Behavior**: Only sent to ERPNext if value > 0

### Backward Compatibility:
✅ **Fully backward compatible** - existing requests with `rate` field will continue to work.

### ERPNext Integration:
- If `rate` > 0: Field included in ERPNext BOM item
- If `rate` = 0 or omitted: Field excluded from ERPNext BOM item
- ERPNext will use its own valuation logic for pricing

## API Endpoints Affected:
- `POST /api/bom` - Legacy BOM creation
- `POST /api/bom/database` - Database BOM creation  
- `POST /api/bom/quick-create` - Quick BOM creation

## Benefits:
1. **Simplified Request**: No need to provide dummy rates
2. **ERPNext Valuation**: Leverages ERPNext's automatic valuation system
3. **Flexibility**: Can still provide rates when needed
4. **Backward Compatible**: Existing integrations continue to work

## Example Usage:

### Minimal Request (No Rates):
```bash
curl -X POST {{base_url}}/api/bom \
-H "Content-Type: application/json" \
-H "Authorization: Bearer YOUR_TOKEN" \
-d '{
  "custom_company": "RM Djati Seroetz",
  "finishedGoodItem": "ITEM-RDS-9063",
  "finishedGoodItemName": "Risol Bihun",
  "quantity": 50.0,
  "items": [
    {
      "itemCode": "ITEM-RDS-6938",
      "quantity": 5,
      "uom": "Set"
    }
  ]
}'
```

### Mixed Request (Some Rates):
```bash
curl -X POST {{base_url}}/api/bom \
-H "Content-Type: application/json" \
-H "Authorization: Bearer YOUR_TOKEN" \
-d '{
  "custom_company": "RM Djati Seroetz", 
  "finishedGoodItem": "ITEM-RDS-9063",
  "finishedGoodItemName": "Risol Bihun",
  "quantity": 50.0,
  "items": [
    {
      "itemCode": "ITEM-RDS-6938",
      "quantity": 5,
      "uom": "Set"
    },
    {
      "itemCode": "ITEM-RDS-7553",
      "quantity": 2.0,
      "uom": "Pcs",
      "rate": 15000
    }
  ]
}'
```

---
**Date**: October 7, 2025  
**Status**: ✅ **IMPLEMENTED**  
**Version**: Compatible with existing API