# API Dokumentasi Perubahan Field `required_by` pada TransactionItem

## Endpoint: Record Transaction

### URL
`POST /api/transactions/:id/record`

### Deskripsi
Merekam transaksi beserta item dengan field baru `required_by` bertipe tanggal pada setiap item.

### Request Body
```json
{
  "erpNextDocType": "string",
  "erpNextDocName": "string",
  "items": [
    {
      "name": "string",
      "quantity": 1,
      "unit": "string",
      "price": 10000,
      "discount": 0,
      "tax": 0,
      "total": 10000,
      "description": "string",
      "itemCode": "string",
      "required_by": "2025-07-21T00:00:00Z" // format ISO8601
    }
  ]
}
```

### Penjelasan Field Baru
- `required_by`: Tanggal item diperlukan, format ISO8601 (contoh: `2025-07-21T00:00:00Z`).

### Response
```json
{
  "transactionId": 123,
  "itemCount": 2,
  "quotaUsed": 2,
  "message": "Transaction recorded successfully"
}
```

### Catatan
- Field `required_by` wajib diisi jika item membutuhkan tanggal tertentu.
- Jika tidak diisi, akan bernilai default (zero value tanggal).
- Field ini akan tersimpan di database dan dapat diakses pada detail transaksi.

### Contoh Item dengan required_by
```json
{
  "name": "Barang A",
  "quantity": 5,
  "unit": "pcs",
  "price": 20000,
  "discount": 0,
  "tax": 0,
  "total": 100000,
  "description": "Kebutuhan urgent",
  "itemCode": "A001",
  "required_by": "2025-07-25T00:00:00Z"
}
```

---

## Perubahan Lain
- Field `required_by` juga tersedia pada response detail transaksi dan list transaksi.
- Pastikan aplikasi client mengirim dan menerima field ini sesuai kebutuhan bisnis.
