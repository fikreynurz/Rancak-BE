# OrderID Generator Implementation

## Overview
Implementasi sistem generate OrderID otomatis untuk payment transactions dengan format unik yang konsisten.

## Format OrderID
```
{tahun-2000}{bulan}{hari}{5 random}{0}{serial per tanggal}
```

### Contoh: `250821XVS1W01`
- `25` = tahun 2025 - 2000 = 25
- `08` = bulan 08 (Agustus)  
- `21` = hari 21
- `XVS1W` = 5 karakter random (huruf besar dan angka)
- `0` = separator tetap
- `01` = serial number untuk hari ini (2 digit)

## Implementation Details

### 1. Utility Function (`utils/order_id.go`)
- `GenerateOrderID(lastSerialToday int)` - Generate OrderID dengan format yang ditentukan
- `IsValidOrderIDFormat(orderID string)` - Validasi format OrderID

### 2. Database Integration
- Method `getTodaySerialNumber()` untuk mendapatkan count transaksi hari ini
- Menggunakan `DATE(created_at) = CURRENT_DATE` untuk menghitung serial

### 3. Service Layer (`services/payment_service.go`)
- Generate OrderID di awal proses `CreatePaymentTransaction`
- Menggunakan serial number untuk menjamin keunikan per hari
- OrderID digunakan untuk semua invoice dalam satu transaksi

### 4. API Changes
#### Request
- `orderId` dalam `CreatePaymentInvoiceRequest` sekarang **optional**
- Jika tidak disediakan, akan di-generate otomatis

#### Response
- `CreatePaymentTransactionResponse` sekarang termasuk `orderId` yang digenerate
- Client dapat menggunakan OrderID ini untuk referensi

## Security & Reliability

### Keunikan (Uniqueness)
- Serial number per hari menjamin tidak ada OrderID duplicate dalam satu hari
- 5 karakter random memberikan tambahan entropi
- Format tanggal memungkinkan identifikasi kapan transaksi dibuat

### Race Condition Protection
- Serial number diambil dari database count yang real-time
- Database constraint dapat ditambahkan sebagai safety net

### Backend-Generated
- Semua logic di backend untuk menjamin konsistensi
- Tidak bergantung pada client untuk generate ID
- Satu source of truth untuk semua platform (mobile, web, etc.)

## Usage Example

### Frontend Request (OrderID tidak perlu disediakan)
```json
{
  "tenantPk": 29,
  "duration": 43200,
  "invoices": [
    {
      "userPk": 123,
      "tenantPk": 29,
      "items": [
        {
          "name": "Product A",
          "quantity": 2,
          "price": 50000
        }
      ],
      "amount": 100000
    }
  ]
}
```

### Backend Response (OrderID di-generate)
```json
{
  "transactionId": "TXN_123456789",
  "orderId": "250821XVS1W01",
  "paymentUrl": "https://payment.gtip.com/pay/{skey}",
  "expiresAt": "2025-08-21T23:59:59Z",
  "amount": 100000,
  "status": "pending"
}
```

## Migration Notes
- Existing API tetap backward compatible
- Frontend dapat mengirim `orderId` jika dibutuhkan (untuk migrasi bertahap)
- Jika `orderId` tidak disediakan, akan di-generate otomatis

## Testing
- Test dengan beberapa transaksi dalam hari yang sama
- Pastikan serial number increment dengan benar
- Test format OrderID sesuai spesifikasi
- Test uniqueness dalam concurrent requests
