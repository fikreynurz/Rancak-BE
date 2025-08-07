# Tutorial Penggunaan API Company Management

Tutorial ini menjelaskan cara menggunakan API untuk manajemen perusahaan dalam sistem Finance Manager. Dokumen ini menyediakan contoh lengkap bagaimana Anda dapat berinteraksi dengan API untuk membuat, melihat, dan memperbarui perusahaan.

## Prasyarat

Sebelum menggunakan API ini, Anda memerlukan:

1. Token otentikasi yang valid dari sistem GTIP
2. Role CLIENT (CEKK_USER) untuk membuat dan mengelola perusahaan
3. Postman, curl, atau alat API lainnya untuk mengirim permintaan

## 1. Membuat Perusahaan Baru

### Deskripsi

Endpoint ini memungkinkan pengguna dengan role CLIENT untuk membuat perusahaan baru yang akan digunakan untuk integrasi dengan ERPNext.

### Request

**URL**: `/api/company`

**Metode**: `POST`

**Headers**:
```
Authorization: Bearer <token>
Content-Type: application/json
```

**Body**:
```json
{
  "name": "PT. Maju Jaya",
  "address": "Jl. Raya Bogor No. 123, Jakarta Selatan",
  "phoneNumber": "081234567890",
  "erpNextId": "PT-MAJU-JAYA"
}
```

> **Catatan**: Field `erpNextId` adalah ID perusahaan yang ingin digunakan di ERPNext. ID ini harus unik di ERPNext dan akan digunakan untuk semua transaksi.

### Contoh dengan cURL

```bash
curl -X POST \
  http://localhost:8080/api/company \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "PT. Maju Jaya",
    "address": "Jl. Raya Bogor No. 123, Jakarta Selatan",
    "phoneNumber": "081234567890"
}'
```

### Response

**Sukses (Status 201 Created)**:
```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T10:30:00Z",
    "name": "PT. Maju Jaya",
    "address": "Jl. Raya Bogor No. 123, Jakarta Selatan",
    "phoneNumber": "081234567890",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42
  },
  "message": "Company created successfully",
  "success": true
}
```

**Error (Status 400 Bad Request - Perusahaan Sudah Ada)**:
```json
{
  "error": {
    "code": 400,
    "title": "Company already exists",
    "detail": "User already has a company. Use PUT to update the existing company."
  },
  "success": false
}
```

## 2. Mendapatkan Informasi Perusahaan

### Deskripsi

Endpoint ini memungkinkan pengguna untuk mendapatkan informasi perusahaan yang terkait dengan akun mereka.

### Request

**URL**: `/api/company`

**Metode**: `GET`

**Headers**:
```
Authorization: Bearer <token>
```

### Contoh dengan cURL

```bash
curl -X GET \
  http://localhost:8080/api/company \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

### Response

**Sukses (Status 200 OK)**:
```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T10:30:00Z",
    "name": "PT. Maju Jaya",
    "address": "Jl. Raya Bogor No. 123, Jakarta Selatan",
    "phoneNumber": "081234567890",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42
  },
  "message": "Company retrieved successfully",
  "success": true
}
```

**Error (Status 404 Not Found - Perusahaan Tidak Ditemukan)**:
```json
{
  "error": {
    "code": 404,
    "title": "Company not found",
    "detail": "No company associated with this user. Please create a company first."
  },
  "success": false
}
```

## 3. Memperbarui Informasi Perusahaan

### Deskripsi

Endpoint ini memungkinkan pengguna untuk memperbarui informasi perusahaan mereka.

### Request

**URL**: `/api/company`

**Metode**: `PUT`

**Headers**:
```
Authorization: Bearer <token>
Content-Type: application/json
```

**Body**:
```json
{
  "name": "PT. Maju Jaya Sejahtera",
  "address": "Jl. Raya Bogor No. 456, Jakarta Selatan",
  "phoneNumber": "089876543210"
}
```

### Contoh dengan cURL

```bash
curl -X PUT \
  http://localhost:8080/api/company \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "PT. Maju Jaya Sejahtera",
    "address": "Jl. Raya Bogor No. 456, Jakarta Selatan",
    "phoneNumber": "089876543210"
}'
```

### Response

**Sukses (Status 200 OK)**:
```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T11:15:00Z",
    "name": "PT. Maju Jaya Sejahtera",
    "address": "Jl. Raya Bogor No. 456, Jakarta Selatan",
    "phoneNumber": "089876543210",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42
  },
  "message": "Company updated successfully",
  "success": true
}
```

**Error (Status 404 Not Found - Perusahaan Tidak Ditemukan)**:
```json
{
  "error": {
    "code": 404,
    "title": "Company not found",
    "detail": "No company associated with this user. Please create a company first."
  },
  "success": false
}
```

## 4. Admin: Mendapatkan Informasi Perusahaan berdasarkan ID

### Deskripsi

Endpoint ini memungkinkan admin untuk mendapatkan informasi perusahaan berdasarkan ID. Hanya bisa diakses oleh pengguna dengan role ADMIN.

### Request

**URL**: `/api/admin/companies/{id}`

**Metode**: `GET`

**Headers**:
```
Authorization: Bearer <token>
```

### Contoh dengan cURL

```bash
curl -X GET \
  http://localhost:8080/api/admin/companies/1 \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

### Response

**Sukses (Status 200 OK)**:
```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T11:15:00Z",
    "name": "PT. Maju Jaya Sejahtera",
    "address": "Jl. Raya Bogor No. 456, Jakarta Selatan",
    "phoneNumber": "089876543210",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42,
    "user": {
      "id": 42,
      "createdAt": "2025-08-01T09:00:00Z",
      "updatedAt": "2025-08-01T09:00:00Z",
      "gtipId": "abcd1234",
      "email": "user@example.com",
      "fullName": "User Lengkap",
      "phoneNumber": "081234567890",
      "role": "CEKK_USER",
      "tenantName": "Tenant Name",
      "tenantId": "tenant-123"
    }
  },
  "message": "Company retrieved successfully",
  "success": true
}
```

**Error (Status 404 Not Found - Perusahaan Tidak Ditemukan)**:
```json
{
  "error": {
    "code": 404,
    "title": "Company not found",
    "detail": "Company with ID 1 not found"
  },
  "success": false
}
```

**Error (Status 403 Forbidden - Akses Ditolak)**:
```json
{
  "error": {
    "code": 403,
    "title": "Access denied",
    "detail": "Only users with ADMIN role can access this endpoint"
  },
  "success": false
}
```

## Penggunaan dalam Integrasi ERPNext

Ketika Anda membuat perusahaan melalui API ini, sistem akan secara otomatis:

1. Membuat perusahaan di ERPNext jika belum ada
2. Menyimpan ID ERPNext di database lokal 
3. Menggunakan ID ini untuk semua transaksi keuangan yang dibuat oleh pengguna

Semua transaksi yang dibuat oleh pengguna akan menggunakan perusahaan ini dalam integrasi dengan ERPNext, sehingga memastikan konsistensi data keuangan.

## Troubleshooting

### Masalah Umum

1. **Token Tidak Valid**
   - Pastikan token GTIP Anda masih valid dan belum kedaluwarsa
   - Refresh token jika diperlukan melalui endpoint `/api/auth/refresh`

2. **Perusahaan Sudah Ada**
   - Pengguna hanya bisa memiliki satu perusahaan
   - Gunakan endpoint PUT untuk memperbarui perusahaan yang sudah ada

3. **Role Tidak Cukup**
   - Untuk membuat perusahaan, Anda memerlukan role CLIENT (CEKK_USER)
   - Untuk melihat perusahaan pengguna lain, Anda memerlukan role ADMIN (CEK2_ADMI)

4. **Gagal Integrasi dengan ERPNext**
   - Pastikan ERPNext dapat diakses oleh sistem
   - Periksa log untuk detail error
   - Hubungi administrator sistem jika masalah berlanjut
