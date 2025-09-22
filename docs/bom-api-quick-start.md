# BOM API Quick Start Guide

## 🚀 Quick Start

This guide provides practical examples for getting started with the BOM Management API quickly.

## 📋 Prerequisites

1. **Authentication Token**: Obtain JWT token from login endpoint
2. **Company Setup**: Ensure your company is configured in the system
3. **Item Codes**: Have your finished goods and raw material item codes ready

## ⚡ Quick Examples

### 1. Create Your First BOM (5 minutes)

#### Step 1: Authenticate
```bash
curl -X POST "http://localhost:8080/api/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "username": "recorder@company.com",
    "password": "your_password"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": { "id": 5, "role": "recorder" }
  }
}
```

#### Step 2: Create Simple BOM
```bash
curl -X POST "http://localhost:8080/api/bom" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "companyId": 1,
    "finishedGoodItem": "CHAIR-WOOD-001",
    "finishedGoodItemName": "Kursi Kayu Jati",
    "quantity": 1.0,
    "uom": "Unit",
    "description": "BOM untuk kursi kayu jati standard",
    "items": [
      {
        "itemCode": "WOOD-TEAK-RAW",
        "itemName": "Kayu Jati Mentah",
        "quantity": 0.5,
        "uom": "m3",
        "rate": 2000000
      },
      {
        "itemCode": "SCREW-WOOD-001",
        "itemName": "Sekrup Kayu 5cm",
        "quantity": 20,
        "uom": "pcs",
        "rate": 500
      }
    ]
  }'
```

#### Step 3: Verify Creation
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/1" \
  -H "Authorization: Bearer your_token"
```

✅ **Success!** Your BOM is now created and synced to ERPNext.

---

### 2. Recorder Quick BOM (3 minutes)

Perfect for manufacturing recorders who need to create BOMs from purchase data:

```bash
curl -X POST "http://localhost:8080/api/bom/quick-create" \
  -H "Authorization: Bearer your_token" \
  -H "Content-Type: application/json" \
  -d '{
    "item": "TABLE-WOOD-002",
    "itemName": "Meja Kayu Mahoni 120cm",
    "company": "PT Furniture ABC",
    "description": "Meja makan kayu mahoni ukuran 120cm",
    "baseOnPurchaseItems": true,
    "targetProductionQty": 5.0,
    "purchaseItems": [
      {
        "itemCode": "WOOD-MAHOGANY-BOARD",
        "name": "Papan Kayu Mahoni",
        "purchaseQty": 10.0,
        "uom": "lembar",
        "estimatedRate": 150000
      },
      {
        "itemCode": "WOOD-GLUE",
        "name": "Lem Kayu",
        "purchaseQty": 2.0,
        "uom": "botol",
        "estimatedRate": 25000
      }
    ],
    "createdByRecorder": true,
    "recorderNotes": "BOM dibuat berdasarkan pembelian untuk order customer ABC"
  }'
```

🎯 **Auto-calculated**: System automatically calculates quantities per unit based on target production.

---

### 3. Get BOM Information

#### Get All BOMs for Company
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/1?activeOnly=true" \
  -H "Authorization: Bearer your_token"
```

#### Get Specific BOM
```bash
curl -X GET "http://localhost:8080/api/bom/123" \
  -H "Authorization: Bearer your_token"
```

#### Find BOM by Product
```bash
curl -X GET "http://localhost:8080/api/bom/finished-good?item=CHAIR-WOOD-001&companyId=1" \
  -H "Authorization: Bearer your_token"
```

---

### 4. Update Existing BOM

```bash
curl -X PUT "http://localhost:8080/api/bom/123" \
  -H "Authorization: Bearer your_token" \
  -H "Content-Type: application/json" \
  -d '{
    "quantity": 1.5,
    "description": "Updated untuk batch produksi baru",
    "notes": "Meningkatkan quantity karena waste factor"
  }'
```

---

## 🎯 Common Use Cases

### Manufacturing Company Workflow

1. **Recorder creates BOMs** from purchase transactions
2. **Manager reviews and approves** BOMs
3. **Production uses BOMs** for manufacturing
4. **Finance tracks costs** through BOM reports

### Daily Operations

#### Morning: Check Active BOMs
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/1?activeOnly=true" \
  -H "Authorization: Bearer $TOKEN" | jq '.data.boms[] | {item: .finishedGoodItem, cost: .totalCost, status: .status}'
```

#### During Production: Validate BOM
```bash
curl -X GET "http://localhost:8080/api/bom/123/validate-manufacturing" \
  -H "Authorization: Bearer $TOKEN"
```

#### End of Day: Update BOM Notes
```bash
curl -X PUT "http://localhost:8080/api/bom/123" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"notes": "Produksi hari ini: 10 unit, waste: 2%"}'
```

---

## 🔧 Environment Setup

### Local Development (Docker)
```bash
# Clone repository
git clone https://github.com/your-repo/finance-manager.git
cd finance-manager

# Start database
docker-compose up -d mysql

# Run migrations
go run database/migrate.go

# Start API server
go run cmd/app/main.go
```

### Production Environment
```bash
# Set environment variables
export DB_HOST=your-db-host
export DB_NAME=finance_manager
export ERPNEXT_URL=https://your-erpnext.com

# Run with production config
./finance-manager --env=production
```

---

## 📊 Monitoring & Debugging

### Health Check
```bash
curl -X GET "http://localhost:8080/api/health"
```

### API Status
```bash
curl -X GET "http://localhost:8080/api/version"
```

### BOM Statistics
```bash
curl -X GET "http://localhost:8080/api/bom/company/id/1" \
  -H "Authorization: Bearer $TOKEN" | \
  jq '{total: .data.totalCount, active: .data.activeCount, inactive: .data.inactiveCount}'
```

---

## ⚠️ Troubleshooting

### Common Issues

#### 1. Authentication Failed
```json
{
  "success": false,
  "message": "User not authenticated",
  "error": "User ID not found in context"
}
```
**Solution**: Check JWT token is valid and included in Authorization header.

#### 2. Invalid Company ID
```json
{
  "success": false,
  "message": "Invalid company ID",
  "error": "Company ID must be a number"
}
```
**Solution**: Ensure companyId is a valid integer.

#### 3. ERPNext Sync Failed
**Solution**: Check ERPNext connection and API credentials.

#### 4. BOM Validation Failed
```json
{
  "success": false,
  "message": "BOM validation failed",
  "error": "BOM has invalid quantities for manufacturing"
}
```
**Solution**: Check all quantities are positive numbers and items exist.

### Debug Mode
```bash
# Start server with debug logging
DEBUG=true go run cmd/app/main.go
```

### Check Application Logs
```bash
# View recent BOM operations
tail -f logs/bom-operations.log | grep "BOM"

# Check ERPNext sync status
tail -f logs/erpnext-sync.log
```

---

## 📱 Mobile/Frontend Integration

### JavaScript Example (React/Vue)
```javascript
// BOM API Client
class BOMApi {
  constructor(baseURL, token) {
    this.baseURL = baseURL;
    this.token = token;
  }

  async createBOM(bomData) {
    const response = await fetch(`${this.baseURL}/api/bom`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${this.token}`,
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(bomData)
    });
    return response.json();
  }

  async getCompanyBOMs(companyId, activeOnly = false) {
    const url = `${this.baseURL}/api/bom/company/id/${companyId}?activeOnly=${activeOnly}`;
    const response = await fetch(url, {
      headers: { 'Authorization': `Bearer ${this.token}` }
    });
    return response.json();
  }
}

// Usage
const bomApi = new BOMApi('http://localhost:8080', 'your_jwt_token');
const boms = await bomApi.getCompanyBOMs(1, true);
console.log('Active BOMs:', boms.data.boms);
```

### Flutter/Dart Example
```dart
class BOMService {
  final String baseUrl;
  final String token;
  
  BOMService(this.baseUrl, this.token);
  
  Future<Map<String, dynamic>> createBOM(Map<String, dynamic> bomData) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/bom'),
      headers: {
        'Authorization': 'Bearer $token',
        'Content-Type': 'application/json',
      },
      body: jsonEncode(bomData),
    );
    return jsonDecode(response.body);
  }
}
```

---

## 🔄 Migration from Legacy System

### From ERPNext-only to Database-driven

#### Step 1: Export Existing BOMs
```bash
# Export BOMs from ERPNext
curl -X GET "https://your-erpnext.com/api/resource/BOM" \
  -H "Authorization: token your_api_key:your_api_secret" > existing_boms.json
```

#### Step 2: Convert and Import
```bash
# Convert ERPNext format to new format
go run cmd/migration/convert_erpnext_boms.go --input=existing_boms.json --output=new_format_boms.json

# Import to database
go run cmd/migration/import_boms.go --file=new_format_boms.json
```

#### Step 3: Verify Migration
```bash
# Check imported BOMs count
curl -X GET "http://localhost:8080/api/bom/company/id/1" \
  -H "Authorization: Bearer $TOKEN" | jq '.data.totalCount'
```

---

## 📈 Performance Tips

### Batch Operations
```bash
# Get multiple BOMs efficiently
curl -X GET "http://localhost:8080/api/bom/company/id/1" \
  -H "Authorization: Bearer $TOKEN" | \
  jq '.data.boms[] | select(.isActive == true) | {id, item: .finishedGoodItem, cost: .totalCost}'
```

### Caching Strategy
- **Company BOMs**: Cached for 5 minutes
- **Individual BOM**: Cached for 15 minutes
- **BOM Validation**: Cached for 1 minute

### Rate Limiting
- **Standard Users**: 1000 requests/hour
- **Recorder Users**: 2000 requests/hour
- **Admin Users**: 5000 requests/hour

---

## 🎯 Next Steps

After completing this quick start:

1. **Explore Advanced Features**: BOM versioning, bulk operations
2. **Set up Monitoring**: Implement BOM cost tracking dashboards
3. **Integrate Manufacturing**: Connect BOMs to production workflows
4. **Custom Reports**: Build BOM cost analysis reports
5. **Mobile App**: Implement mobile BOM management

---

## 📚 Additional Resources

- **Complete API Documentation**: `/docs/bom-management-api.md`
- **Database Schema**: `/docs/database-schema.md`
- **ERPNext Integration**: `/docs/erpnext-integration-guide.md`
- **Troubleshooting Guide**: `/docs/troubleshooting.md`

---

**Happy Manufacturing! 🏭**

Need help? Contact our development team or check the full documentation for advanced features.
