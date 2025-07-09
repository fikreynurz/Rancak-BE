# API dengan Nama Lengkap Pengguna

## Deskripsi Perubahan
Dalam update ini, kami telah menambahkan endpoint API baru yang menyediakan informasi transaksi dengan nama lengkap pengguna, bukan hanya GTIP ID. Ini meningkatkan pengalaman pengguna dengan menampilkan nama yang lebih mudah dipahami daripada ID teknis.

## Endpoint Baru
Berikut adalah endpoint API baru yang menampilkan nama lengkap pengguna:

### Untuk Klien
- `GET /api/transactions/with-names` - Mendapatkan semua transaksi dengan nama lengkap pengguna
- `GET /api/transactions/:id/with-names` - Mendapatkan detail transaksi dengan nama lengkap pengguna

### Untuk Recorder
- `GET /api/transactions/record/assignments/with-names` - Mendapatkan semua tugas recorder dengan nama lengkap pengguna

### Untuk Reviewer
- `GET /api/transactions/review/assignments/with-names` - Mendapatkan semua tugas reviewer dengan nama lengkap pengguna

### Untuk Admin
- `GET /api/transactions/admin/all/with-names` - Mendapatkan semua transaksi dengan nama lengkap pengguna

## Contoh Response
```json
{
  "status": "success",
  "message": "Transaction retrieved successfully",
  "data": {
    "id": 1,
    "gtipId": "8d7c9f5a-8892-4a28-a9dd-45c9182a6def",
    "userFullName": "John Doe",
    "type": "purchase",
    "status": "pending",
    "description": "Office supplies purchase",
    "documentDate": "2023-06-15T14:30:00Z",
    "documentFiles": [],
    "items": [],
    "recorderGtipId": "a7b8c9d0-e1f2-3g4h-5i6j-7k8l9m0n1o2p",
    "recorderId": 2,
    "recorderFullName": "Jane Smith",
    "reviewerGtipId": "p0o9i8u7-y6t5r4e3-w2q1",
    "reviewerId": 3,
    "reviewerFullName": "Robert Johnson",
    "assignedAt": "2023-06-16T09:00:00Z",
    "recordedAt": null,
    "reviewedAt": null,
    "submittedAt": null,
    "reviewNotes": "",
    "erpNextDocType": "",
    "erpNextDocName": "",
    "quotaUsed": 0,
    "createdAt": "2023-06-15T14:30:00Z",
    "updatedAt": "2023-06-16T09:00:00Z"
  }
}
```

## Implementasi
1. Menambahkan `UserInfoService` untuk mendapatkan nama lengkap berdasarkan GTIP ID
2. Membuat `TransactionDTO` untuk menyimpan data transaksi dengan nama lengkap
3. Mengimplementasikan `TransactionWithNamesService` untuk mengelola transaksi dengan nama lengkap
4. Menambahkan `TransactionWithNamesHandler` untuk menangani endpoint API baru
5. Mendaftarkan endpoint baru di `main.go`

## Penggunaan
Client dapat menggunakan endpoint baru ini untuk mendapatkan informasi transaksi dengan nama lengkap pengguna. Endpoint ini dapat diakses dengan cara yang sama seperti endpoint lainnya, hanya dengan menambahkan `/with-names` pada URL.

## Contoh Permintaan API
```
GET /api/transactions/with-names
Authorization: Bearer {token}
```

```
GET /api/transactions/123/with-names
Authorization: Bearer {token}
```
