# Script to test document creation in ERPNext

# Replace these values with your actual backend URL
$backendUrl = "http://localhost:4801"  # Use your actual Go backend port from .env

# Available document types to test
$docTypes = @(
    "Purchase Invoice",
    "Sales Invoice"
)

Write-Host "ERPNext Document Creation Test" -ForegroundColor Cyan
Write-Host "===========================" -ForegroundColor Cyan
Write-Host ""
Write-Host "This script will test document creation in ERPNext through your backend API."
Write-Host ""

# Let user select document type
Write-Host "Available document types:" -ForegroundColor Yellow
for ($i=0; $i -lt $docTypes.Length; $i++) {
    Write-Host "$($i+1). $($docTypes[$i])"
}

$selection = Read-Host "Select document type (1-$($docTypes.Length), default=1)"
if ([string]::IsNullOrEmpty($selection)) {
    $selection = 1
}

try {
    $index = [int]$selection - 1
    if ($index -lt 0 -or $index -ge $docTypes.Length) {
        $index = 0
    }
} catch {
    $index = 0
}

$docType = $docTypes[$index]
Write-Host "Selected document type: $docType" -ForegroundColor Green

# Ask if document should be submitted
$submitInput = Read-Host "Submit document after creation? (y/n, default=n)"
$submit = $submitInput -eq "y" -or $submitInput -eq "Y"

# Build URL
$encodedDocType = [System.Web.HttpUtility]::UrlEncode($docType)
$url = "${backendUrl}/api/health/erpnext/create?doctype=${encodedDocType}&submit=$($submit.ToString().ToLower())"

Write-Host "Sending request to: $url" -ForegroundColor Cyan

try {
    $response = Invoke-RestMethod -Uri $url -Method GET
    Write-Host "Request successful!" -ForegroundColor Green
    Write-Host "Response:" -ForegroundColor Green
    $response | ConvertTo-Json -Depth 10
    
    if ($response.status -eq "success") {
        Write-Host "Document created successfully!" -ForegroundColor Green
        Write-Host "Document Type: $($response.data.docType)" -ForegroundColor Green
        Write-Host "Document Name: $($response.data.docName)" -ForegroundColor Green
        
        if ($submit) {
            if ($response.data.submission.status -eq "success") {
                Write-Host "Document submitted successfully!" -ForegroundColor Green
            } else {
                Write-Host "Document submission failed: $($response.data.submission.error)" -ForegroundColor Red
            }
        }
    } else {
        Write-Host "Error: $($response.message)" -ForegroundColor Red
        Write-Host "Error details: $($response.data | ConvertTo-Json -Depth 5)" -ForegroundColor Red
    }
} catch {
    Write-Host "Request failed: $_" -ForegroundColor Red
    Write-Host "Status code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
    
    try {
        $errorResponse = $_.ErrorDetails.Message | ConvertFrom-Json
        Write-Host "Error message: $($errorResponse.message)" -ForegroundColor Red
        if ($errorResponse.data) {
            Write-Host "Error details: $($errorResponse.data | ConvertTo-Json -Depth 5)" -ForegroundColor Red
        }
    } catch {
        Write-Host "Unable to parse error details: $_" -ForegroundColor Red
    }
}
