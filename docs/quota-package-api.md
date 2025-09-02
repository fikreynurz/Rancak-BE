# Quota Package Management API

Dokumentasi API untuk mengelola paket quota yang dapat dibeli oleh client.

## Overview

Sistem quota package memungkinkan client untuk membeli paket quota dengan berbagai pilihan:
- **Paket Basic**: 500 quota - Rp 50.000
- **Paket Standard**: 1000 quota - Rp 100.000  
- **Paket Premium**: 2000 quota - Rp 180.000 (diskon Rp 20.000)
- **Paket Business**: 5000 quota - Rp 400.000 (diskon Rp 100.000)

## Authentication

Semua endpoint memerlukan authentication dengan JWT token di header:
```
Authorization: Bearer <jwt_token>
```

## Endpoints

### 1. Get Available Quota Packages
**GET** `/api/quota/packages/available`

Mendapatkan daftar paket quota yang tersedia untuk dibeli.

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Response Success (200):**
```json
{
  "success": true,
  "message": "Available packages retrieved successfully",
  "data": [
    {
      "id": 1,
      "name": "Paket Basic",
      "description": "Paket quota dasar untuk kebutuhan bisnis kecil",
      "basePrice": 50000,
      "discount": 0,
      "finalPrice": 50000,
      "quantity": 500,
      "isActive": true,
      "sortOrder": 1,
      "createdAt": "2025-09-02T10:00:00Z",
      "updatedAt": "2025-09-02T10:00:00Z"
    },
    {
      "id": 2,
      "name": "Paket Standard",
      "description": "Paket quota standar untuk kebutuhan bisnis menengah",
      "basePrice": 100000,
      "discount": 0,
      "finalPrice": 100000,
      "quantity": 1000,
      "isActive": true,
      "sortOrder": 2,
      "createdAt": "2025-09-02T10:00:00Z",
      "updatedAt": "2025-09-02T10:00:00Z"
    },
    {
      "id": 3,
      "name": "Paket Premium",
      "description": "Paket quota premium dengan diskon menarik",
      "basePrice": 200000,
      "discount": 20000,
      "finalPrice": 180000,
      "quantity": 2000,
      "isActive": true,
      "sortOrder": 3,
      "createdAt": "2025-09-02T10:00:00Z",
      "updatedAt": "2025-09-02T10:00:00Z"
    },
    {
      "id": 4,
      "name": "Paket Business",
      "description": "Paket quota untuk kebutuhan bisnis besar",
      "basePrice": 500000,
      "discount": 100000,
      "finalPrice": 400000,
      "quantity": 5000,
      "isActive": true,
      "sortOrder": 4,
      "createdAt": "2025-09-02T10:00:00Z",
      "updatedAt": "2025-09-02T10:00:00Z"
    }
  ]
}
```

---

### 2. Purchase Quota Package
**POST** `/api/quota/packages/purchase`

Membeli paket quota. Setelah pembelian berhasil, quota akan langsung ditambahkan ke akun user.

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "packageTemplateId": 1,
  "paymentReference": "PAY-2025090201-12345"
}
```

**Parameters:**
- `packageTemplateId` (uint, required): ID dari template paket yang ingin dibeli
- `paymentReference` (string, optional): Referensi pembayaran dari payment gateway

**Response Success (200):**
```json
{
  "success": true,
  "message": "Quota package purchased successfully",
  "data": {
    "id": 1,
    "quotaId": 1,
    "packageTemplateId": 1,
    "packageTemplate": {
      "id": 1,
      "name": "Paket Basic",
      "description": "Paket quota dasar untuk kebutuhan bisnis kecil",
      "basePrice": 50000,
      "discount": 0,
      "finalPrice": 50000,
      "quantity": 500,
      "isActive": true,
      "sortOrder": 1
    },
    "packageName": "Paket Basic",
    "basePrice": 50000,
    "discount": 0,
    "finalPrice": 50000,
    "quantity": 500,
    "purchasedAt": "2025-09-02T10:30:00Z",
    "paymentStatus": "paid",
    "paymentReference": "PAY-2025090201-12345",
    "quotaApplied": true,
    "createdAt": "2025-09-02T10:30:00Z",
    "updatedAt": "2025-09-02T10:30:00Z"
  }
}
```

**Response Error (400):**
```json
{
  "success": false,
  "message": "Invalid input",
  "error": "Key: 'packageTemplateId' Error:Field validation for 'packageTemplateId' failed on the 'required' tag"
}
```

**Response Error (500):**
```json
{
  "success": false,
  "message": "Could not purchase quota package",
  "error": "Package template not found or inactive"
}
```

---

### 3. Get User Purchase History
**GET** `/api/quota/packages/history`

Mendapatkan riwayat pembelian paket quota dari user yang sedang login.

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Response Success (200):**
```json
{
  "success": true,
  "message": "Purchase history retrieved successfully",
  "data": [
    {
      "id": 2,
      "quotaId": 1,
      "packageTemplateId": 3,
      "packageTemplate": {
        "id": 3,
        "name": "Paket Premium",
        "description": "Paket quota premium dengan diskon menarik",
        "basePrice": 200000,
        "discount": 20000,
        "finalPrice": 180000,
        "quantity": 2000,
        "isActive": true,
        "sortOrder": 3
      },
      "packageName": "Paket Premium",
      "basePrice": 200000,
      "discount": 20000,
      "finalPrice": 180000,
      "quantity": 2000,
      "purchasedAt": "2025-09-02T11:00:00Z",
      "paymentStatus": "paid",
      "paymentReference": "PAY-2025090201-67890",
      "quotaApplied": true,
      "createdAt": "2025-09-02T11:00:00Z",
      "updatedAt": "2025-09-02T11:00:00Z"
    },
    {
      "id": 1,
      "quotaId": 1,
      "packageTemplateId": 1,
      "packageTemplate": {
        "id": 1,
        "name": "Paket Basic",
        "description": "Paket quota dasar untuk kebutuhan bisnis kecil",
        "basePrice": 50000,
        "discount": 0,
        "finalPrice": 50000,
        "quantity": 500,
        "isActive": true,
        "sortOrder": 1
      },
      "packageName": "Paket Basic",
      "basePrice": 50000,
      "discount": 0,
      "finalPrice": 50000,
      "quantity": 500,
      "purchasedAt": "2025-09-02T10:30:00Z",
      "paymentStatus": "paid",
      "paymentReference": "PAY-2025090201-12345",
      "quotaApplied": true,
      "createdAt": "2025-09-02T10:30:00Z",
      "updatedAt": "2025-09-02T10:30:00Z"
    }
  ]
}
```

---

### 4. Purchase Custom Quota
**POST** `/api/quota/custom/purchase`

Membeli quota dengan jumlah custom. Harga Rp 100 per quota.

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "quantity": 1500,
  "paymentReference": "CUSTOM-PAY-2025090201-12345"
}
```

**Parameters:**
- `quantity` (int, required): Jumlah quota yang ingin dibeli (min: 1, max: 10000)
- `paymentReference` (string, optional): Referensi pembayaran dari payment gateway

**Response Success (200):**
```json
{
  "success": true,
  "message": "Custom quota purchased successfully",
  "data": {
    "purchase": {
      "id": 3,
      "quotaId": 1,
      "packageTemplateId": 0,
      "packageName": "Custom Quota Purchase",
      "basePrice": 150000,
      "discount": 0,
      "finalPrice": 150000,
      "quantity": 1500,
      "purchasedAt": "2025-09-02T12:00:00Z",
      "paymentStatus": "paid",
      "paymentReference": "CUSTOM-PAY-2025090201-12345",
      "quotaApplied": true,
      "createdAt": "2025-09-02T12:00:00Z",
      "updatedAt": "2025-09-02T12:00:00Z"
    },
    "pricePerQuota": 100,
    "totalPrice": 150000,
    "quotaAdded": 1500
  }
}
```

**Response Error (400):**
```json
{
  "success": false,
  "message": "Invalid input",
  "error": "Key: 'quantity' Error:Field validation for 'quantity' failed on the 'min' tag"
}
```

---

### 5. Get User Quota Information
**GET** `/api/quota/me`

Mendapatkan informasi quota terkini dari user yang sedang login.

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Response Success (200):**
```json
{
  "success": true,
  "message": "Quota information retrieved successfully",
  "data": {
    "id": 1,
    "gtipId": "user123",
    "userId": 1,
    "total": 2550,
    "used": 150,
    "limit": 0,
    "remaining": 2400,
    "usagePercentage": 5.88,
    "limitReached": false,
    "createdAt": "2025-09-01T10:00:00Z",
    "updatedAt": "2025-09-02T11:00:00Z"
  }
}
```

**Penjelasan fields:**
- `total`: Total quota yang dimiliki user (default 50 + pembelian paket)
- `used`: Quota yang sudah terpakai
- `remaining`: Quota yang tersisa
- `usagePercentage`: Persentase penggunaan quota
- `limitReached`: Apakah sudah mencapai limit (jika ada)

---

## Admin Endpoints

### 5. List All Quota Packages (Admin Only)
**GET** `/api/quota/admin/packages`

Mendapatkan semua pembelian paket quota dari semua user (admin only).

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Permission:** Admin role required

**Response Success (200):**
```json
{
  "success": true,
  "message": "Quota packages retrieved successfully",
  "data": [
    {
      "id": 1,
      "quotaId": 1,
      "packageTemplateId": 1,
      "packageTemplate": {
        "id": 1,
        "name": "Paket Basic",
        "description": "Paket quota dasar untuk kebutuhan bisnis kecil",
        "basePrice": 50000,
        "discount": 0,
        "finalPrice": 50000,
        "quantity": 500,
        "isActive": true,
        "sortOrder": 1
      },
      "packageName": "Paket Basic",
      "basePrice": 50000,
      "discount": 0,
      "finalPrice": 50000,
      "quantity": 500,
      "purchasedAt": "2025-09-02T10:30:00Z",
      "paymentStatus": "paid",
      "paymentReference": "PAY-2025090201-12345",
      "quotaApplied": true,
      "createdAt": "2025-09-02T10:30:00Z",
      "updatedAt": "2025-09-02T10:30:00Z"
    }
  ]
}
```

---

## Admin Template Management Endpoints

### 6. Create Quota Package Template (Admin Only)
**POST** `/api/quota/admin/templates`

Membuat template paket quota baru (admin only).

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Permission:** Admin role required

**Request Body:**
```json
{
  "name": "Paket Enterprise",
  "description": "Paket quota untuk enterprise dengan volume besar",
  "basePrice": 1000000,
  "discount": 200000,
  "quantity": 10000,
  "isActive": true,
  "sortOrder": 5
}
```

**Parameters:**
- `name` (string, required): Nama paket
- `description` (string, optional): Deskripsi paket
- `basePrice` (float64, required): Harga dasar paket
- `discount` (float64, optional): Jumlah diskon (default: 0)
- `quantity` (int, required): Jumlah quota dalam paket
- `isActive` (bool, optional): Status aktif paket (default: true)
- `sortOrder` (int, optional): Urutan tampilan paket (default: 0)

**Response Success (200):**
```json
{
  "success": true,
  "message": "Quota package template created successfully",
  "data": {
    "id": 5,
    "name": "Paket Enterprise",
    "description": "Paket quota untuk enterprise dengan volume besar",
    "basePrice": 1000000,
    "discount": 200000,
    "finalPrice": 800000,
    "quantity": 10000,
    "isActive": true,
    "sortOrder": 5,
    "createdAt": "2025-09-02T12:30:00Z",
    "updatedAt": "2025-09-02T12:30:00Z"
  }
}
```

---

### 7. Update Quota Package Template (Admin Only)
**PUT** `/api/quota/admin/templates/:id`

Update template paket quota yang sudah ada (admin only).

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Permission:** Admin role required

**URL Parameters:**
- `id` (uint, required): ID template yang akan diupdate

**Request Body (semua field optional):**
```json
{
  "name": "Paket Enterprise Updated",
  "description": "Deskripsi yang telah diperbarui",
  "basePrice": 1200000,
  "discount": 300000,
  "quantity": 12000,
  "isActive": true,
  "sortOrder": 6
}
```

**Response Success (200):**
```json
{
  "success": true,
  "message": "Quota package template updated successfully",
  "data": null
}
```

---

### 8. Deactivate Quota Package Template (Admin Only)
**DELETE** `/api/quota/admin/templates/:id`

Menonaktifkan template paket quota (admin only). Template tidak dihapus dari database, hanya dinonaktifkan.

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Permission:** Admin role required

**URL Parameters:**
- `id` (uint, required): ID template yang akan dinonaktifkan

**Response Success (200):**
```json
{
  "success": true,
  "message": "Quota package template deactivated successfully",
  "data": null
}
```

---

### 9. Get All Package Templates (Admin Only)
**GET** `/api/quota/packages`

Mendapatkan semua template paket quota termasuk yang inactive (admin only).

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Permission:** Admin role required

**Response Success (200):**
```json
{
  "success": true,
  "message": "All package templates retrieved successfully",
  "data": {
    "templates": [
      {
        "id": 1,
        "name": "Paket Basic",
        "description": "Paket quota dasar untuk kebutuhan bisnis kecil",
        "basePrice": 50000,
        "discount": 0,
        "finalPrice": 50000,
        "quantity": 500,
        "isActive": true,
        "sortOrder": 1,
        "createdAt": "2025-09-02T10:00:00Z",
        "updatedAt": "2025-09-02T10:00:00Z"
      },
      {
        "id": 5,
        "name": "Paket Enterprise",
        "description": "Paket quota untuk enterprise dengan volume besar",
        "basePrice": 1000000,
        "discount": 200000,
        "finalPrice": 800000,
        "quantity": 10000,
        "isActive": false,
        "sortOrder": 5,
        "createdAt": "2025-09-02T12:30:00Z",
        "updatedAt": "2025-09-02T13:00:00Z"
      }
    ],
    "summary": {
      "total": 5,
      "active": 4,
      "inactive": 1
    }
  }
}
```

**Penjelasan:**
- Endpoint ini hanya bisa diakses oleh admin
- Menampilkan semua template packages (active dan inactive)
- Termasuk summary statistics (total, active, inactive)
- Diurutkan berdasarkan sortOrder ASC, kemudian createdAt DESC

---

## Testing Steps di Postman

### 1. Setup Environment
Buat environment baru di Postman dengan variabel:
- `base_url`: `http://localhost:8080` (sesuaikan dengan port server)
- `auth_token`: `<your_jwt_token>`

### 2. Authentication
Pastikan Anda sudah login dan mendapatkan JWT token melalui endpoint auth yang ada.

### 3. Test Sequence

1. **Test Get Available Packages**
   - Method: GET
   - URL: `{{base_url}}/api/quota/packages/available`
   - Headers: Authorization: Bearer {{auth_token}}

2. **Test Get Current Quota**
   - Method: GET
   - URL: `{{base_url}}/api/quota/me`
   - Headers: Authorization: Bearer {{auth_token}}

3. **Test Purchase Package**
   - Method: POST
   - URL: `{{base_url}}/api/quota/packages/purchase`
   - Headers: Authorization: Bearer {{auth_token}}
   - Body (JSON):
   ```json
   {
     "packageTemplateId": 1,
     "paymentReference": "TEST-PAY-001"
   }
   ```

4. **Verify Quota Updated**
   - Method: GET
   - URL: `{{base_url}}/api/quota/me`
   - Headers: Authorization: Bearer {{auth_token}}
   - Verifikasi bahwa `total` quota bertambah sesuai paket yang dibeli

5. **Test Purchase History**
   - Method: GET
   - URL: `{{base_url}}/api/quota/packages/history`
   - Headers: Authorization: Bearer {{auth_token}}

6. **Test Admin View (jika role admin)**
   - Method: GET
   - URL: `{{base_url}}/api/quota/admin/packages`
   - Headers: Authorization: Bearer {{auth_token}}

### 4. Expected Behavior

- Setelah membeli paket, quota user akan langsung bertambah
- Purchase history akan menampilkan semua pembelian user
- Admin dapat melihat semua pembelian dari semua user
- Sistem akan otomatis menginisialisasi 4 template paket default saat pertama kali dijalankan

## Error Codes

- `400 Bad Request`: Input tidak valid
- `401 Unauthorized`: Token tidak valid atau tidak ada
- `403 Forbidden`: Role tidak memiliki akses (untuk endpoint admin)
- `500 Internal Server Error`: Error server atau database

## Database Tables

Sistem ini menggunakan 2 table baru:
1. `quota_package_templates` - Template paket yang tersedia
2. Modifikasi table `quota_packages` - Record pembelian paket oleh user

Template paket akan diinisialisasi otomatis saat server pertama kali dijalankan.
