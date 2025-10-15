# Stock Ledger Report API Endpoint

## Overview
The Stock Ledger API endpoint provides access to ERPNext's Stock Ledger report, which shows detailed stock transactions for items in a company's inventory.

## Endpoint Details

### URL
```
GET /api/reports/stock-ledger
```

### Authentication
- **Required**: Yes (JWT Bearer token)
- **Roles**: All authenticated users (with company access)

### Query Parameters

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `from_date` | string | ✅ Yes | Start date for the report | `2025-08-11` |
| `to_date` | string | ✅ Yes | End date for the report | `2025-09-11` |
| `company` | string | ❌ No | Company name (defaults to user's company) | `RM Djati Seroetz` |
| `item_code` | string | ❌ No | Filter by specific item code | `STOK-RAW-KECAP-01` |
| `warehouse` | string | ❌ No | Filter by specific warehouse | `Stores - RDS` |

### Request Examples

#### Basic Request (All Items)
```bash
GET /api/reports/stock-ledger?from_date=2025-08-11&to_date=2025-09-11
Authorization: Bearer <jwt_token>
```

#### Filter by Item Code
```bash
GET /api/reports/stock-ledger?from_date=2025-08-11&to_date=2025-09-11&item_code=STOK-RAW-KECAP-01
Authorization: Bearer <jwt_token>
```

#### Filter by Warehouse
```bash
GET /api/reports/stock-ledger?from_date=2025-08-11&to_date=2025-09-11&warehouse=Stores - RDS
Authorization: Bearer <jwt_token>
```

#### Specify Company (Admin/Multi-Company)
```bash
GET /api/reports/stock-ledger?from_date=2025-08-11&to_date=2025-09-11&company=RM Djati Seroetz
Authorization: Bearer <jwt_token>
```

### Response Format

#### Success Response (200)
```json
{
  "code": 200,
  "message": "Stock ledger retrieved successfully",
  "data": {
    "company": "RM Djati Seroetz",
    "from_date": "2025-08-11",
    "to_date": "2025-09-11",
    "item_code": "",
    "warehouse": "",
    "total_records": 12,
    "execution_time": 0.021469,
    "data": {
      "result": [
        {
          "item_code": "STOK-RAW-KECAP-01",
          "date": "2025-09-09 16:13:51.970023",
          "warehouse": "Stores - RDS",
          "posting_date": "2025-09-09",
          "posting_time": "16:13:51.970023",
          "actual_qty": 10.0,
          "incoming_rate": 1000.0,
          "valuation_rate": 1000.0,
          "company": "RM Djati Seroetz",
          "voucher_type": "Purchase Invoice",
          "qty_after_transaction": 10.0,
          "stock_value_difference": 10000.0,
          "serial_and_batch_bundle": null,
          "voucher_no": "ACC-PINV-2025-00014",
          "stock_value": 10000.0,
          "batch_no": null,
          "serial_no": null,
          "project": null,
          "name": "STOK-RAW-KECAP-01",
          "item_name": "Kecap Bangau Sachet",
          "description": "Kecap Bangau Sachet",
          "item_group": "Raw Material",
          "brand": null,
          "stock_uom": "Unit",
          "in_qty": 10.0,
          "out_qty": 0,
          "in_out_rate": 1000.0
        }
      ],
      "columns": [
        {
          "label": "Date",
          "fieldname": "date",
          "fieldtype": "Datetime",
          "width": 150
        },
        {
          "label": "Item",
          "fieldname": "item_code",
          "fieldtype": "Link",
          "options": "Item",
          "width": 100
        }
      ],
      "chart": null,
      "report_summary": null,
      "message": null,
      "status": null
    }
  }
}
```

#### Error Responses

##### Missing Parameters (400)
```json
{
  "code": 400,
  "message": "Missing required parameters",
  "error": "from_date and to_date are required parameters"
}
```

##### Unauthorized (401)
```json
{
  "code": 401,
  "message": "User not authenticated",
  "error": "Authentication token is missing or invalid"
}
```

##### Company Not Found (404)
```json
{
  "code": 404,
  "message": "Company not found",
  "error": "Company not found for user: [error details]"
}
```

##### ERPNext Error (500)
```json
{
  "code": 500,
  "message": "Failed to retrieve stock ledger",
  "error": "ERPNext Stock Ledger API error (status 404): Company 'Invalid Company' not found"
}
```

## Data Fields Explanation

### Stock Ledger Entry Fields

| Field | Type | Description |
|-------|------|-------------|
| `item_code` | string | Unique item identifier |
| `item_name` | string | Human-readable item name |
| `date` | datetime | Transaction timestamp |
| `posting_date` | date | Document posting date |
| `posting_time` | time | Document posting time |
| `warehouse` | string | Warehouse where transaction occurred |
| `actual_qty` | number | Quantity change (+/- values) |
| `in_qty` | number | Incoming quantity (positive transactions) |
| `out_qty` | number | Outgoing quantity (negative transactions) |
| `qty_after_transaction` | number | Stock balance after this transaction |
| `incoming_rate` | number | Rate of incoming stock |
| `valuation_rate` | number | Average stock valuation rate |
| `in_out_rate` | number | Transaction rate |
| `stock_value` | number | Total stock value after transaction |
| `stock_value_difference` | number | Value change from this transaction |
| `voucher_type` | string | Source document type (Purchase Invoice, Sales Invoice, etc.) |
| `voucher_no` | string | Source document number |
| `company` | string | Company name |
| `item_group` | string | Item classification group |
| `stock_uom` | string | Stock unit of measure |
| `batch_no` | string | Batch number (if applicable) |
| `serial_no` | string | Serial number (if applicable) |
| `project` | string | Project reference (if applicable) |
| `description` | string | Item description |
| `brand` | string | Item brand (if applicable) |

## Use Cases

### 1. Inventory Tracking
Monitor all stock movements for specific items:
```bash
GET /api/reports/stock-ledger?from_date=2025-09-01&to_date=2025-09-30&item_code=STOK-RAW-KECAP-01
```

### 2. Warehouse Analysis
Track stock movements in specific warehouses:
```bash
GET /api/reports/stock-ledger?from_date=2025-09-01&to_date=2025-09-30&warehouse=Stores - RDS
```

### 3. Period-End Reconciliation
Get complete stock movement history:
```bash
GET /api/reports/stock-ledger?from_date=2025-09-01&to_date=2025-09-30
```

### 4. Manufacturing Workflow Integration
For manufacturing companies, this endpoint provides:
- Raw material consumption tracking
- Finished goods production records
- Work-in-progress movements
- Stock valuation changes

### 5. BOM Analysis Support
Combine with BOM data to analyze:
- Raw material requirements vs. actual usage
- Production efficiency
- Cost variance analysis
- Stock planning accuracy

## Integration with Manufacturing System

This endpoint complements the existing BOM management features:

1. **Production Planning**: Use stock levels to plan manufacturing quantities
2. **Cost Analysis**: Compare BOM estimated costs with actual stock valuations
3. **Material Requirements**: Track raw material availability for production
4. **Inventory Optimization**: Monitor stock turnover and identify slow-moving items

## Frontend Integration

### JavaScript Example
```javascript
const getStockLedger = async (fromDate, toDate, filters = {}) => {
  const params = new URLSearchParams({
    from_date: fromDate,
    to_date: toDate,
    ...filters
  });
  
  const response = await fetch(`/api/reports/stock-ledger?${params}`, {
    headers: {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json'
    }
  });
  
  return response.json();
};

// Usage
const stockData = await getStockLedger('2025-09-01', '2025-09-30', {
  item_code: 'STOK-RAW-KECAP-01'
});

console.log(`Found ${stockData.data.total_records} stock movements`);
```

### React Component Example
```jsx
const StockLedgerReport = () => {
  const [stockData, setStockData] = useState(null);
  const [loading, setLoading] = useState(false);
  
  const fetchStockLedger = async (fromDate, toDate) => {
    setLoading(true);
    try {
      const data = await getStockLedger(fromDate, toDate);
      setStockData(data.data);
    } catch (error) {
      console.error('Stock ledger fetch error:', error);
    } finally {
      setLoading(false);
    }
  };
  
  return (
    <div>
      <h2>Stock Ledger Report</h2>
      {loading ? (
        <div>Loading stock data...</div>
      ) : stockData ? (
        <div>
          <p>Company: {stockData.company}</p>
          <p>Total Records: {stockData.total_records}</p>
          <table>
            <thead>
              <tr>
                <th>Item Code</th>
                <th>Date</th>
                <th>Warehouse</th>
                <th>Qty Change</th>
                <th>Balance Qty</th>
                <th>Voucher</th>
              </tr>
            </thead>
            <tbody>
              {stockData.data.result.map((entry, index) => (
                <tr key={index}>
                  <td>{entry.item_code}</td>
                  <td>{entry.posting_date}</td>
                  <td>{entry.warehouse}</td>
                  <td>{entry.actual_qty}</td>
                  <td>{entry.qty_after_transaction}</td>
                  <td>{entry.voucher_no}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <div>No data available</div>
      )}
    </div>
  );
};
```

## Performance Considerations

1. **Date Range Limits**: Large date ranges may impact performance
2. **Filtering**: Use item_code or warehouse filters to reduce data volume
3. **Caching**: Consider caching frequently accessed reports
4. **Pagination**: For large datasets, consider implementing pagination

## Security

1. **Company Isolation**: Users can only access their company's data by default
2. **Admin Override**: Admin users can specify different companies via query parameter
3. **Authentication**: All requests require valid JWT token
4. **Rate Limiting**: Standard API rate limits apply

## Error Handling

The endpoint includes comprehensive error handling for:
- Missing authentication tokens
- Invalid date formats
- Non-existent companies
- ERPNext connectivity issues
- Malformed requests
- Server errors

All errors return structured JSON responses with appropriate HTTP status codes and descriptive error messages.

This endpoint provides complete access to ERPNext's Stock Ledger functionality while maintaining security, performance, and integration with the existing manufacturing workflow system.
