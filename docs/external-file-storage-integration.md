# External File Storage Integration

## Overview

This document describes the integration of the Financial Record Manager backend with an external file storage service. Instead of storing uploaded files locally in the backend server, files are now uploaded to an external storage service, and only the URL references are stored in the database.

## Features

- Upload files to an external storage service
- Store only the URL references in the local database
- Backward compatibility with previously uploaded local files
- Support for download, processing, and deletion of files

## Technical Implementation

### API Integration

The backend communicates with the external file storage service via a REST API:

- **Base URL**: `http://192.168.102.10:3106/api/files`
- **Authentication**: Uses security key in header
- **Request Format**: JSON with base64-encoded file content

### Request Details

#### File Upload Request

- **Method**: `POST`
- **URL**: `http://192.168.102.10:3106/api/files`
- **Headers**:
  ```
  security-key: security-key
  Content-Type: application/json
  ```

> **Note about security-key**: The security key should be obtained from the external storage service administrator. For development environments, it may be a fixed value like "security-key". For production, it should be a properly generated secure token stored in environment variables.

- **Request Body**:
  ```json
  {
    "bytes": "<base64-encoded-file-content>",
    "appCode": "RANC",
    "folder": "rancak/dev",
    "fileType": "<file-extension>",
    "creatorPk": "<gtip-user-id>"
  }
  ```

#### File Upload Response

- **Response Body**:
  ```json
  {
    "isSuccess": true,
    "data": {
      "imageUrl": "<file-url>"
    }
  }
  ```

### Flow Diagram

```
┌──────────┐          ┌──────────┐          ┌──────────┐
│  Client  │          │  Backend │          │ External │
│          │          │          │          │ Storage  │
└────┬─────┘          └────┬─────┘          └────┬─────┘
     │                     │                     │
     │ Upload File         │                     │
     │ ──────────>         │                     │
     │                     │ Convert to base64   │
     │                     │ ─────────────────   │
     │                     │                     │
     │                     │ Send to External    │
     │                     │ ──────────────────> │
     │                     │                     │
     │                     │     Return URL      │
     │                     │ <────────────────── │
     │                     │                     │
     │                     │ Store URL in DB     │
     │                     │ ────────────────    │
     │                     │                     │
     │ Return Success      │                     │
     │ <──────────         │                     │
     │                     │                     │
```

## Code Implementation

### File Service

The `FileService` has been updated to:

1. Accept uploaded files
2. Convert file content to base64
3. Send the base64-encoded content to the external storage API
4. Store the returned URL in the database

### Changes in File Handling

#### Upload

- File content is now encoded as base64 and sent to the external API
- The returned URL is stored in the `FilePath` field in the database instead of a local file path

#### Download

- For files stored externally, users are redirected to the external URL
- For legacy files (stored locally), the file is still served from the local filesystem

#### Processing

- File processing now supports both local and external files
- External files are identified by URLs starting with "http://" or "https://"

#### Deletion

- When deleting files stored externally, only the database record is removed
- Local files (legacy) are still deleted from the filesystem

## Usage Examples

### Uploading a Document File

```http
POST /api/transactions/123/files HTTP/1.1
Host: your-backend-api.com
Authorization: Bearer <auth-token>
Content-Type: multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW

------WebKitFormBoundary7MA4YWxkTrZu0gW
Content-Disposition: form-data; name="file"; filename="invoice.pdf"
Content-Type: application/pdf

(binary file content)
------WebKitFormBoundary7MA4YWxkTrZu0gW--
```

### Downloading a Document File

```http
GET /api/transactions/files/456/download HTTP/1.1
Host: your-backend-api.com
Authorization: Bearer <auth-token>
```

## Error Handling

The system handles various error scenarios:

- Invalid file types
- File size limitations
- External storage API failures
- Permission issues
- Non-existent files

## Security Considerations

- All file access is protected by authentication and authorization checks
- Only authorized users can access, modify, or delete files
- Transaction owners, assigned recorders/reviewers, and admins have appropriate permissions
- Security key is used for external storage API authentication

### Security Key Generation and Management

The security key used for authentication with the external storage API should be managed securely:

1. **Development Environment**:
   - For development purposes, a simple fixed key like "security-key" may be used
   - This should never be used in production environments

2. **Production Environment**:
   - Generate a strong security key using a secure random generator
   - Example using OpenSSL: `openssl rand -base64 32`
   - Store the key in environment variables, not in code
   - Add the key to the `.env` file as `STORAGE_API_SECURITY_KEY`
   - Update the code to use `os.Getenv("STORAGE_API_SECURITY_KEY")` instead of hardcoded values

3. **Key Rotation**:
   - Establish a schedule for rotating the security key (e.g., quarterly)
   - Ensure both systems (backend and storage API) update the key simultaneously
   - Keep a record of previous keys during transition periods

4. **Monitoring**:
   - Implement logging for all authentication attempts with the storage API
   - Set up alerts for unusual activities or authentication failures

## Backwards Compatibility

The system maintains backwards compatibility with existing files:

- Previously uploaded local files continue to be served from the local filesystem
- File paths are checked to determine if they are URLs or local paths
- All operations (download, process, delete) work with both storage methods

## Future Improvements

Potential improvements for the file storage integration:

1. Implement file caching to improve performance
2. Add file compression before upload to reduce storage and bandwidth
3. Implement file chunking for large file uploads
4. Add client-side encryption for sensitive documents
5. Implement file versioning

## Troubleshooting

Common issues and their solutions:

1. **File upload fails**: Check network connectivity to the external storage API
2. **Unable to access uploaded files**: Verify the URL format and external service availability
3. **Permission errors**: Ensure the user has the correct permissions for the transaction

For any further issues, please contact the system administrator.
