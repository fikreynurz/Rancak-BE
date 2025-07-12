# Script to test document submission with run_method=submit
# Replace these values with your actual backend URL
$backendUrl = "http://localhost:4801"  # Use your actual Go backend port from .env

Write-Host "ERPNext Document Submission Test (run_method=submit)" -ForegroundColor Cyan
Write-Host "=================================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "This script will test document submission with run_method=submit parameter."
Write-Host "It will create a Purchase Invoice and attempt to submit it right away."
Write-Host ""

# Use Purchase Invoice as our test document
$docType = "Purchase Invoice"
Write-Host "Using document type: $docType" -ForegroundColor Green

# Build URL with submit=true to test our fix
$encodedDocType = [uri]::EscapeDataString($docType)
$url = "${backendUrl}/api/health/erpnext/create?doctype=${encodedDocType}&submit=true"

Write-Host "Sending request to: $url" -ForegroundColor Cyan

try {
    $response = Invoke-RestMethod -Uri $url -Method GET
    Write-Host "Request completed!" -ForegroundColor Green
    
    # Check if document creation was successful
    if ($response.status -eq "success" -or $response.status -eq "partial") {
        Write-Host "Document created successfully!" -ForegroundColor Green
        Write-Host "Document Type: $($response.data.docType)" -ForegroundColor Green
        Write-Host "Document Name: $($response.data.docName)" -ForegroundColor Green
        
        # Now check if submission was successful
        if ($response.status -eq "success" -and $response.message -match "submitted successfully") {
            Write-Host "SUCCESS: Document submitted successfully!" -ForegroundColor Green
            Write-Host "Message: $($response.message)" -ForegroundColor Green
            
            if ($response.data.submitResult) {
                Write-Host "Submission result:" -ForegroundColor Green
                $response.data.submitResult | ConvertTo-Json -Depth 5 | Write-Host -ForegroundColor Green
            }
        }
        else {
            Write-Host "SUBMISSION FAILED: Document creation worked but submission failed" -ForegroundColor Red
            Write-Host "Status: $($response.status)" -ForegroundColor Red
            Write-Host "Message: $($response.message)" -ForegroundColor Red
            
            # Examine the submission response in detail
            if ($response.data.submitResponse) {
                Write-Host "Submission Response:" -ForegroundColor Red
                Write-Host $response.data.submitResponse -ForegroundColor Red
            }
            
            if ($response.data.submitError) {
                Write-Host "Submission Error:" -ForegroundColor Red
                Write-Host $response.data.submitError -ForegroundColor Red
            }
        }
    } 
    else {
        Write-Host "Document creation failed: $($response.message)" -ForegroundColor Red
        Write-Host "Error details: $($response.data | ConvertTo-Json -Depth 5)" -ForegroundColor Red
    }
} 
catch {
    Write-Host "Request failed: $_" -ForegroundColor Red
    Write-Host "Status code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
    
    try {
        $errorResponse = $_.ErrorDetails.Message | ConvertFrom-Json
        Write-Host "Error message: $($errorResponse.message)" -ForegroundColor Red
        
        if ($errorResponse.data) {
            Write-Host "Error details: $($errorResponse.data | ConvertTo-Json -Depth 5)" -ForegroundColor Red
        }
    } 
    catch {
        Write-Host "Unable to parse error details: $_" -ForegroundColor Red
    }
}
