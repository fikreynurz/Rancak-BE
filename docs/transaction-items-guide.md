# Panduan Membuat Transaction Items: Item Biasa vs Item Asset

## Overview

Sistem ini mendukung dua jenis item dalam transaksi:
1. **Item Biasa** - Item operasional seperti supplies, jasa, atau barang consumable
2. **Item Asset** - Aset tetap yang memerlukan tracking depresiasi dan manajemen aset

## 📋 Structure Model TransactionItem

```go
type TransactionItem struct {
    Base
    TransactionID uint       `gorm:"column:transaction_id" json:"transactionId"`
    
    // Basic Item Information
    Name          string     `json:"name"`
    Quantity      float64    `json:"quantity"`
    Unit          string     `json:"unit"`
    Price         float64    `json:"price"`
    Discount      float64    `json:"discount"`
    Tax           float64    `json:"tax"`
    Total         float64    `json:"total"`
    Description   string     `json:"description"`
    ItemCode      string     `json:"itemCode"`
    RequiredBy    *time.Time `gorm:"column:required_by" json:"required_by"`

    // Asset-specific fields
    IsAsset            bool   `gorm:"column:is_asset;default:false" json:"isAsset"`
    AssetName          string `gorm:"column:asset_name" json:"assetName,omitempty"`
    AssetCategory      string `gorm:"column:asset_category" json:"assetCategory,omitempty"`
    UsefulLifeMonths   int    `gorm:"column:useful_life_months" json:"usefulLifeMonths,omitempty"`
    DepreciationMethod string `gorm:"column:depreciation_method" json:"depreciationMethod,omitempty"`
}
```

---

## 🛒 1. Membuat Item Biasa (Regular Item)

### Contoh Request Body untuk Item Biasa

```json
{
    "name": "Kertas A4",
    "quantity": 10,
    "unit": "Rim",
    "price": 50000,
    "discount": 0,
    "tax": 5000,
    "total": 505000,
    "description": "Kertas A4 untuk keperluan kantor",
    "itemCode": "PAPER-A4-001",
    "requiredBy": "2024-12-31T00:00:00Z",
    "isAsset": false
}
```

### Karakteristik Item Biasa

- ✅ `isAsset` = `false` (default)
- ✅ Field asset tidak perlu diisi
- ✅ Langsung masuk ke expense/COGS di P&L Statement
- ✅ Tidak ada tracking depresiasi
- ✅ Cocok untuk: supplies, jasa, consumables, raw materials

### Contoh Item Biasa Lainnya

```json
[
    {
        "name": "Jasa Konsultasi IT",
        "quantity": 1,
        "unit": "Jam",
        "price": 500000,
        "total": 500000,
        "description": "Konsultasi pengembangan sistem",
        "itemCode": "SERV-IT-001",
        "isAsset": false
    },
    {
        "name": "Tinta Printer Canon",
        "quantity": 5,
        "unit": "Pcs",
        "price": 150000,
        "total": 750000,
        "description": "Tinta printer untuk operasional",
        "itemCode": "INK-CANON-001",
        "isAsset": false
    }
]
```

---

## 🏢 2. Membuat Item Asset (Fixed Asset)

### Contoh Request Body untuk Item Asset

```json
{
    "name": "Laptop Dell Inspiron",
    "quantity": 1,
    "unit": "Unit",
    "price": 15000000,
    "discount": 0,
    "tax": 1500000,
    "total": 16500000,
    "description": "Laptop untuk karyawan bagian IT",
    "itemCode": "LAPTOP-DELL-001",
    "requiredBy": "2024-12-31T00:00:00Z",
    
    // Asset-specific fields
    "isAsset": true,
    "assetName": "Laptop Dell - IT Department #001",
    "assetCategory": "Electronic Equipments",
    "usefulLifeMonths": 48,
    "depreciationMethod": "Straight Line"
}
```

### Field Asset yang Wajib

| Field | Type | Required | Description | Contoh |
|-------|------|----------|-------------|---------|
| `isAsset` | boolean | ✅ Yes | Menandai item sebagai asset | `true` |
| `assetName` | string | ✅ Yes | Nama spesifik asset instance | `"Laptop Dell - IT Dept #001"` |
| `assetCategory` | string | ⚠️ Optional | Kategori asset di ERPNext | `"Electronic Equipments"` |
| `usefulLifeMonths` | integer | ✅ Yes | Masa manfaat dalam bulan | `48` (4 tahun) |
| `depreciationMethod` | string | ⚠️ Optional | Metode depresiasi | `"Straight Line"` |

### Auto-Generated Asset Category

Jika `assetCategory` kosong, sistem otomatis membuat kategori:
```
Format: "Asset Items - {CompanyAbbr}"
Contoh: "Asset Items - PEB"
```

---

## 🔄 3. Proses Otomatis untuk Asset Items

### Ketika Purchase Invoice di-Submit

1. **Asset Category Creation** (jika belum ada)
   ```json
   {
     "asset_category_name": "Asset Items - PEB",
     "depreciation_method": "Straight Line",
     "total_number_of_depreciations": 48,
     "accounts": [
       {
         "company_name": "PT Expromt Bernada",
         "fixed_asset_account": "Office Equipments - PEB",
         "depreciation_expense_account": "Depreciation - PEB",
         "accumulated_depreciation_account": "Accumulated Depreciation - PEB"
       }
     ]
   }
   ```

2. **Asset Document Creation**
   ```json
   {
     "doctype": "Asset",
     "asset_name": "Laptop Dell - IT Department #001",
     "item_code": "LAPTOP-DELL-001",
     "company": "PT Expromt Bernada",
     "purchase_invoice": "PINV-2024-00001",
     "purchase_date": "2024-08-26",
     "gross_purchase_amount": 16500000,
     "asset_category": "Asset Items - PEB",
     "calculate_depreciation": 1,
     "depreciation_method": "Straight Line",
     "total_number_of_depreciations": 48,
     "frequency_of_depreciation": 1,
     "depreciation_start_date": "2024-08-26"
   }
   ```

3. **Asset Submission & Depreciation Start**
   - Asset document di-submit otomatis
   - Depresiasi mulai berjalan sesuai jadwal
   - Depreciation schedule terbuat otomatis

---

## 📊 4. Perbedaan Accounting Treatment

### Item Biasa
```
Purchase Invoice:
  Dr. Cost of Goods Sold - PEB    15,000,000
      Cr. Creditors - PEB                    15,000,000
```

### Item Asset
```
Purchase Invoice:
  Dr. Office Equipments - PEB     15,000,000
      Cr. Creditors - PEB                    15,000,000

Monthly Depreciation (otomatis):
  Dr. Depreciation - PEB              312,500
      Cr. Accumulated Depreciation - PEB     312,500
```

---

## 🎯 5. Best Practices

### Kapan Menggunakan Item Biasa?
- ✅ Supplies kantor (kertas, tinta, alat tulis)
- ✅ Jasa professional (konsultasi, maintenance)
- ✅ Raw materials untuk produksi
- ✅ Utility expenses (listrik, internet)
- ✅ Marketing materials
- ✅ Consumables dengan masa pakai < 1 tahun

### Kapan Menggunakan Item Asset?
- ✅ Komputer & laptop
- ✅ Furniture kantor (meja, kursi)
- ✅ Kendaraan
- ✅ Mesin produksi
- ✅ Electronic equipment
- ✅ Building improvements
- ✅ Software licenses (yang capitalized)

### Naming Convention untuk Asset

```
Format: {ItemType} {Brand/Model} - {Department} #{SerialNumber}

Contoh:
- "Laptop Dell Inspiron - IT Dept #001"
- "Printer Canon - Admin Office #002" 
- "AC Daikin 1.5PK - Meeting Room #001"
- "Meja Kerja Olympic - Accounting #005"
```

---

## 💡 6. Contoh Transaksi Lengkap

### Mixed Transaction (Item Biasa + Asset)

```json
{
    "type": "purchase",
    "description": "Pembelian supplies dan laptop untuk kantor",
    "documentDate": "2024-08-26",
    "companyId": 1,
    "items": [
        {
            "name": "Kertas A4",
            "quantity": 5,
            "unit": "Rim",
            "price": 50000,
            "total": 250000,
            "itemCode": "PAPER-A4-001",
            "isAsset": false
        },
        {
            "name": "Laptop Dell Inspiron",
            "quantity": 1,
            "unit": "Unit", 
            "price": 15000000,
            "total": 15000000,
            "itemCode": "LAPTOP-DELL-001",
            "isAsset": true,
            "assetName": "Laptop Dell - IT Dept #001",
            "assetCategory": "Electronic Equipments",
            "usefulLifeMonths": 48,
            "depreciationMethod": "Straight Line"
        },
        {
            "name": "Mouse Logitech",
            "quantity": 2,
            "unit": "Pcs",
            "price": 150000,
            "total": 300000,
            "itemCode": "MOUSE-LOG-001", 
            "isAsset": false
        }
    ]
}
```

**Result:** 
- Kertas A4 & Mouse → Langsung ke COGS
- Laptop → Masuk ke Fixed Asset + Mulai depresiasi

---

## 🚨 7. Error Handling

### Common Errors & Solutions

| Error | Cause | Solution |
|-------|-------|----------|
| `AssetName required for asset items` | `isAsset=true` tapi `assetName` kosong | Isi field `assetName` |
| `UsefulLifeMonths must be > 0` | Masa manfaat tidak valid | Set `usefulLifeMonths` minimal 1 |
| `Asset Category creation failed` | ERPNext connection issue | Check ERPNext connectivity |
| `Asset submission failed` | Invalid depreciation setup | Verify depreciation parameters |

### Validation Rules

```go
// Asset validation
if item.IsAsset {
    if item.AssetName == "" {
        return errors.New("asset name is required for asset items")
    }
    if item.UsefulLifeMonths <= 0 {
        return errors.New("useful life months must be greater than 0")
    }
}
```

---

## 📈 8. Monitoring & Reporting

### Asset Tracking
- Asset register otomatis terbuat di ERPNext
- Depreciation schedule dapat dimonitor
- Asset value tracking per periode
- Disposal & maintenance history

### P&L Impact
- **Item Biasa**: Langsung masuk expense period berjalan
- **Item Asset**: Depresiasi terdistribusi selama masa manfaat

---

## 🔧 9. API Endpoints Terkait

```bash
# Create transaction with items
POST /api/transactions
Content-Type: application/json

# Add items to existing transaction  
POST /api/transactions/{id}/items

# Update transaction items
PUT /api/transactions/{id}/items

# Get transaction with items details
GET /api/transactions/{id}

# Get ERPNext items by company (untuk validation)
GET /api/erpnext/items/company/{companyName}
```

---

## ✅ Summary Checklist

### Before Creating Items:
- [ ] Tentukan apakah item tersebut asset atau bukan
- [ ] Siapkan item code yang unique
- [ ] Untuk asset: tentukan nama spesifik dan masa manfaat
- [ ] Pastikan company sudah sync dengan ERPNext

### After Transaction Submit:
- [ ] Verify Purchase Invoice terbuat di ERPNext
- [ ] Untuk asset: Check Asset document terbuat
- [ ] Verify depreciation schedule (untuk asset)
- [ ] Monitor P&L impact sesuai expectation

---

*Dokumentasi ini menjelaskan cara membuat dan mengelola item biasa vs item asset dalam sistem Rancak Finance Manager. Untuk pertanyaan lebih lanjut, hubungi tim development.*
