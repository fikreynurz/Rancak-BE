# Test script for GORM preload fix
Write-Host "Testing GORM preload fix..." -ForegroundColor Green

# Get the authorization token (you'll need to replace this with a valid token for your environment)
# This is a placeholder - you'll need to update this with your actual auth token
$token = "your_auth_token_here"

# Base URL
$baseUrl = "http://localhost:8080/api"

# Test recorder assignments endpoint
Write-Host "Testing recorder assignments endpoint..." -ForegroundColor Cyan
try {
    $recorderResponse = Invoke-RestMethod -Uri "$baseUrl/transactions/record/assignments" -Headers @{
        "Authorization" = "Bearer $token"
    } -Method Get
    Write-Host "✅ Recorder assignments endpoint works!" -ForegroundColor Green
    Write-Host "Retrieved $($recorderResponse.data.data.Count) assignments" -ForegroundColor Green
} catch {
    Write-Host "❌ Recorder assignments endpoint failed: $_" -ForegroundColor Red
}

# Test reviewer assignments endpoint
Write-Host "Testing reviewer assignments endpoint..." -ForegroundColor Cyan
try {
    $reviewerResponse = Invoke-RestMethod -Uri "$baseUrl/transactions/review/assignments" -Headers @{
        "Authorization" = "Bearer $token"
    } -Method Get
    Write-Host "✅ Reviewer assignments endpoint works!" -ForegroundColor Green
    Write-Host "Retrieved $($reviewerResponse.data.data.Count) assignments" -ForegroundColor Green
} catch {
    Write-Host "❌ Reviewer assignments endpoint failed: $_" -ForegroundColor Red
}

# Test all transactions endpoint
Write-Host "Testing all transactions endpoint..." -ForegroundColor Cyan
try {
    $allResponse = Invoke-RestMethod -Uri "$baseUrl/transactions/admin/all" -Headers @{
        "Authorization" = "Bearer $token"
    } -Method Get
    Write-Host "✅ All transactions endpoint works!" -ForegroundColor Green
    Write-Host "Retrieved $($allResponse.data.data.Count) transactions" -ForegroundColor Green
} catch {
    Write-Host "❌ All transactions endpoint failed: $_" -ForegroundColor Red
}

Write-Host "Testing completed!" -ForegroundColor Green
