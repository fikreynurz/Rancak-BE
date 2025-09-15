# 🏭 Manufacturing Workflow - Contoh Praktis

## Scenario Bisnis
**PT ABC Manufacturing** ingin mencatat pembelian bahan baku untuk membuat 50 unit Meja Kantor Kayu.

---

## Step 1: Client Upload Dokumen
Client upload invoice pembelian bahan baku seperti biasa via aplikasi.

## Step 2: Recorder Mencatat dengan Data Manufacturing

### Request ke: `POST /api/transactions/record/31`

```json
{
  "erpNextDocType": "Purchase Invoice",
  "erpNextDocName": "PI-2025-0001",
  
  // ===== DATA MANUFACTURING TAMBAHAN (WAJIB untuk company manufacturing) =====
  "bomRef": "BOM-MEJA-KAYU-001",           // Reference ke BOM yang akan digunakan
  "finishedGoodItem": "MEJA-KAYU-KANTOR",  // Kode item produk jadi
  "productionQty": 50,                     // Target produksi: 50 meja
  "sourceWarehouse": "Raw Materials - ABC", // Gudang bahan baku
  "targetWarehouse": "Finished Goods - ABC", // Gudang produk jadi
  "wipWarehouse": "Work In Progress - ABC",   // Gudang WIP untuk proses produksi
  
  // ===== ITEMS (Bahan baku yang dibeli) =====
  "items": [
    {
      "name": "Kayu Jati Grade A",
      "quantity": 20,
      "unit": "m3", 
      "price": 500000,
      "total": 10000000,
      "description": "Kayu Jati Grade A untuk frame meja",
      "itemCode": "KAYU-JATI-A001"
    },
    {
      "name": "Kayu Mahoni",
      "quantity": 10,
      "unit": "m3",
      "price": 300000, 
      "total": 3000000,
      "description": "Kayu Mahoni untuk top table",
      "itemCode": "KAYU-MAHONI-001"
    },
    {
      "name": "Paku dan Sekrup Set",
      "quantity": 5,
      "unit": "set",
      "price": 50000,
      "total": 250000,
      "description": "Paku dan sekrup untuk assembly",
      "itemCode": "PAKU-SKR-SET001"
    },
    {
      "name": "Lem Kayu Industrial",
      "quantity": 10,
      "unit": "liter",
      "price": 75000,
      "total": 750000,
      "description": "Lem kayu industrial grade",
      "itemCode": "LEM-KAYU-IND001"
    }
  ]
}
```

### Response dari System:
```json
{
  "code": 200,
  "message": "Manufacturing transaction recorded successfully with BOM reference",
  "data": {
    "itemCount": 4,
    "quotaUsed": 4,
    "transactionId": 31,
    "manufacturingFields": {
      "bomRef": "BOM-MEJA-KAYU-001",
      "finishedGoodItem": "MEJA-KAYU-KANTOR", 
      "productionQty": 50,
      "sourceWarehouse": "Raw Materials - ABC",
      "targetWarehouse": "Finished Goods - ABC",
      "wipWarehouse": "Work In Progress - ABC"
    }
  }
}
```

---

## Step 3: System Menyimpan Manufacturing Data

System otomatis update database transaction dengan manufacturing fields:

```sql
UPDATE transactions SET 
  bom_ref = 'BOM-MEJA-KAYU-001',
  finished_good_item = 'MEJA-KAYU-KANTOR',
  production_qty = 50,
  source_warehouse = 'Raw Materials - ABC',
  target_warehouse = 'Finished Goods - ABC', 
  wip_warehouse = 'Work In Progress - ABC',
  status = 'recorded'
WHERE id = 31;
```

**Log yang muncul:**
```
🏭 Manufacturing fields updated for transaction 31
📋 BOM Reference: BOM-MEJA-KAYU-001
🎯 Target Product: MEJA-KAYU-KANTOR (Qty: 50)
📦 Warehouses: Raw Materials - ABC → Work In Progress - ABC → Finished Goods - ABC
```

---

## Step 4: Reviewer Approve

Reviewer melihat data lengkap dan approve transaksi.

## Step 5: System Kirim ke ERPNext dengan Manufacturing Context

Ketika reviewer approve, system otomatis:

### 5.1 Buat Purchase Invoice di ERPNext
```json
{
  "doctype": "Purchase Invoice",
  "supplier": "PT Rancak Supplier",
  "company": "PT ABC Manufacturing",
  "posting_date": "2025-09-10",
  "update_stock": 1,  // ← PENTING: Enable stock karena manufacturing company
  "items": [
    {
      "item_code": "KAYU-JATI-A001",
      "qty": 20,
      "rate": 500000,
      "warehouse": "Raw Materials - ABC",  // ← Langsung ke gudang bahan baku
      "expense_account": "Stock In Hand - ABC"  // ← Stock account untuk manufacturing
    },
    {
      "item_code": "KAYU-MAHONI-001", 
      "qty": 10,
      "rate": 300000,
      "warehouse": "Raw Materials - ABC",
      "expense_account": "Stock In Hand - ABC"
    },
    // ... items lainnya
  ]
}
```

### 5.2 Buat BOM di ERPNext (jika belum ada)

Jika BOM "BOM-MEJA-KAYU-001" belum ada, system bisa buat otomatis:

```json
{
  "doctype": "BOM",
  "item": "MEJA-KAYU-KANTOR",
  "company": "PT ABC Manufacturing", 
  "quantity": 1,
  "items": [
    {
      "item_code": "KAYU-JATI-A001",
      "qty": 0.4,  // 20m3 untuk 50 meja = 0.4m3 per meja
      "rate": 500000
    },
    {
      "item_code": "KAYU-MAHONI-001",
      "qty": 0.2,  // 10m3 untuk 50 meja = 0.2m3 per meja  
      "rate": 300000
    },
    {
      "item_code": "PAKU-SKR-SET001",
      "qty": 0.1,  // 5 set untuk 50 meja = 0.1 set per meja
      "rate": 50000
    },
    {
      "item_code": "LEM-KAYU-IND001", 
      "qty": 0.2,  // 10 liter untuk 50 meja = 0.2 liter per meja
      "rate": 75000
    }
  ]
}
```

### 5.3 Siapkan Work Order (Opsional)

Untuk tracking produksi aktual:

```json
{
  "doctype": "Work Order",
  "production_item": "MEJA-KAYU-KANTOR",
  "qty": 50,
  "company": "PT ABC Manufacturing",
  "bom_no": "BOM-MEJA-KAYU-001",
  "wip_warehouse": "Work In Progress - ABC",
  "fg_warehouse": "Finished Goods - ABC",
  "source_warehouse": "Raw Materials - ABC"
}
```

---

## Step 6: Hasil Akhir di ERPNext

Setelah semua berhasil:

1. **Purchase Invoice**: ✅ Dibuat dan submitted
2. **Stock Ledger**: ✅ Bahan baku masuk ke "Raw Materials - ABC"  
3. **BOM**: ✅ Siap digunakan untuk produksi
4. **Work Order**: ✅ Siap untuk start produksi
5. **Payment Entry**: ✅ Invoice otomatis marked as "Paid"

**Log hasil:**
```
✅ Purchase Invoice PI-2025-0001 created and submitted
📦 Stock updated: Raw Materials - ABC (+20 m3 Kayu Jati, +10 m3 Mahoni, +5 set Paku, +10L Lem)
🏭 BOM BOM-MEJA-KAYU-001 ready for production of MEJA-KAYU-KANTOR
💰 Payment Entry AUTO-PAY-PI-2025-0001 created (Invoice marked as Paid)
🎯 Manufacturing workflow completed for 50 units production target
```

---

## Manfaat Manufacturing Integration

1. **Traceability**: Semua bahan baku ter-link ke produk jadi via BOM
2. **Stock Management**: ERPNext otomatis track stock movement
3. **Cost Calculation**: BOM otomatis hitung cost per unit produk
4. **Production Planning**: Work Order siap untuk eksekusi produksi
5. **Financial Accuracy**: COGS dan inventory valuation otomatis

## Perbedaan dengan Non-Manufacturing

| Aspect | Service/Trading Company | Manufacturing Company |
|--------|------------------------|----------------------|
| **Stock Update** | `update_stock: 0/1` | `update_stock: 1` (wajib) |
| **Expense Account** | COGS / Stock In Hand | Stock In Hand (wajib) |
| **Additional Fields** | - | BOM, Production Qty, Warehouses |
| **ERPNext Docs** | Invoice saja | Invoice + BOM + Work Order |
| **Workflow** | Linear | Manufacturing-aware |

---

## API Endpoints Tambahan untuk Manufacturing

```bash
# Lihat BOM perusahaan
GET /api/bom/company/PT ABC Manufacturing

# Lihat BOM untuk item tertentu  
GET /api/bom/item/MEJA-KAYU-KANTOR

# Buat BOM baru
POST /api/bom
{
  "item": "MEJA-KAYU-KANTOR",
  "company": "PT ABC Manufacturing",
  "items": [...]
}

# Update cost BOM
PUT /api/bom/BOM-MEJA-KAYU-001/cost
```

Sekarang manufacturing workflow sudah lengkap dan terintegrasi! 🚀
