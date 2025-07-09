# Wait for the application to start
Start-Sleep -Seconds 5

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

# Step 1: Create a new transaction to test the fix
Write-Host "Creating a test transaction..." -ForegroundColor Cyan
$transaction = @{
    type = "purchase"
    description = "Test transaction after migration fix"
} | ConvertTo-Json

try {
    $newTx = Call-API -Method "POST" -Endpoint "/api/transactions" -Body $transaction
    $txId = $newTx.data.id
    Write-Host "Created transaction with ID: $txId" -ForegroundColor Green

    # Step 2: Add items to the transaction
    Write-Host "Adding items to transaction..." -ForegroundColor Cyan
    $items = @{
        items = @(
            @{
                name = "Test Item"
                quantity = 1
                unit = "pcs"
                price = 10000
                discount = 0
                tax = 0
                total = 10000
                description = "Test item after migration fix"
            }
        )
    } | ConvertTo-Json

    $addItems = Call-API -Method "POST" -Endpoint "/api/transactions/$txId/items" -Body $items
    Write-Host "Items added successfully" -ForegroundColor Green

    # Step 3: Get transaction details to verify items
    Write-Host "Getting transaction details..." -ForegroundColor Cyan
    $txDetails = Call-API -Method "GET" -Endpoint "/api/transactions/$txId"

    if ($txDetails.data.items.Length -gt 0) {
        Write-Host "Transaction has $($txDetails.data.items.Length) items - SUCCESS!" -ForegroundColor Green
        foreach ($item in $txDetails.data.items) {
            Write-Host "- $($item.name): $($item.quantity) x $($item.price) = $($item.total)" -ForegroundColor Yellow
        }
    } else {
        Write-Host "Transaction has no items - Something is still wrong." -ForegroundColor Red
    }

    # Success message
    Write-Host "`nVerification completed." -ForegroundColor Cyan
} catch {
    Write-Host "Error occurred during verification: $_" -ForegroundColor Red
    Write-Host $_.Exception.Response.StatusCode.Value__
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $reader.BaseStream.Position = 0
        $reader.DiscardBufferedData()
        $responseBody = $reader.ReadToEnd()
        Write-Host $responseBody -ForegroundColor Red
    }
}
