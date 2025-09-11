# 🚀 Enhanced Manufacturing Workflow Testing Guide

## **Option 1: BOM Pre-Management Implementation**

### **Complete End-to-End Testing**

---

## 📋 **Phase 1: BOM Setup (One-time per product)**

### **Create BOM for Premium Table**

```bash
POST http://localhost:8080/api/bom
Authorization: Bearer <client_token>
Content-Type: application/json

{
  "item": "MEJA-KAYU-PREMIUM",
  "company": "PT ABC Manufacturing",
  "quantity": 1,
  "isActive": 1,
  "isDefault": 1,
  "items": [
    {
      "itemCode": "KAYU-JATI-001",
      "qty": 0.5,
      "rate": 500000,
      "uom": "m3"
    },
    {
      "itemCode": "PAKU-KAYU-001", 
      "qty": 10,
      "rate": 1000,
      "uom": "pcs"
    },
    {
      "itemCode": "LEM-KAYU-001",
      "qty": 0.2,
      "rate": 25000,
      "uom": "liter"
    }
  ]
}
```

**Expected Response:**
```json
{
  "code": 200,
  "message": "BOM created and submitted successfully",
  "data": {
    "bomName": "BOM-MEJA-KAYU-001",
    "item": "MEJA-KAYU-PREMIUM",
    "company": "PT ABC Manufacturing"
  }
}
```

---

## 📊 **Phase 2: BOM Discovery (Recorder Workflow)**

### **Step 1: List Available BOMs**

```bash
GET http://localhost:8080/api/bom/company/PT ABC Manufacturing
Authorization: Bearer <recorder_token>
```

**Response:**
```json
{
  "code": 200,
  "message": "Available BOMs for manufacturing selection",
  "data": [
    {
      "name": "BOM-MEJA-KAYU-001",
      "item": "MEJA-KAYU-PREMIUM",
      "itemName": "Premium Wooden Table",
      "company": "PT ABC Manufacturing",
      "quantity": 1,
      "totalCost": 450000,
      "isActive": 1,
      "rawMaterials": 3,
      "description": "Premium wooden table with steel legs",
      "lastModified": "2025-01-15"
    }
  ]
}
```

### **Step 2: Calculate BOM Requirements**

```bash
GET http://localhost:8080/api/bom/BOM-MEJA-KAYU-001/calculate?qty=100
Authorization: Bearer <recorder_token>
```

**Response:**
```json
{
  "code": 200,
  "message": "BOM requirements calculated for 100 units",
  "data": {
    "bomName": "BOM-MEJA-KAYU-001",
    "productionQty": 100,
    "calculatedItems": [
      {
        "itemCode": "KAYU-JATI-001",
        "itemName": "Premium Teak Wood",
        "qtyPerUnit": 0.5,
        "totalQty": 50,
        "uom": "m3",
        "estimatedRate": 500000,
        "totalCost": 25000000,
        "warehouse": "Raw Materials - ABC"
      },
      {
        "itemCode": "PAKU-KAYU-001",
        "itemName": "Wood Screws", 
        "qtyPerUnit": 10,
        "totalQty": 1000,
        "uom": "pcs",
        "estimatedRate": 1000,
        "totalCost": 1000000,
        "warehouse": "Raw Materials - ABC"
      },
      {
        "itemCode": "LEM-KAYU-001",
        "itemName": "Wood Glue",
        "qtyPerUnit": 0.2,
        "totalQty": 20,
        "uom": "liter",
        "estimatedRate": 25000,
        "totalCost": 500000,
        "warehouse": "Raw Materials - ABC"
      }
    ],
    "summary": {
      "totalItems": 3,
      "totalCost": 26500000,
      "costPerUnit": 265000,
      "calculatedAt": "2025-01-15T10:30:00Z"
    },
    "instructions": "Use 'calculatedItems' for recording. You can override quantities if needed."
  }
}
```

---

## 🛒 **Phase 3: Enhanced Purchase Recording**

### **Option A: Using Calculated Items (Recommended)**

```bash
POST http://localhost:8080/api/transactions/record/101
Authorization: Bearer <recorder_token>
Content-Type: application/json

{
  "erpNextDocType": "Purchase Invoice",
  "erpNextDocName": "PI-ABC-2025-001",
  
  // Enhanced Manufacturing Fields (Option 1)
  "bomRef": "BOM-MEJA-KAYU-001",
  "finishedGoodItem": "MEJA-KAYU-PREMIUM",
  "productionQty": 100,
  "useCalculatedItems": true,
  "sourceWarehouse": "Supplier",
  "targetWarehouse": "Raw Materials - ABC",
  "wipWarehouse": "Work In Progress - ABC",
  
  // Items from BOM calculation with manual adjustments
  "items": [
    {
      "itemCode": "KAYU-JATI-001",
      "name": "Premium Teak Wood",
      "quantity": 55,  // 50 + 10% buffer
      "unit": "m3",
      "price": 500000,
      "total": 27500000,
      "description": "Premium teak wood for table production"
    },
    {
      "itemCode": "PAKU-KAYU-001",
      "name": "Wood Screws",
      "quantity": 1000,  // Exact BOM calculation
      "unit": "pcs", 
      "price": 1000,
      "total": 1000000,
      "description": "Screws for table assembly"
    },
    {
      "itemCode": "LEM-KAYU-001",
      "name": "Wood Glue",
      "quantity": 25,  // 20 + 25% buffer for waste
      "unit": "liter",
      "price": 25000,
      "total": 625000,
      "description": "Wood glue for table joints"
    }
  ],
  
  // Track quantity overrides from BOM calculation
  "itemOverrides": [
    {
      "itemCode": "KAYU-JATI-001",
      "calculatedQty": 50,
      "actualQty": 55,
      "reason": "Include 10% waste allowance for wood cutting"
    },
    {
      "itemCode": "LEM-KAYU-001", 
      "calculatedQty": 20,
      "actualQty": 25,
      "reason": "Extra glue for quality assurance"
    }
  ]
}
```

**Expected Response:**
```json
{
  "code": 200,
  "message": "Transaction recorded successfully", 
  "data": {
    "transactionId": 101,
    "itemCount": 3,
    "manufacturingFields": {
      "bomRef": "BOM-MEJA-KAYU-001",
      "finishedGoodItem": "MEJA-KAYU-PREMIUM",
      "productionQty": 100,
      "useCalculatedItems": true,
      "overrideCount": 2
    },
    "itemOverrides": [
      {
        "itemCode": "KAYU-JATI-001",
        "calculatedQty": 50,
        "actualQty": 55,
        "reason": "Include 10% waste allowance for wood cutting"
      },
      {
        "itemCode": "LEM-KAYU-001",
        "calculatedQty": 20,
        "actualQty": 25,
        "reason": "Extra glue for quality assurance"
      }
    ]
  }
}
```

---

## 💰 **Phase 4: Sales Recording (Later)**

### **Sales with BOM Context for COGS Calculation**

```bash
POST http://localhost:8080/api/transactions/record/102
Authorization: Bearer <recorder_token>
Content-Type: application/json

{
  "erpNextDocType": "Sales Invoice",
  "erpNextDocName": "SI-ABC-2025-001",
  
  // Manufacturing context for COGS calculation
  "bomRef": "BOM-MEJA-KAYU-001",
  "finishedGoodItem": "MEJA-KAYU-PREMIUM", 
  "productionQty": 0,  // Not relevant for sales
  "useCalculatedItems": false,  // Sales items are different
  "sourceWarehouse": "Finished Goods - ABC",
  "targetWarehouse": "Delivery - ABC",
  "wipWarehouse": "Work In Progress - ABC",
  
  "items": [
    {
      "itemCode": "MEJA-KAYU-PREMIUM",
      "name": "Premium Wooden Table",
      "quantity": 50,  // Selling 50 tables from 100 produced
      "unit": "pcs",
      "price": 750000,  // Selling price
      "total": 37500000,
      "description": "Premium handcrafted wooden table"
    },
    {
      "itemCode": "DELIVERY-SVC-001",
      "name": "Delivery Service",
      "quantity": 1,
      "unit": "service", 
      "price": 500000,
      "total": 500000,
      "description": "Professional delivery and setup"
    }
  ]
}
```

**Expected Response:**
```json
{
  "code": 200,
  "message": "Transaction recorded successfully",
  "data": {
    "transactionId": 102,
    "itemCount": 2,
    "manufacturingFields": {
      "bomRef": "BOM-MEJA-KAYU-001",
      "finishedGoodItem": "MEJA-KAYU-PREMIUM",
      "productionQty": 0,
      "useCalculatedItems": false,
      "overrideCount": 0
    }
  }
}
```

---

## ✅ **Phase 5: Validation & Benefits**

### **System Intelligence:**

1. **🧠 BOM Pre-setup**: BOMs created once, reused multiple times
2. **📊 Smart Calculation**: Auto-calculate raw material requirements
3. **🔧 Override Flexibility**: Recorder can adjust quantities with reasons
4. **🏭 Manufacturing Context**: Complete traceability from raw materials to finished goods
5. **💰 COGS Accuracy**: Automatic cost calculation based on BOM

### **Workflow Benefits:**

| Feature | Traditional | Enhanced Option 1 |
|---------|-------------|-------------------|
| **BOM Management** | Manual/External | ✅ Integrated & Pre-managed |
| **Quantity Calculation** | Manual calculation | ✅ Auto-calculated with overrides |
| **Traceability** | Limited | ✅ Complete BOM → Production → Sales |
| **Error Prevention** | High risk | ✅ Validation & suggestions |
| **Efficiency** | Time-consuming | ✅ Fast with intelligence |

### **Error Prevention:**

```json
// System validates BOM existence before recording
{
  "error": "BOM-NONEXISTENT-001 not found. Available BOMs: BOM-MEJA-KAYU-001, BOM-KURSI-001"
}

// System suggests reasonable quantities
{
  "warning": "Quantity 1000 for KAYU-JATI-001 seems high. BOM suggests 50 for 100 units production."
}
```

---

## 🎯 **Testing Checklist:**

- [x] ✅ BOM creation and management
- [x] ✅ BOM listing for company
- [x] ✅ BOM calculation helper  
- [x] ✅ Enhanced purchase recording with BOM context
- [x] ✅ Sales recording with manufacturing context
- [x] ✅ Override tracking and validation
- [x] ✅ Complete manufacturing traceability

## 🚀 **Production Readiness:**

**Option 1 Enhanced** provides the best balance of:
- ✅ **Accuracy**: Pre-managed BOMs ensure consistent data
- ✅ **Flexibility**: Recorders can override with business reasons  
- ✅ **Efficiency**: Auto-calculation reduces manual work
- ✅ **Traceability**: Complete manufacturing workflow tracking
- ✅ **Scalability**: Works for all manufacturing company sizes

**Ready for manufacturing companies!** 🏭
