#!/bin/bash

echo "🧪 FCM Backend Troubleshooting Guide"
echo "==================================="

echo ""
echo "📋 Step 1: Check if backend server is running"
echo "Run this command to check if server is listening on port 4801:"
echo "netstat -an | findstr :4801"
echo ""

echo "📋 Step 2: Check Firebase service account"
echo "Run: go run test_firebase_auth.go"
echo ""

echo "📋 Step 3: Check database performance"  
echo "Run: go run test_db_performance.go"
echo ""

echo "📋 Step 4: Test FCM endpoint directly"
echo "Run: go run test_fcm_endpoint.go"
echo ""

echo "📋 Step 5: Apply database optimizations"
echo "Connect to your MySQL database and run:"
echo "mysql -h 192.168.102.10 -u pencatat -p erp < database/optimize_fcm_indexes.sql"
echo ""

echo "📋 Step 6: Monitor server logs"
echo "Look for these patterns in server logs:"
echo "  ✅ '✅ Firebase messaging client initialized successfully'"
echo "  ✅ '🔥 FCM: Registration request received'"
echo "  ❌ 'Failed to register FCM token'"
echo "  ❌ Any database timeout errors"
echo ""

echo "📋 Step 7: Test end-to-end FCM"
echo "After fixes, run: go run test_fcm_e2e.go"
echo ""

echo "🎯 Common Fixes:"
echo "1. If Firebase auth fails → Re-download service account from Firebase Console"
echo "2. If database is slow → Add indexes using optimize_fcm_indexes.sql"
echo "3. If endpoint times out → Check server resources and logs"
echo "4. If FCM sending fails → Verify Firebase project config and token validity"
echo ""

echo "📱 Frontend Fix:"
echo "Update Flutter app timeout in http client:"
echo "  timeout: Duration(seconds: 15)  // instead of 10"
