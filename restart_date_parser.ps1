# Stop any running process
Get-Process -Name "finance-manager" -ErrorAction SilentlyContinue | Stop-Process -Force

# Wait a moment to ensure ports are freed
Start-Sleep -Seconds 2

# Build the Go application
go build -o finance-manager.exe cmd/app/main.go

# Check if build was successful
if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed. Please check the error messages above."
    exit $LASTEXITCODE
}

Write-Host "Build successful! Starting application..."

# Start the application
Start-Process -FilePath "./finance-manager.exe"

Write-Host "Application is now running!"
