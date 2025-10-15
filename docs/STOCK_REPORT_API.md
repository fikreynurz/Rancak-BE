# Stock Report API Documentation

## Overview
Stock Report API menyediakan endpoint untuk mengakses data stock item dari ERPNext berdasarkan company. API ini hanya dapat diakses oleh user dengan role Admin, Recorder, dan Reviewer.

## Authentication
Semua endpoint memerlukan authentication header dengan token yang valid:
```
Authorization: Bearer <your_token>
```

## Role Requirements
- **Admin**: Full access
- **Recorder**: Full access  
- **Reviewer**: Full access
- **Client**: No access (akan mendapat error 403 Forbidden)

## Endpoints

### 1. Get Stock Report
Mendapatkan laporan stock komprehensif untuk suatu company.

**Endpoint:**
```
GET /api/reports/stock
```

**Query Parameters:**
- `company` (required): Nama company dalam ERPNext

**Example Request:**
```bash
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer your_token_here"
```

**Example Response:**
```json
{
  "success": true,
  "message": "Stock report retrieved successfully",
  "data": {
    "company": "pt pengolahan",
    "generated_at": "2025-10-01T10:30:00Z",
    "stock_balance": [
      {
        "item_code": "ITEM-PP-001",
        "warehouse": "Stores - PP",
        "actual_qty": 100,
        "planned_qty": 100,
        "reserved_qty": 0,
        "projected_qty": 100,
        "valuation_rate": 10000.0,
        "stock_value": 1000000.0,
        "is_in_stock": true,
        "stock_status": "In Stock",
        "valuation_rate_formatted": "Rp 10000.00",
        "stock_value_formatted": "Rp 1000000.00"
      }
    ],
    "summary": {
      "total_items": 50,
      "total_value": 15000000.0,
      "items_with_stock": 45,
      "items_out_of_stock": 5,
      "warehouse_count": 3
    }
  }
}
```

### 2. Get Stock Ledger Report
Mendapatkan stock ledger entries untuk item dan company tertentu.

**Endpoint:**
```
GET /api/reports/stock/ledger
```

**Query Parameters:**
- `company` (required): Nama company dalam ERPNext
- `item_code` (optional): Kode item spesifik
- `from_date` (optional): Tanggal mulai (format: YYYY-MM-DD)
- `to_date` (optional): Tanggal akhir (format: YYYY-MM-DD)

**Example Request:**
```bash
curl -X GET "http://localhost:8080/api/reports/stock/ledger?company=pt%20pengolahan&item_code=ITEM-PP-001&from_date=2025-09-01&to_date=2025-10-01" \
  -H "Authorization: Bearer your_token_here"
```

**Example Response:**
```json
{
  "success": true,
  "message": "Stock ledger report retrieved successfully",
  "data": {
    "company": "pt pengolahan",
    "item_code": "ITEM-PP-001",
    "from_date": "2025-09-01T00:00:00Z",
    "to_date": "2025-10-01T00:00:00Z",
    "count": 25,
    "entries": [
      {
        "item_code": "ITEM-PP-001",
        "item_name": "ITEM-PP-001",
        "warehouse": "Stores - PP",
        "posting_date": "2025-09-30",
        "posting_time": "15:30:00",
        "voucher_type": "Purchase Invoice",
        "voucher_no": "ACC-PINV-2025-00040",
        "actual_qty": 5.0,
        "qty_after_transaction": 105.0,
        "stock_uom": "Set",
        "valuation_rate": 10000.0,
        "stock_value_difference": 50000.0,
        "stock_value": 1050000.0
      }
    ]
  }
}
```

## Error Responses

### Authentication Error (401)
```json
{
  "success": false,
  "message": "Unauthorized access",
  "error_code": "UNAUTHORIZED",
  "data": null
}
```

### Permission Error (403)
```json
{
  "success": false,
  "message": "Access denied. Admin, Recorder, or Reviewer role required",
  "error_code": "FORBIDDEN",
  "data": null
}
```

### Missing Company Parameter (400)
```json
{
  "success": false,
  "message": "Company parameter is required",
  "error_code": "MISSING_COMPANY",
  "data": null
}
```

### ERPNext Error (500)
```json
{
  "success": false,
  "message": "Failed to retrieve stock report",
  "error_code": "STOCK_REPORT_ERROR",
  "data": "ERPNext database error occurred during current stock balance for company pt pengolahan"
}
```

## Data Models

### StockReportResponse
- `company`: String - Nama company
- `generated_at`: DateTime - Waktu generate report
- `stock_balance`: Array - Data stock balance per item dan warehouse
- `summary`: Object - Summary statistik

### StockSummary
- `total_items`: Integer - Total unique items
- `total_value`: Float - Total nilai stock
- `items_with_stock`: Integer - Jumlah item yang ada stock
- `items_out_of_stock`: Integer - Jumlah item yang habis stock
- `warehouse_count`: Integer - Jumlah warehouse

### Stock Balance Item
- `item_code`: String - Kode item
- `warehouse`: String - Nama warehouse
- `actual_qty`: Float - Qty aktual tersedia
- `planned_qty`: Float - Qty yang direncanakan
- `reserved_qty`: Float - Qty yang direserve
- `projected_qty`: Float - Qty proyeksi
- `valuation_rate`: Float - Rate valuasi per unit
- `stock_value`: Float - Total nilai stock
- `is_in_stock`: Boolean - Status ada stock
- `stock_status`: String - Status stock ("In Stock", "Low Stock", "Out of Stock")
- `valuation_rate_formatted`: String - Rate formatted dalam IDR
- `stock_value_formatted`: String - Stock value formatted dalam IDR

## Usage Notes

1. **Company Parameter**: Company name harus sesuai dengan nama company di ERPNext (case sensitive)

2. **Date Format**: Gunakan format ISO date (YYYY-MM-DD) untuk parameter tanggal

3. **Performance**: Stock report dapat memakan waktu lama untuk company dengan banyak item, gunakan parameter filter jika memungkinkan

4. **Caching**: Data diambil real-time dari ERPNext, tidak ada caching

5. **Error Handling**: API sudah include error handling untuk ERPNext infrastructure issues

## Examples

### Get All Stock for Company
```bash
curl -X GET "http://localhost:8080/api/reports/stock?company=pt%20pengolahan" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```

### Get Stock Ledger for Specific Item
```bash
curl -X GET "http://localhost:8080/api/reports/stock/ledger?company=pt%20pengolahan&item_code=ITEM-PP-001" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```

### Get Stock Ledger for Date Range
```bash
curl -X GET "http://localhost:8080/api/reports/stock/ledger?company=pt%20pengolahan&from_date=2025-09-01&to_date=2025-10-01" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```