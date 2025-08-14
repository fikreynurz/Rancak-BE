# User-Specific Company Query API

## Overview
Implementasi query company berdasarkan nama company milik user ID sesuai dengan token yang request. API ini memungkinkan user untuk mendapatkan informasi company yang spesifik berdasarkan authentication token mereka.

## Authentication
Semua endpoint memerlukan authentication token GTIP yang valid. Token akan diekstrak untuk mendapatkan `gt_ip_id` user yang kemudian digunakan untuk query company.

## Endpoints

### 1. Get Current User Company
```
GET /api/companies/current
```
**Description**: Mendapatkan company utama untuk user yang sedang login berdasarkan token authentication.

**Headers**:
```
Authorization: Bearer <GTIP_TOKEN>
```

**Response Success (200)**:
```json
{
  "company": {
    "company_id": 1,
    "name": "PT Example Company",
    "company_name": "PT Example Company",
    "abbr": "",
    "erp_next_id": "PT Example Company",
    "erp_next_synced": true,
    "business_type": "manufacturing",
    "maintain_stock": true,
    "enable_manufacturing": true,
    "gtip_id": "user123",
    "user_id": 1,
    "source": "database"
  },
  "message": "Primary company retrieved successfully"
}
```

### 2. Get Company for ERPNext Integration
```
GET /api/companies/erp-next
```
**Description**: Mendapatkan informasi company dengan format yang kompatibel untuk integrasi ERPNext berdasarkan user authentication token.

**Headers**:
```
Authorization: Bearer <GTIP_TOKEN>
```

**Response Success (200)**:
```json
{
  "company": {
    "company_id": 1,
    "name": "PT Example Company",
    "company_name": "PT Example Company",
    "abbr": "PEB",
    "erp_next_id": "PT Example Company",
    "erp_next_synced": true,
    "business_type": "manufacturing",
    "maintain_stock": true,
    "enable_manufacturing": true,
    "gtip_id": "user123",
    "user_id": 1,
    "source": "database",
    "default_currency": "IDR",
    "country": "Indonesia",
    "erp_next_data": {
      "name": "PT Example Company",
      "company_name": "PT Example Company",
      "abbr": "PEB",
      "default_currency": "IDR",
      "country": "Indonesia",
      "gtip_user_id": "user123"
    }
  },
  "user_gtip_id": "user123",
  "message": "Company information retrieved successfully for authenticated user"
}
```

### 3. Get All User Companies with ERPNext Data
```
GET /api/companies/all-erp-next
```
**Description**: Mendapatkan semua company yang dimiliki user berdasarkan authentication token.

**Headers**:
```
Authorization: Bearer <GTIP_TOKEN>
```

**Response Success (200)**:
```json
{
  "companies": [
    {
      "company_id": 1,
      "name": "PT Example Company",
      "company_name": "PT Example Company",
      "abbr": "",
      "erp_next_id": "PT Example Company",
      "erp_next_synced": true,
      "business_type": "manufacturing",
      "maintain_stock": true,
      "enable_manufacturing": true,
      "gtip_id": "user123",
      "user_id": 1,
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    }
  ],
  "count": 1,
  "user_gtip_id": "user123",
  "message": "User companies retrieved successfully"
}
```

## Implementation Details

### Service Layer Architecture

#### 1. TransactionService Methods
- `GetCompanyByUserID(userGTIPID string)`: Query company berdasarkan User.GTIPID atau Company.GTIPID
- `GetUserCompanies(userGTIPID string)`: Query semua companies untuk user tertentu
- `GetERPNextCompanyByUser(userGTIPID string)`: Integrasi dengan ERPNext untuk data company

#### 2. ERPNext Service Integration
- `GetCompanyByUser(userID string)`: Query company dari ERPNext berdasarkan custom field `gtip_user_id`
- `GetUserCompanies(userID string)`: Query semua companies dari ERPNext untuk user

#### 3. Database Query Logic
```go
// Primary query by User ID relation
result := s.db.Where("user_id = ?", userID).First(&company)

// Fallback query by GTIP ID direct
if result.Error != nil {
    result = s.db.Where("gtipid = ?", userID).First(&company)
}
```

### Authentication Flow
1. Middleware mengekstrak GTIP token dari Authorization header
2. Token di-parse untuk mendapatkan `gt_ip_id` user
3. `gt_ip_id` disimpan dalam Gin context dengan key `models.GtipUserIDKey`
4. Handler mengambil `gt_ip_id` dari context: `gtipID, exists := c.Get(models.GtipUserIDKey)`
5. Service menggunakan `gt_ip_id` untuk query database

### ERPNext Integration Features
- Auto-creation supplier/customer jika belum ada
- Dynamic warehouse name generation
- Fallback mechanism jika ERPNext tidak tersedia
- Enhanced response dengan data from both database dan ERPNext

## Error Responses

### 401 Unauthorized
```json
{
  "error": "User not authenticated"
}
```

### 404 Not Found
```json
{
  "error": "Company not found for user: <user_id>"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to fetch companies: <error_details>"
}
```

## Usage Examples

### Frontend Integration
```javascript
// Get current user company
const getCurrentCompany = async () => {
  const response = await fetch('/api/companies/current', {
    headers: {
      'Authorization': `Bearer ${gtipToken}`
    }
  });
  const data = await response.json();
  return data.company;
};

// Get company for ERPNext operations
const getERPNextCompany = async () => {
  const response = await fetch('/api/companies/erp-next', {
    headers: {
      'Authorization': `Bearer ${gtipToken}`
    }
  });
  const data = await response.json();
  return data.company;
};
```

### Backend Integration
```go
// Example usage dalam transaction processing
func (s *TransactionService) ProcessTransaction(userGTIPID string) error {
    // Get user's company
    company, err := s.GetCompanyByUserID(userGTIPID)
    if err != nil {
        return err
    }
    
    // Get ERPNext company data if needed
    erpNextCompany, err := s.GetERPNextCompanyByUser(userGTIPID)
    if err != nil {
        log.Printf("ERPNext data not available: %v", err)
        // Continue with database company data
    }
    
    // Process transaction with company context
    return s.processWithCompany(company, erpNextCompany)
}
```

## Migration and Backward Compatibility

### Database Relations
- Existing `Company.UserID` tetap dipertahankan untuk backward compatibility
- `Company.GTIPID` digunakan sebagai primary identifier untuk user-company relation
- `User.GTIPID` digunakan untuk authentication dan authorization

### ERPNext Custom Field
Pastikan ERPNext Company doctype memiliki custom field:
- Field Name: `gtip_user_id`
- Field Type: Data
- Description: "GTIP User ID for company association"

## Security Considerations

1. **Token Validation**: Semua endpoint memvalidasi GTIP token
2. **User Isolation**: Query hanya mengembalikan company milik user yang authenticated
3. **Role-based Access**: Endpoint hanya tersedia untuk role Client
4. **Data Sanitization**: Response tidak mengandung sensitive data user lain

## Performance Optimizations

1. **Database Indexing**: Index pada `Company.GTIPID` dan `User.GTIPID`
2. **Preloading**: Efficient querying dengan GORM preload untuk relasi
3. **Fallback Logic**: Graceful degradation jika ERPNext tidak tersedia
4. **Caching**: Bisa ditambahkan Redis caching untuk frequent queries

## Testing

### Unit Tests
```go
func TestGetCompanyByUserID(t *testing.T) {
    // Test successful company retrieval
    // Test user not found
    // Test multiple companies
}

func TestGetERPNextCompanyByUser(t *testing.T) {
    // Test ERPNext integration
    // Test fallback mechanism
    // Test data enhancement
}
```

### Integration Tests
```bash
# Test dengan real GTIP token
curl -H "Authorization: Bearer <token>" http://localhost:8080/api/companies/current

# Test error cases
curl -H "Authorization: Bearer invalid_token" http://localhost:8080/api/companies/current
```
