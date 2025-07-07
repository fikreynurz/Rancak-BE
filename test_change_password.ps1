# Test script for change password API
# Ganti nilai-nilai berikut dengan nilai yang sesuai
$url = "http://localhost:4801/api/users/change-password"
$token = "your_access_token_here" # Ganti dengan token yang valid
$currentPassword = "current_password_here" # Ganti dengan password saat ini
$newPassword = "new_password_here" # Ganti dengan password baru yang diinginkan

# Siapkan headers dan body
$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

$body = @{
    currentPassword = $currentPassword
    newPassword = $newPassword
} | ConvertTo-Json

# Kirim request
try {
    $response = Invoke-RestMethod -Uri $url -Method Put -Headers $headers -Body $body -ContentType "application/json"
    Write-Host "Success! Response:" -ForegroundColor Green
    $response | ConvertTo-Json -Depth 5
} catch {
    Write-Host "Error: $_" -ForegroundColor Red
    Write-Host "Status Code: $($_.Exception.Response.StatusCode.value__)" -ForegroundColor Red
    
    # Try to get more information about the error
    try {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $reader.BaseStream.Position = 0
        $reader.DiscardBufferedData()
        $errorResponse = $reader.ReadToEnd()
        Write-Host "Error Details:" -ForegroundColor Red
        Write-Host $errorResponse
    } catch {
        Write-Host "Could not read error details: $_" -ForegroundColor Red
    }
}
