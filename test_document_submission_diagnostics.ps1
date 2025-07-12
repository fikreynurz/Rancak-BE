# Script to test various document submission approaches with ERPNext
# Replace these values with your actual backend URL
$backendUrl = "http://localhost:4801"  # Use your actual Go backend port from .env

# Get ERPNext connection info from the backend
function Get-ERPNextInfo {
    Write-Host "Getting ERPNext connection information..." -ForegroundColor Cyan
    try {
        $response = Invoke-RestMethod -Uri "${backendUrl}/api/health/erpnext" -Method GET
        if ($response.status -eq "success") {
            return @{
                Connected = $true
                BaseURL = $null  # We don't have this in the response
                Message = $response.message
            }
        }
        else {
            return @{
                Connected = $false
                BaseURL = $null
                Message = $response.message
            }
        }
    }
    catch {
        return @{
            Connected = $false
            BaseURL = $null
            Message = "Error connecting to backend: $_"
        }
    }
}

# Create a test document
function Create-TestDocument {
    param (
        [string]$DocType = "Purchase Invoice"
    )
    
    Write-Host "Creating test document of type: $DocType..." -ForegroundColor Cyan
    $encodedDocType = [uri]::EscapeDataString($DocType)
    $url = "${backendUrl}/api/health/erpnext/create?doctype=${encodedDocType}&submit=false"
    
    try {
        $response = Invoke-RestMethod -Uri $url -Method GET
        if ($response.status -eq "success") {
            Write-Host "Document created successfully: $($response.data.docName)" -ForegroundColor Green
            return @{
                Success = $true
                DocType = $DocType
                DocName = $response.data.docName
            }
        }
        else {
            Write-Host "Failed to create document: $($response.message)" -ForegroundColor Red
            return @{
                Success = $false
                Message = $response.message
            }
        }
    }
    catch {
        Write-Host "Error creating document: $_" -ForegroundColor Red
        return @{
            Success = $false
            Message = "Error: $_"
        }
    }
}

# Main script
Write-Host "ERPNext Document Submission Diagnostics" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# Check connection to ERPNext
$erpInfo = Get-ERPNextInfo
if (-not $erpInfo.Connected) {
    Write-Host "Cannot connect to ERPNext: $($erpInfo.Message)" -ForegroundColor Red
    exit
}

Write-Host "ERPNext connection successful: $($erpInfo.Message)" -ForegroundColor Green
Write-Host ""

# Create a test document
$document = Create-TestDocument -DocType "Purchase Invoice"
if (-not $document.Success) {
    Write-Host "Exiting due to document creation failure." -ForegroundColor Red
    exit
}

# Now try to submit the document using our new diagnostic endpoint
Write-Host "Attempting to submit document using the diagnostic endpoint..." -ForegroundColor Cyan
$submitUrl = "${backendUrl}/api/health/erpnext/document/submit?doctype=$($document.DocType)&name=$($document.DocName)"
Write-Host "Sending POST request to: $submitUrl" -ForegroundColor Yellow

try {
    $submitResponse = Invoke-RestMethod -Uri $submitUrl -Method POST
    
    Write-Host "Response status: $($submitResponse.status)" -ForegroundColor Cyan
    Write-Host "Message: $($submitResponse.message)" -ForegroundColor Cyan
    
    if ($submitResponse.status -eq "success") {
        Write-Host "Submission succeeded!" -ForegroundColor Green
        Write-Host "Method used: $($submitResponse.data.method)" -ForegroundColor Green
    }
    else {
        Write-Host "Submission failed!" -ForegroundColor Red
        Write-Host "First attempt details:" -ForegroundColor Yellow
        Write-Host "  URL: $($submitResponse.data.attempt1.url)" -ForegroundColor Yellow
        Write-Host "  Status Code: $($submitResponse.data.attempt1.statusCode)" -ForegroundColor Yellow
        Write-Host "  Response: $($submitResponse.data.attempt1.response)" -ForegroundColor Yellow
        
        if ($submitResponse.data.attempt2) {
            Write-Host "Second attempt details:" -ForegroundColor Yellow
            Write-Host "  URL: $($submitResponse.data.attempt2.url)" -ForegroundColor Yellow
            Write-Host "  Status Code: $($submitResponse.data.attempt2.statusCode)" -ForegroundColor Yellow
            Write-Host "  Response: $($submitResponse.data.attempt2.response)" -ForegroundColor Yellow
        }
    }
}
catch {
    Write-Host "Request failed: $_" -ForegroundColor Red
}

Write-Host "`nDiagnostics completed. Try using the direct document submission endpoint:" -ForegroundColor Green
Write-Host "POST /api/health/erpnext/document/submit?doctype=[doctype]&name=[name]" -ForegroundColor Yellow
