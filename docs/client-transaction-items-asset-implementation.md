# Client Transaction Items Asset Support Implementation

## 📋 Overview

Dokumen ini menjelaskan implementasi penambahan field asset ke `client_transaction_items` table agar sesuai dengan `transaction_items` table.

## 🔄 Changes Made

### 1. Model Updates

**File**: `models/models.go`

Updated `ClientTransactionItem` struct to include asset fields:

```go
type ClientTransactionItem struct {
    Base
    TransactionID uint       `gorm:"column:transaction_id" json:"transactionId"`
    Name          string     `json:"name"`
    Quantity      float64    `json:"quantity"`
    Unit          string     `json:"unit"`
    Price         float64    `json:"price"`
    Discount      float64    `json:"discount"`
    Tax           float64    `json:"tax"`
    Total         float64    `json:"total"`
    Description   string     `json:"description"`
    ItemCode      string     `json:"itemCode"`
    RequiredBy    *time.Time `gorm:"column:required_by" json:"requiredBy"`
    
    // ✅ NEW: Asset-specific fields (same as TransactionItem)
    IsAsset            bool   `gorm:"column:is_asset;default:false" json:"isAsset"`
    AssetName          string `gorm:"column:asset_name" json:"assetName,omitempty"`
    AssetCategory      string `gorm:"column:asset_category" json:"assetCategory,omitempty"`
    UsefulLifeMonths   int    `gorm:"column:useful_life_months" json:"usefulLifeMonths,omitempty"`
    DepreciationMethod string `gorm:"column:depreciation_method" json:"depreciationMethod,omitempty"`
}
```

### 2. Database Migration

**File**: `database/migration_add_asset_fields_to_client_transaction_items.go`

Created new migration to add asset columns:

```go
func MigrationAddAssetFieldsToClientTransactionItems(db *gorm.DB) error {
    // Adds:
    // - is_asset (BOOLEAN DEFAULT FALSE)
    // - asset_name (VARCHAR(255) NULL)
    // - asset_category (VARCHAR(255) NULL)  
    // - useful_life_months (INT NULL)
    // - depreciation_method (VARCHAR(100) NULL)
}
```

**File**: `database/migrations.go`

Added migration to the migration chain:

```go
// Add asset-related fields to client_transaction_items table
if err := MigrationAddAssetFieldsToClientTransactionItems(db); err != nil {
    return err
}
```

### 3. Updated Existing Migration

**File**: `database/migration_create_client_transaction_items.go`

Updated the struct used in migration to include asset fields to prevent future conflicts.

## 🚀 How to Deploy

### Step 1: Run Migration

```bash
# The migration will run automatically when the app starts
go run ./cmd/app/main.go

# Or if you build first:
go build ./cmd/app/main.go
./main.exe
```

The migration is **safe** and **idempotent**:
- ✅ Checks if columns already exist before adding
- ✅ Uses transaction for atomic operations  
- ✅ Can be run multiple times safely
- ✅ Won't affect existing data

### Step 2: Verify Database Schema

After migration, your `client_transaction_items` table should have:

```sql
DESCRIBE client_transaction_items;
```

Expected new columns:
```
is_asset              | tinyint(1) | YES  |     | 0       |
asset_name           | varchar(255)| YES  |     | NULL    |
asset_category       | varchar(255)| YES  |     | NULL    |
useful_life_months   | int        | YES  |     | NULL    |
depreciation_method  | varchar(100)| YES  |     | NULL    |
```

### Step 3: Test API Endpoints

Test the client items API with asset support:

```bash
# Create client items with assets
POST /api/transactions/{id}/client-items
Content-Type: application/json

[
    {
        "name": "Laptop Dell",
        "quantity": 1,
        "unit": "Unit",
        "price": 15000000,
        "total": 15000000,
        "description": "Laptop untuk development",
        "itemCode": "LAPTOP-DELL-001",
        "isAsset": true,
        "assetName": "Laptop Dell - Dev Team #001",
        "usefulLifeMonths": 48,
        "depreciationMethod": "Straight Line"
    },
    {
        "name": "Kertas A4",
        "quantity": 10,
        "unit": "Rim", 
        "price": 50000,
        "total": 500000,
        "description": "Supplies kantor",
        "itemCode": "PAPER-A4-001",
        "isAsset": false
    }
]
```

## 📊 Data Compatibility

### Existing Data
- ✅ **Safe**: All existing `client_transaction_items` records remain intact
- ✅ **Default Values**: New asset fields will have default values:
  - `is_asset` = `false`
  - Other fields = `NULL`

### New Features Available

1. **Client Asset Input**: Clients can now specify asset information upfront
2. **Consistent Model**: Same structure as `transaction_items` for consistency
3. **Forward Compatibility**: Recorder can copy asset info from client items to transaction items

## 🔄 Workflow Impact

### Before (Client → Recorder → ERPNext)

```
Client creates transaction with basic items
↓
Recorder adds detailed item information 
↓
ERPNext sync with Purchase Invoice + Asset creation
```

### After (Enhanced Client Input)

```
Client creates transaction with FULL item info (including assets)
↓
Recorder reviews/validates/modifies item information
↓  
ERPNext sync with Purchase Invoice + Asset creation
```

## 🎯 Benefits

1. **Better Client Experience**: Clients can specify complete item details including assets
2. **Reduced Recorder Work**: Less manual input required from recorder
3. **Early Asset Planning**: Asset information captured at transaction creation
4. **Data Consistency**: Same field structure across client and transaction items
5. **Audit Trail**: Complete item history from client input to final recording

## ⚠️ Important Notes

1. **Asset Category Override**: Even if clients specify `assetCategory`, the system will still use standardized format `"Asset Items - {CompanyAbbr}"` during ERPNext sync.

2. **Validation**: Recorder still needs to validate and can modify client items before recording.

3. **ERPNext Sync**: Only final `transaction_items` (not `client_transaction_items`) are synced to ERPNext.

4. **Backward Compatibility**: Existing API endpoints and functionality remain unchanged.

## 🧪 Testing Scenarios

### Test Case 1: Regular Item (Non-Asset)
```json
{
    "name": "Office Supplies",
    "quantity": 1,
    "price": 100000,
    "total": 100000,
    "isAsset": false
    // asset fields omitted or null
}
```

### Test Case 2: Asset Item  
```json
{
    "name": "Laptop",
    "quantity": 1,
    "price": 15000000,
    "total": 15000000,
    "isAsset": true,
    "assetName": "Laptop HP - Finance Dept #001",
    "usefulLifeMonths": 36,
    "depreciationMethod": "Straight Line"
}
```

### Test Case 3: Mixed Items
```json
[
    {
        "name": "Printer Canon",
        "isAsset": true,
        "assetName": "Printer Canon - Office #001",
        "usefulLifeMonths": 60
    },
    {
        "name": "Paper A4", 
        "isAsset": false
    }
]
```

---

✅ **Implementation Complete!** Client transaction items now support full asset management features identical to transaction items.
