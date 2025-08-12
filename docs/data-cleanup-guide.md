# Data Cleanup Guide

## Cara 1: Menggunakan Cleanup Utility (Recommended)

Jalankan utility khusus cleanup:

```bash
cd cmd/cleanup
go run main.go
```

Utility ini akan memberikan pilihan:
1. **Clean ALL data** - Hapus semua data termasuk companies
2. **Clean transaction data only** - Hapus data transaksi tapi simpan companies
3. **Cancel** - Batalkan operasi

## Cara 2: Menggunakan Migration (Otomatis saat restart)

Tambahkan line berikut di `migrations.go` dalam function `RunAllMigrations`:

```go
// UNCOMMENT BELOW FOR DATA CLEANUP (BE CAREFUL!)
// if err := CleanupAllTransactionData_20250812(db); err != nil {
//     return err
// }
```

## Cara 3: Manual SQL Commands

Jika ingin menjalankan manual via SQL:

### Option A: Hapus SEMUA data (termasuk companies)
```sql
-- Disable foreign key checks
SET foreign_key_checks = 0;

-- Delete data in correct order
DELETE FROM transaction_revisions;
DELETE FROM transaction_items;
DELETE FROM client_transaction_items;
DELETE FROM document_files;
DELETE FROM transactions;
DELETE FROM companies;

-- Reset auto increment
ALTER TABLE transaction_revisions AUTO_INCREMENT = 1;
ALTER TABLE transaction_items AUTO_INCREMENT = 1;
ALTER TABLE client_transaction_items AUTO_INCREMENT = 1;
ALTER TABLE document_files AUTO_INCREMENT = 1;
ALTER TABLE transactions AUTO_INCREMENT = 1;
ALTER TABLE companies AUTO_INCREMENT = 1;

-- Re-enable foreign key checks
SET foreign_key_checks = 1;
```

### Option B: Hapus data transaksi saja (simpan companies)
```sql
-- Disable foreign key checks
SET foreign_key_checks = 0;

-- Delete transaction data only
DELETE FROM transaction_revisions;
DELETE FROM transaction_items;
DELETE FROM client_transaction_items;
DELETE FROM document_files;
DELETE FROM transactions;

-- Reset auto increment
ALTER TABLE transaction_revisions AUTO_INCREMENT = 1;
ALTER TABLE transaction_items AUTO_INCREMENT = 1;
ALTER TABLE client_transaction_items AUTO_INCREMENT = 1;
ALTER TABLE document_files AUTO_INCREMENT = 1;
ALTER TABLE transactions AUTO_INCREMENT = 1;

-- Re-enable foreign key checks
SET foreign_key_checks = 1;
```

## ⚠️ PERINGATAN PENTING

1. **BACKUP DATABASE** sebelum melakukan cleanup!
2. **Operasi ini TIDAK BISA dibatalkan**
3. Semua data yang dihapus akan **HILANG PERMANEN**
4. Pastikan aplikasi dalam keadaan **TIDAK DIGUNAKAN** saat cleanup

## Urutan Penghapusan Data

Data dihapus dalam urutan berikut untuk menghindari foreign key constraint errors:

1. `transaction_revisions` (child table)
2. `transaction_items` (child table)
3. `client_transaction_items` (child table)
4. `document_files` (child table)
5. `transactions` (parent table)
6. `companies` (independent table) - *opsional*

## Verifikasi Cleanup

Setelah cleanup, verifikasi dengan query berikut:

```sql
SELECT 
    'transactions' as table_name, COUNT(*) as row_count FROM transactions
UNION ALL
SELECT 
    'transaction_items' as table_name, COUNT(*) as row_count FROM transaction_items
UNION ALL
SELECT 
    'client_transaction_items' as table_name, COUNT(*) as row_count FROM client_transaction_items
UNION ALL
SELECT 
    'document_files' as table_name, COUNT(*) as row_count FROM document_files
UNION ALL
SELECT 
    'companies' as table_name, COUNT(*) as row_count FROM companies;
```

Semua count harus 0 (kecuali companies jika Anda pilih preserve companies).
