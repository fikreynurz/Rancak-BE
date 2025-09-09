# BOM (Bill of Materials) API Reference untuk ERPNext

## Overview
Dokumentasi untuk membuat BOM melalui REST API ERPNext dalam konteks manufacturing companies.

## 📋 **Required Fields untuk BOM Creation**

### **1. BOM Header**
| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| `doctype` | string | ✅ | Document type | `"BOM"` |
| `item` | string | ✅ | Finished good item code | `"MEJA-KAYU-001"` |
| `company` | string | ✅ | Company name | `"PT Example Company"` |
| `quantity` | float | ✅ | Production quantity | `1.0` |
| `uom` | string | ✅ | Unit of measure | `"Nos"` |
| `is_default` | int | ❌ | Default BOM for item | `1` |
| `is_active` | int | ❌ | BOM status | `1` |
| `currency` | string | ❌ | Currency | `"IDR"` |

### **2. BOM Items (Raw Materials)**
| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| `item_code` | string | ✅ | Raw material item code | `"KAYU-JATI-001"` |
| `qty` | float | ✅ | Required quantity | `2.0` |
| `uom` | string | ✅ | Unit of measure | `"m3"` |
| `rate` | float | ❌ | Cost per unit | `1500000` |
| `stock_uom` | string | ❌ | Stock UOM | `"m3"` |
| `conversion_factor` | float | ❌ | UOM conversion | `1.0` |

## 🏭 **Simplified BOM for Financial Tracking**

Untuk aplikasi finance-focused, BOM dapat disederhanakan:

```json
{
  "doctype": "BOM",
  "item": "MEJA-KAYU-JATI-001",
  "company": "PT Furniture ABC",
  "quantity": 1.0,
  "uom": "Unit",
  "is_default": 1,
  "is_active": 1,
  "currency": "IDR",
  "items": [
    {
      "item_code": "KAYU-JATI-RAW",
      "qty": 2.0,
      "uom": "m3",
      "rate": 1500000,
      "amount": 3000000
    },
    {
      "item_code": "CAT-WOOD-STAIN",
      "qty": 1.0,
      "uom": "kaleng", 
      "rate": 150000,
      "amount": 150000
    },
    {
      "item_code": "LABOR-ASSEMBLY",
      "qty": 8.0,
      "uom": "jam",
      "rate": 50000,
      "amount": 400000
    }
  ]
}
```

## 🔄 **Manufacturing Workflow for Finance App**

### **Step 1: BOM Creation (One-time setup)**
```http
POST /api/resource/BOM
Content-Type: application/json

{
  "doctype": "BOM",
  "item": "MEJA-KAYU-001",
  "company": "PT Furniture ABC", 
  "quantity": 1.0,
  "items": [...]
}
```

### **Step 2: Manufacturing Entry (Regular)**
```http
POST /api/resource/Stock Entry
Content-Type: application/json

{
  "doctype": "Stock Entry",
  "purpose": "Manufacture",
  "bom_no": "BOM-MEJA-KAYU-001",
  "fg_completed_qty": 10,
  "company": "PT Furniture ABC"
}
```

## 💡 **Auto-BOM Creation Strategy**

Untuk manufacturing companies, sistem dapat:

1. **Auto-detect dari transaction items**
   - Jika company = manufacturing
   - Dan transaction type = manufacturing
   - Auto-create simple BOM

2. **Smart BOM generation**
   ```json
   {
     "finished_good": "Item dari transaction",
     "raw_materials": "Items dengan cost breakdown",
     "total_cost": "Sum of all materials + labor"
   }
   ```

3. **BOM Template creation**
   - Standard templates untuk common products
   - Auto-populate berdasarkan industry type

## 🎯 **Focus: Financial Impact vs Manufacturing Process**

Untuk aplikasi finance, BOM lebih seperti "Cost Recipe":

```json
{
  "product": "Meja Kayu Jati",
  "cost_breakdown": {
    "materials": 3150000,
    "labor": 400000, 
    "overhead": 200000,
    "total_cost": 3750000
  },
  "target_selling_price": 5500000,
  "profit_margin": 1750000,
  "margin_percentage": 31.8
}
```

## 📊 **ERPNext BOM vs Finance BOM**

| Aspect | ERPNext BOM | Finance BOM |
|--------|-------------|-------------|
| **Purpose** | Production planning | Cost tracking |
| **Complexity** | Full manufacturing details | Simplified cost breakdown |
| **Operations** | Detailed routing | Optional/simplified |
| **Focus** | Process optimization | Financial impact |
| **Updates** | Real-time production | Period-based cost analysis |

## 🚀 **Implementation Recommendation**

1. **Simple BOM for financial tracking**
2. **Auto-create dari transaction items**
3. **Focus pada cost calculation**
4. **Periodic cost analysis** 
5. **Profit margin tracking**

Ini sesuai dengan tujuan aplikasi: **financial reporting** bukan **production management**.
