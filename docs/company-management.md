# Company Management API

Dokumentasi ini menjelaskan API untuk manajemen perusahaan dalam sistem Finance Manager. API ini memungkinkan pengguna dengan role CLIENT (CEKK_USER) untuk membuat, melihat, dan memperbarui informasi perusahaan mereka untuk integrasi dengan ERPNext.

## Autentikasi

Semua endpoint API memerlukan autentikasi menggunakan token Bearer. Token harus disertakan dalam header HTTP:

```
Authorization: Bearer <token>
```

## Endpoints

### 1. Membuat Perusahaan Baru

Endpoint ini memungkinkan pengguna dengan role CLIENT untuk membuat perusahaan baru.

**URL**: `/api/company`

**Metode**: `POST`

**Auth Required**: Ya (Role CLIENT/CEKK_USER)

**Body Request**:

```json
{
  "name": "Nama Perusahaan",
  "address": "Alamat Perusahaan",
  "phoneNumber": "081234567890",
  "erpNextId": "COMPANY-001" 
}
```

> **Catatan**: Field `erpNextId` adalah opsional. Jika disediakan, sistem akan menggunakan ID ini untuk membuat perusahaan di ERPNext. Jika tidak disediakan, perusahaan tidak akan dibuat di ERPNext sampai ID ini diperbarui.

**Response Sukses**:

```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T10:30:00Z",
    "name": "Nama Perusahaan",
    "address": "Alamat Perusahaan",
    "phoneNumber": "081234567890",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42
  },
  "message": "Company created successfully",
  "success": true
}
```

**Response Error**:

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

### 2. Mendapatkan Informasi Perusahaan

Endpoint ini memungkinkan pengguna untuk mendapatkan informasi perusahaan yang terkait dengan akun mereka.

**URL**: `/api/company`

**Metode**: `GET`

**Auth Required**: Ya

**Response Sukses**:

```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T10:30:00Z",
    "name": "Nama Perusahaan",
    "address": "Alamat Perusahaan",
    "phoneNumber": "081234567890",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42
  },
  "message": "Company retrieved successfully",
  "success": true
}
```

**Response Error**:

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

### 3. Memperbarui Informasi Perusahaan

Endpoint ini memungkinkan pengguna untuk memperbarui informasi perusahaan mereka.

**URL**: `/api/company`

**Metode**: `PUT`

**Auth Required**: Ya

**Body Request**:

```json
{
  "name": "Nama Perusahaan Baru",
  "address": "Alamat Perusahaan Baru",
  "phoneNumber": "089876543210"
}
```

**Response Sukses**:

```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T11:15:00Z",
    "name": "Nama Perusahaan Baru",
    "address": "Alamat Perusahaan Baru",
    "phoneNumber": "089876543210",
    "erpNextId": "abcd1234 - user@example.com",
    "userId": 42
  },
  "message": "Company updated successfully",
  "success": true
}
```

**Response Error**:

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

### 4. Mendapatkan Informasi Perusahaan berdasarkan ID (Admin Only)

Endpoint ini memungkinkan admin untuk mendapatkan informasi perusahaan berdasarkan ID.

**URL**: `/api/admin/companies/{id}`

**Metode**: `GET`

**Auth Required**: Ya (Role ADMIN/CEK2_ADMI)

**Response Sukses**:

```json
{
  "data": {
    "id": 1,
    "createdAt": "2025-08-05T10:30:00Z",
    "updatedAt": "2025-08-05T11:15:00Z",
    "name": "Nama Perusahaan",
    "address": "Alamat Perusahaan",
    "phoneNumber": "081234567890",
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

**Response Error**:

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

## Integrasi dengan ERPNext

Ketika sebuah perusahaan dibuat dengan ERPNextID yang ditentukan, sistem akan:

1. Membuat perusahaan di ERPNext dengan ID yang diberikan jika belum ada
2. Menggunakan ID ini untuk semua transaksi di ERPNext

Pengguna dengan role CLIENT dapat menentukan ERPNextID yang akan digunakan, memungkinkan mereka mengintegrasikan dengan perusahaan yang sudah ada di ERPNext.

## Batasan

- Setiap pengguna hanya dapat memiliki satu perusahaan
- Perubahan pada ID perusahaan tidak diperbolehkan
- Hanya pengguna dengan role CLIENT (CEKK_USER) yang dapat membuat perusahaan
- Hanya admin yang dapat melihat perusahaan pengguna lain
