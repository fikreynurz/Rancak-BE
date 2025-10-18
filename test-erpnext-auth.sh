#!/bin/bash

echo "=== ERPNext Authentication Test ==="

# Load .env file
if [ -f .env ]; then
    source .env
    echo "✓ .env file loaded"
else
    echo "✗ .env file not found"
    exit 1
fi

# Test ERPNext connection
echo ""
echo "Testing ERPNext Connection..."
echo "Base URL: $ERPNEXT_BASE_URL"

if [ -z "$ERPNEXT_TOKEN" ]; then
    echo "✗ ERPNEXT_TOKEN not set - this will cause Guest user errors"
    exit 1
fi

# Test UOM endpoint (simplest endpoint)
echo "Testing UOM endpoint..."
UOM_URL="${ERPNEXT_BASE_URL}/resource/UOM?limit_page_length=1"

curl -s \
  -H "Authorization: $ERPNEXT_TOKEN" \
  -H "Content-Type: application/json" \
  "$UOM_URL" | jq .

echo ""
echo "=== Test Complete ==="
echo "If you see 'Guest' user error, the token is not working correctly."
echo "If you see actual UOM data, authentication is working."