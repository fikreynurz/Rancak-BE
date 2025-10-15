# Stock Validation Fix Documentation

## Masalah yang Diperbaiki

Sebelumnya, ketika reviewer melakukan approve terhadap transaksi Sales Invoice yang tidak memiliki stock yang cukup di ERPNext, sistem otomatis menambahkan stock melalui Stock Entry. Hal ini menyebabkan:

1. **Quota client berkurang** meskipun seharusnya transaksi gagal
2. **Stock bertambah secara otomatis** tanpa proses yang tepat
3. **Tidak ada validasi proper** sebelum approve

## Solusi yang Diimplementasikan

### 1. Validasi Stock Sebelum Approval

**File:** `services/transaction_service.go`

Ditambahkan fungsi `validateStockBeforeApproval()` yang:
- ✅ Melakukan pengecekan stock sebelum approve untuk transaksi Sales
- ✅ Menggunakan ERPNext Stock Balance API untuk validasi real-time  
- ✅ Memberikan error message yang jelas jika stock tidak mencukupi
- ✅ Hanya berlaku untuk manufacturing dan trading companies (service companies diabaikan)

```go
// VALIDASI STOCK UNTUK SALES INVOICE SEBELUM APPROVE
if fullTx.Type == models.TransactionTypeSales {
    if err := s.validateStockBeforeApproval(&fullTx); err != nil {
        return fmt.Errorf("validasi stock gagal: %w", err)
    }
}
```

### 2. Perbaikan Logic Submit ke ERPNext

**File:** `services/transaction_service.go`

Diperbaiki logic pada `submitToERPNext()` agar:
- ✅ **Sales Invoice dengan stock kurang = ERROR** (tidak auto-add stock)
- ✅ Purchase Invoice dengan stock kurang = auto-add stock (masih diizinkan)
- ✅ Error message yang user-friendly dengan regex parsing

```go
if strings.Contains(err.Error(), "NegativeStockError") {
    // Check if this is a Sales Invoice - don't auto-add stock for sales
    if docType == "Sales Invoice" {
        errorMsg := "Stok tidak mencukupi untuk menyelesaikan transaksi penjualan ini"
        if strings.Contains(err.Error(), "units of") && strings.Contains(err.Error(), "needed") {
            errorMsg = fmt.Sprintf("Gagal menyimpan transaksi: %s", extractStockErrorMessage(err.Error()))
        }
        return docType, docName, fmt.Errorf("%s. Silakan periksa stok di ERPNext atau hubungi administrator", errorMsg)
    }
    
    // For Purchase Invoice and other document types, attempt auto stock entry
    // ...existing code for auto stock entry...
}
```

### 3. User-Friendly Error Messages

Ditambahkan fungsi `extractStockErrorMessage()` yang:
- ✅ Mengparse error dari ERPNext dengan regex
- ✅ Memberikan pesan yang mudah dipahami user
- ✅ Menampilkan item code, nama item, quantity yang dibutuhkan, dan warehouse

**Contoh Output:**
```
"Stok tidak mencukupi. Dibutuhkan 1 unit dari item ITEM-PP-9636 (Tahu Gejrot) di warehouse Stores - PP"
```

## Flow Perbaikan

### Sebelum (❌ Bermasalah):
1. User submit transaksi Sales
2. Recorder input items
3. Reviewer approve 
4. **Quota langsung berkurang**
5. Submit ke ERPNext 
6. ERPNext error: stock kurang
7. **Auto-add stock entry** (tidak seharusnya!)
8. Submit ulang ke ERPNext (berhasil)

### Sesudah (✅ Diperbaiki):
1. User submit transaksi Sales
2. Recorder input items  
3. Reviewer approve
4. **Validasi stock SEBELUM kurangi quota**
5. Jika stock kurang: **ERROR - quota tidak berkurang**
6. Jika stock cukup: Kurangi quota → Submit ke ERPNext

## Dampak Perubahan

### ✅ Keuntungan:
- **Quota client terlindungi** - tidak berkurang jika stock tidak mencukupi
- **Validasi real-time** sebelum approve
- **Error message yang jelas** untuk user dan reviewer
- **Stock integrity terjaga** - tidak ada auto-add stock untuk sales

### ⚠️ Catatan Penting:
- **Purchase Invoice** masih bisa auto-add stock (sesuai business logic)
- **Service companies** tidak terpengaruh (tidak manage stock)
- **Manufacturing & Trading companies** mendapat validasi stock penuh

## Testing yang Direkomendasikan

1. **Test Sales Invoice dengan stock kurang:**
   ```
   Expected: Error "Stok tidak mencukupi..." dan quota tidak berkurang
   ```

2. **Test Sales Invoice dengan stock cukup:**
   ```
   Expected: Berhasil approve, quota berkurang, submit ke ERPNext
   ```

3. **Test Purchase Invoice dengan stock kurang:**
   ```
   Expected: Auto-add stock dan submit berhasil (behavior tidak berubah)
   ```

4. **Test Service Company:**
   ```
   Expected: Tidak ada validasi stock (behavior tidak berubah)
   ```

## Konfigurasi yang Diperlukan

Tidak ada konfigurasi tambahan yang diperlukan. Perubahan ini:
- ✅ Backward compatible
- ✅ Tidak mengubah database schema
- ✅ Tidak mengubah API interface
- ✅ Hanya memperbaiki business logic

## Rollback Plan

Jika perlu rollback, hapus/comment code berikut di `ReviewTransactionWithGTIPID()`:

```go
// COMMENT/HAPUS BLOCK INI UNTUK ROLLBACK:
if fullTx.Type == models.TransactionTypeSales {
    if err := s.validateStockBeforeApproval(&fullTx); err != nil {
        return fmt.Errorf("validasi stock gagal: %w", err)
    }
}
```

Dan restore logic lama di `submitToERPNext()` untuk Sales Invoice auto-add stock.