# Get the token
$token = Get-Content -Path "token.txt" -Raw
$baseUrl = "http://localhost:8080"

# Function to call API with authorization
function Call-API {
    param (
        [string]$Method,
        [string]$Endpoint,
        [string]$Body = $null
    )
    
    $headers = @{
        "Content-Type" = "application/json"
        "Authorization" = "Bearer $token"
    }
    
    $params = @{
        Uri = "$baseUrl$Endpoint"
        Method = $Method
        Headers = $headers
    }
    
    if ($Body) {
        $params.Body = $Body
    }
    
    return Invoke-RestMethod @params
}

# Step 1: Create a new transaction
Write-Host "Creating a new transaction..." -ForegroundColor Cyan
$transaction = @{
    type = "purchase"
    description = "Office supplies with manual items test"
} | ConvertTo-Json

$newTx = Call-API -Method "POST" -Endpoint "/api/transactions" -Body $transaction
$txId = $newTx.data.id
Write-Host "Created transaction with ID: $txId" -ForegroundColor Green

# Step 2: Add items to the transaction
Write-Host "Adding items to transaction..." -ForegroundColor Cyan
$items = @{
    items = @(
        @{
            name = "Laptop"
            quantity = 2
            unit = "pcs"
            price = 12000000
            discount = 500000
            tax = 2640000
            total = 26140000
            description = "Laptop for office use"
            itemCode = "ELE-001"
        },
        @{
            name = "Office Desk"
            quantity = 5
            unit = "pcs"
            price = 2000000
            discount = 0
            tax = 1100000
            total = 11100000
            description = "Standard office desk"
            itemCode = "FUR-002"
        }
    )
} | ConvertTo-Json

$addItems = Call-API -Method "POST" -Endpoint "/api/transactions/$txId/items" -Body $items
Write-Host "Items added successfully" -ForegroundColor Green

# Step 3: Get transaction details to verify items
Write-Host "Getting transaction details..." -ForegroundColor Cyan
$txDetails = Call-API -Method "GET" -Endpoint "/api/transactions/$txId"

Write-Host "Transaction has $($txDetails.data.items.Length) items:" -ForegroundColor Green
foreach ($item in $txDetails.data.items) {
    Write-Host "- $($item.name): $($item.quantity) x $($item.price) = $($item.total)" -ForegroundColor Yellow
}

# Note: The "Mark as ready" step has been removed as transactions are now assumed to be ready automatically

# Step 4: Update the items
Write-Host "Updating transaction items..." -ForegroundColor Cyan
$updatedItems = @{
    items = @(
        @{
            name = "Updated Laptop"
            quantity = 3
            unit = "pcs"
            price = 15000000
            discount = 1000000
            tax = 4620000
            total = 48620000
            description = "High-end laptops for development team"
            itemCode = "ELE-001-PRO"
        }
    )
} | ConvertTo-Json

$updateItems = Call-API -Method "PUT" -Endpoint "/api/transactions/$txId/items" -Body $updatedItems
Write-Host "Items updated successfully" -ForegroundColor Green

# Step 6: Get updated transaction details
Write-Host "Getting updated transaction details..." -ForegroundColor Cyan
$updatedTxDetails = Call-API -Method "GET" -Endpoint "/api/transactions/$txId"

Write-Host "Transaction now has $($updatedTxDetails.data.items.Length) items:" -ForegroundColor Green
foreach ($item in $updatedTxDetails.data.items) {
    Write-Host "- $($item.name): $($item.quantity) x $($item.price) = $($item.total)" -ForegroundColor Yellow
}

# Success message
Write-Host "`nTransaction items test completed successfully!" -ForegroundColor Cyan
