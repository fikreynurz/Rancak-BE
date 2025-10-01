# ERPNext Error Handling Documentation

## Overview
This document describes the enhanced error handling mechanisms implemented for ERPNext API integration to handle database errors, infrastructure issues, and provide better user experience.

## Enhanced Error Handling Features

### 1. User-Friendly Error Messages
The system now provides more descriptive error messages based on the type of ERPNext error:

- **Database Schema Errors**: Specific handling for missing columns (e.g., "Unknown column 'p.fieldname'")
- **Database Connection Errors**: General database/MySQL/SQL related issues
- **Validation Errors**: ERPNext validation failures
- **Permission Errors**: Authorization/access issues
- **Duplicate Entry Errors**: Record already exists
- **Link Validation Errors**: Referenced documents not found
- **Mandatory Field Errors**: Required fields missing

### 2. Retry Mechanism
New methods with automatic retry functionality:

```go
// Retry document submission with configurable max retries
err := erpNextService.SubmitDocumentWithRetry("Purchase Invoice", "PI-001", 3)

// Retry workflow submission with automatic backoff
err := erpNextService.SubmitDocumentUsingWorkflowWithRetry("Sales Invoice", "SI-001", 3)
```

### 3. ERPNext Health Check
Monitor ERPNext system health:

```go
// Check if ERPNext is responding properly
err := erpNextService.CheckERPNextHealth()
if err != nil {
    log.Printf("ERPNext system is not healthy: %v", err)
}
```

## Common Error Scenarios and Solutions

### 1. Database Schema Error
**Error**: `Unknown column 'p.fieldname' in 'where clause'`
**Cause**: ERPNext database schema mismatch or missing migration
**Solution**: 
- Contact ERPNext administrator to fix database schema
- Consider upgrading ERPNext to latest version
- Check ERPNext migrations and apply missing ones

### 2. Database Connection Issues
**Error**: `database connection failed` or `mysql timeout`
**Cause**: Database server overload, network issues, or ERPNext infrastructure problems
**Solution**:
- Check ERPNext server status
- Verify database connectivity
- Monitor server resources (CPU, memory, disk)
- Use retry mechanism for temporary issues

### 3. Validation Errors
**Error**: `ValidationError: Field X is mandatory`
**Cause**: Missing required fields in document submission
**Solution**:
- Review document structure and ensure all mandatory fields are provided
- Check ERPNext customizations for additional required fields

### 4. Permission Errors
**Error**: `PermissionError: No permission to submit`
**Cause**: User lacks necessary permissions in ERPNext
**Solution**:
- Verify user role permissions in ERPNext
- Check document permission rules
- Ensure API user has correct access rights

## Code Examples

### Basic Usage with Error Handling
```go
// Standard submission
err := erpNextService.SubmitDocument("Purchase Invoice", "PI-001")
if err != nil {
    // Error message will be user-friendly and descriptive
    log.Printf("Submission failed: %v", err)
    
    // Check if it's a database schema issue
    if strings.Contains(err.Error(), "database schema error") {
        // Handle infrastructure issue
        // Maybe notify admin or switch to alternative approach
    }
}
```

### Using Retry Mechanism
```go
// Automatic retry with exponential backoff
err := erpNextService.SubmitDocumentWithRetry("Purchase Invoice", "PI-001", 3)
if err != nil {
    // This error persisted after 3 retry attempts
    log.Printf("Document submission failed after retries: %v", err)
}
```

### Health Check Before Operations
```go
// Check ERPNext health before performing operations
if err := erpNextService.CheckERPNextHealth(); err != nil {
    log.Printf("ERPNext system is not healthy, postponing operations: %v", err)
    return err
}

// Proceed with operations
err := erpNextService.SubmitDocument("Sales Invoice", "SI-001")
```

## Monitoring and Logging

The enhanced error handling includes comprehensive logging:

- **Success Operations**: ✅ Clear success messages with document details
- **Error Operations**: ❌ Detailed error logs with context and original error messages
- **Retry Attempts**: 🔄 Retry attempt logs with backoff timing
- **Health Checks**: 🏥 System health status monitoring

## Best Practices

1. **Use Retry Methods**: For critical operations, use retry-enabled methods to handle temporary issues
2. **Health Checks**: Implement periodic health checks to monitor ERPNext availability
3. **Error Categorization**: Handle different error types appropriately (don't retry validation errors)
4. **User Communication**: Provide meaningful error messages to end users based on error type
5. **Infrastructure Monitoring**: Monitor ERPNext logs and database performance for proactive issue resolution

## Configuration

The retry mechanism uses exponential backoff:
- Initial retry: 2 seconds
- Second retry: 4 seconds  
- Third retry: 6 seconds
- etc.

Database schema errors and validation errors are not retried as they require manual intervention.

## Troubleshooting

### Common Issues:

1. **"Unknown column 'p.fieldname'"**
   - This is an ERPNext database schema issue
   - Contact ERPNext administrator
   - May require ERPNext upgrade or manual database migration

2. **Frequent timeout errors**
   - Check ERPNext server performance
   - Consider increasing timeout values
   - Monitor database connection pool

3. **Permission errors**
   - Verify API user permissions in ERPNext
   - Check role-based access controls
   - Review document permission rules

For additional support, check ERPNext logs and database performance metrics.