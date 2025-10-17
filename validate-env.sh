#!/bin/bash

echo "=== Environment Variables Validation ==="

# Load .env file
if [ -f .env ]; then
    source .env
    echo "✓ .env file loaded"
else
    echo "✗ .env file not found"
    exit 1
fi

# Check critical ERPNext variables
echo ""
echo "=== ERPNext Configuration ==="
echo "ERPNEXT_BASE_URL: ${ERPNEXT_BASE_URL:-'NOT SET'}"
echo "ERPNEXT_API_KEY: ${ERPNEXT_API_KEY:-'NOT SET'}"
echo "ERPNEXT_API_SECRET: ${ERPNEXT_API_SECRET:-'NOT SET'}"
echo "ERPNEXT_TOKEN: ${ERPNEXT_TOKEN:-'NOT SET'}"

# Validate ERPNEXT_TOKEN format
if [ -n "$ERPNEXT_TOKEN" ]; then
    if [[ $ERPNEXT_TOKEN == token* ]]; then
        echo "✓ ERPNEXT_TOKEN format is correct"
    else
        echo "✗ ERPNEXT_TOKEN format is incorrect (should start with 'token ')"
        echo "  Current: $ERPNEXT_TOKEN"
        echo "  Expected format: token api_key:api_secret"
    fi
else
    echo "✗ ERPNEXT_TOKEN is not set"
fi

# Check other critical variables
echo ""
echo "=== Database Configuration ==="
echo "DB_HOST: ${DB_HOST:-'NOT SET'}"
echo "DB_NAME: ${DB_NAME:-'NOT SET'}"
echo "DB_USER: ${DB_USER:-'NOT SET'}"

echo ""
echo "=== GTIP Configuration ==="
echo "GTIP_BASE_URL: ${GTIP_BASE_URL:-'NOT SET'}"
echo "GTIP_SECURITY_KEY: ${GTIP_SECURITY_KEY:0:20}... (truncated)"

echo ""
echo "=== Validation Complete ==="