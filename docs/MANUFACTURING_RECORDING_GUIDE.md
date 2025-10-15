# 🏭 Manufacturing Company Recording Guide

## Panduan Lengkap untuk Recorder dalam Mencatat Transaksi Manufacturing Company

---

## 📋 **Overview**

Untuk client dengan **company manufacturing**, recorder perlu input **data tambahan** yang berbeda antara **Purchase** dan **Sales** karena setiap jenis transaksi memiliki tujuan yang berbeda dalam manufacturing workflow.

---

## 🛒 **1. PURCHASE INVOICE (Pembelian Bahan Baku)**

### **Tujuan:**
- Membeli bahan baku untuk produksi
- Stock bahan baku masuk ke warehouse
- Link ke BOM untuk production planning

### **Request Body Format:**

```json
{
  "erpNextDocType": "Purchase Invoice",
  "erpNextDocName": "PI-2025-0001",
  
  // ===== MANUFACTURING FIELDS untuk PURCHASE =====
  "bomRef": "BOM-PRODUCT-001",              // BOM yang akan digunakan
  "finishedGoodItem": "FINISHED-PRODUCT-001", // Target produk jadi
  "productionQty": 100,                     // Target quantity produksi
  "sourceWarehouse": "Supplier",           // Dari supplier (virtual)
  "targetWarehouse": "Raw Materials - ABC", // Ke gudang bahan baku
  "wipWarehouse": "Work In Progress - ABC", // Gudang WIP (untuk referensi)
  
  // ===== ITEMS (Bahan baku yang dibeli) =====
  "items": [
    {
      "name": "Steel Raw Material",
      "quantity": 50,
      "unit": "kg",
      "price": 15000,
      "total": 750000,
      "description": "Steel untuk frame produk",
      "itemCode": "STEEL-RAW-001"
    },
    {
      "name": "Plastic Components",
      "quantity": 200,
      "unit": "pcs",
      "price": 5000,
      "total": 1000000,
      "description": "Komponen plastik untuk assembly",
      "itemCode": "PLASTIC-COMP-001"
    }
  ]
}
```

### **Karakteristik Purchase Manufacturing:**

| Field | Purpose | Example |
|-------|---------|---------|
| `bomRef` | Link ke BOM recipe | `"BOM-MEJA-KAYU-001"` |
| `finishedGoodItem` | Target produk yang akan dibuat | `"MEJA-KAYU-PREMIUM"` |
| `productionQty` | Berapa unit yang akan diproduksi | `100` |
| `sourceWarehouse` | Asal barang (biasanya supplier) | `"Supplier"` atau `"External"` |
| `targetWarehouse` | **Raw Materials warehouse** | `"Raw Materials - ABC"` |
| `wipWarehouse` | Work in Progress warehouse | `"WIP - ABC"` |

### **ERPNext Result untuk Purchase:**
```
✅ Purchase Invoice created: Supplier → Raw Materials warehouse
📦 Stock Movement: +50kg Steel, +200pcs Plastic → Raw Materials
🏭 BOM Link: Materials linked to BOM-PRODUCT-001 for 100 units production
💰 Cost Tracking: Raw material cost tracked for COGS calculation
```

---

## 💰 **2. SALES INVOICE (Penjualan Produk Jadi)**

### **Tujuan:**
- Menjual produk jadi hasil manufacturing
- Stock produk jadi keluar dari warehouse
- COGS calculation berdasarkan BOM

### **Request Body Format:**

```json
{
  "erpNextDocType": "Sales Invoice",
  "erpNextDocName": "SI-2025-0001",
  
  // ===== MANUFACTURING FIELDS untuk SALES =====
  "bomRef": "BOM-PRODUCT-001",              // BOM untuk COGS calculation
  "finishedGoodItem": "FINISHED-PRODUCT-001", // Produk yang dijual
  "productionQty": 0,                       // Tidak relevan untuk sales
  "sourceWarehouse": "Finished Goods - ABC", // Dari gudang produk jadi
  "targetWarehouse": "Delivery - ABC",      // Ke gudang pengiriman
  "wipWarehouse": "Work In Progress - ABC", // WIP (untuk referensi)
  
  // ===== ITEMS (Produk jadi yang dijual) =====
  "items": [
    {
      "name": "Premium Steel Cabinet",
      "quantity": 25,
      "unit": "pcs",
      "price": 150000,
      "total": 3750000,
      "description": "Premium steel cabinet dengan finishing powder coating",
      "itemCode": "FINISHED-PRODUCT-001"
    },
    {
      "name": "Installation Service",
      "quantity": 1,
      "unit": "service",
      "price": 500000,
      "total": 500000,
      "description": "Jasa instalasi profesional",
      "itemCode": "SVC-INSTALL-001"
    }
  ]
}
```

### **Karakteristik Sales Manufacturing:**

| Field | Purpose | Example |
|-------|---------|---------|
| `bomRef` | **COGS calculation** dari BOM | `"BOM-MEJA-KAYU-001"` |
| `finishedGoodItem` | Produk yang dijual | `"MEJA-KAYU-PREMIUM"` |
| `productionQty` | **Tidak digunakan** (set 0) | `0` |
| `sourceWarehouse` | **Finished Goods warehouse** | `"Finished Goods - ABC"` |
| `targetWarehouse` | Delivery/Customer warehouse | `"Delivery - ABC"` |
| `wipWarehouse` | Work in Progress warehouse | `"WIP - ABC"` |

### **ERPNext Result untuk Sales:**
```
✅ Sales Invoice created: Finished Goods → Customer
📦 Stock Movement: -25pcs Premium Cabinet from Finished Goods
💰 COGS Calculation: Auto-calculated from BOM cost (Steel + Plastic + Labor)
📊 Profit Analysis: Sales Price vs BOM Cost = Gross Margin
```

---

## 🔄 **3. Perbedaan Utama Purchase vs Sales**

| Aspect | Purchase Invoice | Sales Invoice |
|--------|------------------|---------------|
| **🎯 Tujuan** | Beli bahan baku untuk produksi | Jual produk jadi |
| **📦 Stock Flow** | Supplier → Raw Materials | Finished Goods → Customer |
| **🏭 BOM Usage** | Production planning & tracking | COGS calculation |
| **📊 Warehouse** | Target = Raw Materials | Source = Finished Goods |
| **💰 Costing** | Input cost untuk manufacturing | Output revenue dari sales |
| **🔢 Production Qty** | **Relevant** (target production) | **Not relevant** (set 0) |

---

## 📝 **4. Contoh Praktis: PT XYZ Manufacturing**

### **Scenario:** PT XYZ Manufacturing memproduksi kursi kantor

### **A. Recording Purchase (Beli Bahan Baku)**

**POST /api/transactions/record/101**
```json
{
  "erpNextDocType": "Purchase Invoice",
  "erpNextDocName": "PI-XYZ-2025-001",
  
  // Manufacturing context: Akan produksi 50 kursi
  "bomRef": "BOM-KURSI-KANTOR-001",
  "finishedGoodItem": "KURSI-KANTOR-PREMIUM",
  "productionQty": 50,
  "sourceWarehouse": "Supplier",
  "targetWarehouse": "Raw Materials - XYZ",
  "wipWarehouse": "Work In Progress - XYZ",
  
  "items": [
    {
      "name": "Kain Kulit Sintetis",
      "quantity": 25,
      "unit": "meter",
      "price": 85000,
      "total": 2125000,
      "itemCode": "KAIN-KULIT-001"
    },
    {
      "name": "Frame Besi Hollow",
      "quantity": 50,
      "unit": "pcs",
      "price": 45000,
      "total": 2250000,
      "itemCode": "FRAME-BESI-001"
    },
    {
      "name": "Roda Kursi Set",
      "quantity": 50,
      "unit": "set",
      "price": 25000,
      "total": 1250000,
      "itemCode": "RODA-KURSI-001"
    }
  ]
}
```

**System Response:**
```json
{
  "code": 200,
  "message": "Manufacturing purchase recorded successfully",
  "data": {
    "transactionId": 101,
    "itemCount": 3,
    "quotaUsed": 3,
    "manufacturingFields": {
      "bomRef": "BOM-KURSI-KANTOR-001",
      "finishedGoodItem": "KURSI-KANTOR-PREMIUM",
      "productionQty": 50,
      "targetWarehouse": "Raw Materials - XYZ"
    }
  }
}
```

### **B. Recording Sales (Jual Produk Jadi)**

**POST /api/transactions/record/102**
```json
{
  "erpNextDocType": "Sales Invoice",
  "erpNextDocName": "SI-XYZ-2025-001",
  
  // Manufacturing context: Jual hasil produksi
  "bomRef": "BOM-KURSI-KANTOR-001",
  "finishedGoodItem": "KURSI-KANTOR-PREMIUM",
  "productionQty": 0,  // Tidak relevan untuk sales
  "sourceWarehouse": "Finished Goods - XYZ",
  "targetWarehouse": "Delivery - XYZ",
  "wipWarehouse": "Work In Progress - XYZ",
  
  "items": [
    {
      "name": "Kursi Kantor Premium",
      "quantity": 30,
      "unit": "pcs",
      "price": 450000,
      "total": 13500000,
      "itemCode": "KURSI-KANTOR-PREMIUM"
    },
    {
      "name": "Extended Warranty 2 Years",
      "quantity": 30,
      "unit": "pcs",
      "price": 50000,
      "total": 1500000,
      "itemCode": "WARRANTY-2Y-001"
    }
  ]
}
```

**System Response:**
```json
{
  "code": 200,
  "message": "Manufacturing sales recorded successfully",
  "data": {
    "transactionId": 102,
    "itemCount": 2,
    "quotaUsed": 2,
    "manufacturingFields": {
      "bomRef": "BOM-KURSI-KANTOR-001",
      "finishedGoodItem": "KURSI-KANTOR-PREMIUM",
      "sourceWarehouse": "Finished Goods - XYZ"
    }
  }
}
```

---

## ⚠️ **5. Important Notes untuk Recorder**

### **🔴 Common Mistakes:**

1. **Salah Warehouse Direction:**
   - ❌ Purchase: `targetWarehouse: "Finished Goods"` 
   - ✅ Purchase: `targetWarehouse: "Raw Materials"`
   - ❌ Sales: `sourceWarehouse: "Raw Materials"`
   - ✅ Sales: `sourceWarehouse: "Finished Goods"`

2. **Wrong Production Qty:**
   - ❌ Sales: `productionQty: 100` (should be 0)
   - ✅ Sales: `productionQty: 0`

3. **BOM Mismatch:**
   - ❌ BOM untuk produk A, tapi items untuk produk B
   - ✅ BOM dan items harus konsisten

### **✅ Best Practices:**

1. **Selalu Cross-check BOM:**
   ```bash
   GET /api/bom/BOM-PRODUCT-001
   # Pastikan items sesuai dengan BOM content
   ```

2. **Validate Warehouse:**
   - Purchase: Raw Materials warehouse
   - Sales: Finished Goods warehouse

3. **Production Qty Logic:**
   - Purchase: Hitung berdasarkan target produksi
   - Sales: Set 0 (tidak relevan)

---

## 🚀 **6. ERPNext Integration Result**

### **Purchase Flow:**
```
🛒 Purchase Invoice → 📦 Raw Materials Stock ↑ → 🏭 BOM Ready → 🔄 Production Planning
```

### **Sales Flow:**
```
💰 Sales Invoice → 📦 Finished Goods Stock ↓ → 💸 COGS Auto-calculated → 📊 Profit Analysis
```

### **Complete Manufacturing Cycle:**
```
Purchase (Bahan Baku) → Manufacturing (BOM) → Sales (Produk Jadi) → Financial Reporting
```

---

## 🎯 **Summary untuk Recorder**

| Transaction Type | Key Focus | Warehouse Direction | Production Qty |
|-----------------|-----------|-------------------|----------------|
| **Purchase** | 🛒 Raw materials for production | Supplier → Raw Materials | ✅ **Required** |
| **Sales** | 💰 Finished goods revenue | Finished Goods → Customer | ❌ **Not used** (0) |

**Remember:** Manufacturing companies need **complete traceability** dari bahan baku sampai produk jadi melalui BOM reference! 🏭

---

*Generated for Rancak Finance Manager Manufacturing Module v1.0*
