# Test script untuk upload profile picture
# File: test_profile_picture_upload.ps1

# URL endpoint
$url = "http://localhost:4801/api/users/profile-picture"

# Token (ganti dengan token yang valid)
$token = "YOUR_ACCESS_TOKEN_HERE"

# Path ke file gambar (ganti dengan path yang sesuai)
$imagePath = "path/to/your/image.jpg"

# Buat form data
$form = @{
    profilePicture = Get-Item -Path $imagePath
}

# Headers
$headers = @{
    "Authorization" = "Bearer $token"
}

try {
    Write-Host "Uploading profile picture..." -ForegroundColor Yellow
    Write-Host "File: $imagePath" -ForegroundColor Cyan
    
    # Kirim request
    $response = Invoke-RestMethod -Uri $url -Method Put -Form $form -Headers $headers
    
    Write-Host "Success!" -ForegroundColor Green
    Write-Host "Response:" -ForegroundColor Green
    $response | ConvertTo-Json -Depth 3
}
catch {
    Write-Host "Error occurred:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response Body:" -ForegroundColor Yellow
        Write-Host $responseBody -ForegroundColor Yellow
    }
}
