# Payment URL Redirection Troubleshooting Guide

## Issue Overview

This document addresses the common issue where payment transactions are created successfully in the backend but the Flutter frontend is not redirecting users to the payment page properly.

## Problem Analysis

Based on the logs, the payment flow works correctly up to the point where the payment transaction is created:

1. ✅ Payment transaction created successfully
2. ✅ GTIP payment gateway responds correctly
3. ✅ Payment URL with skey is generated
4. ❌ User is not redirected to the payment page

## Common Root Causes

### 1. Flutter Frontend Implementation Issues

The most common cause is incorrect implementation of the payment URL redirection in the Flutter app.

### 2. URL Encoding Problems

The `skey` parameter might not be properly URL-encoded, causing the payment gateway to reject the request.

### 3. Missing URL Launcher Configuration

The Flutter app might not have proper URL launcher setup or permissions.

## Solution Steps

### Step 1: Verify Flutter URL Launcher Implementation

Ensure the Flutter app has the correct implementation for opening payment URLs:

```dart
// pubspec.yaml
dependencies:
  url_launcher: ^6.1.12

// Add these imports
import 'package:url_launcher/url_launcher.dart';
import 'dart:convert';

// Correct payment URL generation
String buildPaymentUrl(String paymentUrlTemplate, String transactionId, String accessToken) {
  // Generate skey: "5bdai1" + base64(transactionId|accessToken)
  final raw = '$transactionId|$accessToken';
  final b64 = base64.encode(utf8.encode(raw));
  final skey = '5bdai1$b64';
  
  // Replace {skey} in payment URL template with properly encoded skey
  return paymentUrlTemplate.replaceFirst('{skey}', Uri.encodeComponent(skey));
}

// Proper URL launching implementation
Future<void> openPaymentPage(String paymentUrl) async {
  try {
    final uri = Uri.parse(paymentUrl);
    
    if (await canLaunchUrl(uri)) {
      await launchUrl(
        uri,
        mode: LaunchMode.externalApplication, // Force external browser
      );
    } else {
      throw Exception('Could not launch payment URL');
    }
  } catch (e) {
    print('Error opening payment URL: $e');
    // Show error dialog to user
  }
}

// Usage in payment service
Future<void> createPaymentAndRedirect() async {
  try {
    // Create payment transaction
    final response = await paymentService.createTransaction(paymentData);
    
    if (response.isSuccess) {
      final paymentUrl = response.data['paymentUrl'];
      final transactionId = response.data['transactionId'];
      
      // Build final payment URL with skey
      final finalPaymentUrl = buildPaymentUrl(
        paymentUrl,
        transactionId,
        accessToken, // Your JWT access token
      );
      
      // Open payment page
      await openPaymentPage(finalPaymentUrl);
    }
  } catch (e) {
    print('Payment creation failed: $e');
  }
}
```

### Step 2: Android Configuration

Add required permissions in `android/app/src/main/AndroidManifest.xml`:

```xml
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.QUERY_ALL_PACKAGES" />

<!-- Add intent filter for handling web URLs -->
<activity
    android:name=".MainActivity"
    android:exported="true"
    android:launchMode="singleTop"
    android:theme="@style/LaunchTheme">
    
    <intent-filter android:autoVerify="true">
        <action android:name="android.intent.action.VIEW" />
        <category android:name="android.intent.category.DEFAULT" />
        <category android:name="android.intent.category.BROWSABLE" />
        <data android:scheme="http" />
        <data android:scheme="https" />
    </intent-filter>
</activity>
```

### Step 3: iOS Configuration

Add URL schemes in `ios/Runner/Info.plist`:

```xml
<key>LSApplicationQueriesSchemes</key>
<array>
    <string>http</string>
    <string>https</string>
</array>
```

### Step 4: Debugging Payment URL Generation

Add debug logging to verify the payment URL is correctly generated:

```dart
Future<void> debugPaymentUrl(String paymentUrlTemplate, String transactionId, String accessToken) async {
  print('🔍 Debug Payment URL Generation');
  print('Template: $paymentUrlTemplate');
  print('Transaction ID: $transactionId');
  print('Access Token: ${accessToken.substring(0, 20)}...');
  
  final raw = '$transactionId|$accessToken';
  print('Raw string: $raw');
  
  final b64 = base64.encode(utf8.encode(raw));
  print('Base64: $b64');
  
  final skey = '5bdai1$b64';
  print('Generated skey: $skey');
  
  final finalUrl = paymentUrlTemplate.replaceFirst('{skey}', Uri.encodeComponent(skey));
  print('Final URL: $finalUrl');
  
  // Test if URL is valid
  try {
    final uri = Uri.parse(finalUrl);
    print('✅ URL is valid: ${uri.toString()}');
  } catch (e) {
    print('❌ URL is invalid: $e');
  }
}
```

### Step 5: Alternative Implementation with WebView

If external browser launching fails, use WebView as fallback:

```dart
// pubspec.yaml
dependencies:
  webview_flutter: ^4.2.4

// WebView implementation
import 'package:webview_flutter/webview_flutter.dart';

class PaymentWebViewPage extends StatefulWidget {
  final String paymentUrl;
  
  const PaymentWebViewPage({Key? key, required this.paymentUrl}) : super(key: key);

  @override
  State<PaymentWebViewPage> createState() => _PaymentWebViewPageState();
}

class _PaymentWebViewPageState extends State<PaymentWebViewPage> {
  late final WebViewController controller;

  @override
  void initState() {
    super.initState();
    controller = WebViewController()
      ..setJavaScriptMode(JavaScriptMode.unrestricted)
      ..loadRequest(Uri.parse(widget.paymentUrl));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Payment'),
        leading: IconButton(
          icon: const Icon(Icons.close),
          onPressed: () => Navigator.pop(context),
        ),
      ),
      body: WebViewWidget(controller: controller),
    );
  }
}

// Usage
Future<void> openPaymentPageWithWebView(String paymentUrl) async {
  Navigator.push(
    context,
    MaterialPageRoute(
      builder: (context) => PaymentWebViewPage(paymentUrl: paymentUrl),
    ),
  );
}
```

## Backend Verification

### Check Current Payment URL Format

From the logs, the backend is generating URLs correctly:
```
paymentUrl: http://192.168.102.10:8102/?skey={skey}
```

The skey is properly generated and stored in the database.

### Verify Backend Response

Ensure the backend response includes all required fields:

```json
{
  "code": 200,
  "message": "Payment transaction created successfully",
  "data": {
    "transactionId": "20250827PWPOOUU07",
    "orderId": "250827LUKQY005",
    "paymentUrl": "http://192.168.102.10:8102/?skey={skey}",
    "skey": "5bdai1MjAyNTA4MjdQV1BPT1VVMDd8...",
    "expiresAt": "2025-08-28T02:57:29+07:00",
    "amount": 60000,
    "status": "pending"
  }
}
```

## Testing Steps

### 1. Test URL Generation Manually

Test the payment URL generation logic:

```dart
void testPaymentUrlGeneration() {
  const template = 'http://192.168.102.10:8102/?skey={skey}';
  const transactionId = '20250827PWPOOUU07';
  const accessToken = 'your-jwt-token-here';
  
  final finalUrl = buildPaymentUrl(template, transactionId, accessToken);
  print('Generated URL: $finalUrl');
  
  // Try opening in browser manually to test
}
```

### 2. Test URL Launcher Separately

```dart
Future<void> testUrlLauncher() async {
  const testUrl = 'https://www.google.com';
  
  try {
    if (await canLaunchUrl(Uri.parse(testUrl))) {
      await launchUrl(Uri.parse(testUrl));
      print('✅ URL Launcher works');
    } else {
      print('❌ Cannot launch URLs');
    }
  } catch (e) {
    print('❌ URL Launcher error: $e');
  }
}
```

### 3. Verify Payment Gateway Accessibility

Test if the payment gateway URL is accessible:

```bash
# Test from command line
curl -I http://192.168.102.10:8102/?skey=test

# Or test in browser directly
http://192.168.102.10:8102/?skey=test
```

## Common Error Messages and Solutions

### "Could not launch URL"
- **Cause**: Missing URL launcher permissions or incorrect configuration
- **Solution**: Follow Step 2 (Android) and Step 3 (iOS) configurations

### "Invalid URL format"
- **Cause**: Improper skey encoding or malformed URL
- **Solution**: Use `Uri.encodeComponent()` for skey parameter

### "Payment gateway not responding"
- **Cause**: Network issues or gateway server down
- **Solution**: Check gateway server status and network connectivity

### "Authentication failed"
- **Cause**: Invalid or expired access token
- **Solution**: Refresh JWT token before creating payment

## Production Checklist

- [ ] URL launcher permissions configured
- [ ] Payment URL generation tested
- [ ] External browser launching works
- [ ] WebView fallback implemented
- [ ] Error handling for network issues
- [ ] User feedback for loading states
- [ ] Payment completion callback handling

## Debug Logs Analysis

From the provided logs:

1. ✅ Payment transaction created: `20250827PWPOOUU07`
2. ✅ Order ID generated: `250827LUKQY005`
3. ✅ Amount correct: `60000`
4. ✅ Payment URL template: `http://192.168.102.10:8102/?skey={skey}`
5. ✅ Skey generated and stored

The issue is likely in the Flutter frontend not properly handling the payment URL redirection after receiving the successful response.

## Next Steps

1. Implement the debugging payment URL generation code
2. Test URL launcher functionality
3. Add proper error handling and user feedback
4. Consider WebView fallback for better user experience
5. Test the complete flow end-to-end

This should resolve the payment redirection issue and ensure users are properly directed to the payment gateway.
