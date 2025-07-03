// filepath: d:\1Fikri\1Kampus\1PKL\Project\project1-erpnext\docs\auth-example.md
# Authentication Middleware Usage Examples

## 1. Protecting an Endpoint

```go
// In your route setup
protected := router.Group("/api")
protected.Use(authMiddleware.GtipProtectedHandler) // Apply authentication middleware

// All routes defined here require authentication
protected.GET("/profile", userHandler.GetProfile)
```

## 2. Role-Based Access Control

```go
// Client-only routes
clientRoutes := router.Group("/api/client")
clientRoutes.Use(authMiddleware.GtipProtectedHandler) // First check authentication
clientRoutes.Use(authMiddleware.GtipRolesGuard(middleware.RoleClient)) // Then check roles

// Recorder-only routes
recorderRoutes := router.Group("/api/recorder")
recorderRoutes.Use(authMiddleware.GtipProtectedHandler)
recorderRoutes.Use(authMiddleware.GtipRolesGuard(middleware.RoleRecorder))
```

## 3. Accessing User Information in Handlers

```go
func (h *Handler) SomeHandlerFunction(c *gin.Context) {
    // Get user ID
    userID := c.GetUint(models.GtipUserPkKey)
    
    // Get user email
    userEmail := c.GetString(models.GtipUserEmailKey)
    
    // Get user roles - using camelCase as per supervisor's instruction
    userRoles := c.GetStringSlice(models.GtipUserRoleKey) // Key value is "gtipUserRole"
    
    // Use the user information
    if containsRole(userRoles, middleware.RoleAdmin) {
        // Admin-specific logic
    } else {
        // Regular user logic
    }
}

// Helper function to check if a specific role exists in user roles
func containsRole(roles []string, targetRole string) bool {
    for _, role := range roles {
        if role == targetRole {
            return true
        }
    }
    return false
}
```

## 4. Logging User Access with Roles

```go
func LogUserAccess(c *gin.Context, action string) {
    userID := c.GetUint(models.GtipUserPkKey)
    userEmail := c.GetString(models.GtipUserEmailKey)
    userRoles := c.GetStringSlice(models.GtipUserRoleKey)
    
    log.Printf("User Access: ID=%d, Email=%s, Roles=%v, Action=%s", 
        userID, userEmail, userRoles, action)
}
