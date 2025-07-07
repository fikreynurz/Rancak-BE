# Test script to verify document files are properly attached to transactions
$BaseURL = "http://localhost:4801/api"

# 1. Login to get token
Write-Host "Logging in..." -ForegroundColor Cyan
$loginData = @{
    email = "user@example.com"
    password = "password123"
} | ConvertTo-Json

$loginResponse = Invoke-RestMethod -Uri "$BaseURL/login" -Method Post -Body $loginData -ContentType "application/json"
$token = $loginResponse.data.token
Write-Host "Login successful, got token" -ForegroundColor Green

# 2. Create a new transaction
Write-Host "Creating a new transaction..." -ForegroundColor Cyan
$transactionData = @{
    type = "expense"
    description = "Test transaction for file upload"
    documentDate = (Get-Date -Format "yyyy-MM-dd")
} | ConvertTo-Json

$headers = @{
    "Authorization" = "Bearer $token"
}

$transactionResponse = Invoke-RestMethod -Uri "$BaseURL/transactions" -Method Post -Headers $headers -Body $transactionData -ContentType "application/json"
$transactionId = $transactionResponse.data.id
Write-Host "Created transaction with ID: $transactionId" -ForegroundColor Green

# 3. Upload a file to the transaction
Write-Host "Uploading a file to transaction..." -ForegroundColor Cyan

# Create a temporary test file
$tempFilePath = "$env:TEMP\test_file.txt"
"This is a test file content for transaction $transactionId" | Out-File -FilePath $tempFilePath

$fileUploadResponse = Invoke-RestMethod -Uri "$BaseURL/transactions/$transactionId/files" -Method Post -Headers $headers -Form @{
    file = Get-Item -Path $tempFilePath
}

$fileId = $fileUploadResponse.data.id
Write-Host "File uploaded successfully with ID: $fileId" -ForegroundColor Green

# 4. Get the transaction details to verify the document file is included
Write-Host "Getting transaction details..." -ForegroundColor Cyan
$transactionDetails = Invoke-RestMethod -Uri "$BaseURL/transactions/$transactionId" -Method Get -Headers $headers

# Check if document files are included
if ($transactionDetails.data.documentFiles -and $transactionDetails.data.documentFiles.Count -gt 0) {
    Write-Host "SUCCESS: Document files are attached to the transaction!" -ForegroundColor Green
    Write-Host "Found $($transactionDetails.data.documentFiles.Count) document file(s)" -ForegroundColor Green
    
    # Display file details
    $transactionDetails.data.documentFiles | ForEach-Object {
        Write-Host "File ID: $($_.id)" -ForegroundColor Yellow
        Write-Host "File Name: $($_.fileName)" -ForegroundColor Yellow
        Write-Host "File Type: $($_.fileType)" -ForegroundColor Yellow
        Write-Host "File Size: $($_.fileSize) bytes" -ForegroundColor Yellow
    }
} else {
    Write-Host "ERROR: No document files found in the transaction response" -ForegroundColor Red
    Write-Host "Transaction details:" -ForegroundColor Red
    $transactionDetails.data | ConvertTo-Json -Depth 3
}

# Clean up the temporary file
Remove-Item -Path $tempFilePath
