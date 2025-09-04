# User ID Synchronization Endpoints

## Overview

Setelah mengimplementasikan solusi foreign key constraint, berikut adalah endpoint-endpoint yang tersedia untuk melakukan sinkronisasi ID user dengan GTIP Auth system.

## Endpoint-endpoint Sync

### 1. Otomatis Sync (Sudah Aktif)
**Endpoint:** Semua endpoint yang memerlukan autentikasi
**Method:** Automatic
**Description:** Setiap kali user login atau mengakses endpoint yang memerlukan auth, middleware akan otomatis melakukan sinkronisasi ID jika diperlukan.

**Log yang akan muncul:**
```
[INFO] User exists - comparing IDs: Local=232 vs GTIP=418
[INFO] IDs don't match! Synchronizing user ID: Current local ID 232 -> GTIP userPk 418 for user fikri@example.com
[INFO] SUCCESS: Updated user ID from 232 to 418 with all related records
```

### 2. Manual Sync untuk User Saat Ini
**Endpoint:** `GET /debug/user-sync/manual`
**Method:** GET
**Auth:** Required (Bearer token)
**Description:** Melihat status sinkronisasi untuk user yang sedang login

**Response Example:**
```json
{
  "success": true,
  "data": {
    "before_sync": {
      "local_user_id": 232,
      "gtip_user_id": "fikri@example.com",
      "expected_user_pk": 418,
      "needs_sync": true
    },
    "sync_needed": true,
    "message": "Manual sync needed: 232 -> 418",
    "recommendation": "Login again to trigger automatic sync through middleware"
  }
}
```

### 3. Trigger Profile Sync
**Endpoint:** `GET /debug/user-sync/trigger`
**Method:** GET
**Auth:** Required (Bearer token)
**Description:** Memaksa sinkronisasi profil user saat ini dengan GTIP

**Response Example:**
```json
{
  "success": true,
  "data": {
    "before_sync": {
      "local_id": 232,
      "gtip_id": "fikri@example.com",
      "user_pk": 418,
      "email": "fikri@example.com"
    },
    "after_sync": {
      "local_id": 418,
      "gtip_id": "fikri@example.com", 
      "email": "fikri@example.com",
      "full_name": "Fikri",
      "updated_at": "2025-09-04T10:45:00Z"
    },
    "id_changed": true
  },
  "message": "Profile sync completed with ID update: 232 -> 418"
}
```

### 4. Bulk Analysis Semua User
**Endpoint:** `GET /debug/user-sync/bulk-analysis`
**Method:** GET
**Auth:** Required (Admin only)
**Description:** Menganalisis semua user yang memerlukan sinkronisasi ID

**Response Example:**
```json
{
  "success": true,
  "data": {
    "total_users": 15,
    "sync_needed": 3,
    "sync_performed": 0,
    "errors": [],
    "users_synced": [
      {
        "gtip_id": "fikri@example.com",
        "current_id": 232,
        "email": "fikri@example.com",
        "full_name": "Fikri",
        "status": "needs_login_to_sync"
      },
      {
        "gtip_id": "budi@example.com",
        "current_id": 220,
        "email": "budi@example.com", 
        "full_name": "Budi",
        "status": "needs_login_to_sync"
      }
    ]
  },
  "message": "Bulk sync analysis complete. 3 users need synchronization. Each user must login to trigger automatic ID sync."
}
```

## Cara Menggunakan

### 1. Untuk Sync Otomatis (Direkomendasikan)
- User cukup logout dan login kembali
- Atau akses endpoint profile: `GET /api/users/profile`
- Sistem otomatis akan mensinkronkan ID

### 2. Untuk Sync Manual (Development Only)
```bash
# 1. Login untuk mendapatkan token
curl -X POST http://localhost:4801/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"fikri@example.com","password":"password"}'

# 2. Cek status sync
curl -X GET http://localhost:4801/debug/user-sync/manual \
  -H "Authorization: Bearer YOUR_TOKEN"

# 3. Trigger profile sync
curl -X GET http://localhost:4801/debug/user-sync/trigger \
  -H "Authorization: Bearer YOUR_TOKEN"

# 4. Bulk analysis (Admin only)
curl -X GET http://localhost:4801/debug/user-sync/bulk-analysis \
  -H "Authorization: Bearer ADMIN_TOKEN"
```

## Kontroler Otomatisasi Quota

Untuk mematikan pembuatan quota otomatis sementara:

**File:** `.env`
```env
# Set ke false untuk disable quota auto-init
ENABLE_QUOTA_AUTO_INIT=false
```

**Log yang akan muncul saat disabled:**
```
⚠️  Quota auto-initialization is DISABLED (set ENABLE_QUOTA_AUTO_INIT=true to enable)
```

**Log yang akan muncul saat enabled:**
```
✅ Quota auto-initialization is ENABLED
```

## Sequence Sync untuk Semua User

Untuk mensinkronkan semua user ID:

1. **Set ENABLE_QUOTA_AUTO_INIT=false** (untuk mencegah quota dibuat dengan ID lama)
2. **Bersihkan data dengan cleanup utility** (opsional)
3. **Minta semua user untuk logout dan login kembali** 
4. **Atau akses endpoint profile mereka sekali**
5. **Set ENABLE_QUOTA_AUTO_INIT=true** (setelah semua ID tersinkronisasi)

## Troubleshooting

### Error: Foreign Key Constraint
Jika masih ada error foreign key constraint:
- Solusi sudah diimplementasikan dengan transaction-based update
- Check log untuk melihat proses sinkronisasi
- Pastikan tidak ada user dengan ID conflict

### Error: Target ID Occupied  
```
CONFLICT: Cannot sync user ID - target ID 418 is occupied by different user
```
- Sistem akan skip sync untuk user ini
- Pastikan tidak ada duplicate GTIP ID
- Manual cleanup mungkin diperlukan

### Quota Tetap Dibuat Otomatis
- Pastikan `ENABLE_QUOTA_AUTO_INIT=false` di `.env`
- Restart aplikasi setelah mengubah setting
- Check log startup untuk konfirmasi

## Environment Variables

```env
# Mengontrol quota auto-initialization
ENABLE_QUOTA_AUTO_INIT=false  # true/false

# Untuk debug endpoints
ENVIRONMENT=development  # development/production
```

## Keamanan

- Debug endpoints hanya tersedia dalam mode `development`
- Endpoint manual sync memerlukan autentikasi
- Endpoint bulk analysis hanya untuk admin
- Production mode akan disable semua debug endpoints
