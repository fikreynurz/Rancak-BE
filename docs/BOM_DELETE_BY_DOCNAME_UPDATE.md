# BOM Delete API Update - Using Document Name Instead of ID

## Overview
BOM delete endpoint sudah diperbaiki untuk menggunakan **ERPNext document name** sebagai parameter instead of database ID.

## API Changes

### Before (Database ID):
```bash
DELETE {{base_url}}/api/bom/123
```

### After (ERPNext Document Name):
```bash
DELETE {{base_url}}/api/bom/BOM-ITEM-RDS-2685-004
```

## Endpoint Details

### Delete BOM by Document Name
- **Method**: `DELETE`
- **Endpoint**: `/api/bom/:id` 
- **Parameter**: `:id` is now **ERPNext document name** (e.g., `BOM-ITEM-RDS-2685-004`)
- **Access**: Recorder role or above
- **Content-Type**: `application/json`

### Request Example:
```bash
curl -X DELETE "{{base_url}}/api/bom/BOM-ITEM-RDS-2685-004" \
-H "Authorization: Bearer YOUR_TOKEN"
```

### Response Example:
```json
{
  "code": 200,
  "message": "BOM deleted successfully",
  "data": {
    "message": "BOM deleted successfully",
    "docName": "BOM-ITEM-RDS-2685-004",
    "deletedBy": "UserID: 5"
  }
}
```

### Error Response Example:
```json
{
  "code": 404,
  "message": "Failed to delete BOM",
  "error": "failed to find BOM with document name BOM-ITEM-RDS-2685-004: BOM with document name BOM-ITEM-RDS-2685-004 not found: record not found"
}
```

## Implementation Details

### New Service Methods Added:

#### 1. `GetBOMByDocName(docName)`
```go
func (s *BOMService) GetBOMByDocName(ctx context.Context, docName string) (*BOMResponse, error)
```
- Searches BOM by `erp_next_bom_name` field
- Returns full BOM data with calculated fields
- Includes preloaded relationships (Company, BOMItems, CreatedByUser)

#### 2. `DeleteBOMByDocName(docName, deletedBy)`
```go
func (s *BOMService) DeleteBOMByDocName(ctx context.Context, docName string, deletedBy uint) error
```
- Finds BOM by document name
- Delegates to existing `DeleteBOM(bomID, deletedBy)` method
- Maintains same cancel + delete ERPNext workflow

### Handler Updated:
```go
func (h *BOMHandler) DeleteBOM(c *gin.Context) {
    bomDocName := c.Param("id") // Now expects document name
    
    // Validate document name
    if bomDocName == "" {
        // Return error
    }
    
    // Call service with document name
    h.bomService.DeleteBOMByDocName(context.Background(), bomDocName, userID)
}
```

## Workflow Process

### Step 1: Validate Document Name
- Check if document name is provided
- Should be format like `BOM-ITEM-RDS-2685-004`

### Step 2: Find BOM in Database
- Query: `WHERE erp_next_bom_name = ? AND is_active = ?`
- Load related data (BOMItems, Company)

### Step 3: Delete Process (Same as Before)
1. Cancel document in ERPNext
2. Delete document from ERPNext  
3. Soft delete in database (mark inactive)

## Benefits

1. **Intuitive API**: Use meaningful document names instead of database IDs
2. **ERPNext Consistency**: Direct mapping to ERPNext document names
3. **Better Traceability**: Document names are visible in ERPNext UI
4. **Backward Compatible Workflow**: Same delete process, just different lookup

## Document Name Format

ERPNext BOM document names typically follow pattern:
- `BOM-{ITEM-CODE}-{SEQUENCE}`
- Examples:
  - `BOM-ITEM-RDS-2685-004`
  - `BOM-ITEM-PP-4459-001`
  - `BOM-Risol-Bihun-002`

## Error Handling

### Invalid Document Name:
```json
{
  "code": 400,
  "message": "Invalid BOM document name",
  "error": "BOM document name is required"
}
```

### Document Not Found:
```json
{
  "code": 500,
  "message": "Failed to delete BOM",
  "error": "failed to find BOM with document name BOM-ITEM-RDS-2685-999: BOM with document name BOM-ITEM-RDS-2685-999 not found: record not found"
}
```

### ERPNext Delete Failed (Still Deletes from DB):
```bash
⚠️ Failed to cancel/delete BOM from ERPNext: ERPNext bulk cancel error (417): Document not found
🗑️ Successfully deleted BOM ID 123 (ERPNext: BOM-ITEM-RDS-2685-004)
```

## Testing Examples

### Valid Document Name:
```bash
DELETE {{base_url}}/api/bom/BOM-ITEM-RDS-2685-004
Authorization: Bearer YOUR_TOKEN
```

### Invalid Document Name:
```bash
DELETE {{base_url}}/api/bom/invalid-name
Authorization: Bearer YOUR_TOKEN
```

### Non-existent Document:
```bash
DELETE {{base_url}}/api/bom/BOM-ITEM-NONEXISTENT-999
Authorization: Bearer YOUR_TOKEN
```

## Migration Notes

### For Frontend Applications:
- **Before**: `DELETE /api/bom/123` (database ID)
- **After**: `DELETE /api/bom/BOM-ITEM-RDS-2685-004` (ERPNext doc name)

### To Get Document Name:
Use existing GET endpoints to retrieve BOM list with `erpnextBomName` field:
```bash
GET {{base_url}}/api/bom/
GET {{base_url}}/api/bom/company/RM%20Djati%20Seroetz
```

---
**Date**: October 8, 2025  
**Status**: ✅ **IMPLEMENTED**  
**Breaking Change**: Yes - parameter type changed from ID to document name