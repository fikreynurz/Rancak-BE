# Script untuk me-restart aplikasi dengan fitur nama lengkap pengguna

Write-Host "Menghentikan proses aplikasi yang sedang berjalan..." -ForegroundColor Cyan
$processes = Get-Process -Name "finance-manager" -ErrorAction SilentlyContinue
if ($processes) {
    Stop-Process -Name "finance-manager" -Force
    Start-Sleep -Seconds 2
    Write-Host "Aplikasi berhasil dihentikan" -ForegroundColor Green
} else {
    Write-Host "Tidak ada proses aplikasi yang berjalan" -ForegroundColor Yellow
}

Write-Host "Membangun aplikasi..." -ForegroundColor Cyan
go build -o finance-manager.exe cmd/app/main.go
if ($LASTEXITCODE -ne 0) {
    Write-Host "Gagal membangun aplikasi" -ForegroundColor Red
    exit 1
}
Write-Host "Aplikasi berhasil dibangun" -ForegroundColor Green

Write-Host "Menjalankan aplikasi..." -ForegroundColor Cyan
Start-Process -FilePath "./finance-manager.exe" -NoNewWindow
Start-Sleep -Seconds 3
Write-Host "Aplikasi berhasil dijalankan" -ForegroundColor Green

Write-Host "`nFiltur baru telah diterapkan: GTIP ID diganti dengan nama lengkap pengguna" -ForegroundColor Green
Write-Host "Endpoint baru tersedia:" -ForegroundColor Cyan
Write-Host "- GET /api/transactions/with-names" -ForegroundColor White
Write-Host "- GET /api/transactions/:id/with-names" -ForegroundColor White
Write-Host "- GET /api/transactions/record/assignments/with-names" -ForegroundColor White
Write-Host "- GET /api/transactions/review/assignments/with-names" -ForegroundColor White
Write-Host "- GET /api/transactions/admin/all/with-names" -ForegroundColor White

Write-Host "`nUntuk menguji fitur baru, jalankan:" -ForegroundColor Cyan
Write-Host ".\test_transaction_with_names.ps1" -ForegroundColor White
