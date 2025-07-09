# Script to test the removal of isReady logic

# Import the shared functions
. .\verify_fix.ps1

# Step 1: Create a new transaction
Write-Host "Creating a new transaction..." -ForegroundColor Cyan
$txCreate = Call-API -Method "POST" -Endpoint "/api/transactions" -Body @{
    type = "purchase"
    description = "Test transaction without isReady field"
}
$txId = $txCreate.data.id
Write-Host "Created transaction ID: $txId" -ForegroundColor Green

# Step 2: Add items to the transaction
Write-Host "Adding items to transaction..." -ForegroundColor Cyan
$items = @{
    items = @(
        @{
            name = "Test Item 1"
            quantity = 2
            unit = "pcs"
            price = 10000
            total = 20000
        },
        @{
            name = "Test Item 2"
            quantity = 1
            unit = "service"
            price = 50000
            total = 50000
        }
    )
}
$addItems = Call-API -Method "POST" -Endpoint "/api/transactions/$txId/items" -Body $items
Write-Host "Added items to transaction" -ForegroundColor Green

# Step 3: Check that transaction exists
$tx = Call-API -Method "GET" -Endpoint "/api/transactions/$txId"
Write-Host "Transaction details:" -ForegroundColor Cyan
$tx.data | ConvertTo-Json -Depth 5 | Write-Host

# Step 4: Verify isReady field doesn't exist
if ($null -eq $tx.data.isReady) {
    Write-Host "PASS: isReady field has been removed" -ForegroundColor Green
} else {
    Write-Host "FAIL: isReady field still exists" -ForegroundColor Red
}

# Step 5: Try to directly assign the transaction (requires admin role)
Write-Host "NOTE: The next step requires admin credentials to test assignment" -ForegroundColor Yellow
Write-Host "Test complete. You can manually verify in the admin interface that transactions can be assigned without being marked as ready." -ForegroundColor Cyan
