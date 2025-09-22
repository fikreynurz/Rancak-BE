# BOM (Bill of Materials) Management API Documentation

## 📋 Overview

This documentation covers the complete BOM Management API system that provides both database-driven BOM operations and ERPNext integration for manufacturing companies. The system supports dual approaches: local database storage with ERPNext synchronization and legacy ERPNext-only operations.

## 🏗️ Architecture

The BOM Management system consists of:
- **Local Database Storage**: MySQL database with BOM, BOM Items, and BOM Revisions tables
- **ERPNext Integration**: Automatic synchronization with ERPNext ERP system
- **Manufacturing Workflow**: Integration with existing manufacturing processes
- **Role-based Access**: Recorder-level permissions for BOM operations

## 🔧 Base Configuration

**Base URL**: `http://localhost:8080/api`

**Authentication**: Bearer token required for all endpoints
```http
Authorization: Bearer <your_jwt_token>
```

**Content-Type**: `application/json` for all POST/PUT requests

---

## 📚 API Endpoints

### 1. Create BOM (Database + ERPNext Sync)

**Endpoint**: `POST /bom`

**Description**: Creates a new BOM in the local database and synchronizes with ERPNext

**Request Body**:
```json
{
  "companyId": 1,
  "finishedGoodItem": "MEJA-KAYU-001",
  "finishedGoodItemName": "Meja Kayu Jati Premium",
  "quantity": 1.0,
  "uom": "Unit",
  "description": "BOM untuk produksi meja kayu jati premium",
  "isDefault": true,
  "isActive": true,
  "items": [
    {
      "itemCode": "KAYU-JATI-RAW",
      "itemName": "Kayu Jati Grade A",
      "quantity": 2.5,
      "uom": "m3",
      "rate": 1500000,
      "description": "Kayu jati berkualitas tinggi"
    },
    {
      "itemCode": "CAT-WOOD-STAIN",
      "itemName": "Cat Wood Stain Brown",
      "quantity": 1.0,
      "uom": "kaleng",
      "rate": 150000,
      "description": "Cat pelapis kayu warna coklat"
    }
  ],
  "notes": "BOM untuk produksi batch pertama",
  "createdBy": 5
}
```

**Success Response** (201):
```json
{
  "success": true,
  "message": "BOM created successfully",
  "data": {
    "bom": {
      "id": 1,
      "bomRef": "BOM-MEJA-001-2025-001",
      "companyId": 1,
      "finishedGoodItem": "MEJA-KAYU-001",
      "finishedGoodItemName": "Meja Kayu Jati Premium",
      "quantity": 1.0,
      "uom": "Unit",
      "totalCost": 3650000,
      "isDefault": true,
      "isActive": true,
      "status": "Active",
      "erpNextSynced": true,
      "erpNextBOMName": "BOM-MEJA-KAYU-001-001",
      "createdAt": "2025-09-22T10:30:00Z",
      "items": [...]
    },
    "totalItems": 2,
    "validationPassed": true,
    "manufacturingReady": true
  }
}
```

**Error Response** (400):
```json
{
  "success": false,
  "message": "Invalid input",
  "error": "Validation failed: Finished good item is required"
}
```

---

### 2. Quick Create BOM (Recorder Workflow)

**Endpoint**: `POST /bom/quick-create`

**Description**: Creates BOM quickly from purchase items, designed for recorder workflow

**Request Body**:
```json
{
  "item": "MEJA-KAYU-002",
  "itemName": "Meja Kayu Mahoni",
  "company": "PT Furniture ABC",
  "description": "Meja kayu mahoni untuk ruang tamu",
  "quantity": 1.0,
  "baseOnPurchaseItems": true,
  "targetProductionQty": 10.0,
  "purchaseItems": [
    {
      "itemCode": "KAYU-MAHONI-RAW",
      "name": "Kayu Mahoni Grade B",
      "purchaseQty": 25.0,
      "targetProductionQty": 10.0,
      "bomQtyPerUnit": 2.5,
      "uom": "m3",
      "estimatedRate": 1200000
    }
  ],
  "createdByRecorder": true,
  "recorderNotes": "BOM dibuat berdasarkan pembelian batch ketiga"
}
```

**Success Response** (200):
```json
{
  "success": true,
  "message": "Quick BOM created successfully and ready for manufacturing",
  "data": {
    "bomName": "BOM-MEJA-KAYU-002-001",
    "item": "MEJA-KAYU-002",
    "itemName": "Meja Kayu Mahoni",
    "company": "PT Furniture ABC",
    "autoCalculated": true,
    "itemsCount": 1,
    "estimatedCostPerUnit": 3000000,
    "targetProductionQty": 10.0,
    "createdByRecorder": true
  }
}
```

---

### 3. Get BOM by ID

**Endpoint**: `GET /bom/{id}`

**Description**: Retrieves a specific BOM by its database ID

**Path Parameters**:
- `id` (integer): BOM ID

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOM retrieved successfully",
  "data": {
    "bom": {
      "id": 1,
      "bomRef": "BOM-MEJA-001-2025-001",
      "companyId": 1,
      "company": {
        "id": 1,
        "companyName": "PT Furniture ABC",
        "abbreviation": "PFA"
      },
      "finishedGoodItem": "MEJA-KAYU-001",
      "finishedGoodItemName": "Meja Kayu Jati Premium",
      "quantity": 1.0,
      "uom": "Unit",
      "totalCost": 3650000,
      "isDefault": true,
      "isActive": true,
      "status": "Active",
      "items": [
        {
          "id": 1,
          "itemCode": "KAYU-JATI-RAW",
          "itemName": "Kayu Jati Grade A",
          "quantity": 2.5,
          "uom": "m3",
          "rate": 1500000,
          "amount": 3750000
        }
      ],
      "revisions": [],
      "createdAt": "2025-09-22T10:30:00Z",
      "updatedAt": "2025-09-22T10:30:00Z"
    }
  }
}
```

**Error Response** (404):
```json
{
  "success": false,
  "message": "BOM not found",
  "error": "BOM with given ID does not exist"
}
```

---

### 4. Get BOMs by Company (Database Route)

**Endpoint**: `GET /bom/company/id/{companyId}`

**Description**: Retrieves all BOMs for a specific company using company ID

**Path Parameters**:
- `companyId` (integer): Company ID

**Query Parameters**:
- `activeOnly` (boolean, optional): Filter only active BOMs (default: false)

**Example**: `GET /bom/company/id/1?activeOnly=true`

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOMs retrieved successfully",
  "data": {
    "boms": [
      {
        "id": 1,
        "bomRef": "BOM-MEJA-001-2025-001",
        "finishedGoodItem": "MEJA-KAYU-001",
        "finishedGoodItemName": "Meja Kayu Jati Premium",
        "quantity": 1.0,
        "totalCost": 3650000,
        "isActive": true,
        "status": "Active",
        "itemCount": 2,
        "createdAt": "2025-09-22T10:30:00Z"
      }
    ],
    "totalCount": 1,
    "activeCount": 1,
    "inactiveCount": 0
  }
}
```

---

### 5. Get BOMs by Company (Legacy Route)

**Endpoint**: `GET /bom/company/{companyName}`

**Description**: Legacy endpoint for ERPNext-based BOM retrieval (placeholder)

**Path Parameters**:
- `companyName` (string): Company name

**Response** (501):
```json
{
  "success": false,
  "message": "Legacy endpoint",
  "error": "Legacy ERPNext BOM retrieval by company name not yet implemented. Use /api/bom/company/id/:companyId instead."
}
```

---

### 6. Get BOM by Finished Good Item

**Endpoint**: `GET /bom/finished-good`

**Description**: Retrieves BOM for a specific finished good item

**Query Parameters**:
- `item` (string, required): Finished good item code
- `companyId` (integer, required): Company ID

**Example**: `GET /bom/finished-good?item=MEJA-KAYU-001&companyId=1`

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOM retrieved successfully",
  "data": {
    "bom": {
      "id": 1,
      "bomRef": "BOM-MEJA-001-2025-001",
      "finishedGoodItem": "MEJA-KAYU-001",
      "items": [...]
    }
  }
}
```

**Error Response** (404):
```json
{
  "success": false,
  "message": "BOM not found",
  "error": "No BOM found for the specified finished good item"
}
```

---

### 7. Update BOM

**Endpoint**: `PUT /bom/{id}`

**Description**: Updates an existing BOM

**Path Parameters**:
- `id` (integer): BOM ID

**Request Body**:
```json
{
  "quantity": 1.5,
  "description": "Updated BOM description",
  "isActive": true,
  "notes": "Updated for new production requirements"
}
```

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOM updated successfully",
  "data": {
    "bom": {
      "id": 1,
      "bomRef": "BOM-MEJA-001-2025-001",
      "version": 2,
      "quantity": 1.5,
      "description": "Updated BOM description",
      "updatedAt": "2025-09-22T14:30:00Z"
    },
    "revisionCreated": true,
    "previousVersion": 1
  }
}
```

---

### 8. Delete BOM (Soft Delete)

**Endpoint**: `DELETE /bom/{id}`

**Description**: Soft deletes a BOM (marks as inactive)

**Path Parameters**:
- `id` (integer): BOM ID

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOM deleted successfully",
  "data": {
    "message": "BOM deleted successfully"
  }
}
```

---

### 9. Validate BOM for Manufacturing

**Endpoint**: `GET /bom/{id}/validate-manufacturing`

**Description**: Validates if BOM is ready for manufacturing

**Path Parameters**:
- `id` (integer): BOM ID

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOM is valid for manufacturing",
  "data": {
    "status": "valid",
    "validationResults": {
      "hasRequiredItems": true,
      "hasValidQuantities": true,
      "hasValidRates": true,
      "erpNextSynced": true,
      "isActive": true
    }
  }
}
```

**Error Response** (400):
```json
{
  "success": false,
  "message": "BOM validation failed",
  "error": "BOM has invalid quantities for manufacturing"
}
```

---

### 10. Legacy ERPNext BOM Creation

**Endpoint**: `POST /bom/erpnext`

**Description**: Creates BOM directly in ERPNext (legacy endpoint)

**Request Body**:
```json
{
  "item": "MEJA-KAYU-001",
  "company": "PT Furniture ABC",
  "quantity": 1,
  "isActive": 1,
  "isDefault": 1,
  "items": [
    {
      "itemCode": "KAYU-JATI-RAW",
      "qty": 2.0,
      "rate": 1500000,
      "uom": "m3"
    }
  ],
  "withOperations": false
}
```

**Success Response** (200):
```json
{
  "success": true,
  "message": "BOM created and submitted successfully",
  "data": {
    "bomName": "BOM-MEJA-KAYU-001-001",
    "item": "MEJA-KAYU-001",
    "company": "PT Furniture ABC"
  }
}
```

---

## 📊 Data Models

### BOM Model
```json
{
  "id": "integer (Primary Key)",
  "bomRef": "string (Unique Reference)",
  "companyId": "integer (Foreign Key to Company)",
  "finishedGoodItem": "string (Item Code)",
  "finishedGoodItemName": "string (Display Name)",
  "quantity": "float (Production Quantity)",
  "uom": "string (Unit of Measure)",
  "totalCost": "float (Calculated Total Cost)",
  "isDefault": "boolean",
  "isActive": "boolean",
  "status": "string (Active/Inactive/Draft)",
  "description": "text",
  "notes": "text",
  "erpNextSynced": "boolean",
  "erpNextBOMName": "string",
  "version": "integer",
  "createdBy": "integer (User ID)",
  "updatedBy": "integer (User ID)",
  "createdAt": "datetime",
  "updatedAt": "datetime"
}
```

### BOM Item Model
```json
{
  "id": "integer (Primary Key)",
  "bomId": "integer (Foreign Key to BOM)",
  "itemCode": "string (Material Item Code)",
  "itemName": "string (Display Name)",
  "quantity": "float (Required Quantity)",
  "uom": "string (Unit of Measure)",
  "rate": "float (Cost per Unit)",
  "amount": "float (Total Amount)",
  "description": "text",
  "createdAt": "datetime",
  "updatedAt": "datetime"
}
```

### BOM Revision Model
```json
{
  "id": "integer (Primary Key)",
  "bomId": "integer (Foreign Key to BOM)",
  "version": "integer (Revision Version)",
  "changes": "json (Change Details)",
  "notes": "text (Revision Notes)",
  "createdBy": "integer (User ID)",
  "createdAt": "datetime"
}
```

---

## 🔐 Authentication & Authorization

### Required Roles
- **Recorder**: Can create, read, and update BOMs
- **Manager**: Full access to all BOM operations
- **Admin**: System administration access

### JWT Token Structure
```json
{
  "user_id": 123,
  "role": "recorder",
  "company_id": 1,
  "permissions": ["bom:read", "bom:create", "bom:update"]
}
```

---

## ⚠️ Error Handling

### Common HTTP Status Codes

| Status Code | Description | Example |
|-------------|-------------|---------|
| 200 | OK | Successful GET, PUT operations |
| 201 | Created | Successful POST operations |
| 400 | Bad Request | Invalid input data |
| 401 | Unauthorized | Missing or invalid authentication |
| 403 | Forbidden | Insufficient permissions |
| 404 | Not Found | BOM or resource not found |
| 500 | Internal Server Error | Server-side errors |
| 501 | Not Implemented | Legacy endpoints |

### Error Response Format
```json
{
  "success": false,
  "message": "Human readable error message",
  "error": "Technical error details",
  "timestamp": "2025-09-22T10:30:00Z",
  "path": "/api/bom/1"
}
```

---

## 🔄 Workflow Integration

### Manufacturing Workflow Trigger
When a BOM is created with `targetProductionQty`, the system automatically triggers manufacturing workflow:

1. **BOM Creation** → Database record created
2. **ERPNext Sync** → BOM synchronized to ERPNext
3. **Manufacturing Trigger** → Work Order creation initiated
4. **Material Planning** → Raw material requirements calculated
5. **Stock Allocation** → Materials reserved for production

### ERPNext Integration
- **Automatic Sync**: All BOMs are automatically synced to ERPNext
- **Bidirectional Updates**: Changes in ERPNext reflect in local database
- **Fallback Support**: System works even if ERPNext is unavailable

---

## 📈 Performance Considerations

### Optimization Features
- **Database Indexing**: Optimized queries for company and item lookups
- **Caching**: Frequently accessed BOMs cached for faster retrieval
- **Batch Processing**: Multiple BOM operations handled efficiently
- **Pagination**: Large result sets paginated automatically

### Rate Limiting
- **API Calls**: 1000 requests per hour per user
- **BOM Creation**: 50 BOMs per hour per user
- **Bulk Operations**: 10 bulk operations per hour per user

---

## 🧪 Testing Examples

### cURL Examples

#### Create BOM
```bash
curl -X POST "http://localhost:8080/api/bom" \
  -H "Authorization: Bearer your_jwt_token" \
  -H "Content-Type: application/json" \
  -d '{
    "companyId": 1,
    "finishedGoodItem": "TEST-ITEM-001",
    "quantity": 1.0,
    "items": [
      {
        "itemCode": "RAW-MAT-001",
        "quantity": 2.0,
        "rate": 1000
      }
    ]
  }'
```

#### Get Company BOMs
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/1?activeOnly=true" \
  -H "Authorization: Bearer your_jwt_token"
```

### Postman Collection
Import the included Postman collection for complete API testing:
- File: `bom-management-api.postman_collection.json`
- Environment: `bom-api-environment.postman_environment.json`

---

## 📋 Migration Guide

### From Legacy ERPNext-only to Database-driven

1. **Data Export**: Export existing BOMs from ERPNext
2. **Database Migration**: Run BOM table creation migration
3. **Data Import**: Import existing BOMs to local database
4. **Sync Verification**: Verify ERPNext synchronization
5. **Endpoint Update**: Update API calls to new endpoints

### Migration Commands
```bash
# Run BOM tables migration
go run database/migration_add_bom_tables.go

# Import existing ERPNext BOMs
go run cmd/migration/import_erpnext_boms.go

# Verify data integrity
go run cmd/migration/verify_bom_data.go
```

---

## 🛠️ Development Setup

### Prerequisites
- Go 1.19+
- MySQL 8.0+
- ERPNext instance (for integration)

### Environment Variables
```bash
DB_HOST=localhost
DB_PORT=3306
DB_NAME=finance_manager
DB_USER=root
DB_PASSWORD=your_password

ERPNEXT_URL=https://your-erpnext-instance.com
ERPNEXT_API_KEY=your_api_key
ERPNEXT_API_SECRET=your_api_secret

JWT_SECRET=your_jwt_secret
```

### Running the Application
```bash
# Install dependencies
go mod tidy

# Run migrations
go run database/migrate.go

# Start the server
go run cmd/app/main.go
```

---

## 📞 Support

### Documentation Issues
- GitHub Issues: [Project Issues](https://github.com/your-repo/issues)
- Email Support: developer@yourcompany.com

### API Status
- Health Check: `GET /api/health`
- Version Info: `GET /api/version`
- API Documentation: `GET /api/docs`

---

**Last Updated**: September 22, 2025  
**API Version**: v1.0  
**Documentation Version**: 1.0.0
