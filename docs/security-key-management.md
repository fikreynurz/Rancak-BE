# Security Key Management for External Storage API

This document describes how to generate, manage, and rotate the security keys used for authentication with the external file storage API.

## Overview

The external file storage API requires a security key for authentication. This key must be included in the request headers for all API calls. Proper management of this key is essential for maintaining the security of the system.

## Generating Security Keys

### For Development Environments

In development environments, our application automatically generates a random security key if one isn't provided through environment variables. If the key generation fails, it falls back to a default key:

```
security-key: security-key
```

However, it's strongly recommended to use a proper generated key even in development. You can generate a random key using various methods:

#### Using OpenSSL

```bash
openssl rand -base64 32
```

#### Using Node.js

```javascript
require('crypto').randomBytes(32).toString('base64');
```

#### Using Python

```python
import secrets
import base64
print(base64.b64encode(secrets.token_bytes(32)).decode())
```

#### Using Go

```go
package main

import (
    "crypto/rand"
    "encoding/base64"
    "fmt"
)

func generateSecurityKey() (string, error) {
    bytes := make([]byte, 32)
    _, err := rand.Read(bytes)
    if err != nil {
        return "", err
    }
    return base64.StdEncoding.EncodeToString(bytes), nil
}

func main() {
    key, err := generateSecurityKey()
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    fmt.Println("Security Key:", key)
}
```

### For Production Environments

For production environments, always use a strong, randomly generated key:

1. Generate a key using one of the methods above
2. Store the key in a secure location (e.g., environment variables, secrets manager)
3. Never hardcode the key in source code
4. Ensure the key is at least 256 bits (32 bytes) in length

## Implementing Security Keys in the Codebase

### Environment Variables

Add the security key to your `.env` file:

```
STORAGE_API_SECURITY_KEY=your_generated_key_here
```

### Current Implementation

The `FileService` generates a secure random key and checks for an environment variable:

```go
// generateSecurityKey creates a cryptographically secure random key
func generateSecurityKey() (string, error) {
    bytes := make([]byte, 32) // 32 bytes = 256 bits
    _, err := rand.Read(bytes)
    if err != nil {
        return "", err
    }
    return base64.StdEncoding.EncodeToString(bytes), nil
}

// NewFileService creates a new file service
func NewFileService(uploadDir, apiURLOpenFile, _ string, transactionService *TransactionService) *FileService {
    // First check for a security key in environment variables (recommended for production)
    securityKey := os.Getenv("EXTERNAL_API_SECURITY_KEY")
    
    // If not found in environment, generate a secure random key
    if securityKey == "" {
        generatedKey, err := generateSecurityKey()
        if err != nil {
            // Fallback to a default key if generation fails - this should only be for development
            securityKey = "security-key"
            fmt.Println("Warning: Using default security key. This is not secure for production!")
        } else {
            securityKey = generatedKey
            fmt.Println("Generated a random security key. For production, set EXTERNAL_API_SECURITY_KEY environment variable.")
        }
    }

    return &FileService{
        uploadDir:          uploadDir,
        apiURLOpenFile:     apiURLOpenFile,
        apiURLUploadFile:   "http://192.168.102.10:3106/api/files",
        securityKey:        securityKey,
        transactionService: transactionService,
    }
}

// In API request methods:
req.Header.Set("security-key", s.securityKey)
```

## Key Rotation Procedures

Periodically rotating security keys is a security best practice. Follow these steps to rotate the key:

1. **Generate a new key** using the methods described above
2. **Update the external storage service** with the new key
   - This may involve working with the service administrator
   - Ensure the service can temporarily accept both old and new keys during transition
3. **Update your environment variables** with the new key
4. **Deploy the changes** to your application
5. **Verify** that file operations continue to work with the new key
6. **Remove the old key** from the external storage service after confirming all systems are using the new key

## Security Considerations

1. **Limit access** to the security key to only those who absolutely need it
2. **Never expose** the key in client-side code or public repositories
3. **Audit usage** of the security key through logging
4. **Monitor for unusual activity** that might indicate a compromised key
5. **Have a response plan** in case the key is compromised

## Troubleshooting

If you encounter authentication issues with the external storage API:

1. **Verify the key** is correctly set in environment variables
2. **Check that the key** is being properly read by the application
3. **Ensure the header name** is exactly `security-key` (case-sensitive)
4. **Confirm with the storage service administrator** that the key is active and valid
5. **Check logs** for any errors related to the authentication process

## Conclusion

Proper security key management is essential for maintaining the security of the external file storage integration. By following these guidelines, you can ensure that your application securely communicates with the external storage service while minimizing the risk of unauthorized access.
