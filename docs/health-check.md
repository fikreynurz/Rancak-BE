# Health Check API

Dokumentasi ini menjelaskan endpoint-endpoint untuk memeriksa kesehatan sistem.

## Test API Connection

Memeriksa apakah API berjalan dengan baik.

**URL**: `/api/health`

**Method**: `GET`

**Auth Required**: Tidak

### Respons Sukses

**Kode**: `200 OK`

**Contoh Konten**:

```json
{
  "status": "success",
  "message": "API connection is working",
  "data": {
    "service": "Finance Manager API",
    "version": "1.0.0"
  }
}
```

## Test ERPNext Connection

Memeriksa apakah koneksi ke ERPNext berjalan dengan baik.

**URL**: `/api/health/erpnext`

**Method**: `GET`

**Auth Required**: Tidak

### Respons Sukses (Koneksi Berhasil)

**Kode**: `200 OK`

**Contoh Konten**:

```json
{
  "status": "success",
  "message": "ERPNext connection is working",
  "data": {
    "service": "ERPNext",
    "connected": true
  }
}
```

### Respons Error (Koneksi Gagal)

**Kode**: `200 OK` (dengan status "error")

**Contoh Konten**:

```json
{
  "status": "error",
  "message": "ERPNext connection failed",
  "data": {
    "service": "ERPNext",
    "connected": false,
    "error": "connection timeout: failed to connect to ERPNext server"
  }
}
```

## Penggunaan

Endpoint health check dapat digunakan untuk:

1. Memverifikasi bahwa API berjalan dengan baik
2. Memeriksa koneksi ke layanan ERPNext
3. Mendiagnosa masalah koneksi ketika terjadi kegagalan komunikasi dengan ERPNext

Rekomendasi:

- Frontend dapat secara berkala memeriksa status koneksi ke ERPNext menggunakan endpoint `/api/health/erpnext` dan menampilkan peringatan jika koneksi terputus.
- Panggil endpoint ini sebelum melakukan operasi yang memerlukan interaksi dengan ERPNext untuk menghindari kegagalan operasi.
