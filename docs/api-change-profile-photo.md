# API Documentation: Change Profile Photo

## Overview
This endpoint allows authenticated users to update their profile picture by uploading an image file. The file is automatically converted to base64 format and forwarded to the GTIP authentication system.

## Endpoint Details

### URL
```
PUT /api/users/profile-picture
```

### Authentication
- **Required**: Yes
- **Type**: Bearer Token
- **Header**: `Authorization: Bearer <access_token>`

### Content Type
- **Request**: `multipart/form-data`
- **Response**: `application/json`

## Request

### Headers
| Key           | Value                    | Required |
|---------------|--------------------------|----------|
| Authorization | `Bearer <access_token>`  | Yes      |
| Content-Type  | `multipart/form-data`    | Yes      |

### Form Data Parameters
| Parameter      | Type | Description                           | Required | Constraints |
|----------------|------|---------------------------------------|----------|-------------|
| profilePicture | File | Image file for profile picture       | Yes      | See below   |

### File Constraints
- **Allowed formats**: JPEG, PNG, GIF
- **Maximum file size**: 5MB
- **Maximum form size**: 10MB
- **MIME type validation**: Server validates actual file content, not just extension

## Response

### Success Response (200 OK)
```json
{
  "code": 200,
  "message": "Profile picture updated successfully",
  "data": {
    "isSuccess": true,
    "message": "Profile picture updated successfully",
    "data": {
      "avatar": "https://example.com/path/to/new/avatar.jpg"
    }
  }
}
```

### Error Responses

#### 400 Bad Request - Missing Token
```json
{
  "code": 400,
  "message": "No token provided",
  "error": "Authorization header is required"
}
```

#### 400 Bad Request - Missing File
```json
{
  "code": 400,
  "message": "Profile picture file is required",
  "error": "Please upload a profile picture file with field name 'profilePicture'"
}
```

#### 400 Bad Request - Invalid File Type
```json
{
  "code": 400,
  "message": "Invalid file type",
  "error": "Only JPEG, PNG, and GIF images are allowed"
}
```

#### 400 Bad Request - File Too Large
```json
{
  "code": 400,
  "message": "File too large",
  "error": "Maximum file size is 5MB"
}
```

#### 401 Unauthorized
```json
{
  "code": 401,
  "message": "Unauthorized",
  "error": "Invalid or expired token"
}
```

#### 500 Internal Server Error
```json
{
  "code": 500,
  "message": "Failed to connect to authentication server",
  "error": "Internal server error details"
}
```

## Implementation Details

### File Processing Flow
1. **Validation**: Server validates file type, size, and format
2. **Conversion**: File is converted to base64 string
3. **GTIP Forward**: Base64 data is sent to GTIP API endpoint `/api/auth/profile-picture`
4. **Response**: GTIP response is forwarded back to client
5. **Sync**: Local database is updated asynchronously

### GTIP Integration
- **Target Endpoint**: `{GTIP_AUTH_API_URL}/api/auth/profile-picture`
- **Method**: PUT
- **Payload**: `{"imageBytes": "base64_encoded_string"}`
- **Headers**: Authorization, Content-Type, User-Agent forwarded

## Usage Examples

### cURL Example
```bash
curl -X PUT "http://192.168.102.122:4801/api/users/profile-picture" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -F "profilePicture=@/path/to/your/image.jpg"
```

### PowerShell Example
```powershell
$headers = @{
    "Authorization" = "Bearer your_access_token_here"
}

$form = @{
    profilePicture = Get-Item -Path "C:\path\to\your\image.jpg"
}

$response = Invoke-RestMethod -Uri "http://192.168.102.122:4801/api/users/profile-picture" `
                             -Method Put `
                             -Form $form `
                             -Headers $headers

Write-Output $response
```

### JavaScript (Fetch API) Example
```javascript
const formData = new FormData();
const fileInput = document.getElementById('profilePictureInput');
formData.append('profilePicture', fileInput.files[0]);

fetch('http://192.168.102.122:4801/api/users/profile-picture', {
  method: 'PUT',
  headers: {
    'Authorization': `Bearer ${accessToken}`
  },
  body: formData
})
.then(response => response.json())
.then(data => {
  console.log('Success:', data);
})
.catch(error => {
  console.error('Error:', error);
});
```

### HTML Form Example
```html
<form id="profilePictureForm" enctype="multipart/form-data">
  <div>
    <label for="profilePicture">Select Profile Picture:</label>
    <input type="file" 
           id="profilePicture" 
           name="profilePicture" 
           accept="image/jpeg,image/png,image/gif" 
           required>
  </div>
  <button type="submit">Update Profile Picture</button>
</form>

<script>
document.getElementById('profilePictureForm').addEventListener('submit', async (e) => {
  e.preventDefault();
  
  const formData = new FormData(e.target);
  
  try {
    const response = await fetch('/api/users/profile-picture', {
      method: 'PUT',
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('accessToken')}`
      },
      body: formData
    });
    
    const result = await response.json();
    
    if (response.ok) {
      alert('Profile picture updated successfully!');
      // Update UI with new avatar
      document.getElementById('userAvatar').src = result.data.data.avatar;
    } else {
      alert(`Error: ${result.message}`);
    }
  } catch (error) {
    alert('Network error occurred');
    console.error('Error:', error);
  }
});
</script>
```

## Testing

### Using the Provided Test Script
A PowerShell test script is included in the project:

```powershell
# Edit test_profile_picture_upload.ps1 with your details
$url = "http://192.168.102.122:4801/api/users/profile-picture"
$token = "your_access_token_here"
$imagePath = "path/to/your/image.jpg"

# Run the test
.\test_profile_picture_upload.ps1
```

### Manual Testing Steps
1. **Start the server**: Ensure your Go server is running on port 4801
2. **Get access token**: Authenticate and obtain a valid Bearer token
3. **Prepare test image**: Have a JPEG, PNG, or GIF image ready (< 5MB)
4. **Send request**: Use any HTTP client to send the multipart form request
5. **Verify response**: Check that the response contains updated avatar URL

## Configuration

### Environment Variables
| Variable           | Description                    | Default                      |
|-------------------|--------------------------------|------------------------------|
| GTIP_AUTH_API_URL | GTIP authentication server URL | http://192.168.102.10:3101   |

### Application Settings
- Maximum file size: 5MB (configurable in code)
- Maximum form size: 10MB (configurable in code)
- Allowed MIME types: image/jpeg, image/png, image/gif

## Security Considerations

1. **File Type Validation**: Server validates actual MIME type, not just file extension
2. **Size Limits**: Enforced to prevent DoS attacks
3. **Authentication**: Bearer token required for all requests
4. **GTIP Integration**: All profile data managed through secure GTIP system

## Troubleshooting

### Common Issues

1. **"Profile picture file is required"**
   - Ensure form field name is exactly `profilePicture`
   - Verify Content-Type is `multipart/form-data`

2. **"Invalid file type"**
   - Check that file is actually JPEG, PNG, or GIF
   - Some files may have incorrect extensions

3. **"File too large"**
   - Compress image or use smaller file
   - Maximum allowed size is 5MB

4. **"No token provided"**
   - Include Authorization header with Bearer token
   - Ensure token is not expired

5. **Network errors**
   - Check server is running
   - Verify GTIP_AUTH_API_URL is accessible

### Debugging
- Enable debug logs by setting `ENVIRONMENT=development`
- Check server logs for detailed error messages
- Verify GTIP server connectivity

## Related Endpoints
- `GET /api/users/profile` - Get current user profile (includes avatar URL)
- `PUT /api/users/profile` - Update user profile information
- `POST /api/auth/refresh` - Refresh authentication token
