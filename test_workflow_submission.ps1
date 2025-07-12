# Script to test document submission with the workflow method
# Replace these values with your actual backend URL
$backendUrl = "http://localhost:4801"  # Use your actual Go backend port from .env

Write-Host "ERPNext Document Submission Test (workflow.submit)" -ForegroundColor Cyan
Write-Host "=================================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "This script will test document submission with the frappe.model.workflow.submit method."
Write-Host "It will create a Purchase Invoice and attempt to submit it right away."
Write-Host ""

# Use Purchase Invoice as our test document
$docType = "Purchase Invoice"
Write-Host "Using document type: $docType" -ForegroundColor Green

# First create a document
$encodedDocType = [uri]::EscapeDataString($docType)
$createUrl = "${backendUrl}/api/health/erpnext/create?doctype=${encodedDocType}&submit=false"

Write-Host "Creating document at: $createUrl" -ForegroundColor Cyan

try {
    $createResponse = Invoke-RestMethod -Uri $createUrl -Method GET
    Write-Host "Document creation completed!" -ForegroundColor Green
    
    # Check if document creation was successful
    if ($createResponse.status -eq "success") {
        Write-Host "Document created successfully!" -ForegroundColor Green
        Write-Host "Document Type: $($createResponse.data.docType)" -ForegroundColor Green
        Write-Host "Document Name: $($createResponse.data.docName)" -ForegroundColor Green
        
        # Now try to submit using the transactionService
        $docName = $createResponse.data.docName
        Write-Host "Attempting to submit document directly via transaction service..." -ForegroundColor Cyan
        
        # Build a test endpoint that will use our service method
        $submitUrl = "${backendUrl}/api/health/erpnext/document/workflow-submit?doctype=${encodedDocType}&name=${docName}"
        Write-Host "Sending request to: $submitUrl" -ForegroundColor Yellow
        
        try {
            $submitResponse = Invoke-RestMethod -Uri $submitUrl -Method POST
            Write-Host "Submission request completed!" -ForegroundColor Green
            
            if ($submitResponse.status -eq "success") {
                Write-Host "SUCCESS: Document submitted successfully!" -ForegroundColor Green
                Write-Host "Message: $($submitResponse.message)" -ForegroundColor Green
                if ($submitResponse.data) {
                    Write-Host "Response data:" -ForegroundColor Green
                    $submitResponse.data | ConvertTo-Json -Depth 3 | Write-Host -ForegroundColor Green
                }
            } else {
                Write-Host "SUBMISSION FAILED!" -ForegroundColor Red
                Write-Host "Status: $($submitResponse.status)" -ForegroundColor Red
                Write-Host "Message: $($submitResponse.message)" -ForegroundColor Red
                if ($submitResponse.data) {
                    Write-Host "Error details:" -ForegroundColor Red
                    $submitResponse.data | ConvertTo-Json -Depth 3 | Write-Host -ForegroundColor Red
                }
            }
        }
        catch {
            Write-Host "Submission request failed: $_" -ForegroundColor Red
            Write-Host "Status code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
            
            try {
                $errorResponse = $_.ErrorDetails.Message | ConvertFrom-Json
                Write-Host "Error message: $($errorResponse.message)" -ForegroundColor Red
                if ($errorResponse.data) {
                    Write-Host "Error details: $($errorResponse.data | ConvertTo-Json -Depth 3)" -ForegroundColor Red
                }
            } 
            catch {
                Write-Host "Unable to parse error details: $_" -ForegroundColor Red
            }
        }
    } 
    else {
        Write-Host "Document creation failed: $($createResponse.message)" -ForegroundColor Red
        if ($createResponse.data) {
            Write-Host "Error details: $($createResponse.data | ConvertTo-Json -Depth 3)" -ForegroundColor Red
        }
    }
} 
catch {
    Write-Host "Request failed: $_" -ForegroundColor Red
    Write-Host "Status code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
    
    try {
        $errorResponse = $_.ErrorDetails.Message | ConvertFrom-Json
        Write-Host "Error message: $($errorResponse.message)" -ForegroundColor Red
        if ($errorResponse.data) {
            Write-Host "Error details: $($errorResponse.data | ConvertTo-Json -Depth 3)" -ForegroundColor Red
        }
    } 
    catch {
        Write-Host "Unable to parse error details: $_" -ForegroundColor Red
    }
}
