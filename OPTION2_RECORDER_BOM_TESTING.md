# Option 2: Recorder-Managed BOM Testing Guide

## Overview
This guide provides comprehensive testing procedures for Option 2 manufacturing workflow where recorders are responsible for creating BOMs from client purchase data analysis.

## Workflow Summary
1. **Client Upload**: Manufacturing company uploads transaction with purchase items
2. **Recorder Analysis**: Recorder analyzes purchase items and creates BOM using quick-create API
3. **Recorder Recording**: Recorder records transaction with BOM reference and manufacturing details
4. **Reviewer Approval**: Reviewer validates and approves for ERPNext submission

## Prerequisites
- Manufacturing company registered in system
- Recorder account with client+ permissions
- Reviewer account with reviewer+ permissions
- ERPNext system configured for BOM operations

## Test Scenarios

### Scenario 1: Complete Recorder-Managed BOM Workflow

#### Step 1: Client Transaction Upload
```json
POST /api/transactions
Authorization: Bearer <client_token>
Content-Type: application/json

{
  "company_id": "manufacturing_company_123",
  "transaction_date": "2024-01-15",
  "items": [
    {
      "item_code": "RAW-001",
      "item_name": "Steel Rod 10mm",
      "quantity": 100,
      "rate": 25000,
      "amount": 2500000
    },
    {
      "item_code": "RAW-002", 
      "item_name": "Aluminum Sheet 2mm",
      "quantity": 50,
      "rate": 45000,
      "amount": 2250000
    },
    {
      "item_code": "COMP-001",
      "item_name": "Motor Component",
      "quantity": 10,
      "rate": 150000,
      "amount": 1500000
    }
  ],
  "notes": "Purchase for Motor Manufacturing Project Q1 2024"
}
```

**Expected Response**:
```json
{
  "success": true,
  "message": "Transaction uploaded successfully",
  "data": {
    "transaction_id": "TXN-2024-001",
    "status": "uploaded",
    "company": "manufacturing_company_123"
  }
}
```

#### Step 2: Recorder BOM Quick Creation
```json
POST /api/bom/quick-create
Authorization: Bearer <recorder_token>
Content-Type: application/json

{
  "transaction_id": "TXN-2024-001",
  "finished_good_item": "MOTOR-ASSEMBLY-V1",
  "finished_good_description": "Electric Motor Assembly Version 1",
  "production_quantity": 10,
  "item_mappings": [
    {
      "raw_item_code": "RAW-001",
      "bom_item_code": "STEEL-ROD-10MM",
      "quantity_per_unit": 8,
      "notes": "8 rods needed per motor assembly"
    },
    {
      "raw_item_code": "RAW-002", 
      "bom_item_code": "ALUMINUM-SHEET-2MM",
      "quantity_per_unit": 3,
      "notes": "3 sheets for housing per assembly"
    },
    {
      "raw_item_code": "COMP-001",
      "bom_item_code": "MOTOR-COMPONENT",
      "quantity_per_unit": 1,
      "notes": "Main motor component"
    }
  ],
  "bom_notes": "BOM created from purchase analysis - Q1 2024 Motor Production"
}
```

**Expected Response**:
```json
{
  "success": true,
  "message": "BOM created successfully with auto-calculated costs",
  "data": {
    "bom_name": "BOM-MOTOR-ASSEMBLY-V1-001",
    "finished_good_item": "MOTOR-ASSEMBLY-V1",
    "total_cost": 625000,
    "items": [
      {
        "item_code": "STEEL-ROD-10MM",
        "quantity": 8,
        "rate": 25000,
        "amount": 200000
      },
      {
        "item_code": "ALUMINUM-SHEET-2MM", 
        "quantity": 3,
        "rate": 45000,
        "amount": 135000
      },
      {
        "item_code": "MOTOR-COMPONENT",
        "quantity": 1,
        "rate": 150000,
        "amount": 150000
      }
    ],
    "erpnext_status": "Draft"
  }
}
```

#### Step 3: Recorder Transaction Recording with Manufacturing
```json
POST /api/transactions/<transaction_id>/record
Authorization: Bearer <recorder_token>
Content-Type: application/json

{
  "bom_reference": "BOM-MOTOR-ASSEMBLY-V1-001",
  "finished_good_item": "MOTOR-ASSEMBLY-V1",
  "production_quantity": 10,
  "source_warehouse": "Raw Material - MC",
  "target_warehouse": "Finished Goods - MC", 
  "wip_warehouse": "Work In Progress - MC",
  "notes": "Motor assembly production based on Q1 purchase materials"
}
```

**Expected Response**:
```json
{
  "success": true,
  "message": "Transaction recorded with manufacturing details",
  "data": {
    "transaction_id": "TXN-2024-001",
    "status": "recorded",
    "manufacturing_fields": {
      "bom_reference": "BOM-MOTOR-ASSEMBLY-V1-001",
      "finished_good_item": "MOTOR-ASSEMBLY-V1",
      "production_quantity": 10,
      "warehouses": {
        "source": "Raw Material - MC",
        "target": "Finished Goods - MC",
        "wip": "Work In Progress - MC"
      }
    }
  }
}
```

#### Step 4: Reviewer Approval and Submission
```json
POST /api/transactions/<transaction_id>/review
Authorization: Bearer <reviewer_token>
Content-Type: application/json

{
  "action": "approve",
  "notes": "Manufacturing transaction approved - BOM and production details validated"
}
```

**Expected Response**:
```json
{
  "success": true,
  "message": "Transaction approved and submitted to ERPNext",
  "data": {
    "transaction_id": "TXN-2024-001",
    "status": "approved_submitted",
    "erpnext_references": {
      "bom_docname": "BOM-MOTOR-ASSEMBLY-V1-001",
      "work_order": "WO-MOTOR-001"
    }
  }
}
```

### Scenario 2: BOM Validation and Error Handling

#### Test Case: Invalid Item Mapping
```json
POST /api/bom/quick-create
{
  "transaction_id": "TXN-2024-002",
  "finished_good_item": "",  // Invalid: empty item code
  "production_quantity": 0,   // Invalid: zero quantity
  "item_mappings": []         // Invalid: empty mappings
}
```

**Expected Response**:
```json
{
  "success": false,
  "error": "validation_failed",
  "details": [
    "finished_good_item cannot be empty",
    "production_quantity must be greater than 0", 
    "item_mappings cannot be empty"
  ]
}
```

#### Test Case: Transaction Not Found
```json
POST /api/bom/quick-create
{
  "transaction_id": "INVALID-TXN",
  "finished_good_item": "TEST-ITEM"
}
```

**Expected Response**:
```json
{
  "success": false,
  "error": "transaction_not_found",
  "message": "Transaction INVALID-TXN not found or not accessible"
}
```

### Scenario 3: BOM Operations Testing

#### Get BOMs by Company
```json
GET /api/bom?company_id=manufacturing_company_123
Authorization: Bearer <recorder_token>
```

**Expected Response**:
```json
{
  "success": true,
  "data": {
    "boms": [
      {
        "name": "BOM-MOTOR-ASSEMBLY-V1-001",
        "item": "MOTOR-ASSEMBLY-V1",
        "quantity": 10,
        "total_cost": 625000,
        "status": "Submitted"
      }
    ],
    "total_count": 1
  }
}
```

#### Get Specific BOM Details
```json
GET /api/bom/BOM-MOTOR-ASSEMBLY-V1-001
Authorization: Bearer <recorder_token>
```

#### Update BOM Cost
```json
PUT /api/bom/BOM-MOTOR-ASSEMBLY-V1-001/cost
Authorization: Bearer <recorder_token>
Content-Type: application/json

{
  "items": [
    {
      "item_code": "STEEL-ROD-10MM",
      "rate": 26000  // Updated price
    }
  ]
}
```

## Performance Testing

### Load Testing Scenarios
1. **Concurrent BOM Creation**: 10 recorders creating BOMs simultaneously
2. **Large Item Mapping**: BOM with 50+ raw materials
3. **Bulk Transaction Processing**: 100 transactions with manufacturing details

### Expected Performance Metrics
- BOM creation: < 3 seconds
- Cost calculation: < 1 second
- ERPNext submission: < 5 seconds

## Integration Testing

### ERPNext System Validation
1. Verify BOM creation in ERPNext
2. Validate item mappings and quantities
3. Confirm cost calculations
4. Test Work Order generation

### Database Consistency
1. Transaction status updates
2. Manufacturing field persistence
3. BOM reference integrity

## Error Recovery Testing

### Scenario: ERPNext Connection Failure
1. Create BOM when ERPNext is unavailable
2. Verify local storage of BOM data
3. Test retry mechanism
4. Validate eventual consistency

### Scenario: Incomplete BOM Creation
1. Simulate partial BOM creation failure
2. Test rollback mechanism
3. Verify data consistency

## Security Testing

### Authorization Validation
1. Client cannot access recorder endpoints
2. Recorder cannot approve transactions
3. Proper role-based access control

### Data Protection
1. Sensitive BOM data encryption
2. Audit trail for BOM operations
3. Company data isolation

## Reporting and Analytics

### BOM Creation Metrics
- Success rate by recorder
- Average BOM creation time
- Cost calculation accuracy
- ERPNext submission success rate

### Manufacturing Workflow Analytics
- Time from upload to approval
- Recorder productivity metrics
- Error patterns and resolution

## Troubleshooting Guide

### Common Issues
1. **BOM Creation Fails**: Check item codes, company access, ERPNext connectivity
2. **Cost Calculation Errors**: Verify purchase item rates, quantity mappings
3. **ERPNext Submission Delays**: Check API limits, system load

### Debug Commands
```bash
# Check BOM status
GET /api/bom/<bom_name>

# Verify transaction manufacturing fields
GET /api/transactions/<transaction_id>

# Review system logs
tail -f logs/manufacturing.log
```

## Success Criteria

### Functional Requirements
- ✅ Recorders can create BOMs from purchase analysis
- ✅ Automatic cost calculation from purchase rates
- ✅ Manufacturing fields integration in recording
- ✅ Complete workflow from upload to ERPNext submission

### Performance Requirements  
- ✅ BOM creation within 3 seconds
- ✅ Support for concurrent operations
- ✅ Reliable ERPNext integration

### User Experience Requirements
- ✅ Intuitive BOM creation process
- ✅ Clear error messages and validation
- ✅ Comprehensive audit trail

This testing guide ensures Option 2 Recorder-Managed BOM workflow functions correctly, efficiently, and securely within the manufacturing transaction ecosystem.
