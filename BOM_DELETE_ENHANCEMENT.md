# BOM Delete Enhancement - ERPNext Cancel & Delete Workflow

## Overview
BOM delete operation sudah diperbaiki untuk mengikuti workflow ERPNext yang benar:
1. **Cancel document** terlebih dahulu di ERPNext
2. **Delete document** dari ERPNext 
3. **Soft delete** dalam database lokal

## Implementation Details

### ERPNext Service Methods Added:

#### 1. `BulkCancelDocuments(docType, docNames)`
- **Endpoint**: `POST /api/method/frappe.desk.doctype.bulk_update.bulk_update.submit_cancel_or_update_docs`
- **Payload**:
  - `doctype`: "BOM"
  - `action`: "cancel"
  - `docnames`: `["BOM-ITEM-RDS-2685-005"]`
  - `task_id`: Generated timestamp-based ID

#### 2. `BulkDeleteDocuments(docType, docNames)`
- **Endpoint**: `POST /api/method/frappe.desk.reportview.delete_items`
- **Payload**:
  - `doctype`: "BOM"
  - `items`: `["BOM-ITEM-RDS-2685-005"]`

#### 3. `CancelAndDeleteDocument(docType, docName)`
- **Combined operation**: Calls cancel → then delete
- **Error handling**: Logs ERPNext errors but continues with database deletion

### BOM Service Enhanced:

#### Updated `DeleteBOM()` Method:
```go
func (s *BOMService) DeleteBOM(ctx context.Context, bomID uint, deletedBy uint) error {
    // 1. Get BOM info
    bom, err := s.GetBOM(ctx, bomID)
    
    // 2. Cancel & Delete from ERPNext (if exists)
    if bom.BOM.ERPNextBOMName != "" {
        s.erpnextService.CancelAndDeleteDocument("BOM", bom.BOM.ERPNextBOMName)
    }
    
    // 3. Soft delete in database
    updates := map[string]interface{}{
        "is_active":      false,
        "deleted_at":     time.Now(),
        "deleted_by":     deletedBy,
        "deletion_notes": "BOM deleted and cancelled in ERPNext",
    }
    s.UpdateBOM(ctx, bomID, updates, deletedBy)
}
```

## API Usage

### Delete BOM Request:
```bash
DELETE {{base_url}}/api/bom/123
Authorization: Bearer YOUR_TOKEN
```

### Response:
```json
{
  "code": 200,
  "message": "BOM deleted successfully",
  "data": {
    "message": "BOM deleted successfully"
  }
}
```

## Workflow Process:

### Step 1: Cancel in ERPNext
```http
POST http://192.168.102.10:8089/api/method/frappe.desk.doctype.bulk_update.bulk_update.submit_cancel_or_update_docs
Content-Type: application/x-www-form-urlencoded

doctype=BOM&action=cancel&docnames=["BOM-ITEM-RDS-2685-005"]&task_id=cancel_1696745234
```

### Step 2: Delete from ERPNext
```http
POST http://192.168.102.10:8089/api/method/frappe.desk.reportview.delete_items
Content-Type: application/x-www-form-urlencoded

items=["BOM-ITEM-RDS-2685-005"]&doctype=BOM
```

### Step 3: Soft Delete in Database
- Mark `is_active = false`
- Set `deleted_at = current_timestamp`
- Set `deleted_by = user_id`
- Set `deletion_notes = "BOM deleted and cancelled in ERPNext"`

## Error Handling

### ERPNext Errors:
- **Cancel fails**: Logs warning, continues with database deletion
- **Delete fails**: Logs warning, continues with database deletion
- **Network errors**: Logs error, continues with database deletion

### Database Errors:
- **GetBOM fails**: Returns error immediately
- **UpdateBOM fails**: Returns error after ERPNext operations

## Benefits

1. **Proper ERPNext Workflow**: Follows standard ERPNext document lifecycle
2. **Data Consistency**: Ensures documents are properly removed from both systems
3. **Error Resilience**: Database deletion continues even if ERPNext fails
4. **Audit Trail**: Tracks deletion info in database
5. **Bulk Operations**: Uses efficient ERPNext bulk APIs

## Logging

### Success Logs:
```
🗑️ Deleting BOM BOM-ITEM-RDS-2685-005 from ERPNext...
✅ Successfully cancelled 1 documents of type BOM
🗑️ Successfully deleted 1 documents of type BOM  
✅ Successfully deleted BOM BOM-ITEM-RDS-2685-005 from ERPNext
🗑️ Successfully deleted BOM ID 123 (ERPNext: BOM-ITEM-RDS-2685-005)
```

### Error Logs:
```
⚠️ Failed to cancel/delete BOM from ERPNext: ERPNext bulk cancel error (417): Document already cancelled
```

## API Endpoints

| Method | Endpoint | Access | Description |
|--------|----------|---------|-------------|
| DELETE | `/api/bom/:id` | Recorder+ | Delete BOM (cancel+delete ERPNext, soft delete DB) |

## Compatibility

- ✅ **Backward Compatible**: Existing soft-delete behavior maintained for DB
- ✅ **ERPNext Integration**: Proper document lifecycle management
- ✅ **Permission Control**: Requires Recorder role or above
- ✅ **Error Handling**: Graceful degradation on ERPNext errors

---
**Date**: October 8, 2025  
**Status**: ✅ **IMPLEMENTED**  
**Breaking Changes**: None - enhanced existing functionality