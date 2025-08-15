# Financial Report API Documentation

## Overview
The Financial Report API provides Profit & Loss (P&L) statements for authenticated users. The API automatically falls back to a constructed P&L report from General Ledger data if the standard ERPNext P&L report returns null data.

## Endpoint

```
GET /api/reports/financial
```

## Authentication
- **Required**: Yes
- **Type**: Bearer Token (JWT)
- **Header**: `Authorization: Bearer <token>`

## Query Parameters

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `from` | string | ✅ Yes | Start date in YYYY-MM-DD format | `2025-01-01` |
| `to` | string | ✅ Yes | End date in YYYY-MM-DD format | `2025-12-31` |

## Request Example

```http
GET /api/reports/financial?from=2025-01-01&to=2025-12-31
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

## Response Format

### Success Response (200 OK)

```json
{
    "company_info": {
        "id": 2,
        "name": "PT Expromt Bernada",
        "business_type": "manufacturing",
        "erp_next_synced": true,
        "user_gtip_id": "f9a8eed9-45fe-42f2-bbad-a3d7e94ee2bf"
    },
    "report_period": {
        "from": "2025-01-01",
        "to": "2025-12-31"
    },
    "financial_data": {
        "result": [
            {
                "account": "Total Income",
                "amount": 0,
                "indent": 0
            },
            {
                "account": "Total Expenses", 
                "amount": 104000,
                "indent": 0
            },
            {
                "account": "Net Profit/Loss",
                "amount": -104000,
                "indent": 0
            }
        ],
        "columns": [
            {
                "fieldname": "account",
                "label": "Account",
                "width": 200
            },
            {
                "fieldname": "amount",
                "fieldtype": "Currency",
                "label": "Amount (IDR)",
                "width": 150
            }
        ],
        "chart": null,
        "report_summary": null,
        "execution_time": 0
    },
    "message": "Financial report retrieved successfully for user's company"
}
```

## Response Fields

### Company Info Object
| Field | Type | Description |
|-------|------|-------------|
| `id` | number | Internal company ID |
| `name` | string | Company name |
| `business_type` | string | Type of business (e.g., "manufacturing") |
| `erp_next_synced` | boolean | Whether company is synced with ERPNext |
| `user_gtip_id` | string | User's GTIP identifier |

### Report Period Object
| Field | Type | Description |
|-------|------|-------------|
| `from` | string | Start date of the report |
| `to` | string | End date of the report |

### Financial Data Object
| Field | Type | Description |
|-------|------|-------------|
| `result` | array | Array of financial line items |
| `columns` | array | Column definitions for display |
| `chart` | object/null | Chart data (currently null) |
| `report_summary` | object/null | Summary data (currently null) |
| `execution_time` | number | Report generation time in seconds |

### Result Item Object
| Field | Type | Description |
|-------|------|-------------|
| `account` | string | Account name or category |
| `amount` | number | Amount in IDR |
| `indent` | number | Indentation level for display (0=main category, 1=sub-item) |

### Column Definition Object
| Field | Type | Description |
|-------|------|-------------|
| `fieldname` | string | Field identifier |
| `label` | string | Display label |
| `width` | number | Recommended column width |
| `fieldtype` | string | Data type (e.g., "Currency") |

## Error Responses

### 400 Bad Request - Missing Parameters
```json
{
    "error": "Missing required parameters: 'from' and 'to' date are required",
    "code": "MISSING_DATE_PARAMS"
}
```

### 401 Unauthorized
```json
{
    "error": "User not authenticated"
}
```

### 404 Not Found - Company Not Found
```json
{
    "error": "Company not found for user: [error details]",
    "code": "COMPANY_NOT_FOUND"
}
```

### 404 Not Found - No Financial Data
```json
{
    "error": "No financial data available for the specified period",
    "code": "NO_FINANCIAL_DATA",
    "company_name": "PT Expromt Bernada",
    "period": "2025-01-01 to 2025-12-31"
}
```

### 502 Bad Gateway - ERPNext Error
```json
{
    "error": "Failed to fetch financial report: [error details]",
    "code": "ERPNEXT_ERROR",
    "company_name": "PT Expromt Bernada"
}
```

## Frontend Implementation Guide

### 1. Data Fetching Example (React/TypeScript)

```typescript
interface FinancialReportResponse {
  company_info: {
    id: number;
    name: string;
    business_type: string;
    erp_next_synced: boolean;
    user_gtip_id: string;
  };
  report_period: {
    from: string;
    to: string;
  };
  financial_data: {
    result: Array<{
      account: string;
      amount: number;
      indent: number;
    }>;
    columns: Array<{
      fieldname: string;
      label: string;
      width: number;
      fieldtype?: string;
    }>;
    chart: any;
    report_summary: any;
    execution_time: number;
  };
  message: string;
}

const fetchFinancialReport = async (
  fromDate: string, 
  toDate: string
): Promise<FinancialReportResponse> => {
  const token = localStorage.getItem('authToken');
  
  const response = await fetch(
    `/api/reports/financial?from=${fromDate}&to=${toDate}`,
    {
      headers: {
        'Authorization': `Bearer ${token}`,
        'Content-Type': 'application/json',
      },
    }
  );

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error || 'Failed to fetch financial report');
  }

  return response.json();
};
```

### 2. Display Component Example

```tsx
import React, { useState, useEffect } from 'react';

const FinancialReport: React.FC = () => {
  const [reportData, setReportData] = useState<FinancialReportResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadReport = async (fromDate: string, toDate: string) => {
    setLoading(true);
    setError(null);
    
    try {
      const data = await fetchFinancialReport(fromDate, toDate);
      setReportData(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  };

  const formatCurrency = (amount: number) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0,
    }).format(amount);
  };

  if (loading) return <div>Loading financial report...</div>;
  if (error) return <div className="error">Error: {error}</div>;
  if (!reportData) return <div>No data available</div>;

  return (
    <div className="financial-report">
      <h2>Financial Report - {reportData.company_info.name}</h2>
      
      <div className="report-period">
        Period: {reportData.report_period.from} to {reportData.report_period.to}
      </div>

      <table className="financial-table">
        <thead>
          <tr>
            {reportData.financial_data.columns.map((col) => (
              <th key={col.fieldname} style={{ width: col.width }}>
                {col.label}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {reportData.financial_data.result.map((item, index) => (
            <tr 
              key={index} 
              className={`indent-${item.indent}`}
              style={{ paddingLeft: `${item.indent * 20}px` }}
            >
              <td>{item.account}</td>
              <td className={item.amount < 0 ? 'negative' : 'positive'}>
                {formatCurrency(item.amount)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      <div className="company-info">
        <p>Company: {reportData.company_info.name}</p>
        <p>Business Type: {reportData.company_info.business_type}</p>
        <p>ERPNext Synced: {reportData.company_info.erp_next_synced ? 'Yes' : 'No'}</p>
      </div>
    </div>
  );
};

export default FinancialReport;
```

### 3. CSS Styling Example

```css
.financial-report {
  padding: 20px;
  font-family: Arial, sans-serif;
}

.financial-table {
  width: 100%;
  border-collapse: collapse;
  margin: 20px 0;
}

.financial-table th,
.financial-table td {
  border: 1px solid #ddd;
  padding: 12px;
  text-align: left;
}

.financial-table th {
  background-color: #f5f5f5;
  font-weight: bold;
}

.financial-table tr:nth-child(even) {
  background-color: #f9f9f9;
}

.indent-0 {
  font-weight: bold;
  background-color: #e8f4fd;
}

.indent-1 {
  padding-left: 20px;
}

.positive {
  color: #28a745;
}

.negative {
  color: #dc3545;
}

.error {
  color: #dc3545;
  padding: 10px;
  border: 1px solid #dc3545;
  border-radius: 4px;
  background-color: #f8d7da;
}

.report-period {
  font-style: italic;
  margin-bottom: 15px;
  color: #666;
}

.company-info {
  margin-top: 20px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 5px;
}

.company-info p {
  margin: 5px 0;
}
```

## Key Features

### 1. Automatic Fallback
- If standard ERPNext P&L returns null, the API automatically uses constructed P&L from General Ledger data
- Ensures consistent data availability even when ERPNext P&L configuration issues occur

### 2. Currency Formatting
- All amounts are in Indonesian Rupiah (IDR)
- Negative amounts indicate losses
- Positive amounts indicate profits

### 3. Data Structure
- **Total Income**: Sum of all income accounts
- **Total Expenses**: Sum of all expense accounts  
- **Net Profit/Loss**: Income minus Expenses (negative = loss, positive = profit)

### 4. Indentation Levels
- `indent: 0` = Main categories (Total Income, Total Expenses, Net Profit/Loss)
- `indent: 1` = Sub-items (individual accounts)

## Testing
- Test endpoint: `GET /api/test-constructed-pl` (no authentication required)
- Debug endpoints available for development

## Notes for Frontend Developers

1. **Always handle loading states** - Financial reports may take time to generate
2. **Implement proper error handling** - Various error codes provide specific context
3. **Format currency properly** - Use Indonesian Rupiah formatting
4. **Respect indentation levels** - Use CSS classes for proper visual hierarchy
5. **Handle negative amounts** - Style negative numbers (losses) differently
6. **Date validation** - Ensure from/to dates are valid before making requests

## Example Integration Scenarios

### Date Range Picker Integration
```typescript
const handleDateRangeChange = (startDate: Date, endDate: Date) => {
  const from = startDate.toISOString().split('T')[0]; // YYYY-MM-DD
  const to = endDate.toISOString().split('T')[0];     // YYYY-MM-DD
  
  loadReport(from, to);
};
```

### Export Functionality
```typescript
const exportToCSV = (reportData: FinancialReportResponse) => {
  const csvContent = [
    ['Account', 'Amount (IDR)'],
    ...reportData.financial_data.result.map(item => [
      item.account,
      item.amount.toString()
    ])
  ].map(row => row.join(',')).join('\n');
  
  const blob = new Blob([csvContent], { type: 'text/csv' });
  const url = window.URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `financial-report-${reportData.company_info.name}-${reportData.report_period.from}-to-${reportData.report_period.to}.csv`;
  a.click();
};
```

This API now successfully retrieves and displays financial data, resolving the original issue where P&L reports were returning null data.
