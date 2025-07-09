Write-Host "Restarting with transaction filters..." -ForegroundColor Cyan

# Kill any existing processes
$processName = "finance-manager"
Get-Process | Where-Object { $_.ProcessName -eq $processName } | ForEach-Object { 
    Write-Host "Killing process $($_.Id)" -ForegroundColor Yellow
    Stop-Process -Id $_.Id -Force 
}

# Build and run
go build -o finance-manager.exe cmd/app/main.go
if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed!" -ForegroundColor Red
    exit 1
}

Write-Host "Starting application..." -ForegroundColor Green
Start-Process -FilePath "./finance-manager.exe"

# Wait for the app to start
Write-Host "Waiting for application to start..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

Write-Host "Application is ready!" -ForegroundColor Green
