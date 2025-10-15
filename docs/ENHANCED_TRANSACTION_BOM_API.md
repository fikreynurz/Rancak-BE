# Enhanced GET /api/transactions/{assignmentId} with BOM Data

## Overview
The `GET /api/transactions/{assignmentId}` endpoint has been enhanced to include BOM (Bill of Materials) data for manufacturing companies when accessed by REVIEWER or RECORDER roles.

## Conditional BOM Data Inclusion

### Conditions for BOM Data
The BOM data is included in the response when **ALL** of the following conditions are met:

1. **Company Business Type**: `"manufacturing"`
2. **User Role**: `"REVIEWER"` (`CEK2_REVI`) OR `"RECORDER"` (`CEK2_RECO`)
3. **Assignment has BOM Data**: The transaction contains BOM information from previous recording

### BOM Fields Included

When conditions are met, the following additional fields are included in the response:

```json
{
  "bomRef": "BOM-RAW-MATERIALS-2024-0123",
  "finishedGoodItem": "MEJA-KAYU-PREMIUM", 
  "productionQty": 100,
  "sourceWarehouse": "Supplier",
  "targetWarehouse": "Raw Materials - ABC",
  "wipWarehouse": "Work in Progress - ABC",
  "bomCreatedByRecorder": true,
  "estimatedCostPerUnit": 250000,
  "totalProjectValue": 25000000,
  "recorderNotes": "BOM notes from recorder",
  "autoCalculated": true
}
```

## Field Descriptions

| Field | Type | Description |
|-------|------|-------------|
| `bomRef` | string | Reference to the Bill of Materials document |
| `finishedGoodItem` | string | Item code of the finished product |
| `productionQty` | number | Target production quantity |
| `sourceWarehouse` | string | Source warehouse for raw materials |
| `targetWarehouse` | string | Target warehouse for finished goods |
| `wipWarehouse` | string | Work in Progress warehouse |
| `bomCreatedByRecorder` | boolean | Whether BOM was created by recorder (Option 2) |
| `estimatedCostPerUnit` | number | Calculated cost per unit from transaction items |
| `totalProjectValue` | number | Total project value (production qty × cost per unit) |
| `recorderNotes` | string | Recorder's notes about the BOM |
| `autoCalculated` | boolean | Whether BOM quantities were auto-calculated |

## Implementation Details

### 1. Enhanced TransactionDTO
- Added manufacturing fields with `omitempty` JSON tags
- Fields only appear in response when they have values

### 2. Role-Based Data Inclusion
- New `TransactionDTOFromTransactionWithRoles()` function
- Conditionally includes BOM data based on user roles and company type
- Calculates derived fields (estimatedCostPerUnit, totalProjectValue)

### 3. Service Layer Enhancement
- New `GetTransactionDTOByIDWithRoles()` method
- Accepts user roles as parameter for conditional data inclusion
- Maintains backward compatibility with existing methods

### 4. Handler Updates
- Modified `GetTransactionWithNames()` to use role-aware service method
- Passes user roles from JWT context to service layer

## Usage Examples

### Example 1: REVIEWER accessing Manufacturing Transaction

**Request:**
```http
GET /api/transactions/123
Authorization: Bearer <reviewer_token>
```

**Response (Manufacturing Company):**
```json
{
  "success": true,
  "data": {
    "id": 123,
    "companyName": "ABC Manufacturing",
    "companyBusinessType": "manufacturing",
    "status": "recorded",
    "bomRef": "BOM-TABLE-2024-001",
    "finishedGoodItem": "MEJA-KAYU-PREMIUM",
    "productionQty": 50,
    "sourceWarehouse": "Raw Materials - ABC",
    "targetWarehouse": "Finished Goods - ABC",
    "wipWarehouse": "WIP - ABC",
    "estimatedCostPerUnit": 450000,
    "totalProjectValue": 22500000,
    "bomCreatedByRecorder": true,
    "autoCalculated": true,
    // ... other transaction fields
  }
}
```

### Example 2: CLIENT accessing Same Transaction

**Request:**
```http
GET /api/transactions/123
Authorization: Bearer <client_token>
```

**Response (Manufacturing Company - No BOM Data):**
```json
{
  "success": true,
  "data": {
    "id": 123,
    "companyName": "ABC Manufacturing",
    "companyBusinessType": "manufacturing",
    "status": "recorded",
    // BOM fields are excluded for CLIENT role
    // ... other transaction fields
  }
}
```

### Example 3: RECORDER accessing Non-Manufacturing Transaction

**Request:**
```http
GET /api/transactions/124
Authorization: Bearer <recorder_token>
```

**Response (Service Company - No BOM Data):**
```json
{
  "success": true,
  "data": {
    "id": 124,
    "companyName": "XYZ Services",
    "companyBusinessType": "service",
    "status": "recorded",
    // BOM fields are excluded for non-manufacturing companies
    // ... other transaction fields
  }
}
```

## Benefits

1. **Role-Based Security**: BOM data only visible to authorized roles
2. **Business Type Awareness**: Manufacturing-specific data only for manufacturing companies
3. **Enhanced Manufacturing Workflow**: REVIEWER and RECORDER get complete context
4. **Backward Compatibility**: Existing functionality unchanged for other users
5. **Clean API**: BOM fields only appear when relevant (omitempty)

## Testing Scenarios

### Positive Test Cases
1. ✅ REVIEWER + Manufacturing Company + BOM Data → Include BOM fields
2. ✅ RECORDER + Manufacturing Company + BOM Data → Include BOM fields
3. ✅ ADMIN + Manufacturing Company + BOM Data → Include BOM fields (inherits reviewer access)

### Negative Test Cases
1. ❌ CLIENT + Manufacturing Company + BOM Data → Exclude BOM fields
2. ❌ REVIEWER + Service Company + BOM Data → Exclude BOM fields
3. ❌ RECORDER + Manufacturing Company + No BOM Data → Exclude BOM fields

### Edge Cases
1. Empty BOM fields → Fields with empty values excluded (omitempty)
2. Partial BOM data → Only populated fields included
3. Invalid roles → Fallback to basic transaction data

## Future Enhancements

1. **Metadata Storage**: Store `bomCreatedByRecorder` and `autoCalculated` flags in database
2. **BOM History**: Track BOM changes and revisions
3. **Cost Accuracy**: Integrate with real-time ERPNext BOM cost data
4. **Permissions**: Fine-grained BOM field permissions
5. **Audit Trail**: Log BOM data access for compliance

This enhancement supports both Option 1 (Client-Managed BOM) and Option 2 (Recorder-Managed BOM) workflows while maintaining security and data integrity.
