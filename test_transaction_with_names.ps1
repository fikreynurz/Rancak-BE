# Script untuk menguji API dengan nama lengkap pengguna

# Import fungsi dari verify_fix.ps1
. .\verify_fix.ps1

# Langkah 1: Login untuk mendapatkan token
Write-Host "Login untuk mendapatkan token..." -ForegroundColor Cyan
$loginResponse = Call-API -Method "POST" -Endpoint "/api/login" -Body @{
    username = $env:TEST_USERNAME
    password = $env:TEST_PASSWORD
}
$token = $loginResponse.data.token
Write-Host "Token berhasil didapatkan" -ForegroundColor Green

# Fungsi untuk melakukan permintaan dengan token
function Call-API-Auth {
    param(
        [string]$Method,
        [string]$Endpoint,
        [object]$Body = $null
    )
    
    $headers = @{
        "Authorization" = "Bearer $token"
    }
    
    $result = Call-API -Method $Method -Endpoint $Endpoint -Body $Body -Headers $headers
    return $result
}

# Langkah 2: Buat transaksi baru
Write-Host "Membuat transaksi baru..." -ForegroundColor Cyan
$txCreate = Call-API-Auth -Method "POST" -Endpoint "/api/transactions" -Body @{
    type = "purchase"
    description = "Transaksi untuk menguji nama lengkap pengguna"
}
$txId = $txCreate.data.id
Write-Host "Transaksi berhasil dibuat dengan ID: $txId" -ForegroundColor Green

# Langkah 3: Dapatkan transaksi dengan nama lengkap
Write-Host "Mengambil transaksi dengan nama lengkap..." -ForegroundColor Cyan
$txWithNames = Call-API-Auth -Method "GET" -Endpoint "/api/transactions/$txId/with-names"
Write-Host "Informasi transaksi dengan nama lengkap:" -ForegroundColor Green
$txWithNames.data | ConvertTo-Json -Depth 5 | Write-Host

# Langkah 4: Dapatkan semua transaksi dengan nama lengkap
Write-Host "Mengambil semua transaksi dengan nama lengkap..." -ForegroundColor Cyan
$allTxWithNames = Call-API-Auth -Method "GET" -Endpoint "/api/transactions/with-names"
Write-Host "Jumlah transaksi dengan nama lengkap: $($allTxWithNames.data.data.Length)" -ForegroundColor Green

# Verifikasi hasil
Write-Host "`nHasil verifikasi:" -ForegroundColor Yellow
if ($txWithNames.data.userFullName) {
    Write-Host "✓ Nama lengkap pengguna berhasil ditampilkan: $($txWithNames.data.userFullName)" -ForegroundColor Green
} else {
    Write-Host "✗ Nama lengkap pengguna tidak ditemukan" -ForegroundColor Red
}

if ($txWithNames.data.recorderFullName -or $txWithNames.data.reviewerFullName) {
    Write-Host "✓ Nama recorder/reviewer berhasil ditampilkan" -ForegroundColor Green
    if ($txWithNames.data.recorderFullName) {
        Write-Host "  - Recorder: $($txWithNames.data.recorderFullName)" -ForegroundColor Green
    }
    if ($txWithNames.data.reviewerFullName) {
        Write-Host "  - Reviewer: $($txWithNames.data.reviewerFullName)" -ForegroundColor Green
    }
} else {
    Write-Host "ℹ Tidak ada recorder/reviewer yang ditugaskan untuk transaksi ini" -ForegroundColor Blue
}

Write-Host "`nPengujian selesai" -ForegroundColor Cyan
