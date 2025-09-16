# Create UOM (Unit of Measure) API Endpoint

## Overview
This document describes the implementation of the Create UOM endpoint that allows creating new Units of Measure in ERPNext through the backend API.

## Endpoint Details

### Create UOM
**POST** `/api/erpnext/uom`

Creates a new Unit of Measure in ERPNext with the specified name.

#### Request Headers
```
Authorization: Bearer <token>
Content-Type: application/json
```

#### Request Body
```json
{
  "uom_name": "Renceng"
}
```

#### Request Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uom_name` | string | Yes | The name of the UOM to create |

#### Response

##### Success (201 Created)
Returns the ERPNext response for the created UOM:

```json
{
  "data": {
    "name": "Renceng",
    "docstatus": 0,
    "doctype": "UOM",
    "uom_name": "Renceng",
    "must_be_whole_number": 0,
    "is_default": 0,
    "creation": "2025-09-16 10:30:45.123456",
    "modified": "2025-09-16 10:30:45.123456",
    "modified_by": "Administrator",
    "owner": "Administrator"
  }
}
```

##### Error Responses

**400 Bad Request** - Invalid request format:
```json
{
  "error": "Invalid request format",
  "details": "Key: 'uom_name' Error:Field validation for 'uom_name' failed on the 'required' tag"
}
```

**400 Bad Request** - Empty UOM name:
```json
{
  "error": "UOM name cannot be empty"
}
```

**500 Internal Server Error** - ERPNext creation failed:
```json
{
  "error": "Failed to create UOM in ERPNext",
  "details": "UOM Renceng already exists"
}
```

## Implementation Architecture

### 1. Service Layer (`erpnext_service.go`)
```go
func (s *ERPNextService) CreateUOM(uomName string) (string, error) {
    uomData := map[string]interface{}{
        "doctype":               "UOM",
        "uom_name":             uomName,
        "must_be_whole_number": 0,
        "is_default":           0,
    }

    uomDocName, err := s.CreateDocument("UOM", uomData)
    if err != nil {
        return "", fmt.Errorf("failed to create UOM %s: %w", uomName, err)
    }
    
    log.Printf("✅ Created UOM: %s", uomName)
    return uomDocName, nil
}
```

### 2. Proxy Service Layer (`erpnext_proxy_service.go`)
```go
func (s *ERPNextProxyService) CreateUOM(uomName string) ([]byte, error) {
    log.Printf("[DEBUG] CreateUOM: Creating UOM with name: %s", uomName)
    
    uomData := map[string]interface{}{
        "uom_name":             uomName,
        "must_be_whole_number": 0,
        "is_default":           0,
    }
    
    // Make direct HTTP request to handle different status codes
    url := fmt.Sprintf("%s/resource/UOM", s.BaseURL)
    jsonBody, _ := json.Marshal(uomData)
    req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
    req.Header.Set("Authorization", s.AuthToken)
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := s.HTTPClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    bodyBytes, _ := io.ReadAll(resp.Body)
    
    // Handle different response status codes
    switch resp.StatusCode {
    case http.StatusOK:
        log.Printf("[DEBUG] CreateUOM: Successfully created UOM: %s", uomName)
        return bodyBytes, nil
    case http.StatusConflict:
        log.Printf("[WARN] CreateUOM: UOM already exists: %s", uomName)
        // Return special error format for duplicate handling
        return bodyBytes, fmt.Errorf("UOM_DUPLICATE:%s", string(bodyBytes))
    default:
        return nil, fmt.Errorf("ERPNext API returned status %d: %s", resp.StatusCode, string(bodyBytes))
    }
}
```

### 3. Handler Layer (`erpnext_proxy_handler.go`)
```go
func (h *ERPNextProxyHandler) CreateUOM(c *gin.Context) {
    var request struct {
        UOMName string `json:"uom_name" binding:"required"`
    }

    if err := c.ShouldBindJSON(&request); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error":   "Invalid request format",
            "details": err.Error(),
        })
        return
    }

    // Validate UOM name
    if request.UOMName == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "UOM name cannot be empty",
        })
        return
    }

    // Create UOM through proxy service
    data, err := h.ProxyService.CreateUOM(request.UOMName)
    if err != nil {
        // Check if this is a duplicate entry error
        if len(err.Error()) > 13 && err.Error()[:13] == "UOM_DUPLICATE" {
            // Extract the ERPNext error response
            erpNextResponse := err.Error()[14:] // Remove "UOM_DUPLICATE:" prefix
            log.Printf("[WARN] CreateUOM handler: UOM '%s' already exists", request.UOMName)
            
            // Parse ERPNext error response to extract user-friendly message
            var erpNextError map[string]interface{}
            if jsonErr := json.Unmarshal([]byte(erpNextResponse), &erpNextError); jsonErr == nil {
                if serverMessages, exists := erpNextError["_server_messages"]; exists {
                    if serverMsgStr, ok := serverMessages.(string); ok {
                        var messages []map[string]interface{}
                        if jsonErr := json.Unmarshal([]byte(serverMsgStr), &messages); jsonErr == nil && len(messages) > 0 {
                            if message, exists := messages[0]["message"]; exists {
                                c.JSON(http.StatusConflict, gin.H{
                                    "error":   "UOM already exists",
                                    "message": message,
                                    "uom_name": request.UOMName,
                                    "details": erpNextResponse,
                                })
                                return
                            }
                        }
                    }
                }
            }

            // Fallback response if parsing fails
            c.JSON(http.StatusConflict, gin.H{
                "error":    "UOM already exists",
                "message":  fmt.Sprintf("UOM '%s' already exists in ERPNext", request.UOMName),
                "uom_name": request.UOMName,
                "details":  erpNextResponse,
            })
            return
        }

        // Handle other types of errors
        log.Printf("[ERROR] CreateUOM handler: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error":   "Failed to create UOM in ERPNext",
            "details": err.Error(),
        })
        return
    }

    // Success case - return the ERPNext response with appropriate status
    log.Printf("[SUCCESS] CreateUOM handler: Successfully created UOM '%s'", request.UOMName)
    c.Data(http.StatusCreated, "application/json", data)
}
```

### 4. Route Registration (`main.go`)
```go
// ERPNext proxy routes
api.GET("/erpnext/uom", erpNextProxyHandler.GetUOM)
api.POST("/erpnext/uom", middleware.APIAccessLogger("POST /api/erpnext/uom"), erpNextProxyHandler.CreateUOM)
```

## ERPNext Integration

### ERPNext API Endpoint
The backend proxies requests to ERPNext's REST API:

**Endpoint:** `POST /api/resource/UOM`

**Request Body:**
```json
{
  "uom_name": "Renceng",
  "must_be_whole_number": 0,
  "is_default": 0
}
```

### Default Values
- `must_be_whole_number`: Always set to `0` (allows decimal quantities)
- `is_default`: Always set to `0` (not a default UOM)

## Usage Examples

### 1. Create a New UOM

**cURL Example:**
```bash
curl -X POST "http://localhost:8080/api/erpnext/uom" \
  -H "Authorization: Bearer <your_token>" \
  -H "Content-Type: application/json" \
  -d '{
    "uom_name": "Renceng"
  }'
```

**JavaScript Example:**
```javascript
const response = await fetch('/api/erpnext/uom', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer ' + token,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    uom_name: 'Renceng'
  })
});

const result = await response.json();
console.log('Created UOM:', result.data.name);
```

### 2. Common UOM Examples
```json
// Indonesian packaging units
{"uom_name": "Renceng"}     // Bundle/pack (cigarettes)
{"uom_name": "Slof"}        // Carton (cigarettes)
{"uom_name": "Dos"}         // Box
{"uom_name": "Lusin"}       // Dozen
{"uom_name": "Gros"}        // Gross (144 pieces)
{"uom_name": "Kodi"}        // Score (20 pieces)
{"uom_name": "Pak"}         // Pack
{"uom_name": "Biji"}        // Individual piece
```

## API Response Examples

### Successful Creation (HTTP 201 Created)

When a UOM is successfully created, ERPNext returns HTTP 200 OK, but our API returns HTTP 201 Created with the ERPNext response:

```json
{
    "data": {
        "name": "Pcs",
        "owner": "Administrator", 
        "creation": "2025-09-16 09:54:50.119660",
        "modified": "2025-09-16 09:54:50.119660",
        "modified_by": "Administrator",
        "docstatus": 0,
        "idx": 0,
        "enabled": 1,
        "uom_name": "Pcs",
        "must_be_whole_number": 0,
        "doctype": "UOM"
    }
}
```

### Duplicate UOM Error (HTTP 409 Conflict)

When a UOM with the same name already exists, ERPNext returns HTTP 409 Conflict. Our API processes this and returns a user-friendly response:

```json
{
    "error": "UOM already exists",
    "message": "UOM <strong>Pcs</strong> already exists",
    "uom_name": "Pcs",
    "details": "{\"exception\": \"frappe.exceptions.DuplicateEntryError...\", ...}"
}
```

**Original ERPNext Error Response:**
```json
{
    "exception": "frappe.exceptions.DuplicateEntryError: ('UOM', 'Pcs', IntegrityError(1062, \"Duplicate entry 'Pcs' for key 'PRIMARY'\"))",
    "exc_type": "DuplicateEntryError", 
    "exc": "[\"Traceback (most recent call last):\\n...\"]",
    "_server_messages": "[\"{\\\"message\\\": \\\"UOM <strong>Pcs</strong> already exists\\\", \\\"title\\\": \\\"Duplicate Name\\\", \\\"indicator\\\": \\\"red\\\"}\"]"
}
```

### Validation Error (HTTP 400 Bad Request)

```json
{
    "error": "Invalid request format",
    "details": "Key: 'UOMName' Error:Field validation for 'UOMName' failed on the 'required' tag"
}
```

Or:

```json
{
    "error": "UOM name cannot be empty"
}
```

### Server Error (HTTP 500 Internal Server Error)

```json
{
    "error": "Failed to create UOM in ERPNext",
    "details": "ERPNext API returned status 500: Internal Server Error"
}
```

## Error Handling

### Enhanced Error Processing

The API now properly handles different ERPNext response scenarios:

1. **Success Responses (HTTP 200 → HTTP 201)**
   - ERPNext returns HTTP 200 OK with UOM data
   - Backend converts to HTTP 201 Created for REST compliance

2. **Duplicate Entry (HTTP 409 → HTTP 409)**
   - ERPNext returns detailed exception with stacktrace
   - Backend extracts user-friendly message from `_server_messages`
   - Provides clean response with original details for debugging

3. **Validation Errors (HTTP 400)**
   - Invalid JSON format
   - Missing required fields
   - Empty UOM names

4. **Server Errors (HTTP 500)**
   - ERPNext connectivity issues
   - Authentication problems
   - Internal ERPNext errors

### Common Error Scenarios

1. **Duplicate UOM Name**
   ```json
   {
     "error": "UOM already exists",
     "message": "UOM <strong>Renceng</strong> already exists",
     "uom_name": "Renceng"
   }
   ```

2. **Invalid UOM Name Characters**
   - ERPNext may reject UOM names with special characters
   - Use alphanumeric characters and spaces

3. **Authentication Issues**
   - Ensure valid bearer token is provided
   - Check ERPNext user permissions

4. **Network/Connection Issues**
   - ERPNext server unavailable
   - Network timeout

### Error Prevention
- Validate UOM names on frontend
- Check for existing UOMs before creation
- Implement retry mechanism for network issues

## Security & Permissions

### Authentication Required
- Endpoint requires valid JWT bearer token
- User must be authenticated in the system

### ERPNext Permissions
- User must have permission to create UOM in ERPNext
- Default ERPNext permissions usually allow UOM creation

## Integration with Other Features

### Item Management
- Created UOMs can be used when creating items
- Available through GET `/api/erpnext/uom` endpoint

### Transaction Recording
- UOMs available for transaction item units
- Supports manufacturing and inventory management

### BOM Creation
- Custom UOMs available for raw materials and finished goods
- Supports manufacturing workflows

## Monitoring & Logging

### Debug Logs
```
[DEBUG] CreateUOM: Creating UOM with name: Renceng
[DEBUG] CreateUOM: Successfully created UOM: Renceng
✅ Created UOM: Renceng
```

### Error Logs
```
[ERROR] CreateUOM: failed to create UOM Renceng: UOM already exists
[ERROR] CreateUOM handler: Failed to create UOM in ERPNext
```

## Testing

### Unit Tests
```bash
# Test UOM creation
POST /api/erpnext/uom
{
  "uom_name": "Test-UOM-123"
}

# Expected: 201 Created with UOM data
```

### Integration Tests
1. Create UOM with valid name
2. Attempt duplicate UOM creation
3. Create UOM with invalid characters
4. Verify UOM appears in GET /api/erpnext/uom

## Future Enhancements

1. **Batch UOM Creation**
   - Create multiple UOMs in single request
   - Bulk import from CSV/Excel

2. **UOM Validation**
   - Check for existing UOMs before creation
   - Validate name format and restrictions

3. **UOM Conversion**
   - Define conversion factors between UOMs
   - Support for UOM hierarchies

4. **Custom Fields**
   - Support for additional UOM metadata
   - Company-specific UOM categories

This implementation provides a clean, secure, and well-documented way to create UOMs in ERPNext through the backend API, supporting both the existing system architecture and future expansion needs.
