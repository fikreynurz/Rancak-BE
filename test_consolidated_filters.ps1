Write-Host "Testing all transaction filter functionality..."

# Test basic transaction endpoints with filters
Write-Host "`nTesting user transactions with status filter"
curl "http://localhost:8080/api/transactions?status=pending" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting user transactions with date range"
curl "http://localhost:8080/api/transactions?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting user transactions with both filters"
curl "http://localhost:8080/api/transactions?status=pending&startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

# Test recorder assignments with filters
Write-Host "`nTesting recorder assignments with status filter"
curl "http://localhost:8080/api/transactions/record/assignments?status=pending" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting recorder assignments with date range"
curl "http://localhost:8080/api/transactions/record/assignments?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

# Test reviewer assignments with filters
Write-Host "`nTesting reviewer assignments with status filter" 
curl "http://localhost:8080/api/transactions/review/assignments?status=pending" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting reviewer assignments with date range"
curl "http://localhost:8080/api/transactions/review/assignments?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

# Test admin all transactions with filters
Write-Host "`nTesting admin all transactions with status filter"
curl "http://localhost:8080/api/transactions/admin/all?status=pending" -H "Authorization: Bearer yourtoken"

Write-Host "`nTesting admin all transactions with date range"
curl "http://localhost:8080/api/transactions/admin/all?startDate=2025-04-11T00:00:00.000Z&endDate=2025-07-09T00:00:00.000Z" -H "Authorization: Bearer yourtoken"

# Test for error handling with invalid date format
Write-Host "`nTesting error handling with invalid date format"
curl "http://localhost:8080/api/transactions?startDate=invalid-date" -H "Authorization: Bearer yourtoken"

Write-Host "`nAll tests completed!"
