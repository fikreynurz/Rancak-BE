# Flexible Date Format Support

## Overview
The Transaction API has been enhanced to support multiple date formats for the `startDate` and `endDate` query parameters. This improvement makes the API more user-friendly and robust by accepting various common date format patterns.

## Supported Date Formats
The API now accepts the following date formats:

1. **RFC3339 Format (with timezone)**
   - Example: `2025-07-09T00:00:00.000Z`

2. **ISO Format with milliseconds (no timezone)**
   - Example: `2025-07-09T00:00:00.000`

3. **ISO Format without milliseconds**
   - Example: `2025-07-09T00:00:00`

4. **Simple date format (YYYY-MM-DD)**
   - Example: `2025-07-09`

## Implementation Details

A new utility function `parseDateWithMultipleFormats` has been added to try multiple date formats in order from most specific to least specific. This function is used by all handler methods to parse date query parameters consistently.

Additionally, a helper function `parseDateQueryParams` has been introduced to standardize the parsing and error handling for date parameters across all transaction-related API endpoints.

## Affected Endpoints
All transaction endpoints that accept date filters now support the flexible date formats:

- `GET /api/transactions`
- `GET /api/transactions/record/assignments`
- `GET /api/transactions/review/assignments`
- `GET /api/transactions/admin/all`

## Example Requests

### Using RFC3339 Format
```
GET /api/transactions?startDate=2025-07-01T00:00:00.000Z&endDate=2025-07-09T23:59:59.999Z
```

### Using Simple Date Format
```
GET /api/transactions?startDate=2025-07-01&endDate=2025-07-09
```

### Combined with Status Filter
```
GET /api/transactions?status=pending&startDate=2025-07-01&endDate=2025-07-09
```

## Error Handling
If an invalid date format is provided, the API returns a 400 Bad Request response with a clear error message indicating that the date format should be either RFC3339 or YYYY-MM-DD.
