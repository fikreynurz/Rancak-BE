# Company Management API Documentation

## Overview
Client dapat membuat dan mengelola company mereka sendiri. Setiap client harus memiliki minimal satu company sebelum dapat membuat transaksi. Company name dan ERPNext ID akan selalu memiliki nilai yang sama (ERPNext ID adalah versi formatted dari company name).

## Company Endpoints

### 1. Create Company
**POST** `/api/companies`

**Headers:**
- `Authorization: Bearer <token>`

**Request Body:**
```json
{
    "name": "PT Contoh Perusahaan",
    "address": "Jalan Contoh No. 123, Jakarta",
    "phoneNumber": "+62-21-1234567"
}
```

**Response (201):**
```json
{
    "message": "Company created successfully",
    "company": {
        "id": 1,
        "gtipId": "user123",
        "userId": 1,
        "name": "PT Contoh Perusahaan",
        "address": "Jalan Contoh No. 123, Jakarta",
        "phoneNumber": "+62-21-1234567",
        "erpNextId": "pt_contoh_perusahaan",
        "createdAt": "2025-01-01T10:00:00Z",
        "updatedAt": "2025-01-01T10:00:00Z"
    }
}
```

**Error (409):**
```json
{
    "error": "Company with this name already exists"
}
```

### 2. Get User Companies
**GET** `/api/companies`

**Headers:**
- `Authorization: Bearer <token>`

**Response (200):**
```json
{
    "companies": [
        {
            "id": 1,
            "gtipId": "user123",
            "userId": 1,
            "name": "PT Contoh Perusahaan",
            "address": "Jalan Contoh No. 123, Jakarta",
            "phoneNumber": "+62-21-1234567",
            "erpNextId": "pt_contoh_perusahaan",
            "createdAt": "2025-01-01T10:00:00Z",
            "updatedAt": "2025-01-01T10:00:00Z"
        }
    ]
}
```

### 3. Get Company by ID
**GET** `/api/companies/{id}`

**Headers:**
- `Authorization: Bearer <token>`

**Response (200):**
```json
{
    "company": {
        "id": 1,
        "gtipId": "user123",
        "userId": 1,
        "name": "PT Contoh Perusahaan",
        "address": "Jalan Contoh No. 123, Jakarta",
        "phoneNumber": "+62-21-1234567",
        "erpNextId": "pt_contoh_perusahaan",
        "createdAt": "2025-01-01T10:00:00Z",
        "updatedAt": "2025-01-01T10:00:00Z"
    }
}
```

**Error (404):**
```json
{
    "error": "Company not found"
}
```

### 4. Update Company
**PUT** `/api/companies/{id}`

**Headers:**
- `Authorization: Bearer <token>`

**Request Body:**
```json
{
    "name": "PT Contoh Perusahaan Baru",
    "address": "Jalan Baru No. 456, Jakarta",
    "phoneNumber": "+62-21-7654321"
}
```

**Response (200):**
```json
{
    "message": "Company updated successfully",
    "company": {
        "id": 1,
        "gtipId": "user123",
        "userId": 1,
        "name": "PT Contoh Perusahaan Baru",
        "address": "Jalan Baru No. 456, Jakarta",
        "phoneNumber": "+62-21-7654321",
        "erpNextId": "pt_contoh_perusahaan_baru",
        "createdAt": "2025-01-01T10:00:00Z",
        "updatedAt": "2025-01-01T10:30:00Z"
    }
}
```

### 5. Delete Company
**DELETE** `/api/companies/{id}`

**Headers:**
- `Authorization: Bearer <token>`

**Response (200):**
```json
{
    "message": "Company deleted successfully"
}
```

**Error (400):**
```json
{
    "error": "Cannot delete company with existing transactions",
    "transactionCount": 5
}
```

## Transaction Changes

### Create Transaction (Modified)
**POST** `/api/transactions`

**Headers:**
- `Authorization: Bearer <token>`

**Request Body:**
```json
{
    "type": "sales",
    "description": "Invoice untuk penjualan produk A"
}
```

**Response (201):**
```json
{
    "status": "success",
    "message": "Transaction created successfully",
    "data": {
        "id": 1,
        "gtipId": "user123",
        "userId": 1,
        "companyId": 1,
        "company": {
            "id": 1,
            "name": "PT Contoh Perusahaan",
            "erpNextId": "pt_contoh_perusahaan"
        },
        "type": "sales",
        "description": "Invoice untuk penjualan produk A",
        "status": "pending",
        "documentDate": "2025-01-01T10:00:00Z",
        "createdAt": "2025-01-01T10:00:00Z",
        "updatedAt": "2025-01-01T10:00:00Z"
    }
}
```

**Error (400):**
```json
{
    "error": "Invalid company",
    "message": "You do not have access to this company or it does not exist"
}
```

## Rules and Validations

1. **Company Name and ERPNext ID:**
   - ERPNext ID otomatis digenerate dari company name
   - Spasi, tanda baca, dan karakter khusus akan diganti dengan underscore
   - Contoh: "PT Contoh Perusahaan!" → "pt_contoh_perusahaan"

2. **Company Ownership:**
   - Setiap company hanya dapat diakses oleh owner-nya
   - Client tidak dapat melihat atau mengedit company milik client lain

3. **Transaction Validation:**
   - Client harus memiliki minimal satu company sebelum dapat membuat transaksi
   - Setiap transaksi akan secara otomatis dikaitkan dengan company milik user
   - CompanyId tidak perlu disertakan karena sistem akan otomatis mengaitkan transaksi dengan company user

4. **Company Deletion:**
   - Company tidak dapat dihapus jika masih memiliki transaksi
   - Semua transaksi harus dihapus terlebih dahulu sebelum company dapat dihapus

## Database Changes

### Companies Table (Modified)
```sql
ALTER TABLE companies 
ADD COLUMN gt_ip_id VARCHAR(255),
ADD COLUMN user_id INTEGER,
ADD INDEX idx_companies_gt_ip_id (gt_ip_id),
ADD UNIQUE INDEX idx_companies_name_unique (name),
ADD UNIQUE INDEX idx_companies_erp_next_id_unique (erp_next_id),
ADD CONSTRAINT fk_companies_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
```

### Transactions Table (Modified)
```sql
ALTER TABLE transactions 
ADD COLUMN company_id INTEGER NOT NULL,
ADD INDEX idx_transactions_company_id (company_id),
ADD CONSTRAINT fk_transactions_company FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE RESTRICT;
```

## Error Codes

- **400**: Bad Request - Invalid input atau company tidak valid
- **401**: Unauthorized - Token tidak valid atau tidak ada
- **403**: Forbidden - User tidak memiliki akses ke resource
- **404**: Not Found - Company atau resource tidak ditemukan
- **409**: Conflict - Company dengan nama yang sama sudah ada
- **500**: Internal Server Error - Error server internal
