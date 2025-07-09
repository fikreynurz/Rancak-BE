# Test script for flexible date format validation
# This script tests different date formats to ensure they work with the updated API

# Base URL
$baseUrl = "http://localhost:8080/api/transactions"

# Get auth token - adjust this part based on your auth mechanism
$token = "your-auth-token-here"  # Replace with actual token retrieval logic

# Headers
$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

# Test cases with different date formats
$testCases = @(
    @{
        name = "RFC3339 Format";
        url = "$baseUrl`?startDate=2025-07-01T00:00:00.000Z&endDate=2025-07-09T23:59:59.999Z";
    },
    @{
        name = "ISO Format with milliseconds";
        url = "$baseUrl`?startDate=2025-07-01T00:00:00.000&endDate=2025-07-09T23:59:59.999";
    },
    @{
        name = "ISO Format without milliseconds";
        url = "$baseUrl`?startDate=2025-07-01T00:00:00&endDate=2025-07-09T23:59:59";
    },
    @{
        name = "Simple date format";
        url = "$baseUrl`?startDate=2025-07-01&endDate=2025-07-09";
    },
    @{
        name = "With status filter";
        url = "$baseUrl`?status=pending&startDate=2025-07-01&endDate=2025-07-09";
    }
)

# Run the tests
Write-Host "Running tests for flexible date formats..."
Write-Host "=============================================`n"

foreach ($test in $testCases) {
    Write-Host "Test: $($test.name)"
    Write-Host "URL: $($test.url)"
    
    try {
        $response = Invoke-RestMethod -Uri $test.url -Headers $headers -Method Get -ErrorAction Stop
        Write-Host "Status: SUCCESS ✓" -ForegroundColor Green
        Write-Host "Response count: $($response.data.pagination.totalRows) transactions" -ForegroundColor Green
    } catch {
        Write-Host "Status: FAILED ✗" -ForegroundColor Red
        Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    }
    
    Write-Host "=============================================`n"
}

Write-Host "All tests completed!"
