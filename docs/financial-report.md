# Financial Report API Documentation

## Endpoint

**GET** `http://192.168.102.122:4801/api/reports/financial`

Retrieve the Profit and Loss Statement for a specified company within a date range (defaults to the current month).

---

## Authentication

Include the following header in every request:

```
Authorization: Bearer <your_access_token>
```

---

## Query Parameters

| Parameter | Type   | Required | Description                                                                         |
| --------- | ------ | -------- | ----------------------------------------------------------------------------------- |
| `company` | string | Yes      | Company identifier: 8-character GTIP-Id code plus full name, e.g. `f9a8eed9 - Expromt` |
| `from`    | date   | Yes      | Start date in `YYYY-MM-DD` (e.g., `2025-07-01` for July 1st)                        |
| `to`      | date   | Yes      | End date in `YYYY-MM-DD` (e.g., `2025-07-31` for July 31st)                         |

> **Note:** For convenience, if `from` and `to` are omitted, the backend will default them to the first and last day of the current month.

---

## Example Request

```http
GET http://192.168.102.122:4801/api/reports/financial?company=f9a8eed9%20-%20Expromt&from=2025-07-01&to=2025-07-31
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

---

## Example Response

```json
{
  "result": [
    {
      "account": "Income - F-E",
      "account_name": "Income",
      "account_type": "",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 0,
      "is_group": 1,
      "jul_2025": 2250000,
      "opening_balance": -0,
      "parent_account": "",
      "total": 2250000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "Direct Income - F-E",
      "account_name": "Direct Income",
      "account_type": "",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 1,
      "is_group": 1,
      "jul_2025": 2250000,
      "opening_balance": -0,
      "parent_account": "Income - F-E",
      "total": 2250000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "Sales - F-E",
      "account_name": "Sales",
      "account_type": "",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 2,
      "is_group": 0,
      "jul_2025": 2250000,
      "opening_balance": -0,
      "parent_account": "Direct Income - F-E",
      "total": 2250000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "'Total Income (Credit)'",
      "account_name": "'Total Income (Credit)'",
      "currency": "IDR",
      "jul_2025": 2250000,
      "opening_balance": 0,
      "total": 2250000
    },
    {},
    {
      "account": "Expenses - F-E",
      "account_name": "Expenses",
      "account_type": "",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 0,
      "is_group": 1,
      "jul_2025": 1983000,
      "opening_balance": 0,
      "parent_account": "",
      "total": 1983000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "Direct Expenses - F-E",
      "account_name": "Direct Expenses",
      "account_type": "",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 1,
      "is_group": 1,
      "jul_2025": 1983000,
      "opening_balance": 0,
      "parent_account": "Expenses - F-E",
      "total": 1983000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "Stock Expenses - F-E",
      "account_name": "Stock Expenses",
      "account_type": "",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 2,
      "is_group": 1,
      "jul_2025": 1983000,
      "opening_balance": 0,
      "parent_account": "Direct Expenses - F-E",
      "total": 1983000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "Cost of Goods Sold - F-E",
      "account_name": "Cost of Goods Sold",
      "account_type": "Cost of Goods Sold",
      "currency": "IDR",
      "has_value": true,
      "include_in_gross": 0,
      "indent": 3,
      "is_group": 0,
      "jul_2025": 1983000,
      "opening_balance": 0,
      "parent_account": "Stock Expenses - F-E",
      "total": 1983000,
      "year_start_date": "2025-07-01",
      "year_end_date": "2025-07-31"
    },
    {
      "account": "'Total Expense (Debit)'",
      "account_name": "'Total Expense (Debit)'",
      "currency": "IDR",
      "jul_2025": 1983000,
      "opening_balance": 0,
      "total": 1983000
    },
    {},
    {
      "account": "'Profit for the year'",
      "account_name": "'Profit for the year'",
      "currency": "IDR",
      "jul_2025": 267000,
      "total": 267000,
      "warn_if_negative": true
    }
  ],
  "columns": [
    {
      "fieldname": "account",
      "fieldtype": "Link",
      "label": "Account",
      "options": "Account",
      "width": 300
    },
    {
      "fieldname": "currency",
      "fieldtype": "Link",
      "hidden": 1,
      "label": "Currency",
      "options": "Currency"
    },
    {
      "fieldname": "jul_2025",
      "fieldtype": "Currency",
      "label": "Jul 2025",
      "options": "currency",
      "width": 150
    }
  ],
  "chart": {
    "currency": "IDR",
    "data": {
      "datasets": [
        {"name": "Income", "values": [2250000]},
        {"name": "Expense", "values": [1983000]},
        {"name": "Net Profit/Loss", "values": [267000]}
      ],
      "labels": ["Jul 2025"]
    },
    "fieldtype": "Currency",
    "options": "currency",
    "type": "line"
  },
  "report_summary": [
    {"currency": "IDR", "datatype": "Currency", "label": "Total Income", "value": 2250000},
    {"type": "separator", "value": "-"},
    {"currency": "IDR", "datatype": "Currency", "label": "Total Expense", "value": 1983000},
    {"color": "blue", "type": "separator", "value": "="},
    {"currency": "IDR", "datatype": "Currency", "indicator": "Green", "label": "Net Profit", "value": 267000}
  ],
  "execution_time": 0.067675
}
```

---

## Response Fields

### `result` (array of objects)

* `account` (string): Account ID/link.
* `account_name` (string): Human-readable name.
* `account_type` (string): Account type (empty for groups).
* `currency` (string): Currency code (e.g., "IDR").
* `has_value` (boolean): Indicates non-zero value.
* `include_in_gross` (number): Flag for gross calculation.
* `indent` (number): Hierarchy level of account.
* `is_group` (number): 1 if group account, 0 otherwise.
* `<period_field>` (number): Amount for the period (e.g., `jul_2025`).
* `opening_balance` (number): Balance at period start.
* `parent_account` (string): Parent group reference.
* `total` (number): Aggregated total for period.
* `year_start_date`, `year_end_date` (string): Period boundaries.
* `warn_if_negative` (boolean, optional): Highlight negative net profit.

### `columns` (array)

* Metadata for grid rendering:

  * `fieldname`, `fieldtype`, `label`, `options`, `width`, `hidden`

### `chart` (object)

* `data.labels` (array of string)
* `data.datasets` (array of `{ name: string; values: number[] }`)
* `type` (string), `fieldtype` (string), `options` (string), `currency` (string)

### `report_summary` (array)

* Sequence of summary items and separators (Total Income, Total Expense, Net Profit).

### `execution_time` (number)

* Time in seconds taken to generate the report.

---