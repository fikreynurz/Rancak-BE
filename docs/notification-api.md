# Notification API Documentation

API untuk mengelola sistem notifikasi yang terintegrasi dengan sistem transaksi Finance Manager.

## Base URL
```
https://your-api-domain.com/api
```

**⚠️ PENTING: Semua endpoint notification harus menggunakan prefix `/api`**

Contoh URL lengkap:
- ✅ `http://192.168.102.128:4801/api/notifications/unread-count`
- ❌ `http://192.168.102.128:4801/notifications/unread-count`

## Authentication
Semua endpoint memerlukan autentikasi menggunakan JWT token yang diperoleh dari login endpoint.

**Header Required:**
```
Authorization: Bearer <jwt_token>
```

---

## Endpoints

### 1. Get Notifications
Mengambil daftar notifikasi untuk user yang sedang login.

**Endpoint:** `GET /notifications`

**Query Parameters:**
| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `page` | integer | 1 | Nomor halaman untuk pagination |
| `page_size` | integer | 20 | Jumlah notifikasi per halaman (max: 100) |
| `only_unread` | boolean | false | Filter hanya notifikasi yang belum dibaca |

**Example Request:**
```bash
GET /api/notifications?page=1&page_size=10&only_unread=true
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**⚠️ Flutter Frontend Fix:**
Pastikan frontend menggunakan URL yang benar:
```dart
// ❌ SALAH - Tanpa /api prefix
'http://192.168.102.128:4801/notifications/unread-count'

// ✅ BENAR - Dengan /api prefix  
'http://192.168.102.128:4801/api/notifications/unread-count'
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Notifications retrieved successfully",
  "data": {
    "data": [
      {
        "id": 1,
        "user_gtip_id": "user123",
        "transaction_id": 144,
        "title": "Transaksi Disetujui",
        "message": "Transaksi \"Pembelian Laptop\" telah disetujui!",
        "type": "success",
        "is_read": false,
        "metadata": "{\"transaction_status\":\"approved\",\"old_status\":\"recorded\",\"transaction_type\":\"purchase\"}",
        "created_at": "2025-08-13T10:30:00Z",
        "updated_at": "2025-08-13T10:30:00Z",
        "transaction": {
          "id": 144,
          "description": "Pembelian Laptop",
          "status": "approved",
          "type": "purchase"
        }
      }
    ],
    "total": 25,
    "page": 1,
    "page_size": 10
  }
}
```

**Error Response (500):**
```json
{
  "success": false,
  "message": "Failed to get notifications",
  "error": "database connection error"
}
```

---

### 2. Mark Notification as Read
Menandai satu notifikasi sebagai sudah dibaca.

**Endpoint:** `PUT /notifications/{id}/mark-read`

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | integer | ID notifikasi yang akan ditandai sebagai dibaca |

**Example Request:**
```bash
PUT /api/notifications/1/mark-read
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Notification marked as read",
  "data": null
}
```

**Error Response (400):**
```json
{
  "success": false,
  "message": "Invalid notification ID",
  "error": "ID must be a number"
}
```

**Error Response (500):**
```json
{
  "success": false,
  "message": "Failed to mark notification as read",
  "error": "database error"
}
```

---

### 3. Mark All Notifications as Read
Menandai semua notifikasi user sebagai sudah dibaca.

**Endpoint:** `PUT /notifications/mark-all-read`

**Example Request:**
```bash
PUT /api/notifications/mark-all-read
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "All notifications marked as read",
  "data": null
}
```

**Error Response (500):**
```json
{
  "success": false,
  "message": "Failed to mark all notifications as read",
  "error": "database error"
}
```

---

### 4. Get Unread Count
Mendapatkan jumlah notifikasi yang belum dibaca.

**Endpoint:** `GET /notifications/unread-count`

**Example Request:**
```bash
GET /api/notifications/unread-count
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Success Response (200):**
```json
{
  "success": true,
  "message": "Unread count retrieved successfully",
  "data": {
    "unread_count": 5
  }
}
```

**Error Response (500):**
```json
{
  "success": false,
  "message": "Failed to get unread count",
  "error": "database error"
}
```

---

## Data Models

### Notification Object
```json
{
  "id": 1,
  "user_gtip_id": "string",
  "transaction_id": 144,
  "title": "string",
  "message": "string",
  "type": "success|warning|error|info",
  "is_read": false,
  "metadata": "string", // JSON string dengan data tambahan
  "created_at": "2025-08-13T10:30:00Z",
  "updated_at": "2025-08-13T10:30:00Z",
  "transaction": {
    // Transaction object (optional, hanya jika ada relasi)
  }
}
```

### Notification Types
| Type | Description | Use Case |
|------|-------------|----------|
| `success` | Notifikasi positif | Transaksi disetujui, selesai |
| `warning` | Peringatan | Transaksi menunggu, butuh klarifikasi |
| `error` | Error/kesalahan | Transaksi ditolak |
| `info` | Informasi umum | Status update, transaksi dicatat |

---

## Auto-Generated Notifications

Sistem akan otomatis membuat notifikasi ketika status transaksi berubah:

### Transaction Status Notifications

| Transaction Status | Notification Type | Title | Message Template |
|-------------------|-------------------|--------|------------------|
| `pending` | `warning` | "Transaksi Menunggu Diproses" | "Transaksi \"{description}\" sedang menunggu diproses." |
| `approved` | `success` | "Transaksi Disetujui" | "Transaksi \"{description}\" telah disetujui!" |
| `recorded` | `info` | "Transaksi Dicatat" | "Transaksi \"{description}\" telah berhasil dicatat." |
| `rejected` | `error` | "Transaksi Ditolak" | "Transaksi \"{description}\" ditolak. Silakan cek ulang data!" |
| `revision` | `warning` | "Transaksi Butuh Klarifikasi" | "Transaksi \"{description}\" memerlukan klarifikasi: {clarification_notes}" |
| `submitted` | `success` | "Transaksi Selesai" | "Transaksi \"{description}\" selesai diproses." |

### Metadata Structure
Setiap notifikasi memiliki metadata dalam format JSON yang berisi informasi tambahan:

```json
{
  "transaction_status": "approved",
  "old_status": "recorded", 
  "transaction_type": "purchase"
}
```

---

## Error Codes

| HTTP Status | Error Type | Description |
|-------------|------------|-------------|
| 400 | Bad Request | Parameter tidak valid (ID bukan angka, dll) |
| 401 | Unauthorized | Token tidak valid atau expired |
| 403 | Forbidden | User tidak memiliki akses ke resource |
| 404 | Not Found | Notifikasi tidak ditemukan |
| 500 | Internal Server Error | Error server/database |

---

## Usage Examples

### Frontend Integration Example (JavaScript)

```javascript
// ⚠️ PASTIKAN MENGGUNAKAN BASE URL YANG BENAR
const API_BASE_URL = 'http://192.168.102.128:4801/api'; // Harus ada /api

// Get unread notifications count for badge
async function getUnreadCount() {
  const response = await fetch(`${API_BASE_URL}/notifications/unread-count`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`
    }
  });
  const data = await response.json();
  updateNotificationBadge(data.data.unread_count);
}

// Get notifications with pagination
async function getNotifications(page = 1, onlyUnread = false) {
  const params = new URLSearchParams({
    page: page,
    page_size: 10,
    only_unread: onlyUnread
  });
  
  const response = await fetch(`${API_BASE_URL}/notifications?${params}`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`
    }
  });
  const data = await response.json();
  renderNotifications(data.data.data);
}

// Mark notification as read
async function markAsRead(notificationId) {
  await fetch(`${API_BASE_URL}/notifications/${notificationId}/mark-read`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`
    }
  });
  // Refresh notifications
  getNotifications();
}

// Mark all as read
async function markAllAsRead() {
  await fetch(`${API_BASE_URL}/notifications/mark-all-read`, {
    method: 'PUT', 
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`
    }
  });
  getNotifications();
}
```

### Flutter/Dart Integration Example

```dart
class NotificationService {
  static const String baseUrl = 'http://192.168.102.128:4801/api'; // ✅ Dengan /api
  
  // Get unread count
  Future<int> getUnreadCount() async {
    final response = await http.get(
      Uri.parse('$baseUrl/notifications/unread-count'),
      headers: {
        'Authorization': 'Bearer ${await getToken()}',
        'Content-Type': 'application/json',
      },
    );
    
    if (response.statusCode == 200) {
      final data = json.decode(response.body);
      return data['data']['unread_count'];
    } else {
      throw Exception('Failed to get unread count: ${response.statusCode}');
    }
  }
  
  // Get notifications with pagination
  Future<List<Notification>> getNotifications({
    int page = 1,
    int pageSize = 20,
    bool onlyUnread = false,
  }) async {
    final queryParams = {
      'page': page.toString(),
      'page_size': pageSize.toString(),
      'only_unread': onlyUnread.toString(),
    };
    
    final uri = Uri.parse('$baseUrl/notifications').replace(
      queryParameters: queryParams,
    );
    
    final response = await http.get(
      uri,
      headers: {
        'Authorization': 'Bearer ${await getToken()}',
        'Content-Type': 'application/json',
      },
    );
    
    if (response.statusCode == 200) {
      final data = json.decode(response.body);
      return (data['data']['data'] as List)
          .map((json) => Notification.fromJson(json))
          .toList();
    } else {
      throw Exception('Failed to get notifications: ${response.statusCode}');
    }
  }
  
  // Mark as read
  Future<void> markAsRead(int notificationId) async {
    final response = await http.put(
      Uri.parse('$baseUrl/notifications/$notificationId/mark-read'),
      headers: {
        'Authorization': 'Bearer ${await getToken()}',
        'Content-Type': 'application/json',
      },
    );
    
    if (response.statusCode != 200) {
      throw Exception('Failed to mark notification as read: ${response.statusCode}');
    }
  }
  
  // Mark all as read
  Future<void> markAllAsRead() async {
    final response = await http.put(
      Uri.parse('$baseUrl/notifications/mark-all-read'),
      headers: {
        'Authorization': 'Bearer ${await getToken()}',
        'Content-Type': 'application/json',
      },
    );
    
    if (response.statusCode != 200) {
      throw Exception('Failed to mark all notifications as read: ${response.statusCode}');
    }
  }
}
```

### Polling for Real-time Updates
```javascript
// Poll for new notifications every 30 seconds
setInterval(async () => {
  const count = await getUnreadCount();
  if (count > lastKnownCount) {
    showNewNotificationAlert();
    getNotifications(); // Refresh notification list
  }
}, 30000);
```

---

## Rate Limiting
- Maximum 100 requests per minute per user
- Pagination maximum page_size: 100

## Security Notes
- Notifikasi hanya dapat diakses oleh pemiliknya (berdasarkan GTIP ID)
- Semua endpoint memerlukan autentikasi JWT
- ID notifikasi harus valid dan milik user yang sedang login

---

## Troubleshooting

### Common Issues

#### 1. Error 404 - Route Not Found
**Problem:** Frontend mendapat response 404 saat mengakses endpoint notification.

**Log Example:**
```
[GIN] 2025/08/13 - 11:11:23 | 404 | GET "/notifications/unread-count"
```

**Solution:** Pastikan menggunakan prefix `/api` pada semua endpoint notification.

```dart
// ❌ SALAH
final url = 'http://192.168.102.128:4801/notifications/unread-count';

// ✅ BENAR  
final url = 'http://192.168.102.128:4801/api/notifications/unread-count';
```

#### 2. Error 401 - Unauthorized
**Problem:** Token tidak dikirim atau tidak valid.

**Solution:** 
1. Pastikan token JWT disertakan di header Authorization
2. Cek format header: `Authorization: Bearer <token>`
3. Pastikan token belum expired

```dart
// Contoh header yang benar
final headers = {
  'Authorization': 'Bearer ${await getToken()}',
  'Content-Type': 'application/json',
};
```

#### 3. Error 500 - Internal Server Error
**Problem:** Error pada server/database.

**Common Causes:**
- Database connection issue
- Migration belum dijalankan (tabel notifications belum ada)
- Service dependency issue

**Solution:**
1. Cek log server untuk detail error
2. Pastikan database migration sudah dijalankan
3. Restart server jika diperlukan

#### 4. Empty Notifications List
**Problem:** API berhasil tapi tidak ada notifikasi yang dikembalikan.

**Possible Causes:**
- User belum memiliki notifikasi
- Filter `only_unread=true` tapi semua notifikasi sudah dibaca
- Transaksi user belum mengalami perubahan status

**Solution:**
1. Coba tanpa filter: `only_unread=false`
2. Buat transaksi test dan ubah statusnya untuk generate notifikasi
3. Cek apakah user ID/GTIP ID sudah benar

### Testing Endpoints

#### Manual Testing dengan cURL:

```bash
# 1. Get unread count
curl -X GET "http://192.168.102.128:4801/api/notifications/unread-count" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# 2. Get notifications
curl -X GET "http://192.168.102.128:4801/api/notifications?page=1&page_size=10" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# 3. Mark as read
curl -X PUT "http://192.168.102.128:4801/api/notifications/1/mark-read" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# 4. Mark all as read
curl -X PUT "http://192.168.102.128:4801/api/notifications/mark-all-read" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### Debugging Steps:

1. **Verify JWT Token:**
   ```bash
   # Test auth dengan endpoint lain yang sudah bekerja
   curl -X GET "http://192.168.102.128:4801/api/transactions" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN"
   ```

2. **Check Database:**
   ```sql
   -- Cek apakah tabel notifications ada
   SHOW TABLES LIKE 'notifications';
   
   -- Cek data notifications
   SELECT * FROM notifications LIMIT 10;
   ```

3. **Check Server Logs:**
   - Monitor log server saat melakukan request
   - Perhatikan error messages dan status codes

### Migration Issues

Jika mendapat error database, jalankan migration manual:

```sql
-- Create notifications table manually jika auto-migration gagal
CREATE TABLE notifications (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    user_gtip_id VARCHAR(255) NOT NULL,
    transaction_id BIGINT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    type ENUM('success', 'warning', 'error', 'info') DEFAULT 'info',
    is_read BOOLEAN DEFAULT FALSE,
    metadata TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_user_gtip_id (user_gtip_id),
    INDEX idx_transaction_id (transaction_id),
    INDEX idx_is_read (is_read),
    INDEX idx_deleted_at (deleted_at),
    
    FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE SET NULL
);
```
