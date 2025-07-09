#!/usr/bin/env pwsh
# Script to test transaction item management

# Configuration
$baseUrl = "http://localhost:8080"
$tokenFile = "token.txt"
$transactionId = 1  # Change this to a valid transaction ID

# Get auth token from file
$token = Get-Content -Path $tokenFile -Raw

# Function to make API requests
function Invoke-ApiRequest {
    param (
        [string]$Method,
        [string]$Endpoint,
        [string]$Body = ""
    )
    
    $headers = @{
        "Authorization" = "Bearer $token"
        "Content-Type" = "application/json"
    }
    
    $uri = "$baseUrl$Endpoint"
    
    if ($Method -eq "GET") {
        $response = Invoke-RestMethod -Uri $uri -Method $Method -Headers $headers
    } else {
        $response = Invoke-RestMethod -Uri $uri -Method $Method -Headers $headers -Body $Body
    }
    
    return $response
}

# Step 1: Add items to transaction
Write-Host "Adding items to transaction $transactionId..." -ForegroundColor Cyan
$itemsToAdd = Get-Content -Path "docs\transaction-items-sample.json" -Raw
$addResponse = Invoke-ApiRequest -Method "POST" -Endpoint "/api/transactions/$transactionId/items" -Body $itemsToAdd
Write-Host "Response:" -ForegroundColor Green
$addResponse | ConvertTo-Json -Depth 5

# Step 2: Get transaction with items
Write-Host "`nGetting transaction details..." -ForegroundColor Cyan
$getResponse = Invoke-ApiRequest -Method "GET" -Endpoint "/api/transactions/$transactionId"
Write-Host "Transaction has" $getResponse.data.items.Count "items:" -ForegroundColor Green
$getResponse.data.items | ForEach-Object { Write-Host "- $($_.name): $($_.quantity) x $($_.price) = $($_.total)" }

# Step 3: Update an item
Write-Host "`nUpdating transaction items..." -ForegroundColor Cyan
$updatedItems = @{
    items = @(
        @{
            name = "Modified Item"
            quantity = 3
            unit = "pcs"
            price = 500000
            discount = 0
            tax = 165000
            total = 1665000
            description = "This is a modified item"
            itemCode = "MOD-001"
        }
    )
} | ConvertTo-Json
$updateResponse = Invoke-ApiRequest -Method "PUT" -Endpoint "/api/transactions/$transactionId/items" -Body $updatedItems
Write-Host "Response:" -ForegroundColor Green
$updateResponse | ConvertTo-Json -Depth 5

# Step 4: Get transaction again to see updated items
Write-Host "`nGetting updated transaction details..." -ForegroundColor Cyan
$getUpdatedResponse = Invoke-ApiRequest -Method "GET" -Endpoint "/api/transactions/$transactionId"
Write-Host "Transaction now has" $getUpdatedResponse.data.items.Count "items:" -ForegroundColor Green
$getUpdatedResponse.data.items | ForEach-Object { Write-Host "- $($_.name): $($_.quantity) x $($_.price) = $($_.total)" }

Write-Host "`nTest completed successfully!" -ForegroundColor Green
