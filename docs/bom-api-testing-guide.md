# BOM API Testing Guide

## 📋 Overview

This guide provides comprehensive instructions for testing the BOM (Bill of Materials) Management API using various methods including Postman, cURL, and automated scripts.

## 📁 Documentation Files

The BOM API documentation includes the following files:

1. **bom-management-api.md** - Complete API reference with all endpoints
2. **bom-api-quick-start.md** - Quick start guide with practical examples
3. **bom-management-api.postman_collection.json** - Postman collection for API testing
4. **bom-api-environment.postman_environment.json** - Postman environment variables
5. **bom-api-testing-guide.md** - This testing guide

## 🚀 Getting Started

### Prerequisites

1. **Running Application**: Ensure the BOM API server is running
   ```bash
   go run cmd/app/main.go
   ```

2. **Database**: MySQL database with BOM tables migrated
3. **Authentication**: Valid user account for obtaining JWT tokens
4. **ERPNext**: (Optional) ERPNext instance for full integration testing

### Quick Health Check

Before testing, verify the API is running:

```bash
curl -X GET "http://localhost:8080/api/health"
```

Expected response:
```json
{
  "success": true,
  "message": "API is healthy",
  "timestamp": "2025-09-22T10:30:00Z"
}
```

## 🔧 Testing Methods

### 1. Postman Testing (Recommended)

#### Import Collection and Environment

1. **Import Collection**:
   - Open Postman
   - Click Import → Upload Files
   - Select `bom-management-api.postman_collection.json`

2. **Import Environment**:
   - Import `bom-api-environment.postman_environment.json`
   - Select "BOM API Environment" in environment dropdown

3. **Configure Variables**:
   - Update `base_url` if different from `http://localhost:8080/api`
   - Update `username` and `password` with valid credentials
   - Update `company_id` with your test company ID

#### Running Tests

1. **Authentication First**:
   ```
   Authentication → Login
   ```
   This will automatically set the JWT token for other requests.

2. **Create Test BOM**:
   ```
   BOM Management → Create BOM (Database + ERPNext)
   ```
   This will automatically save the BOM ID for other tests.

3. **Run Full Test Suite**:
   - Right-click on "BOM Management" folder
   - Select "Run collection"
   - Choose "BOM API Environment"
   - Click "Run BOM Management"

#### Test Execution Order

For best results, run tests in this order:

1. **Authentication → Login** ✅
2. **Create BOM (Database + ERPNext)** ✅ → Saves BOM ID
3. **Get BOM by ID** ✅
4. **Get BOMs by Company ID** ✅
5. **Get BOM by Finished Good Item** ✅
6. **Update BOM** ✅
7. **Validate BOM for Manufacturing** ✅
8. **Quick Create BOM (Recorder)** ✅
9. **Delete BOM (Soft Delete)** ✅ → Run last

### 2. cURL Testing

#### Authentication
```bash
# Login and capture token
TOKEN=$(curl -s -X POST "http://localhost:8080/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "recorder@company.com", "password": "your_password"}' | \
  jq -r '.data.token')

echo "Token: $TOKEN"
```

#### Create BOM
```bash
curl -X POST "http://localhost:8080/api/bom" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "companyId": 1,
    "finishedGoodItem": "TEST-ITEM-001",
    "finishedGoodItemName": "Test Item 001",
    "quantity": 1.0,
    "uom": "Unit",
    "description": "Test BOM untuk curl testing",
    "items": [
      {
        "itemCode": "RAW-MAT-001",
        "itemName": "Raw Material 001",
        "quantity": 2.0,
        "uom": "kg",
        "rate": 10000
      }
    ]
  }' | jq '.'
```

#### Get Company BOMs
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/1?activeOnly=true" \
  -H "Authorization: Bearer $TOKEN" | jq '.data.boms[] | {id, item: .finishedGoodItem, cost: .totalCost}'
```

### 3. Automated Script Testing

#### Bash Test Script (Linux/Mac)
```bash
#!/bin/bash
# bom-api-test.sh

BASE_URL="http://localhost:8080/api"
USERNAME="recorder@company.com"
PASSWORD="your_password"

echo "🧪 Starting BOM API Tests..."

# 1. Login
echo "1. Authenticating..."
TOKEN=$(curl -s -X POST "$BASE_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\": \"$USERNAME\", \"password\": \"$PASSWORD\"}" | \
  jq -r '.data.token')

if [ "$TOKEN" != "null" ]; then
  echo "✅ Authentication successful"
else
  echo "❌ Authentication failed"
  exit 1
fi

# 2. Create BOM
echo "2. Creating test BOM..."
BOM_RESPONSE=$(curl -s -X POST "$BASE_URL/bom" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "companyId": 1,
    "finishedGoodItem": "SCRIPT-TEST-001",
    "quantity": 1.0,
    "items": [{"itemCode": "RAW-001", "quantity": 1.0, "rate": 1000}]
  }')

BOM_ID=$(echo $BOM_RESPONSE | jq -r '.data.bom.id')
if [ "$BOM_ID" != "null" ]; then
  echo "✅ BOM created with ID: $BOM_ID"
else
  echo "❌ BOM creation failed"
  echo $BOM_RESPONSE | jq '.error'
fi

# 3. Get BOM
echo "3. Retrieving BOM..."
GET_RESPONSE=$(curl -s -X GET "$BASE_URL/bom/$BOM_ID" \
  -H "Authorization: Bearer $TOKEN")

if echo $GET_RESPONSE | jq -e '.success' > /dev/null; then
  echo "✅ BOM retrieved successfully"
else
  echo "❌ BOM retrieval failed"
fi

# 4. Update BOM
echo "4. Updating BOM..."
UPDATE_RESPONSE=$(curl -s -X PUT "$BASE_URL/bom/$BOM_ID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"notes": "Updated by test script"}')

if echo $UPDATE_RESPONSE | jq -e '.success' > /dev/null; then
  echo "✅ BOM updated successfully"
else
  echo "❌ BOM update failed"
fi

# 5. Cleanup - Delete BOM
echo "5. Cleaning up..."
DELETE_RESPONSE=$(curl -s -X DELETE "$BASE_URL/bom/$BOM_ID" \
  -H "Authorization: Bearer $TOKEN")

if echo $DELETE_RESPONSE | jq -e '.success' > /dev/null; then
  echo "✅ BOM deleted successfully"
else
  echo "❌ BOM deletion failed"
fi

echo "🎉 Test completed!"
```

#### PowerShell Test Script (Windows)
```powershell
# bom-api-test.ps1

$BaseUrl = "http://localhost:8080/api"
$Username = "recorder@company.com"
$Password = "your_password"

Write-Host "🧪 Starting BOM API Tests..." -ForegroundColor Green

# 1. Login
Write-Host "1. Authenticating..." -ForegroundColor Yellow
$loginBody = @{
    username = $Username
    password = $Password
} | ConvertTo-Json

$loginResponse = Invoke-RestMethod -Uri "$BaseUrl/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
$token = $loginResponse.data.token

if ($token) {
    Write-Host "✅ Authentication successful" -ForegroundColor Green
} else {
    Write-Host "❌ Authentication failed" -ForegroundColor Red
    exit 1
}

$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

# 2. Create BOM
Write-Host "2. Creating test BOM..." -ForegroundColor Yellow
$bomBody = @{
    companyId = 1
    finishedGoodItem = "PS-SCRIPT-TEST-001"
    quantity = 1.0
    items = @(
        @{
            itemCode = "RAW-001"
            quantity = 1.0
            rate = 1000
        }
    )
} | ConvertTo-Json -Depth 3

$bomResponse = Invoke-RestMethod -Uri "$BaseUrl/bom" -Method Post -Body $bomBody -Headers $headers
$bomId = $bomResponse.data.bom.id

if ($bomId) {
    Write-Host "✅ BOM created with ID: $bomId" -ForegroundColor Green
} else {
    Write-Host "❌ BOM creation failed" -ForegroundColor Red
}

# 3. Get BOM
Write-Host "3. Retrieving BOM..." -ForegroundColor Yellow
$getResponse = Invoke-RestMethod -Uri "$BaseUrl/bom/$bomId" -Method Get -Headers @{"Authorization" = "Bearer $token"}

if ($getResponse.success) {
    Write-Host "✅ BOM retrieved successfully" -ForegroundColor Green
} else {
    Write-Host "❌ BOM retrieval failed" -ForegroundColor Red
}

Write-Host "🎉 Test completed!" -ForegroundColor Green
```

## 📊 Test Data Templates

### Basic BOM Test Data
```json
{
  "companyId": 1,
  "finishedGoodItem": "TEST-PRODUCT-001",
  "finishedGoodItemName": "Test Product 001",
  "quantity": 1.0,
  "uom": "Unit",
  "description": "Test BOM for API validation",
  "isDefault": true,
  "isActive": true,
  "items": [
    {
      "itemCode": "TEST-RAW-001",
      "itemName": "Test Raw Material 001",
      "quantity": 2.0,
      "uom": "kg",
      "rate": 5000,
      "description": "Primary raw material"
    },
    {
      "itemCode": "TEST-RAW-002", 
      "itemName": "Test Raw Material 002",
      "quantity": 1.5,
      "uom": "liter",
      "rate": 3000,
      "description": "Secondary raw material"
    }
  ],
  "notes": "Test BOM created for API validation"
}
```

### Complex BOM Test Data
```json
{
  "companyId": 1,
  "finishedGoodItem": "COMPLEX-PRODUCT-001",
  "finishedGoodItemName": "Complex Product with Multiple Components",
  "quantity": 1.0,
  "uom": "Unit",
  "description": "Complex BOM with multiple raw materials and varying rates",
  "isDefault": true,
  "isActive": true,
  "items": [
    {
      "itemCode": "STEEL-SHEET-001",
      "itemName": "Steel Sheet Grade A",
      "quantity": 3.5,
      "uom": "sqm",
      "rate": 150000,
      "description": "High grade steel for frame"
    },
    {
      "itemCode": "ALUMINUM-ROD-001",
      "itemName": "Aluminum Rod 10mm",
      "quantity": 2.0,
      "uom": "meter",
      "rate": 25000,
      "description": "Aluminum rod for connections"
    },
    {
      "itemCode": "PAINT-PRIMER-001",
      "itemName": "Anti-rust Primer Paint",
      "quantity": 0.5,
      "uom": "liter",
      "rate": 45000,
      "description": "Primer paint for metal coating"
    },
    {
      "itemCode": "BOLT-SET-001",
      "itemName": "Bolt and Nut Set M10",
      "quantity": 50,
      "uom": "set",
      "rate": 2500,
      "description": "Standard bolts for assembly"
    },
    {
      "itemCode": "LABOR-WELDING-001",
      "itemName": "Welding Labor Cost",
      "quantity": 4.0,
      "uom": "hour",
      "rate": 75000,
      "description": "Professional welding service"
    }
  ],
  "notes": "Complex product requiring multiple materials and labor"
}
```

### Quick Create BOM Test Data
```json
{
  "item": "QUICK-PRODUCT-001",
  "itemName": "Quick Created Product",
  "company": "PT Test Manufacturing",
  "description": "Product created using quick BOM workflow",
  "quantity": 1.0,
  "baseOnPurchaseItems": true,
  "targetProductionQty": 10.0,
  "purchaseItems": [
    {
      "itemCode": "PURCHASE-RAW-001",
      "name": "Purchased Raw Material 001",
      "purchaseQty": 25.0,
      "uom": "kg",
      "estimatedRate": 8000
    },
    {
      "itemCode": "PURCHASE-RAW-002",
      "name": "Purchased Raw Material 002",
      "purchaseQty": 15.0,
      "uom": "liter",
      "estimatedRate": 12000
    }
  ],
  "createdByRecorder": true,
  "recorderNotes": "BOM created from purchase order POX-2025-001"
}
```

## 🔍 Validation and Error Testing

### Test Invalid Scenarios

1. **Missing Required Fields**:
```bash
curl -X POST "http://localhost:8080/api/bom" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"companyId": 1}' # Missing required fields
```

2. **Invalid Company ID**:
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/invalid" \
  -H "Authorization: Bearer $TOKEN"
```

3. **Non-existent BOM**:
```bash
curl -X GET "http://localhost:8080/api/bom/999999" \
  -H "Authorization: Bearer $TOKEN"
```

4. **Unauthorized Access**:
```bash
curl -X GET "http://localhost:8080/api/bom/1" # No token
```

### Expected Error Responses

#### 400 Bad Request
```json
{
  "success": false,
  "message": "Invalid input",
  "error": "Validation failed: Finished good item is required",
  "timestamp": "2025-09-22T10:30:00Z"
}
```

#### 401 Unauthorized
```json
{
  "success": false,
  "message": "User not authenticated",
  "error": "User ID not found in context",
  "timestamp": "2025-09-22T10:30:00Z"
}
```

#### 404 Not Found
```json
{
  "success": false,
  "message": "BOM not found",
  "error": "BOM with given ID does not exist",
  "timestamp": "2025-09-22T10:30:00Z"
}
```

## 📈 Performance Testing

### Load Testing with Apache Bench
```bash
# Test BOM retrieval performance
ab -n 100 -c 10 \
   -H "Authorization: Bearer $TOKEN" \
   "http://localhost:8080/api/bom/company/id/1"

# Test BOM creation performance (limited)
ab -n 10 -c 2 -p bom-data.json -T "application/json" \
   -H "Authorization: Bearer $TOKEN" \
   "http://localhost:8080/api/bom"
```

### Concurrent Testing Script
```bash
#!/bin/bash
# concurrent-test.sh

for i in {1..10}; do
  curl -X GET "http://localhost:8080/api/bom/company/id/1" \
    -H "Authorization: Bearer $TOKEN" > /dev/null 2>&1 &
done
wait
echo "Concurrent test completed"
```

## 🐛 Debugging and Troubleshooting

### Common Issues and Solutions

1. **JWT Token Expired**:
   - Re-authenticate to get new token
   - Check token expiration time

2. **Database Connection Issues**:
   - Verify MySQL server is running
   - Check database connection string

3. **ERPNext Sync Failed**:
   - Check ERPNext server connectivity
   - Verify API credentials

4. **Permission Denied**:
   - Ensure user has proper role assignments
   - Check company access permissions

### Debug Mode Testing

Enable debug mode for detailed logs:
```bash
DEBUG=true go run cmd/app/main.go
```

### Log Analysis
```bash
# Monitor BOM operations
tail -f logs/bom-operations.log | grep "BOM"

# Monitor API requests
tail -f logs/api-requests.log

# Monitor ERPNext sync
tail -f logs/erpnext-sync.log
```

## 📋 Test Checklist

### Pre-Testing Checklist
- [ ] Application server running
- [ ] Database migrated and accessible
- [ ] Test user account created
- [ ] ERPNext instance configured (if testing integration)
- [ ] Postman collection imported
- [ ] Environment variables configured

### Core Functionality Tests
- [ ] User authentication works
- [ ] BOM creation (database + ERPNext)
- [ ] BOM retrieval by ID
- [ ] BOM retrieval by company
- [ ] BOM retrieval by finished good item
- [ ] BOM update operations
- [ ] BOM soft deletion
- [ ] BOM validation for manufacturing

### Recorder Workflow Tests
- [ ] Quick BOM creation
- [ ] Purchase items auto-calculation
- [ ] Recorder notes functionality
- [ ] Manufacturing workflow trigger

### Legacy Compatibility Tests
- [ ] ERPNext-only BOM creation
- [ ] Legacy endpoint responses
- [ ] Migration compatibility

### Error Handling Tests
- [ ] Invalid input validation
- [ ] Authentication errors
- [ ] Authorization errors
- [ ] Resource not found errors
- [ ] Server error handling

### Performance Tests
- [ ] Response time under 1 second
- [ ] Concurrent request handling
- [ ] Large BOM data handling
- [ ] Database query optimization

## 🎯 Test Results Documentation

### Test Report Template
```markdown
# BOM API Test Results - [Date]

## Environment
- Server: [URL]
- Database: [MySQL Version]
- ERPNext: [Version/Status]

## Test Summary
- Total Tests: X
- Passed: X
- Failed: X
- Skipped: X

## Test Results
### Authentication
- [✅/❌] User login
- [✅/❌] JWT token validation

### BOM CRUD Operations
- [✅/❌] Create BOM
- [✅/❌] Read BOM
- [✅/❌] Update BOM
- [✅/❌] Delete BOM

### Performance
- Average Response Time: X ms
- Peak Response Time: X ms
- Throughput: X requests/second

## Issues Found
1. [Issue description]
2. [Issue description]

## Recommendations
1. [Recommendation]
2. [Recommendation]
```

---

## 📞 Support

For testing issues or questions:
- GitHub Issues: [Repository Issues](https://github.com/your-repo/issues)
- Email: api-support@yourcompany.com
- Slack: #bom-api-testing

---

**Happy Testing! 🧪**

Remember to test thoroughly in development before deploying to production.
