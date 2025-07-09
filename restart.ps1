# Restart the finance-manager application
Write-Host "Stopping existing process..." -ForegroundColor Cyan
$process = Get-Process finance-manager -ErrorAction SilentlyContinue
if ($process) {
    $process | Stop-Process -Force
    Write-Host "Process stopped" -ForegroundColor Green
} else {
    Write-Host "No running process found" -ForegroundColor Yellow
}

# Wait a moment
Start-Sleep -Seconds 2

# Start the application again
Write-Host "Starting finance-manager..." -ForegroundColor Cyan
Start-Process .\finance-manager.exe
Write-Host "Application started" -ForegroundColor Green
Write-Host "Please wait for a few seconds while the database migrations are applied..." -ForegroundColor Cyan
