# Test script untuk endpoint RecordTransaction dengan item transaksi
$BaseURL = "http://localhost:4801/api"

# 1. Login untuk mendapatkan token
Write-Host "Logging in..." -ForegroundColor Cyan
$loginData = @{
    email = "recorder@example.com"  # Ganti dengan email recorder yang valid
    password = "password123"        # Ganti dengan password yang valid
} | ConvertTo-Json

$loginResponse = Invoke-RestMethod -Uri "$BaseURL/login" -Method Post -Body $loginData -ContentType "application/json"
$token = $loginResponse.data.token
Write-Host "Login successful, got token" -ForegroundColor Green

# 2. Mendapatkan ID transaksi yang ditetapkan ke recorder
Write-Host "Getting recorder assignments..." -ForegroundColor Cyan
$headers = @{
    "Authorization" = "Bearer $token"
}

$assignmentsResponse = Invoke-RestMethod -Uri "$BaseURL/transactions/record/assignments" -Method Get -Headers $headers
if ($assignmentsResponse.data.data.Count -eq 0) {
    Write-Host "ERROR: No transactions assigned to this recorder" -ForegroundColor Red
    exit
}

# Ambil transaksi pertama yang ditetapkan
$transactionId = $assignmentsResponse.data.data[0].id
Write-Host "Found transaction with ID: $transactionId" -ForegroundColor Green

# 3. Rekam transaksi dengan item
Write-Host "Recording transaction..." -ForegroundColor Cyan
$recordData = @{
    erpNextDocType = "Purchase Invoice"
    erpNextDocName = "PI-2025-0001"
    items = @(
        @{
            name = "Kecap Manis"
            quantity = 1
            unit = "pcs"
            price = 10000
            discount = 0
            tax = 0
            total = 10000
            description = "Kecap Manis Cap ABC 600ml"
            itemCode = "KCP-001"
        },
        @{
            name = "Bawang Merah"
            quantity = 10
            unit = "pcs"
            price = 5000
            discount = 0
            tax = 0
            total = 50000
            description = "Bawang Merah Brebes 1kg"
            itemCode = "BWG-002"
        }
    )
} | ConvertTo-Json -Depth 5

$recordResponse = Invoke-RestMethod -Uri "$BaseURL/transactions/record/$transactionId" -Method Post -Headers $headers -Body $recordData -ContentType "application/json"
Write-Host "Transaction recorded successfully" -ForegroundColor Green
Write-Host "Transaction ID: $($recordResponse.data.transactionId)" -ForegroundColor Yellow
Write-Host "Item Count: $($recordResponse.data.itemCount)" -ForegroundColor Yellow
Write-Host "Quota Used: $($recordResponse.data.quotaUsed)" -ForegroundColor Yellow

# 4. Memeriksa transaksi untuk memastikan item disimpan dengan benar
Write-Host "Getting transaction details to verify items..." -ForegroundColor Cyan
$transactionDetails = Invoke-RestMethod -Uri "$BaseURL/transactions/$transactionId" -Method Get -Headers $headers

# Periksa apakah item ada dalam respons
if ($transactionDetails.data.items -and $transactionDetails.data.items.Count -gt 0) {
    Write-Host "SUCCESS: Items are attached to the transaction!" -ForegroundColor Green
    Write-Host "Found $($transactionDetails.data.items.Count) item(s)" -ForegroundColor Green
    
    # Tampilkan detail item
    $transactionDetails.data.items | ForEach-Object {
        Write-Host "Item: $($_.name)" -ForegroundColor Yellow
        Write-Host "  Quantity: $($_.quantity) $($_.unit)" -ForegroundColor Yellow
        Write-Host "  Price: Rp$($_.price)" -ForegroundColor Yellow
        Write-Host "  Total: Rp$($_.total)" -ForegroundColor Yellow
    }
} else {
    Write-Host "ERROR: No items found in the transaction response" -ForegroundColor Red
    Write-Host "Transaction details:" -ForegroundColor Red
    $transactionDetails.data | ConvertTo-Json -Depth 3
}
