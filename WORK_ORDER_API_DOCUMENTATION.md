# Work Order API Documentation

## Overview
Fitur Work Order ini memungkinkan komunikasi langsung dengan ERPNext tanpa penyimpanan database lokal. Semua data work order langsung dikirim ke dan diambil dari ERPNext.

## API Endpoints

### 1. Create Work Order
**POST** `/api/work-orders/`

**Headers:**
```
Authorization: Bearer <your-token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "company": "PT Contoh Perusahaan",        // Optional: nama perusahaan
  "productionItem": "PROD-001",             // Required: item yang akan diproduksi
  "bomNo": "BOM-PROD-001-001",              // Required: BOM number
  "qty": 100,                               // Required: jumlah produksi
  "sourceWarehouse": "Raw Material - CMP", // Required: gudang bahan baku
  "fgWarehouse": "Finished Goods - CMP",   // Required: gudang barang jadi
  "wipWarehouse": "Work In Progress - CMP" // Required: gudang work in progress
}
```

**Response Success (201):**
```json
{
  "message": "Work order created successfully in ERPNext",
  "data": {
    "message": "Work order created successfully in ERPNext",
    "response": "<raw_erpnext_response>"
  }
}
```

**Response Error (400):**
```json
{
  "error": "Invalid request body",
  "details": "<validation_error_details>"
}
```

**Response Error (401):**
```json
{
  "error": "GTIP ID not found in context"
}
```

**Response Error (500):**
```json
{
  "error": "Failed to create work order",
  "details": "<error_details>"
}
```

### 2. Get All Work Orders
**GET** `/api/work-orders/`

**Headers:**
```
Authorization: Bearer <your-token>
```

**Response Success (200):**
```json
{
  "data": []  // Array kosong untuk sementara, akan diimplementasi endpoint ERPNext GET
}
```

**Response Error (401):**
```json
{
  "error": "GTIP ID not found in context"
}
```

**Response Error (500):**
```json
{
  "error": "Failed to retrieve work orders from ERPNext",
  "details": "<error_details>"
}
```

## Authentication
Semua endpoint memerlukan authentication menggunakan Bearer token dalam header `Authorization`.

## Role Requirements
- **GET** endpoints: Semua user yang sudah login
- **POST** endpoints: Minimal role **Recorder**

## Perubahan dari Versi Sebelumnya

### ✅ Yang Sudah Diperbaiki:
1. **Tidak ada penyimpanan database lokal** - Semua komunikasi langsung dengan ERPNext
2. **Tidak memerlukan parameter companyId** - Company bisa dikirim sebagai field opsional
3. **Handler yang sederhana** - Hanya 2 endpoint utama (GET dan POST)
4. **Error "companyId parameter is required" sudah teratasi**

### ✅ Fitur yang Tersedia:
- ✅ Create work order langsung ke ERPNext
- ✅ Authentication dan authorization
- ✅ Logging yang informatif
- ✅ Error handling yang proper
- ✅ CORS support untuk XMLHttpRequest dari frontend

### 🔧 Yang Perlu Dikembangkan:
- [ ] Implementasi endpoint GET work orders dari ERPNext
- [ ] Parsing response ERPNext yang lebih detail
- [ ] Additional validation untuk data work order

## Testing

### Menggunakan Postman:
1. Set method ke `POST`
2. URL: `http://localhost:4801/api/work-orders/`
3. Headers: `Authorization: Bearer <your-token>`
4. Body (JSON): Gunakan format request body di atas
5. Send request

### Server Response Log:
Server akan menampilkan log informatif:
- 🏭 Creating Work Order in ERPNext
- 📤 Sending work order data to ERPNext
- ✅ Work order created successfully in ERPNext

## ERPNext Integration
Sistem terintegrasi dengan ERPNext di:
- **Host**: 192.168.102.140:8085
- **API Path**: `/api/resource/Work Order`
- **Method**: POST untuk create, akan dikembangkan GET untuk retrieve data

Fitur work order ini sekarang siap digunakan untuk komunikasi langsung dengan ERPNext tanpa kompleksitas database lokal!