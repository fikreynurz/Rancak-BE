Write-Host "Stopping any running instances of the app..."
Get-Process finance-manager -ErrorAction SilentlyContinue | Stop-Process -Force

Write-Host "Building the app with changes..."
go build -o finance-manager.exe cmd/app/main.go

if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed! Please fix the errors and try again."
    exit 1
}

Write-Host "Starting the app with consolidated names functionality..."
Start-Process -FilePath ".\finance-manager.exe" -WindowStyle Normal

Write-Host "App started successfully! Testing transaction endpoints..."

# Wait a moment for the server to start
Start-Sleep -Seconds 2

# Test the endpoints with curl
Write-Host "Testing GET /api/transactions (should include names now)"
curl http://localhost:8080/api/transactions -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting GET /api/transactions/:id (should include names now)"
curl http://localhost:8080/api/transactions/1 -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting GET /api/transactions/record/assignments (should include names now)"
curl http://localhost:8080/api/transactions/record/assignments -H "Authorization: Bearer yourtoken"

Write-Host "`nDone! The app is running with consolidated name functionality."
