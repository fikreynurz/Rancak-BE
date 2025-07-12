# Implementasi Otomasi Submit Transaksi ke ERPNext

Dokumen ini menjelaskan alur proses lengkap dari review transaksi oleh reviewer hingga submit otomatis ke ERPNext.

## Diagram Alur

```
+----------+     +------------+     +---------------+     +---------------+
| Reviewer | --> | Approve    | --> | Submit Data   | --> | Update Status |
|          |     | Transaksi  |     | ke ERPNext    |     | jadi Submitted|
+----------+     +------------+     +---------------+     +---------------+
                       |
                       | Jika Gagal
                       V
                +----------------+
                | Tetap dengan   |
                | Status Approved|
                +----------------+
```

## Langkah-langkah Detail

### 1. Review oleh Reviewer

- Reviewer membuka halaman transaksi untuk di-review
- Reviewer mengkaji data transaksi dan itemnya
- Reviewer memutuskan untuk menyetujui (approve), menolak (reject), atau meminta revisi

### 2. Approve Transaksi

- Reviewer mengirim status "approved" melalui API endpoint `/api/transactions/review/:id`
- Server menerima dan memvalidasi request
- `ReviewTransactionWithGTIPID` di TransactionService dijalankan dengan status "approved"

### 3. Submit ke ERPNext (Otomatis)

- Sistem mendeteksi status "approved" dalam `ReviewTransactionWithGTIPID` 
- Data transaksi lengkap diambil dari database termasuk semua item transaksi
- Data dikonversi ke format yang dibutuhkan ERPNext melalui metode `submitToERPNext`:
  - Memetakan tipe transaksi ke dokumen ERPNext yang sesuai (Sales Invoice, Purchase Invoice, dll.)
  - Mengkonversi item transaksi ke format yang diharapkan ERPNext
  - Menambahkan data khusus berdasarkan tipe transaksi (customer untuk sales, supplier untuk purchase)
- Data dikirim ke ERPNext menggunakan metode `CreateDocument` di ERPNextService
- Dokumen yang dibuat kemudian di-submit di ERPNext melalui metode `SubmitDocument`

### 4. Update Status Transaksi

- Jika submit ke ERPNext berhasil sepenuhnya:
  - Status transaksi diubah menjadi "submitted"
  - Tanggal submit (submitted_at) dicatat
  - Referensi dokumen ERPNext (doc_type dan doc_name) disimpan
  
- Jika dokumen berhasil dibuat tapi gagal di-submit:
  - Status transaksi tetap "approved"
  - Referensi dokumen ERPNext tetap disimpan (untuk referensi atau proses manual)
  
- Jika gagal sama sekali:
  - Status transaksi tetap "approved"
  - Tidak ada referensi dokumen ERPNext yang disimpan
  - Referensi dokumen ERPNext disimpan (erp_next_doc_type dan erp_next_doc_name)
- Jika submit ke ERPNext gagal:
  - Status tetap "approved"
  - Error dicatat di log server
  - Transaksi dapat disubmit secara manual nanti

### 5. Response ke Client

- Server memberikan response ke client yang berisi:
  - Status terbaru transaksi
  - Pesan sukses yang menjelaskan apakah transaksi berhasil disubmit ke ERPNext atau hanya diapprove
  - Referensi dokumen ERPNext jika berhasil disubmit

## Implementasi Teknis

### Modifikasi TransactionService

Metode `ReviewTransactionWithGTIPID` diperluas untuk menambahkan fungsionalitas submit otomatis:

```go
func (s *TransactionService) ReviewTransactionWithGTIPID(txID uint, reviewerGTIPID string, status models.TransactionStatus, notes string) error {
    // ...
    
    // If approved, submit to ERPNext
    if status == models.TransactionStatusApproved {
        // Get full transaction data including items
        var fullTx models.Transaction
        if err := s.db.Preload("Items").First(&fullTx, txID).Error; err != nil {
            return err
        }
        
        // Submit to ERPNext
        docType, docName, err := s.submitToERPNext(&fullTx)
        
        // Always update ERPNext document references if available, even on partial failure
        if docType != "" && docName != "" {
            updates["erp_next_doc_type"] = docType
            updates["erp_next_doc_name"] = docName
        }
        
        if err != nil {
            // Log error but continue with approval status
            log.Printf("Failed to submit transaction %d to ERPNext: %v", txID, err)
        } else {
            // Successfully submitted to ERPNext, update status
            updates["status"] = models.TransactionStatusSubmitted
            updates["submitted_at"] = now
        }
    }
    
    return s.db.Model(&models.Transaction{}).Where("id = ?", txID).Updates(updates).Error
}
```

### Tambahan ERPNextService

Metode `SubmitDocument` ditambahkan ke ERPNextService untuk melakukan submit dokumen di ERPNext:

```go
func (s *ERPNextService) SubmitDocument(docType, docName string) error {
    endpoint := fmt.Sprintf("%s/api/resource/%s/%s/submit", s.BaseURL, docType, docName)
    
    // Send request to submit the document
    // ...
    
    return nil
}
```

## Manfaat Implementasi

1. **Otomatisasi**: Mengurangi langkah manual dalam alur kerja transaksi
2. **Konsistensi**: Memastikan format data yang konsisten saat dikirim ke ERPNext
3. **Ketahanan**: Tetap memungkinkan approval transaksi meskipun submit ke ERPNext gagal
4. **Transparansi**: Memberikan informasi yang jelas ke pengguna tentang status submit

## Potensi Pengembangan

1. **Antrian Tugas**: Implementasi antrian untuk submit ke ERPNext secara asinkron
2. **Coba Ulang Otomatis**: Fitur untuk mencoba ulang submit yang gagal secara otomatis
3. **Pemberitahuan**: Notifikasi ke admin saat transaksi gagal disubmit
4. **Pemetaan Data Lebih Lanjut**: Penyesuaian lebih lanjut pada mapping data ke ERPNext berdasarkan kebutuhan bisnis
