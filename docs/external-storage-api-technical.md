# External File Storage API Integration

This document provides technical details on how file uploads have been modified to use an external file storage API instead of storing files locally.

## API Integration Specifics

### External Storage API Endpoint

- **URL**: `http://192.168.102.10:3106/api/files`
- **Method**: `POST`
- **Headers**:
  - `security-key: security-key`
  - `Content-Type: application/json`

### Request Format

```json
{
  "bytes": "<base64-encoded>",
  "appCode": "RANC",
  "folder": "rancak/dev",
  "fileType": "zip|png|etc..",
  "creatorPk": "<userPk>"
}
```

### Response Format

```json
{
  "isSuccess": true,
  "data": {
    "imageUrl": "https://storage-url.com/path/to/file"
  }
}
```

## Implementation Changes

### Core Changes

1. Files are no longer stored locally on the server
2. All uploaded files are converted to base64 and sent to the external API
3. Only the URL returned from the external storage API is saved in the database

### Backend Endpoints

No changes were made to the existing endpoints. The implementation maintains the same API interface:

- `POST /api/transactions/:id/files` - Upload a file for a transaction
- `GET /api/transactions/:id/files` - List files for a transaction
- `GET /api/transactions/files/:id` - Get file metadata
- `GET /api/transactions/files/:id/download` - Download a file
- `DELETE /api/transactions/files/:id` - Delete a file
- `POST /api/transactions/files/:id/process` - Process a file

### File Service Changes

The `FileService` now handles:

- Converting file content to base64
- Sending the encoded content to the external storage API
- Storing only the URL reference in the database
- Handling both external URLs and legacy local files

### Handler Changes

- `UploadDocumentFile`: Now uploads to external storage
- `DownloadDocumentFile`: Redirects to external URL for external files, serves local files for legacy files
- `DeleteDocumentFile`: Handles both external and local files
- `ProcessDocument`: Supports both external and local file paths

## Migration Strategy

For existing files already stored locally, no migration is necessary. The system will continue to serve them from the local filesystem.

New files will automatically be uploaded to the external storage API, and only the URL references will be stored in the database.

## Technical Notes

- The `FilePath` field in the `DocumentFile` model now stores URLs instead of local file paths
- The system detects if a file is external or local by checking if the path starts with "http://" or "https://"
- For external files, the `DeleteFile` method in the `FileService` will not attempt to delete the file from the external storage (as this functionality is not currently provided by the API)

## Backward Compatibility

The implementation maintains backward compatibility with existing files:

- Legacy files continue to be served from the local filesystem
- New files are served via URL redirection to the external storage
- All operations (download, process, delete) work with both storage methods

## Error Handling

Error handling has been enhanced to handle:

- Connection issues with the external storage API
- Invalid responses from the external API
- Base64 encoding/decoding issues

Each error is properly logged and appropriate HTTP responses are returned to the client.

## Security Considerations

- Authentication with the external storage API uses a security key
- All access to files still requires proper authentication and authorization
- No changes to the permission model were needed

## Testing

Testing should include:

1. Uploading various file types and sizes
2. Verifying files can be downloaded properly
3. Ensuring file deletion works correctly
4. Testing file processing for both external and legacy local files

## Known Limitations

- The external API does not provide a way to delete files once uploaded
- File processing for certain file types may be limited when stored externally
- No direct access to file content without going through the external API

## Future Improvements

1. Implement a background job to migrate legacy files to the external storage
2. Add file metadata caching to reduce external API calls
3. Implement better error recovery for failed uploads
