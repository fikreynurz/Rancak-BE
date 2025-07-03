# Authentication Key Update

## Context Key Changes

As per our supervisor's instructions, we've updated the context key for user roles from `gtip_user_role` to `gtipUserRole` for consistency.

### Implementation Changes

1. Updated `models/response.go`:
   - Changed context key constant from snake_case to camelCase: 
   ```go
   const GtipUserRoleKey = "gtipUserRole" // Previously "gtip_user_role"
   ```

2. Updated all references across the codebase:
   - auth.go: Updated the middleware to use the new key when setting user roles in context
   - logger.go: Updated the APIAccessLogger to retrieve user roles using the new key
   - All handler files: Updated to use the consistent key for role extraction

### Best Practices for Context Key Access

When accessing user information from context in handlers, use the following pattern:

```go
// Get user ID
userID := c.GetUint(models.GtipUserPkKey)

// Get user email
userEmail := c.GetString(models.GtipUserEmailKey)

// Get user roles - using camelCase as per supervisor's instruction
userRoles := c.GetStringSlice(models.GtipUserRoleKey) // "gtipUserRole"
```

This ensures consistency across the entire application when accessing authentication context data.

## Why This Matters

Using consistent naming conventions for context keys:
1. Makes the codebase more maintainable
2. Reduces bugs related to incorrect key name references
3. Follows the GTIP authentication system's conventions
4. Improves readability and alignment with Go conventions
