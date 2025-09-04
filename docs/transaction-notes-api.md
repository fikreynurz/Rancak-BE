# Transaction Notes API Documentation

## Overview
Sistem catatan/feedback pada transaksi memungkinkan komunikasi yang terkontrol antara client dan tim reviewer. Sistem ini dirancang untuk mencegah spam dengan menggunakan siklus feedback yang terstruktur.

## Alur Feedback

### 1. Kondisi Awal
- Transaksi memiliki status `recorded`, `submitted` atau `approved`
- Client dapat menambahkan feedback pada tahap ini

### 2. Client Mengirim Feedback
- Client menambahkan catatan melalui API
- Status transaksi otomatis berubah menjadi `need_correction`
- Form feedback dikunci untuk client sampai reviewer merespons

### 3. Reviewer Menangani Koreksi
- Reviewer melihat transaksi dengan status `need_correction`
- Setelah melakukan koreksi, reviewer mengubah status kembali ke `recorded`, `submitted` atau `approved`

### 4. Siklus Berulang
- Setelah status dikembalikan ke status yang diizinkan, client dapat memberikan feedback lagi jika diperlukan

## API Endpoints

### 1. Get Transaction Notes
Mengambil semua catatan untuk transaksi tertentu.

**Endpoint:** `GET /api/transactions/:id/notes`

**Headers:**
```
Authorization: Bearer {token}
```

**Response Success (200):**
```json
{
  "success": true,
  "message": "Notes retrieved successfully",
  "data": [
    {
      "id": 1,
      "transactionId": 123,
      "userGtipId": "user123",
      "userName": "John Doe",
      "note": "Data harga di item pertama tidak sesuai dengan invoice yang saya berikan",
      "noteType": "feedback",
      "createdAt": "2025-09-03T10:30:00Z"
    }
  ]
}
```

### 2. Create Transaction Note
Membuat catatan baru untuk transaksi. Hanya bisa dilakukan oleh pemilik transaksi ketika status `recorded`, `submitted` atau `approved`.

**Endpoint:** `POST /api/transactions/:id/notes`

**Headers:**
```
Authorization: Bearer {token}
Content-Type: application/json
```

**Request Body:**
```json
{
  "note": "Data harga di item pertama tidak sesuai dengan invoice yang saya berikan",
  "noteType": "feedback"
}
```

**Request Body Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| note | string | Yes | Isi catatan/feedback |
| noteType | string | No | Jenis catatan: 'feedback', 'correction', 'clarification' (default: 'feedback') |

**Response Success (200):**
```json
{
  "success": true,
  "message": "Note added successfully",
  "data": {
    "id": 1,
    "transactionId": 123,
    "userGtipId": "user123",
    "userName": "John Doe",
    "note": "Data harga di item pertama tidak sesuai dengan invoice yang saya berikan",
    "noteType": "feedback",
    "createdAt": "2025-09-03T10:30:00Z"
  }
}
```

**Response Error (403) - Cannot Add Note:**
```json
{
  "success": false,
  "error": "Cannot add note at this stage",
  "message": "You can only add feedback to recorded, submitted, or approved transactions that you own"
}
```

## Business Rules

### Kapan Client Bisa Menambah Feedback?
1. Status transaksi harus `recorded`, `submitted` atau `approved`
2. Client harus pemilik transaksi tersebut
3. Jika status sudah `need_correction`, client tidak bisa menambah feedback sampai reviewer merespons

### Perubahan Status Otomatis
- Ketika client menambah note, status transaksi otomatis berubah menjadi `need_correction`
- Ketika reviewer mengubah status transaksi (approve, submit, dll), client bisa menambah feedback lagi

### Anti-Spam Mechanism
- Client hanya bisa mengirim satu feedback per siklus
- Setelah mengirim feedback, mereka harus menunggu reviewer merespons
- Sistem mencegah pengiriman feedback berulang kali tanpa respon reviewer

## Database Schema

### transaction_notes table
```sql
CREATE TABLE transaction_notes (
  id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  transaction_id BIGINT UNSIGNED NOT NULL,
  user_gt_ip_id VARCHAR(255) NOT NULL,
  user_name VARCHAR(255) NOT NULL,
  note TEXT NOT NULL,
  note_type VARCHAR(50) DEFAULT 'feedback',
  created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP NULL,
  
  INDEX idx_transaction_notes_transaction_id (transaction_id),
  INDEX idx_transaction_notes_user_gt_ip_id (user_gt_ip_id),
  
  FOREIGN KEY (transaction_id) REFERENCES transactions(id) ON DELETE CASCADE
);
```

### New Transaction Status
- Added `need_correction` status to transaction status enum
- This status indicates transaction needs client's attention based on feedback

## Frontend Integration Notes

### Status-based UI Logic untuk Flutter:
```dart
// Dalam detail_transaksi.dart, update kondisi untuk menampilkan form notes:

Widget _buildAddNoteForm() {
  final transaksi = _transaksiDetail!;
  final status = parseTxStatus(transaksi.status);

  // BARU: Tambahkan status recorded ke kondisi
  if (status != TxStatus.recorded && 
      status != TxStatus.submitted && 
      status != TxStatus.approved) {
    return Card(
      color: Colors.orange.shade50,
      child: Padding(
        padding: const EdgeInsets.all(12.0),
        child: Row(
          children: [
            Icon(Icons.info_outline, color: Colors.orange.shade800),
            const SizedBox(width: 12),
            Expanded(
              child: Text(
                'Transaksi ini sedang ditinjau oleh tim kami. Anda dapat memberi catatan lagi setelah peninjauan selesai.',
                style: TextStyle(
                  color: Colors.orange.shade900,
                  fontSize: UIStyleConstants.fontSizeCaption,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
  
  // Tampilkan form input notes
  return _buildNoteInputForm();
}
```

## Integration dengan Sistem yang Ada

### Backend Changes Made:
1. ✅ Updated `CanUserAddNote` to include `TransactionStatusRecorded`
2. ✅ Updated error messages to reflect new allowed statuses
3. ✅ Updated status change logic to handle recorded status
4. ✅ Migration file compatible with MySQL versions without IF NOT EXISTS

### Frontend Changes Needed:
1. Update UI conditions in `detail_transaksi.dart`
2. Include `recorded` status in form visibility logic
3. Update error messages and user guidance text

### Notifications
- System akan mengirim notifikasi ke reviewer ketika ada feedback baru
- Notification type: `warning` dengan message yang sesuai

### ERPNext Integration
- Tidak ada perubahan pada integrasi ERPNext
- Status `need_correction` tidak mempengaruhi submission ke ERPNext
- Reviewer tetap bisa approve dan submit transaksi setelah menangani feedback