# Script to verify and create required accounts in ERPNext
# This script checks if the required accounts exist and creates them if they don't

# Replace these values with your actual ERPNext API key and secret
$apiKey = "c8af14ab2a5d51f"  # This should match your ERPNEXT_API_KEY in .env
$apiSecret = "836b5044fe5883f"  # This should match your ERPNEXT_API_SECRET in .env
$erpnextBaseUrl = "http://localhost:8080"  # This should match your ERPNEXT_BASE_URL in .env

$headers = @{
    "Authorization" = "token ${apiKey}:${apiSecret}"
    "Content-Type" = "application/json"
}

# Account structure required for integration
$requiredAccounts = @(
    @{
        "account_name" = "Creditors"
        "account_type" = "Payable"
        "parent_account" = "Accounts Payable - GTI"
        "is_group" = 0
        "company" = "PT. GTI"
    },
    @{
        "account_name" = "Cost of Goods Sold"
        "account_type" = "Cost of Goods Sold"
        "parent_account" = "Expenses - GTI"
        "is_group" = 0
        "company" = "PT. GTI"
    },
    @{
        "account_name" = "Stock Received But Not Billed"
        "account_type" = "Stock Received But Not Billed"
        "parent_account" = "Current Liabilities - GTI"
        "is_group" = 0
        "company" = "PT. GTI"
    },
    @{
        "account_name" = "Debtors"
        "account_type" = "Receivable"
        "parent_account" = "Accounts Receivable - GTI"
        "is_group" = 0
        "company" = "PT. GTI"
    },
    @{
        "account_name" = "Sales"
        "account_type" = "Income Account"
        "parent_account" = "Income - GTI"
        "is_group" = 0
        "company" = "PT. GTI"
    }
)

# Function to check if account exists
function Test-AccountExists {
    param(
        [string]$AccountName
    )
    
    $fullAccountName = "$AccountName - GTI"
    $encodedAccountName = [System.Web.HttpUtility]::UrlEncode($fullAccountName)
    
    try {
        $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Account/$encodedAccountName" -Method GET -Headers $headers
        Write-Host "Account '$fullAccountName' already exists." -ForegroundColor Green
        return $true
    } catch {
        Write-Host "Account '$fullAccountName' does not exist." -ForegroundColor Yellow
        return $false
    }
}

# Function to create account
function New-Account {
    param(
        [hashtable]$AccountDetails
    )
    
    $accountName = $AccountDetails.account_name
    $fullAccountName = "$accountName - GTI"
    
    # Create account payload
    $payload = @{
        "doctype" = "Account"
        "account_name" = $accountName
        "parent_account" = $AccountDetails.parent_account
        "account_type" = $AccountDetails.account_type
        "is_group" = $AccountDetails.is_group
        "company" = $AccountDetails.company
        "account_currency" = "IDR"  # Indonesian Rupiah
    } | ConvertTo-Json
    
    try {
        $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Account" -Method POST -Headers $headers -Body $payload
        Write-Host "Created account '$fullAccountName' successfully." -ForegroundColor Green
        return $true
    } catch {
        Write-Host "Failed to create account '$fullAccountName': $_" -ForegroundColor Red
        return $false
    }
}

# Check and create parties
function Test-PartyExists {
    param(
        [string]$DocType,
        [string]$Name
    )
    
    $encodedName = [System.Web.HttpUtility]::UrlEncode($Name)
    
    try {
        $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/$DocType/$encodedName" -Method GET -Headers $headers
        Write-Host "$DocType '$Name' already exists." -ForegroundColor Green
        return $true
    } catch {
        Write-Host "$DocType '$Name' does not exist." -ForegroundColor Yellow
        return $false
    }
}

function New-Customer {
    param(
        [string]$CustomerName
    )
    
    $payload = @{
        "doctype" = "Customer"
        "customer_name" = $CustomerName
        "customer_type" = "Company"
        "customer_group" = "All Customer Groups"
        "territory" = "All Territories"
    } | ConvertTo-Json
    
    try {
        $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Customer" -Method POST -Headers $headers -Body $payload
        Write-Host "Created customer '$CustomerName' successfully." -ForegroundColor Green
        return $true
    } catch {
        Write-Host "Failed to create customer '$CustomerName': $_" -ForegroundColor Red
        return $false
    }
}

function New-Supplier {
    param(
        [string]$SupplierName
    )
    
    $payload = @{
        "doctype" = "Supplier"
        "supplier_name" = $SupplierName
        "supplier_type" = "Company"
        "supplier_group" = "All Supplier Groups"
    } | ConvertTo-Json
    
    try {
        $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/resource/Supplier" -Method POST -Headers $headers -Body $payload
        Write-Host "Created supplier '$SupplierName' successfully." -ForegroundColor Green
        return $true
    } catch {
        Write-Host "Failed to create supplier '$SupplierName': $_" -ForegroundColor Red
        return $false
    }
}

# Main script execution

# 1. Verify connection
Write-Host "Verifying connection to ERPNext..." -ForegroundColor Cyan
try {
    $response = Invoke-RestMethod -Uri "${erpnextBaseUrl}/api/method/ping" -Method GET -Headers $headers
    Write-Host "Connected to ERPNext successfully!" -ForegroundColor Green
} catch {
    Write-Host "Connection to ERPNext failed: $_" -ForegroundColor Red
    Write-Host "Please check your API key, secret and ERPNext URL."
    exit
}

# 2. Check and create accounts
Write-Host "`nChecking required accounts..." -ForegroundColor Cyan
foreach ($account in $requiredAccounts) {
    $accountName = $account.account_name
    if (-not (Test-AccountExists -AccountName $accountName)) {
        Write-Host "Creating account '$accountName'..." -ForegroundColor Yellow
        New-Account -AccountDetails $account
    }
}

# 3. Check and create parties
Write-Host "`nChecking required parties..." -ForegroundColor Cyan

$customerName = "PT. Perangkat Lunak Nusantara"
if (-not (Test-PartyExists -DocType "Customer" -Name $customerName)) {
    Write-Host "Creating customer '$customerName'..." -ForegroundColor Yellow
    New-Customer -CustomerName $customerName
}

$supplierName = "Toko Roni"
if (-not (Test-PartyExists -DocType "Supplier" -Name $supplierName)) {
    Write-Host "Creating supplier '$supplierName'..." -ForegroundColor Yellow
    New-Supplier -SupplierName $supplierName
}

Write-Host "`nSetup verification complete. Please review any errors above." -ForegroundColor Cyan
