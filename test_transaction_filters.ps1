Write-Host "Testing Transaction Filters" -ForegroundColor Cyan

# Base URL
$baseUrl = "http://localhost:8080/api"

# Get token first
$loginBody = @{
    email = "user@example.com"
    password = "password123"
} | ConvertTo-Json

$loginResponse = Invoke-RestMethod -Uri "$baseUrl/login" -Method Post -ContentType "application/json" -Body $loginBody
$token = $loginResponse.data.token

Write-Host "Got token: $($token.Substring(0, 10))..." -ForegroundColor Green

# Test with status filter
Write-Host "`nTesting with status filter (pending)..." -ForegroundColor Yellow
$statusFilter = "pending"
Invoke-RestMethod -Uri "$baseUrl/transactions?status=$statusFilter" -Method Get -Headers @{
    "Authorization" = "Bearer $token"
} | ConvertTo-Json -Depth 5

# Test with date range filter
Write-Host "`nTesting with date range filter..." -ForegroundColor Yellow
$startDate = [System.Web.HttpUtility]::UrlEncode("2025-04-11T00:00:00.000Z")
$endDate = [System.Web.HttpUtility]::UrlEncode("2025-07-09T00:00:00.000Z")
Invoke-RestMethod -Uri "$baseUrl/transactions?startDate=$startDate&endDate=$endDate" -Method Get -Headers @{
    "Authorization" = "Bearer $token"
} | ConvertTo-Json -Depth 5

# Test with both status and date range filters
Write-Host "`nTesting with status and date range filters..." -ForegroundColor Yellow
$statusFilter = "submitted"
Invoke-RestMethod -Uri "$baseUrl/transactions?status=$statusFilter&startDate=$startDate&endDate=$endDate" -Method Get -Headers @{
    "Authorization" = "Bearer $token"
} | ConvertTo-Json -Depth 5

Write-Host "`nTest completed!" -ForegroundColor Green
