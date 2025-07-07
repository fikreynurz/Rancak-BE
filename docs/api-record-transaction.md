# Dokumentasi API: Record Transaction

Endpoint ini digunakan oleh Recorder untuk mencatat item-item transaksi dari dokumen yang diunggah oleh pengguna.

## Endpoint

```
POST /api/transactions/:id/record
```

Dimana `:id` adalah ID transaksi yang akan direkam.

## Headers

```
Content-Type: application/json
Authorization: Bearer {access_token}
```

## Request Body

```json
{
  "erpNextDocType": "Purchase Invoice",
  "erpNextDocName": "PI-2025-0001",
  "items": [
    {
      "name": "Kecap Manis",
      "quantity": 1,
      "unit": "pcs",
      "price": 10000,
      "discount": 0,
      "tax": 0,
      "total": 10000,
      "description": "Kecap Manis Cap ABC 600ml",
      "itemCode": "KCP-001"
    },
    {
      "name": "Bawang Merah",
      "quantity": 10,
      "unit": "pcs",
      "price": 5000,
      "discount": 0,
      "tax": 0,
      "total": 50000,
      "description": "Bawang Merah Brebes 1kg",
      "itemCode": "BWG-002"
    }
  ]
}
```

### Parameter

| Field          | Tipe      | Deskripsi                                                   | Wajib |
|----------------|-----------|-------------------------------------------------------------|-------|
| erpNextDocType | string    | Tipe dokumen di ERPNext (mis. "Purchase Invoice")            | Ya    |
| erpNextDocName | string    | Nama/ID dokumen di ERPNext (mis. "PI-2025-0001")            | Ya    |
| items          | array     | Daftar item yang tercatat dalam transaksi                   | Ya    |

### Item Transaksi

Setiap item memiliki properti berikut:

| Field       | Tipe    | Deskripsi                                     | Wajib |
|-------------|---------|-----------------------------------------------|-------|
| name        | string  | Nama barang/jasa                              | Ya    |
| quantity    | number  | Jumlah barang                                 | Ya    |
| unit        | string  | Satuan (pcs, kg, dll)                         | Ya    |
| price       | number  | Harga per unit                                | Ya    |
| discount    | number  | Diskon (jika ada)                             | Tidak |
| tax         | number  | Pajak (jika ada)                              | Tidak |
| total       | number  | Total harga (setelah diskon dan pajak)        | Ya    |
| description | string  | Deskripsi tambahan                            | Tidak |
| itemCode    | string  | Kode barang di ERPNext                        | Tidak |

## Response

### Success (HTTP 200)

```json
{
  "code": 200,
  "message": "Transaction recorded successfully",
  "data": {
    "transactionId": 123,
    "itemCount": 2,
    "quotaUsed": 2
  }
}
```

### Error (HTTP 400, 403, 404, 500)

```json
{
  "code": 400,
  "message": "Invalid input",
  "error": "At least one item is required"
}
```

## Catatan

1. Setiap item transaksi yang direkam akan menggunakan 1 unit kuota dari pengguna.
2. Hanya pengguna dengan peran Recorder dan yang ditugaskan untuk transaksi tersebut yang dapat merekam transaksi.
3. Setelah direkam, transaksi akan berubah status menjadi "recorded" dan menunggu untuk di-review.
4. Untuk pengujian, Anda dapat menggunakan contoh request di `docs/record-transaction-sample.json`.

## Contoh Penggunaan dengan cURL

```bash
curl -X POST http://localhost:4801/api/transactions/123/record \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d @docs/record-transaction-sample.json
```
