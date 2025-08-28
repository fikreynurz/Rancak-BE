# Flutter Payment URL Implementation Guide

## Quick Fix for Payment Redirection Issue

Based on your logs, the backend is working correctly but the Flutter app is not redirecting users to the payment page. Here's the exact implementation you need:

## Required Dependencies

Add to your `pubspec.yaml`:

```yaml
dependencies:
  url_launcher: ^6.1.12
  # Optional: for WebView fallback
  webview_flutter: ^4.2.4
```

## Core Implementation

### 1. Payment URL Builder

```dart
import 'dart:convert';

String buildPaymentUrl(String paymentUrlTemplate, String transactionId, String accessToken) {
  // Generate skey exactly as the backend expects: "5bdai1" + base64(transactionId|accessToken)
  final raw = '$transactionId|$accessToken';
  final b64 = base64.encode(utf8.encode(raw));
  final skey = '5bdai1$b64';
  
  // Replace {skey} placeholder with URL-encoded skey
  return paymentUrlTemplate.replaceFirst('{skey}', Uri.encodeComponent(skey));
}
```

### 2. Payment Service Method

Update your payment service to handle the redirection:

```dart
import 'package:url_launcher/url_launcher.dart';

class PaymentService {
  Future<void> createPaymentAndRedirect({
    required Map<String, dynamic> paymentData,
    required String accessToken,
  }) async {
    try {
      // Create payment transaction (your existing code)
      final response = await _createPaymentTransaction(paymentData);
      
      if (response['code'] == 200) {
        final data = response['data'];
        final paymentUrl = data['paymentUrl'] as String;
        final transactionId = data['transactionId'] as String;
        
        // Build final payment URL with skey
        final finalPaymentUrl = buildPaymentUrl(
          paymentUrl,
          transactionId,
          accessToken,
        );
        
        print('💳 Opening payment URL: $finalPaymentUrl');
        
        // Open payment page
        await _openPaymentUrl(finalPaymentUrl);
        
      } else {
        throw Exception('Payment creation failed: ${response['message']}');
      }
    } catch (e) {
      print('❌ Payment error: $e');
      rethrow;
    }
  }

  Future<void> _openPaymentUrl(String paymentUrl) async {
    try {
      final uri = Uri.parse(paymentUrl);
      
      // Check if URL can be launched
      if (await canLaunchUrl(uri)) {
        // Launch in external browser
        await launchUrl(
          uri,
          mode: LaunchMode.externalApplication,
        );
        print('✅ Payment URL opened successfully');
      } else {
        throw Exception('Cannot launch payment URL');
      }
    } catch (e) {
      print('❌ Failed to open payment URL: $e');
      
      // Optional: Show fallback WebView or error message
      throw Exception('Failed to open payment page: $e');
    }
  }
}
```

### 3. UI Integration

In your payment screen widget:

```dart
class PaymentScreen extends StatefulWidget {
  @override
  _PaymentScreenState createState() => _PaymentScreenState();
}

class _PaymentScreenState extends State<PaymentScreen> {
  final PaymentService _paymentService = PaymentService();
  bool _isProcessing = false;

  Future<void> _processPayment() async {
    setState(() {
      _isProcessing = true;
    });

    try {
      final paymentData = {
        'tenantPk': 29, // Your tenant PK
        'invoices': [
          {
            'orderId': 'generated-order-id',
            'userPk': userPk,
            'tenantPk': 29,
            'items': [
              {
                'name': 'Kuota Rancak',
                'quantity': 500,
                'price': 50000,
              }
            ],
            'fees': [
              {
                'name': 'Biaya Admin',
                'value': 10000,
              }
            ],
            'deductions': [],
            'amount': 60000,
          }
        ]
      };

      await _paymentService.createPaymentAndRedirect(
        paymentData: paymentData,
        accessToken: userAccessToken, // Your JWT token
      );

    } catch (e) {
      // Show error dialog
      _showErrorDialog('Payment failed: $e');
    } finally {
      setState(() {
        _isProcessing = false;
      });
    }
  }

  void _showErrorDialog(String message) {
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Payment Error'),
        content: Text(message),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('OK'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Payment')),
      body: Center(
        child: _isProcessing
            ? const CircularProgressIndicator()
            : ElevatedButton(
                onPressed: _processPayment,
                child: const Text('Process Payment'),
              ),
      ),
    );
  }
}
```

## Android Configuration

Add to `android/app/src/main/AndroidManifest.xml`:

```xml
<!-- Add these permissions -->
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.QUERY_ALL_PACKAGES" />

<!-- Inside the <activity> tag for MainActivity -->
<activity
    android:name=".MainActivity"
    android:exported="true"
    android:launchMode="singleTop"
    android:theme="@style/LaunchTheme">
    
    <!-- Add this intent filter -->
    <intent-filter android:autoVerify="true">
        <action android:name="android.intent.action.VIEW" />
        <category android:name="android.intent.category.DEFAULT" />
        <category android:name="android.intent.category.BROWSABLE" />
        <data android:scheme="http" />
        <data android:scheme="https" />
    </intent-filter>
</activity>
```

## Debug Implementation

Add this debug function to test your payment URL generation:

```dart
void debugPaymentFlow() {
  const template = 'http://192.168.102.10:8102/?skey={skey}';
  const transactionId = '20250827PWPOOUU07';
  const accessToken = 'your-jwt-token-here';
  
  print('🔍 Testing Payment URL Generation:');
  print('Template: $template');
  print('Transaction ID: $transactionId');
  print('Token (first 20 chars): ${accessToken.substring(0, 20)}...');
  
  final raw = '$transactionId|$accessToken';
  print('Raw string: $raw');
  
  final b64 = base64.encode(utf8.encode(raw));
  print('Base64: $b64');
  
  final skey = '5bdai1$b64';
  print('Generated skey: $skey');
  
  final finalUrl = template.replaceFirst('{skey}', Uri.encodeComponent(skey));
  print('Final URL: $finalUrl');
  
  // Test URL parsing
  try {
    final uri = Uri.parse(finalUrl);
    print('✅ URL is valid');
    print('Host: ${uri.host}');
    print('Port: ${uri.port}');
    print('Query: ${uri.query}');
  } catch (e) {
    print('❌ URL is invalid: $e');
  }
}
```

## Testing Steps

1. **Run the debug function first** to ensure URL generation works
2. **Test URL launcher** with a simple URL like `https://google.com`
3. **Test the full payment flow** with the actual implementation
4. **Check device logs** for any error messages

## WebView Fallback (Optional)

If external browser fails, implement WebView fallback:

```dart
import 'package:webview_flutter/webview_flutter.dart';

class PaymentWebView extends StatefulWidget {
  final String paymentUrl;
  
  const PaymentWebView({Key? key, required this.paymentUrl}) : super(key: key);

  @override
  State<PaymentWebView> createState() => _PaymentWebViewState();
}

class _PaymentWebViewState extends State<PaymentWebView> {
  late final WebViewController controller;

  @override
  void initState() {
    super.initState();
    controller = WebViewController()
      ..setJavaScriptMode(JavaScriptMode.unrestricted)
      ..setNavigationDelegate(NavigationDelegate(
        onNavigationRequest: (NavigationRequest request) {
          print('🌐 Navigating to: ${request.url}');
          return NavigationDecision.navigate;
        },
      ))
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
```

This implementation should resolve your payment redirection issue and ensure users are properly directed to the payment gateway at `http://192.168.102.10:8102/`.
