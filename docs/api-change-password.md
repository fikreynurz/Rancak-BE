# API Documentation: Change Password

## Overview
This endpoint allows authenticated users to change their password by providing their current password and desired new password. The request is forwarded to the GTIP authentication system.

## Endpoint Details

### URL
```
PUT /api/users/change-password
```

### Authentication
- **Required**: Yes
- **Type**: Bearer Token
- **Header**: `Authorization: Bearer <access_token>`

### Content Type
- **Request**: `application/json`
- **Response**: `application/json`

## Request

### Headers
| Key           | Value                    | Required |
|---------------|--------------------------|----------|
| Authorization | `Bearer <access_token>`  | Yes      |
| Content-Type  | `application/json`       | Yes      |

### Body Parameters
| Parameter       | Type   | Description                 | Required |
|----------------|--------|-----------------------------|----------|
| currentPassword | String | User's current password    | Yes      |
| newPassword     | String | User's desired new password | Yes      |

### Example Request
```json
{
  "currentPassword": "OldP@ssw0rd123",
  "newPassword": "NewP@ssw0rd456"
}
```

## Response

### Success Response (200 OK)
```json
{
  "code": 200,
  "message": "Password changed successfully",
  "data": {
    "isSuccess": true,
    "message": "Password changed successfully"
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

#### 400 Bad Request - Invalid Input
```json
{
  "code": 400,
  "message": "Invalid input",
  "error": "Both currentPassword and newPassword are required"
}
```

#### 401 Unauthorized - Invalid Current Password
```json
{
  "code": 401,
  "message": "Current password is incorrect",
  "error": "Please provide the correct current password"
}
```

#### 401 Unauthorized - Invalid Token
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

### Integration Flow
1. The client sends a request to `/api/users/change-password` with current and new passwords
2. The backend forwards the request to the GTIP auth system at `/api/v2/auth/change-password`
3. GTIP validates the current password and updates to the new password if valid
4. The response from GTIP is forwarded back to the client

## Usage Examples

### cURL Example
```bash
curl -X PUT "http://localhost:4801/api/users/change-password" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{"currentPassword": "OldP@ssw0rd123", "newPassword": "NewP@ssw0rd456"}'
```

### JavaScript (Fetch API) Example
```javascript
const changePassword = async () => {
  try {
    const response = await fetch('http://localhost:4801/api/users/change-password', {
      method: 'PUT',
      headers: {
        'Authorization': `Bearer ${localStorage.getItem('accessToken')}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({
        currentPassword: 'OldP@ssw0rd123',
        newPassword: 'NewP@ssw0rd456'
      })
    });
    
    const result = await response.json();
    
    if (response.ok) {
      alert('Password changed successfully!');
    } else {
      alert(`Error: ${result.message}`);
    }
  } catch (error) {
    alert('Network error occurred');
    console.error('Error:', error);
  }
};
```

## Security Considerations

1. **Password Transmission**: Always use HTTPS to encrypt passwords in transit
2. **Authentication**: Bearer token required for all requests
3. **Validation**: Current password must be correctly provided before allowing change
4. **Password Requirements**: New passwords must meet GTIP system requirements for strength and complexity

## Troubleshooting

### Common Issues

1. **"Current password is incorrect"**
   - Ensure the current password is entered correctly
   - Check if the password has special characters that need proper JSON escaping

2. **"No token provided"**
   - Include Authorization header with Bearer token
   - Ensure token is not expired

3. **"Internal server error"**
   - Check server logs for detailed error messages
   - Verify GTIP_AUTH_API_URL is accessible

## Related Endpoints
- `GET /api/users/profile` - Get current user profile
- `PUT /api/users/profile` - Update user profile information
- `POST /api/auth/refresh` - Refresh authentication token
