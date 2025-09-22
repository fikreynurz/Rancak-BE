# Asset Management API Documentation

## Overview

The Asset Management API provides endpoints to retrieve asset information from ERPNext. This API is designed to give the frontend team access to asset data for displaying and managing assets in the application.

## Base URL

The Asset API is accessible through two base URLs:

```
http://localhost:8080/assets          (Direct access)
http://localhost:8080/api/assets      (API group access)
```

Both URLs provide the same functionality. Use whichever pattern fits your application's needs.

## Authentication

All asset endpoints **require authentication** via JWT token in the Authorization header:

```
Authorization: Bearer YOUR_JWT_TOKEN
```

The JWT token must be obtained through the GTIP authentication system. Users can only access assets belonging to their own company.

## Endpoints

### 1. Get Assets List

Retrieve a list of assets with optional filtering and pagination.

**Endpoint:** `GET /api/assets`

**Query Parameters:**

| Parameter | Type | Description | Default | Example |
|-----------|------|-------------|---------|---------|
| `limit_start` | integer | Offset for pagination | 0 | `limit_start=0` |
| `limit_page_length` | integer | Number of items per page (max: 1000) | 20 | `limit_page_length=50` |
| `company` | string | Filter by company name (automatically set to user's company) | - | `company=PT. Darkness kegelapan` |
| `search` | string | Search term for asset name, item code, or item name | - | `search=retra` |
| `fields` | string | Custom fields to retrieve (JSON array format) | Default fields | `fields=["name","asset_name","item_code"]` |
| `filters` | string | Custom filters (ERPNext filter format) | - | `filters=[["status","=","Partially Depreciated"]]` |
| `summary` | boolean | Return simplified asset summary | false | `summary=true` |

**Security Note:** All asset endpoints automatically filter results to show only assets belonging to the authenticated user's company. The `company` parameter is overridden for security purposes.

**Authentication Required:** All endpoints require a valid JWT token in the Authorization header.

**Example Requests:**

```bash
# Get first 20 assets (both patterns work) - requires authentication
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/assets"
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/api/assets"

# Get assets with pagination
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/assets?limit_start=0&limit_page_length=10"
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/api/assets?limit_start=0&limit_page_length=10"

# Search for assets (company filter automatically applied)
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/assets?search=retra"
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/api/assets?search=retra"

# Get asset summaries (this is what your Flutter app is calling)
GET /assets/summaries
GET /api/assets/summaries

# Custom fields and filters
GET /assets?fields=["name","asset_name","status"]&filters=[["status","=","Partially Depreciated"]]
GET /api/assets?fields=["name","asset_name","status"]&filters=[["status","=","Partially Depreciated"]]
```

**Response Format:**

```json
{
  "success": true,
  "message": "Assets retrieved successfully",
  "data": {
    "data": [
      {
        "name": "ACC-ASS-2025-00001",
        "asset_name": "ITEM-PDK-8715",
        "item_code": "ITEM-PDK-8715",
        "item_name": "retra",
        "company": "PT. Darkness kegelapan",
        "asset_category": "Asset Items - PDK",
        "location": "Rancak - Kantor",
        "status": "Partially Depreciated",
        "total_asset_cost": 19990.0,
        "value_after_depreciation": 19976.57,
        "purchase_date": "2025-09-18"
      }
    ]
  }
}
```

### 2. Get Asset Details

Retrieve detailed information about a specific asset.

**Endpoint:** `GET /api/assets/{assetName}`

**Path Parameters:**

| Parameter | Type | Description | Required |
|-----------|------|-------------|----------|
| `assetName` | string | Asset name/ID (e.g., ACC-ASS-2025-00002) | Yes |

**Example Request:**

```bash
GET /api/assets/ACC-ASS-2025-00002
```

**Response Format:**

```json
{
  "success": true,
  "message": "Asset details retrieved successfully",
  "data": {
    "data": {
      "name": "ACC-ASS-2025-00002",
      "owner": "Administrator",
      "creation": "2025-09-18 16:04:37.393915",
      "modified": "2025-09-19 09:25:51.679547",
      "modified_by": "Administrator",
      "docstatus": 1,
      "idx": 0,
      "company": "PT. Darkness kegelapan",
      "item_code": "ITEM-PDK-8715",
      "item_name": "retra",
      "asset_owner": "",
      "is_existing_asset": 0,
      "is_composite_asset": 0,
      "naming_series": "ACC-ASS-.YYYY.-",
      "asset_name": "ITEM-PDK-8715",
      "asset_category": "Asset Items - PDK",
      "location": "Rancak - Kantor",
      "purchase_invoice": "ACC-PINV-2025-00026",
      "purchase_invoice_item": "rr309a3pao",
      "purchase_date": "2025-09-18",
      "available_for_use_date": "2025-09-18",
      "gross_purchase_amount": 19990.0,
      "asset_quantity": 1,
      "additional_asset_cost": 0.0,
      "total_asset_cost": 19990.0,
      "calculate_depreciation": 1,
      "opening_accumulated_depreciation": 0.0,
      "opening_number_of_booked_depreciations": 0,
      "is_fully_depreciated": 0,
      "depreciation_method": "Straight Line",
      "value_after_depreciation": 19990.0,
      "total_number_of_depreciations": 48,
      "frequency_of_depreciation": 1,
      "maintenance_required": 0,
      "status": "Partially Depreciated",
      "booked_fixed_asset": 0,
      "purchase_amount": 19990.0,
      "depr_entry_posting_status": "Successful",
      "doctype": "Asset",
      "finance_books": [
        {
          "name": "rrm6tve8cu",
          "owner": "Administrator",
          "creation": "2025-09-18 16:04:37.393915",
          "modified": "2025-09-18 16:04:37.858240",
          "modified_by": "Administrator",
          "docstatus": 1,
          "idx": 1,
          "depreciation_method": "Straight Line",
          "total_number_of_depreciations": 48,
          "total_number_of_booked_depreciations": 1,
          "daily_prorata_based": 0,
          "shift_based": 0,
          "frequency_of_depreciation": 1,
          "depreciation_start_date": "2025-09-18",
          "salvage_value_percentage": 0.0,
          "expected_value_after_useful_life": 0.0,
          "value_after_depreciation": 19976.57,
          "rate_of_depreciation": 0.0,
          "parent": "ACC-ASS-2025-00002",
          "parentfield": "finance_books",
          "parenttype": "Asset",
          "doctype": "Asset Finance Book"
        }
      ]
    }
  }
}
```

### 3. Get Assets by Company

Retrieve assets filtered by a specific company with pagination.

**Endpoint:** `GET /api/assets/company/{company}`

**Path Parameters:**

| Parameter | Type | Description | Required |
|-----------|------|-------------|----------|
| `company` | string | Company name | Yes |

**Query Parameters:**

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `limit` | integer | Number of items per page (max: 1000) | 20 |
| `offset` | integer | Offset for pagination | 0 |

**Example Request:**

```bash
GET /api/assets/company/PT. Darkness kegelapan?limit=10&offset=0
```

**Response Format:**

Same as the general assets list response.

### 4. Search Assets

Search for assets by name, item code, or item name with optional company filtering.

**Endpoint:** `GET /api/assets/search`

**Query Parameters:**

| Parameter | Type | Description | Required |
|-----------|------|-------------|----------|
| `q` | string | Search query | Yes |
| `company` | string | Filter by company name | No |
| `limit` | integer | Number of items per page (max: 1000) | No (default: 20) |
| `offset` | integer | Offset for pagination | No (default: 0) |

**Example Request:**

```bash
GET /api/assets/search?q=retra&company=PT. Darkness kegelapan&limit=10
```

**Response Format:**

Same as the general assets list response.

### 5. Get Asset Summaries

Retrieve simplified asset information for listing views.

**Endpoint:** `GET /api/assets/summaries`

**Query Parameters:**

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `limit_start` | integer | Offset for pagination | 0 |
| `limit_page_length` | integer | Number of items per page (max: 1000) | 20 |
| `company` | string | Filter by company name | - |
| `filters` | string | Custom filters (ERPNext filter format) | - |

**Example Request:**

```bash
GET /api/assets/summaries?limit_page_length=10&company=PT. Darkness kegelapan
```

**Response Format:**

```json
{
  "success": true,
  "message": "Asset summaries retrieved successfully",
  "data": {
    "data": [
      {
        "name": "ACC-ASS-2025-00002",
        "asset_name": "ITEM-PDK-8715",
        "item_code": "ITEM-PDK-8715",
        "item_name": "retra",
        "company": "PT. Darkness kegelapan",
        "asset_category": "Asset Items - PDK",
        "location": "Rancak - Kantor",
        "status": "Partially Depreciated",
        "total_asset_cost": 19990.0,
        "value_after_depreciation": 19976.57,
        "purchase_date": "2025-09-18"
      }
    ]
  }
}
```

## Data Models

### Asset (Full)

```typescript
interface Asset {
  name: string;                                    // Asset ID/name
  owner: string;                                   // Owner user
  creation: string;                                // Creation timestamp (ERPNext format: YYYY-MM-DD HH:mm:ss.ffffff)
  modified: string;                                // Last modified timestamp (ERPNext format: YYYY-MM-DD HH:mm:ss.ffffff)
  modified_by: string;                             // Last modified by user
  docstatus: number;                               // Document status
  idx: number;                                     // Index
  company: string;                                 // Company name
  item_code: string;                               // Item code
  item_name: string;                               // Item name
  asset_owner: string;                             // Asset owner
  is_existing_asset: number;                       // 0 or 1
  is_composite_asset: number;                      // 0 or 1
  naming_series: string;                           // Naming series
  asset_name: string;                              // Asset name
  asset_category: string;                          // Asset category
  location: string;                                // Asset location
  purchase_invoice: string;                        // Purchase invoice reference
  purchase_invoice_item: string;                   // Purchase invoice item reference
  purchase_date: string;                           // Purchase date
  available_for_use_date: string;                  // Available for use date
  gross_purchase_amount: number;                   // Gross purchase amount
  asset_quantity: number;                          // Asset quantity
  additional_asset_cost: number;                   // Additional asset cost
  total_asset_cost: number;                        // Total asset cost
  calculate_depreciation: number;                  // 0 or 1
  opening_accumulated_depreciation: number;        // Opening accumulated depreciation
  opening_number_of_booked_depreciations: number; // Opening number of booked depreciations
  is_fully_depreciated: number;                    // 0 or 1
  depreciation_method: string;                     // Depreciation method
  value_after_depreciation: number;                // Value after depreciation
  total_number_of_depreciations: number;           // Total number of depreciations
  frequency_of_depreciation: number;               // Frequency of depreciation
  maintenance_required: number;                    // 0 or 1
  status: string;                                  // Asset status
  booked_fixed_asset: number;                      // 0 or 1
  purchase_amount: number;                         // Purchase amount
  depr_entry_posting_status: string;               // Depreciation entry posting status
  doctype: string;                                 // Document type
  finance_books: AssetFinanceBook[];               // Finance books array
}
```

### AssetFinanceBook

```typescript
interface AssetFinanceBook {
  name: string;                                    // Finance book name
  owner: string;                                   // Owner user
  creation: string;                                // Creation timestamp (ERPNext format: YYYY-MM-DD HH:mm:ss.ffffff)
  modified: string;                                // Last modified timestamp (ERPNext format: YYYY-MM-DD HH:mm:ss.ffffff)
  modified_by: string;                             // Last modified by user
  docstatus: number;                               // Document status
  idx: number;                                     // Index
  depreciation_method: string;                     // Depreciation method
  total_number_of_depreciations: number;           // Total number of depreciations
  total_number_of_booked_depreciations: number;    // Total number of booked depreciations
  daily_prorata_based: number;                     // 0 or 1
  shift_based: number;                             // 0 or 1
  frequency_of_depreciation: number;               // Frequency of depreciation
  depreciation_start_date: string;                 // Depreciation start date
  salvage_value_percentage: number;                // Salvage value percentage
  expected_value_after_useful_life: number;        // Expected value after useful life
  value_after_depreciation: number;                // Value after depreciation
  rate_of_depreciation: number;                    // Rate of depreciation
  parent: string;                                  // Parent asset name
  parentfield: string;                             // Parent field
  parenttype: string;                              // Parent type
  doctype: string;                                 // Document type
}
```

### AssetSummary

```typescript
interface AssetSummary {
  name: string;                      // Asset ID/name
  asset_name: string;                // Asset name
  item_code: string;                 // Item code
  item_name: string;                 // Item name
  company: string;                   // Company name
  asset_category: string;            // Asset category
  location: string;                  // Asset location
  status: string;                    // Asset status
  total_asset_cost: number;          // Total asset cost
  value_after_depreciation: number;  // Current value after depreciation (calculated)
  accumulated_depreciation: number;  // Total accumulated depreciation (calculated)
  purchase_date: string;             // Purchase date
}
```

## Error Handling

All endpoints return standardized error responses:

```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error information (in development mode)"
}
```

**Common HTTP Status Codes:**

- `200 OK` - Successful request
- `400 Bad Request` - Invalid request parameters
- `404 Not Found` - Asset not found
- `500 Internal Server Error` - Server error

## Usage Examples

### Frontend Implementation Examples

#### 1. Asset List Component

```typescript
// Fetch assets with pagination
const fetchAssets = async (page: number = 0, limit: number = 20, company?: string) => {
  try {
    const params = new URLSearchParams({
      limit_start: (page * limit).toString(),
      limit_page_length: limit.toString(),
    });
    
    if (company) {
      params.append('company', company);
    }
    
    const response = await fetch(`/api/assets?${params}`);
    const data = await response.json();
    
    if (data.success) {
      return data.data.data; // Array of assets
    } else {
      throw new Error(data.message);
    }
  } catch (error) {
    console.error('Failed to fetch assets:', error);
    throw error;
  }
};
```

#### 2. Asset Search Component

```typescript
// Search assets
const searchAssets = async (query: string, company?: string) => {
  try {
    const params = new URLSearchParams({
      q: query,
    });
    
    if (company) {
      params.append('company', company);
    }
    
    const response = await fetch(`/api/assets/search?${params}`);
    const data = await response.json();
    
    if (data.success) {
      return data.data.data;
    } else {
      throw new Error(data.message);
    }
  } catch (error) {
    console.error('Failed to search assets:', error);
    throw error;
  }
};
```

#### 3. Asset Detail Component

```typescript
// Fetch asset details
const fetchAssetDetail = async (assetName: string) => {
  try {
    const response = await fetch(`/api/assets/${encodeURIComponent(assetName)}`);
    const data = await response.json();
    
    if (data.success) {
      return data.data.data; // Asset object
    } else {
      throw new Error(data.message);
    }
  } catch (error) {
    console.error('Failed to fetch asset detail:', error);
    throw error;
  }
};
```

#### 4. Asset Summary List

```typescript
// Fetch asset summaries for dashboard
const fetchAssetSummaries = async (company?: string) => {
  try {
    const params = new URLSearchParams({
      limit_page_length: '50',
    });
    
    if (company) {
      params.append('company', company);
    }
    
    const response = await fetch(`/api/assets/summaries?${params}`);
    const data = await response.json();
    
    if (data.success) {
      return data.data.data; // Array of AssetSummary
    } else {
      throw new Error(data.message);
    }
  } catch (error) {
    console.error('Failed to fetch asset summaries:', error);
    throw error;
  }
};
```

## Notes for Frontend Team

1. **Data Source**: All asset data comes directly from ERPNext, so the API is a proxy to the ERPNext API.

2. **Caching**: Consider implementing client-side caching for asset data as it doesn't change frequently.

3. **Error Handling**: Always check the `success` field in the response before accessing `data`.

4. **Pagination**: Use `limit_start` and `limit_page_length` for pagination. The API supports up to 1000 items per page.

5. **Company Filtering**: When filtering by company, use the exact company name as it appears in ERPNext.

6. **Asset Names**: Asset names (IDs) typically follow the pattern `ACC-ASS-YYYY-NNNNN` (e.g., `ACC-ASS-2025-00002`).

7. **Date Formats**: Dates are returned in ISO format for detailed views and simple date strings (YYYY-MM-DD) for summaries.

8. **Status Values**: Common asset status values include:
   - "Partially Depreciated"
   - "Fully Depreciated"
   - "Disposed"
   - "In Use"

9. **Currency**: All monetary values are in the base currency of the company (typically IDR for Indonesian companies).

10. **Performance**: For listing views, prefer using the `/summaries` endpoint or the `summary=true` parameter to reduce payload size.

## Security and Authorization

The Asset Management API implements company-based access control to ensure data isolation:

### Authentication
- All endpoints require valid JWT authentication via the Authorization header
- Users must be authenticated through the GTIP system

### Company-Based Filtering
- All asset endpoints automatically filter results to show only assets belonging to the authenticated user's company
- Cross-company access is prevented at the API level
- Users cannot access assets from other companies, even if they know the asset names

### Access Control Rules
1. **Asset Lists**: Only assets from the user's company are returned
2. **Asset Details**: Access denied if asset belongs to different company
3. **Search Results**: Limited to user's company assets only
4. **Company Parameter**: Automatically overridden with user's company for security

## Testing

You can test the API endpoints using tools like Postman, curl, or directly in your browser for GET requests:

```bash
# Test basic asset list (requires authentication)
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/api/assets"

# Test asset detail (requires authentication)
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/api/assets/ACC-ASS-2025-00002"

# Test search (requires authentication)
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" "http://localhost:8080/api/assets/search?q=retra"
```

## Support

For any questions or issues with the Asset API, please contact the backend development team or create an issue in the project repository.