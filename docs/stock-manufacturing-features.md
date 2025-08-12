# Stock and Manufacturing Features

## Overview
Aplikasi sekarang mendukung 2 tipe company berdasarkan kebutuhan bisnis:
1. **Non-Stock Companies** - Hanya tracking finansial tanpa inventory
2. **Stock Companies** - Full inventory management dengan stock tracking
3. **Manufacturing Companies** - Complete manufacturing workflow dengan raw materials → finished goods

## Company Types & Business Types

### Service Company (Non-Stock)
- **maintain_stock**: `false`
- **business_type**: `"service"`
- **Allowed Transactions**: sales, purchase, expense, journal, payment, bank_reconciliation

### Trading Company (Stock-enabled)
- **maintain_stock**: `true`
- **business_type**: `"trading"`
- **Allowed Transactions**: All basic transactions + stock-specific (purchase_receipt, delivery_note, stock_entry, stock_adjustment, inventory)

### Manufacturing Company (Stock + Manufacturing)
- **maintain_stock**: `true` (required)
- **business_type**: `"manufacturing"`
- **enable_manufacturing**: `true` (auto-set)
- **Allowed Transactions**: All transactions including manufacturing-specific (manufacturing, material_request, material_issue, material_receipt, job_work, quality_inspection)

## API Usage Examples

### 1. Create Service Company (Non-Stock)
```json
POST /api/companies
{
    "name": "Konsultan Pajak ABC",
    "address": "Jl. Sudirman No. 123",
    "phoneNumber": "021-12345678",
    "maintainStock": false,
    "businessType": "service"
}
```

### 2. Create Trading Company (Stock-enabled)
```json
POST /api/companies
{
    "name": "Toko Elektronik XYZ",
    "address": "Jl. Thamrin No. 456",
    "phoneNumber": "021-87654321",
    "maintainStock": true,
    "businessType": "trading"
}
```

### 3. Create Manufacturing Company
```json
POST /api/companies
{
    "name": "Pabrik Furniture DEF",
    "address": "Jl. Industri No. 789",
    "phoneNumber": "021-11223344",
    "maintainStock": true,
    "businessType": "manufacturing"
}
```

## Transaction Workflows

### Non-Stock Company Workflow
```
1. Purchase Invoice → Direct to COGS
2. Sales Invoice → Direct to Revenue
3. Expense → Direct to Expense Account
```

### Stock Company Workflow
```
1. Purchase Receipt → Update Stock
2. Purchase Invoice → Link to Receipt
3. Delivery Note → Update Stock (outbound)
4. Sales Invoice → Link to Delivery Note
```

### Manufacturing Company Workflow
```
1. Purchase Raw Materials → Raw Materials Stock
2. Material Request → Plan production
3. Work Order (manufacturing) → Plan work
4. Material Issue → Raw Materials → WIP
5. Material Receipt → WIP → Finished Goods
6. Sales → Finished Goods → Customer
```

## Validation Rules

### Company Creation
- **Manufacturing companies MUST have maintain_stock = true**
- **Stock settings are IMMUTABLE after creation**
- **Business type is IMMUTABLE after creation**

### Transaction Creation
- **Non-stock companies**: Cannot create inventory, stock_entry, or manufacturing transactions
- **Stock companies**: Cannot create manufacturing-specific transactions
- **Manufacturing companies**: Can create all transaction types

### Warehouses (Auto-generated for stock companies)
- **Default Warehouse**: "Stores - {CompanyAbbr}"
- **Manufacturing Warehouse**: "Work In Progress - {CompanyAbbr}" (for manufacturing companies)

## Error Messages

### Company Creation Errors
```json
{
    "error": "Manufacturing companies must maintain stock"
}
```

### Transaction Type Errors
```json
{
    "error": "transaction type inventory not allowed for non-stock companies"
}
```

```json
{
    "error": "transaction type manufacturing is only allowed for manufacturing companies"
}
```

## API Response Examples

### Company Response (Stock-enabled)
```json
{
    "id": 1,
    "name": "Toko Elektronik XYZ",
    "address": "Jl. Thamrin No. 456",
    "phoneNumber": "021-87654321",
    "maintainStock": true,
    "businessType": "trading",
    "enableManufacturing": false,
    "defaultWarehouse": "Stores - TOK",
    "erpNextSynced": true,
    "documentRequirements": {
        "purchase": {
            "requiresReceipt": true,
            "requiresInvoice": true,
            "updatesStock": true
        },
        "sales": {
            "requiresDelivery": true,
            "requiresInvoice": true,
            "updatesStock": true
        }
    },
    "allowedTransactionTypes": [
        "purchase", "purchase_receipt", "sales", "delivery_note", 
        "stock_entry", "stock_adjustment", "expense", "journal", "payment"
    ]
}
```

### Company Response (Manufacturing)
```json
{
    "id": 2,
    "name": "Pabrik Furniture DEF",
    "maintainStock": true,
    "businessType": "manufacturing",
    "enableManufacturing": true,
    "defaultWarehouse": "Stores - PAB",
    "defaultManufacturingWarehouse": "Work In Progress - PAB",
    "allowedTransactionTypes": [
        "purchase", "purchase_receipt", "sales", "delivery_note",
        "stock_entry", "stock_adjustment", "manufacturing",
        "material_request", "material_issue", "material_receipt",
        "job_work", "quality_inspection", "expense", "journal", "payment"
    ]
}
```

## Migration Notes

- Existing companies will have `maintain_stock = false` and `business_type = "service"` by default
- Users can update company basic info (name, address, phone) but NOT stock/manufacturing settings
- Stock and manufacturing settings are permanent once set during company creation
