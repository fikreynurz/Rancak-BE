@echo off
REM Script to test ERPNext Full Workflow Phase 2

echo ===== Enabling Full Workflow Phase 2 for Testing =====
set ENABLE_FULL_WORKFLOW=true
set MAX_RETRY_ATTEMPTS=3
set RETRY_INTERVAL=5
set ENABLE_ROLLBACK=true

echo ===== Starting Application with Full Workflow Phase 2 Enabled =====
echo Environment variables:
echo ENABLE_FULL_WORKFLOW=%ENABLE_FULL_WORKFLOW%
echo MAX_RETRY_ATTEMPTS=%MAX_RETRY_ATTEMPTS%
echo RETRY_INTERVAL=%RETRY_INTERVAL%
echo ENABLE_ROLLBACK=%ENABLE_ROLLBACK%
echo.
echo The application will now start with Full Workflow Phase 2 enabled.
echo Test transaction processing to see:
echo - Retry mechanism in action (disconnect ERPNext temporarily to test)
echo - Rollback on failure
echo - Enhanced logging
echo.
echo Press Ctrl+C to exit at any time.
echo.

go run main.go
