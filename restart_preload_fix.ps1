# Restart script for testing GORM preload fix
Write-Host "Building and restarting the application with GORM preload fix..." -ForegroundColor Green

# Navigate to the project directory
Set-Location -Path $PSScriptRoot

# Build the application
go build -o finance-manager.exe cmd/app/main.go
if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed with error code $LASTEXITCODE" -ForegroundColor Red
    exit $LASTEXITCODE
}

# Stop any existing process
$processName = "finance-manager"
Get-Process | Where-Object { $_.ProcessName -eq $processName } | Stop-Process -Force -ErrorAction SilentlyContinue

# Start the application
Start-Process -FilePath ".\finance-manager.exe" -NoNewWindow

Write-Host "Application restarted successfully!" -ForegroundColor Green
Write-Host "Use the following endpoint to test recorder assignments:" -ForegroundColor Cyan
Write-Host "GET http://localhost:8080/api/transactions/record/assignments" -ForegroundColor Yellow
Write-Host "Use the following endpoint to test reviewer assignments:" -ForegroundColor Cyan
Write-Host "GET http://localhost:8080/api/transactions/review/assignments" -ForegroundColor Yellow
Write-Host "Use the following endpoint to test all transactions:" -ForegroundColor Cyan
Write-Host "GET http://localhost:8080/api/transactions/admin/all" -ForegroundColor Yellow
