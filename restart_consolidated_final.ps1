Write-Host "Stopping any running instances of the app..."
Get-Process finance-manager -ErrorAction SilentlyContinue | Stop-Process -Force

Write-Host "Building the app with consolidated changes..."
go build -o finance-manager.exe ./cmd/app

if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed! Please fix the errors and try again."
    exit 1
}

Write-Host "Starting the app with consolidated name functionality and filters..."
Start-Process -FilePath ".\finance-manager.exe" -WindowStyle Normal

Write-Host "App started successfully! Testing endpoints..."

# Wait a moment for the server to start
Start-Sleep -Seconds 3

# Test the endpoints with curl
Write-Host "`nTesting GET /api/transactions with status filter"
curl "http://localhost:8080/api/transactions?status=pending" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting GET /api/transactions with date range filter"
curl "http://localhost:8080/api/transactions?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting GET /api/transactions/record/assignments with status filter"
curl "http://localhost:8080/api/transactions/record/assignments?status=pending" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting GET /api/transactions/review/assignments with date range"
curl "http://localhost:8080/api/transactions/review/assignments?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

Write-Host "`nDone! The app is running with consolidated functionality and filtering."
