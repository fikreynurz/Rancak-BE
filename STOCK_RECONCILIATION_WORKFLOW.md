# Stock Reconciliation Workflow Documentation

## Overview

The Stock Reconciliation feature allows clients to submit stock adjustment requests that are reviewed and approved by administrators before being automatically submitted to ERPNext. This ensures proper stock management with approval workflows.

## Features

### Client Features
- ✅ Create stock reconciliation requests
- ✅ View own requests and their status
- ✅ Automatic company detection from authentication token
- ✅ Automatic warehouse assignment (Stores - {CompanyAbbr})
- ✅ Item and warehouse validation
- ✅ Automatic current stock quantity detection
- ✅ Automatic valuation rate calculation

### Admin Features
- ✅ View all stock reconciliation requests
- ✅ Approve requests (automatically creates and submits ERPNext document)
- ✅ Reject requests with notes
- ✅ Full audit trail of actions

### Security & Validation
- ✅ **Client Access Control**: Clients can only see requests for their own companies
- ✅ **Admin Global Access**: Admins can see all requests from all companies
- ✅ **Item Validation**: Validates that item_code exists in ERPNext
- ✅ **Warehouse Validation**: Validates warehouse belongs to company using pattern `WarehouseName - CompanyAbbr`
- ✅ **Account Configuration**: Uses hardcoded accounts based on company abbreviation:
  - Default Warehouse: `Stores - {CompanyAbbr}` (automatically assigned)
  - Difference Account: `Stock Adjustment - {CompanyAbbr}`
  - Cost Center: `Main - {CompanyAbbr}`

## Database Schema

### StockReconciliationRequest Table
```sql
CREATE TABLE stock_reconciliation_requests (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    gt_ip_id VARCHAR(255) NOT NULL INDEX,
    user_id BIGINT UNSIGNED,
    company_id BIGINT UNSIGNED NOT NULL,
    name VARCHAR(255) NOT NULL,
    posting_date DATE NOT NULL,
    status ENUM('pending', 'approved', 'rejected') DEFAULT 'pending',
    admin_notes TEXT,
    approved_by_gt_ip_id VARCHAR(255),
    approved_by_name VARCHAR(255),
    approved_at TIMESTAMP NULL,
    erp_next_doc_name VARCHAR(255),
    erp_next_status VARCHAR(255),
    erp_next_submission_log TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_stock_reconciliation_requests_status (status),
    INDEX idx_stock_reconciliation_requests_company_status (company_id, status),
    FOREIGN KEY (company_id) REFERENCES companies(id)
);
```

### StockReconciliationItem Table
```sql
CREATE TABLE stock_reconciliation_items (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    request_id BIGINT UNSIGNED NOT NULL,
    item_code VARCHAR(255) NOT NULL,
    item_name VARCHAR(255),
    warehouse VARCHAR(255) NOT NULL,
    current_qty DECIMAL(15,3) DEFAULT 0,
    new_qty DECIMAL(15,3) NOT NULL,
    difference_qty DECIMAL(15,3) DEFAULT 0,
    valuation_rate DECIMAL(15,3) DEFAULT 0,
    amount_difference DECIMAL(15,3) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    
    INDEX idx_stock_reconciliation_items_request_item (request_id, item_code),
    FOREIGN KEY (request_id) REFERENCES stock_reconciliation_requests(id)
);
```

## API Endpoints

### Client Endpoints

#### Create Stock Reconciliation Request
```http
POST /api/stock-reconciliation
Authorization: Bearer {jwt_token}
Content-Type: application/json

{
    "name": "Penyesuaian Stok Hasil Audit Bulanan - Januari 2024",
    "postingDate": "2024-01-31",
    "items": [
        {
            "itemCode": "ITEM001",
            "newQty": 100.0
        },
        {
            "itemCode": "ITEM002", 
            "newQty": 50.5
        }
    ]
}
```

**Field Descriptions:**
- `name`: **Judul/Deskripsi** untuk request stock reconciliation ini. Bisa berupa:
  - Alasan penyesuaian: "Penyesuaian Stok Hasil Stock Opname"
  - Periode/Waktu: "Stock Reconciliation Bulanan - Januari 2024"
  - Keterangan spesifik: "Koreksi Stok Akibat Kerusakan Barang"
  - Referensi dokumen: "Penyesuaian Berdasarkan Dokumen Audit #AUD-001"
- `postingDate`: Tanggal posting untuk penyesuaian stok (format: YYYY-MM-DD)
- `items`: Array berisi item-item yang akan disesuaikan stock-nya

**Contoh Penggunaan Field `name`:**
- ✅ "Penyesuaian Stok Hasil Audit Fisik - Februari 2024"
- ✅ "Koreksi Stok Barang Rusak - Gudang Utama"  
- ✅ "Stock Opname Akhir Tahun 2024"
- ✅ "Penyesuaian Stok Berdasarkan Laporan Kehilangan"
- ✅ "Rekonsiliasi Stok Pasca Pindah Gudang"

**Response (201 Created):**
```json
{
    "message": "Stock reconciliation request created successfully",
    "data": {
        "id": 1,
        "name": "Penyesuaian Stok Hasil Audit Bulanan - Januari 2024",
        "postingDate": "2024-01-31T00:00:00Z",
        "status": "pending",
        "companyId": 1,
        "company": {
            "id": 1,
            "name": "ABC Company",
            "abbreviation": "ABC"
        },
        "items": [
            {
                "id": 1,
                "itemCode": "ITEM001",
                "itemName": "Sample Item 001",
                "warehouse": "Stores - ABC",
                "currentQty": 80.0,
                "newQty": 100.0,
                "differenceQty": 20.0,
                "valuationRate": 50.0,
                "amountDifference": 1000.0
            }
        ],
        "createdAt": "2024-01-31T10:00:00Z",
        "updatedAt": "2024-01-31T10:00:00Z"
    }
}
```

#### Get User's Own Requests
```http
GET /api/stock-reconciliation/my-requests
Authorization: Bearer {jwt_token}
```

**Response (200 OK):**
```json
{
    "data": [
        {
            "id": 1,
            "name": "Penyesuaian Stok Hasil Audit Bulanan - Januari 2024",
            "postingDate": "2024-01-31T00:00:00Z",
            "status": "approved",
            "companyId": 1,
            "company": {
                "id": 1,
                "name": "ABC Company",
                "abbreviation": "ABC"
            },
            "items": [...],
            "adminNotes": "Approved after verification",
            "approvedByName": "Admin User",
            "approvedAt": "2024-01-31T14:00:00Z",
            "erpNextDocName": "STR-2024-00001",
            "erpNextStatus": "Submitted",
            "createdAt": "2024-01-31T10:00:00Z",
            "updatedAt": "2024-01-31T14:00:00Z"
        }
    ]
}
```

#### Get Specific Request
```http
GET /api/stock-reconciliation/{id}
Authorization: Bearer {jwt_token}
```

### Admin Endpoints

#### Get All Requests
```http
GET /api/stock-reconciliation/admin/all
Authorization: Bearer {jwt_token}
X-User-Role: admin
```

#### Approve Request
```http
POST /api/stock-reconciliation/admin/{id}/approve
Authorization: Bearer {jwt_token}
X-User-Role: admin
Content-Type: application/json

{
    "adminNotes": "Verified and approved. Stock count matches physical verification."
}
```

**Response (200 OK):**
```json
{
    "message": "Stock reconciliation request approved and submitted to ERPNext successfully"
}
```

#### Reject Request
```http
POST /api/stock-reconciliation/admin/{id}/reject
Authorization: Bearer {jwt_token}
X-User-Role: admin
Content-Type: application/json

{
    "adminNotes": "Missing supporting documentation. Please provide physical count sheets."
}
```

**Response (200 OK):**
```json
{
    "message": "Stock reconciliation request rejected successfully"
}
```

## ERPNext Integration

### Automatic Document Creation
When an admin approves a request, the system automatically:

1. **Creates Stock Reconciliation Document** in ERPNext with:
   - Company: Client's company name
   - Posting Date: From request
   - Purpose: "Stock Reconciliation"
   - Expense Account: `Stock Adjustment - {CompanyAbbr}`
   - Cost Center: `Main - {CompanyAbbr}`
   - Difference Account: `Stock Adjustment - {CompanyAbbr}`

2. **Submits the Document** automatically using ERPNext's submit API

3. **Updates Request Status** with:
   - ERPNext document name
   - Submission timestamp
   - Admin details
   - Status change to "approved"

### Example ERPNext Document Structure
```json
{
    "doctype": "Stock Reconciliation",
    "company": "ABC Company",
    "posting_date": "2024-01-31",
    "posting_time": "14:30:00",
    "purpose": "Stock Reconciliation",
    "expense_account": "Stock Adjustment - ABC",
    "cost_center": "Main - ABC",
    "difference_account": "Stock Adjustment - ABC",
    "items": [
        {
            "item_code": "ITEM001",
            "warehouse": "Stores - ABC",
            "qty": 100.0,
            "valuation_rate": 50.0
        }
    ]
}
```

## Validation Rules

### Request Name Field
The `name` field serves as the **title/description** for the stock reconciliation request and supports various use cases:

**Best Practices for `name` field:**
1. **Audit References**: "Penyesuaian Stok Hasil Audit Fisik - Q1 2024"
2. **Reason Descriptions**: "Koreksi Stok Barang Rusak dan Hilang"
3. **Periodic Adjustments**: "Stock Opname Bulanan - Januari 2024"
4. **Event-based**: "Penyesuaian Pasca Pindah Gudang"
5. **Document References**: "Rekonsiliasi Berdasarkan BA Audit #AUD-001"

**Examples of Good `name` Values:**
- ✅ "Penyesuaian Stok Hasil Stock Opname Tahunan 2024"
- ✅ "Koreksi Quantity Barang Expired - Periode Januari"
- ✅ "Rekonsiliasi Stok Pasca Migrasi Sistem ERP"
- ✅ "Adjustment Stok Berdasarkan Laporan Audit Internal"

**Examples to Avoid:**
- ❌ "Test" (too generic)
- ❌ "Update" (not descriptive)
- ❌ "123" (not meaningful)

### Item Code Validation
- Must exist in ERPNext Item master
- Retrieved using ERPNext Item API
- Item name automatically populated from ERPNext

### Warehouse Validation
- Automatically assigned as `Stores - {CompanyAbbr}` based on client's company
- No manual warehouse input required
- Uses company abbreviation from ERPNext to ensure proper warehouse assignment

### Company Access Validation
- Clients can only create requests for their own companies
- Validated using GTIP ID and company relationship
- Automatic company abbreviation retrieval

### Current Stock Calculation
- Automatically fetched from ERPNext Bin doctype
- Uses actual_qty field for current stock
- Calculates difference as: `new_qty - current_qty`

### Valuation Rate Calculation
- Automatically fetched from ERPNext Bin doctype
- Uses valuation_rate field
- Calculates amount difference as: `difference_qty * valuation_rate`

## Workflow States

### Pending State
- Initial state when client creates request
- Awaiting admin review
- Items show calculated differences and amounts

### Approved State
- Admin has approved the request
- ERPNext document created and submitted
- Stock adjustments applied in ERPNext
- Cannot be modified

### Rejected State
- Admin has rejected the request
- Admin notes explain rejection reason
- Can be used for audit trail
- Cannot be modified

## Error Handling

### Common Error Responses

#### Item Not Found
```json
{
    "error": "item validation failed for ITEM001: item ITEM001 not found in ERPNext"
}
```

#### Warehouse Access Denied
```json
{
    "error": "warehouse validation failed for Store-XYZ: warehouse Store-XYZ does not belong to company ABC"
}
```

#### Company Access Denied
```json
{
    "error": "Access denied to this company"
}
```

#### Request Already Processed
```json
{
    "error": "Request has already been processed"
}
```

## Implementation Notes

### Service Layer Architecture
- `StockReconciliationService`: Business logic and ERPNext integration
- Validation using ERPNext API calls
- Transaction-based database operations for consistency

### Handler Layer
- Role-based access control
- DTO pattern for clean API contracts
- Comprehensive error handling

### Database Integration
- GORM-based models with proper relationships
- Soft deletes for audit trail
- Optimized indexes for query performance

### ERPNext Integration
- Direct API calls to ERPNext
- Document creation and submission
- Error handling for ERPNext failures

## Configuration Requirements

### Environment Variables
- ERPNext connection details in existing config
- Company abbreviation caching enabled
- Authentication middleware configured

### ERPNext Setup
- Stock Reconciliation doctype enabled
- Proper account structure:
  - Stock Adjustment accounts per company
  - Main cost centers per company
- Item master with proper validation
- Warehouse master with company linkage

## Testing Recommendations

### Unit Tests
- Service layer validation logic
- ERPNext API integration mocking
- Database operations

### Integration Tests
- End-to-end workflow testing
- ERPNext document creation verification
- Role-based access control

### Manual Testing Scenarios
1. **Client creates request with descriptive name**: 
   - Test dengan name: "Penyesuaian Stok Hasil Audit Fisik - Maret 2024"
   - Verify request created with proper title
2. **Company auto-detection validation**: 
   - Test that company is automatically detected from client's authentication token
   - Verify only the authenticated client's company is used
3. **Admin approves request and verifies ERPNext document**: 
   - Check ERPNext Stock Reconciliation document creation
   - Verify document uses the request name as reference
4. **Admin rejects request with notes**: 
   - Test rejection workflow with admin feedback
5. **Error handling for invalid items**: 
   - Test with non-existent item codes
6. **Warehouse auto-assignment validation**:
   - Verify warehouse is automatically set to "Stores - {CompanyAbbr}"
7. **Name field validation**:
   - Test with descriptive names vs generic names
   - Verify name appears correctly in all responses