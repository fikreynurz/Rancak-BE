# Script to test the integration between the Go backend and ERPNext
# This tests both direct API calls to ERPNext and the Go backend's integration

# Replace these values with your actual ERPNext API key and secret
$apiKey = "c8af14ab2a5d51f"  # This should match your ERPNEXT_API_KEY in .env
$apiSecret = "836b5044fe5883f"  # This should match your ERPNEXT_API_SECRET in .env
$erpnextBaseUrl = "http://localhost:8080"  # This should match your ERPNEXT_BASE_URL in .env
$backendUrl = "http://localhost:8080"  # Your Go backend URL

# Test 1: Verify ERPNext connection directly
Write-Host "Test 1: Verifying ERPNext connection..."
$headers = @{
    "Authorization" = "token ${apiKey}:${apiSecret}"
}
try {
    $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/method/ping" -Method GET -Headers $headers
    Write-Host "ERPNext connection successful!" -ForegroundColor Green
    Write-Host "Response: $($response | ConvertTo-Json -Depth 3)"
} catch {
    Write-Host "ERPNext connection failed: $_" -ForegroundColor Red
}

# Test 2: Verify backend health check for ERPNext connection
Write-Host "`nTest 2: Verifying backend's ERPNext health check..."
try {
    $response = Invoke-RestMethod -Uri "${backendUrl}/api/health/erpnext" -Method GET
    Write-Host "Backend health check successful!" -ForegroundColor Green
    Write-Host "Response: $($response | ConvertTo-Json -Depth 3)"
} catch {
    Write-Host "Backend health check failed: $_" -ForegroundColor Red
}

# Test 3: Check if the required accounts exist in ERPNext
Write-Host "`nTest 3: Checking if required accounts exist..."
$accounts = @(
    "Creditors - GTI",
    "Cost of Goods Sold - GTI",
    "Stock Received But Not Billed - GTI",
    "Debtors - GTI",
    "Sales - GTI"
)

foreach ($account in $accounts) {
    $encodedAccount = [System.Web.HttpUtility]::UrlEncode($account)
    try {
        $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Account/$encodedAccount" -Method GET -Headers $headers
        Write-Host "Account '$account' exists!" -ForegroundColor Green
    } catch {
        Write-Host "Account '$account' not found or error: $_" -ForegroundColor Red
        Write-Host "Please create this account in ERPNext."
    }
}

# Test 4: Check if required parties exist
Write-Host "`nTest 4: Checking if required parties exist..."
# Check customer
try {
    $customer = "PT. Perangkat Lunak Nusantara"
    $encodedCustomer = [System.Web.HttpUtility]::UrlEncode($customer)
    $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Customer/$encodedCustomer" -Method GET -Headers $headers
    Write-Host "Customer '$customer' exists!" -ForegroundColor Green
} catch {
    Write-Host "Customer 'PT. Perangkat Lunak Nusantara' not found or error: $_" -ForegroundColor Red
    Write-Host "Please create this customer in ERPNext."
}

# Check supplier
try {
    $supplier = "Toko Roni"
    $encodedSupplier = [System.Web.HttpUtility]::UrlEncode($supplier)
    $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Supplier/$encodedSupplier" -Method GET -Headers $headers
    Write-Host "Supplier '$supplier' exists!" -ForegroundColor Green
} catch {
    Write-Host "Supplier 'Toko Roni' not found or error: $_" -ForegroundColor Red
    Write-Host "Please create this supplier in ERPNext."
}

# Test 5: Try to create a test transaction in ERPNext
Write-Host "`nTest 5: Trying to create a test document in ERPNext..."
try {
    $response = Invoke-RestMethod -Uri "${backendUrl}/api/health/erpnext/create?doctype=Purchase+Invoice&submit=false" -Method GET
    Write-Host "Test document creation successful!" -ForegroundColor Green
    Write-Host "Response: $($response | ConvertTo-Json -Depth 3)"
} catch {
    Write-Host "Test document creation failed: $_" -ForegroundColor Red
}

Write-Host "`nIntegration testing complete. Please review the results above."
Write-Host "For final testing, approve a transaction in the app and check if it appears in ERPNext."
