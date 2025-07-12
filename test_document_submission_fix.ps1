# test_document_submission_fix.ps1
param(
    [string]$BackendUrl = "http://localhost:4801",
    [string]$DocType = "Purchase Invoice"
)

$Time = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
Write-Host "[$Time] Starting ERPNext document submission test..." -ForegroundColor Cyan
Write-Host "[$Time] Backend URL: $BackendUrl" -ForegroundColor Cyan
Write-Host "[$Time] Document type: $DocType" -ForegroundColor Cyan
Write-Host "========================================"

$EncodedDocType = [uri]::EscapeDataString($DocType)
$Url = "$BackendUrl/api/health/erpnext/create?doctype=$EncodedDocType&submit=true"

try {
    $Response = Invoke-RestMethod -Uri $Url -Method GET

    $Time = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    Write-Host "[$Time] Request completed!" -ForegroundColor Green
    Write-Host "[$Time] Status: $($Response.status)" -ForegroundColor Green
    Write-Host "[$Time] Message: $($Response.message)" -ForegroundColor Green

    if ($Response.status -eq "success" -or $Response.status -eq "partial") {
        Write-Host "[$Time] Document Type: $($Response.data.docType)" -ForegroundColor Green
        Write-Host "[$Time] Document Name: $($Response.data.docName)" -ForegroundColor Green

        if ($Response.message -match "submitted successfully") {
            Write-Host "[$Time] ✅ Submission success!" -ForegroundColor Green
        }
        else {
            Write-Host "[$Time] ⚠️ Submission failed after creation" -ForegroundColor Yellow
            if ($Response.data.submitResponse) {
                Write-Host "Submit Response: $($Response.data.submitResponse | ConvertTo-Json -Depth 5)" -ForegroundColor Yellow
            }
            if ($Response.data.submitError) {
                Write-Host "Submit Error: $($Response.data.submitError)" -ForegroundColor Yellow
            }
        }
    }
    else {
        Write-Host "[$Time] ❌ Document creation failed" -ForegroundColor Red
        Write-Host "Details: $($Response.data | ConvertTo-Json -Depth 5)" -ForegroundColor Red
    }
}
catch {
    $Time = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    Write-Host "[$Time] ❌ Request failed: $_" -ForegroundColor Red
    if ($_.ErrorDetails.Message) {
        try {
            $ErrJson = $_.ErrorDetails.Message | ConvertFrom-Json
            Write-Host "[$Time] Error: $($ErrJson.message)" -ForegroundColor Red
            if ($ErrJson.data) {
                Write-Host "Details: $($ErrJson.data | ConvertTo-Json -Depth 5)" -ForegroundColor Red
            }
        } catch {
            Write-Host "[$Time] Failed to parse error JSON" -ForegroundColor Red
        }
    }
}

$Time = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
Write-Host "[$Time] Test finished." -ForegroundColor Cyan
Write-Host "========================================"
