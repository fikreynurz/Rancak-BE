#!/usr/bin/env powershell

# Test PDF Processing Script
# This script creates a sample PDF file and tests the PDF processing functionality

Write-Host "PDF Processing Test Utility" -ForegroundColor Green
Write-Host "=========================" -ForegroundColor Green

# Check if we have a test PDF file
$tempDir = [System.IO.Path]::GetTempPath()
$testPdfPath = Join-Path -Path $tempDir -ChildPath "test_invoice.pdf"

if (-not (Test-Path -Path $testPdfPath)) {
    Write-Host "Creating a test PDF file..." -ForegroundColor Yellow
    
    # In a real scenario, you would create a PDF file with actual content
    # For this simple test, we'll just copy an existing PDF if available
    
    $sourcePdf = ".\test_data\sample_invoice.pdf"
    if (Test-Path -Path $sourcePdf) {
        Copy-Item -Path $sourcePdf -Destination $testPdfPath
        Write-Host "Test PDF created from sample file: $testPdfPath" -ForegroundColor Green
    } else {
        Write-Host "No sample PDF available. Please create a test PDF file manually at: $testPdfPath" -ForegroundColor Red
        exit 1
    }
}

# Run the tests
Write-Host "Running PDF processing tests..." -ForegroundColor Yellow

# Set environment variable for testing
$env:RUN_PDF_TESTS = "true"

# Run the tests
go test -v ./utils/pdf

# Clean up
Write-Host "Cleaning up..." -ForegroundColor Yellow
$env:RUN_PDF_TESTS = ""

Write-Host "PDF Processing Test Completed" -ForegroundColor Green
