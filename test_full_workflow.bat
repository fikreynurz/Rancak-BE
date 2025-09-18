@echo off
REM Script to test ERPNext Full Workflow

echo ===== Enabling Full Workflow for Testing =====
set ENABLE_FULL_WORKFLOW=true

echo ===== Starting Application with Full Workflow Enabled =====
echo Environment variable ENABLE_FULL_WORKFLOW=%ENABLE_FULL_WORKFLOW%
echo.
echo The application will now start with Full Workflow enabled.
echo Test transaction processing to see:
echo - Purchase workflow: PO - PR - PI - Payment
echo - Sales workflow: SO - DN - SI - Payment
echo.
echo Press Ctrl+C to exit at any time.
echo.

go run main.go
