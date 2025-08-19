import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/foundation.dart';
import '../api_client.dart';
import 'dart:convert';

class FCMService {
  static final FCMService _instance = FCMService._internal();
  factory FCMService() => _instance;
  FCMService._internal();

  final FirebaseMessaging _messaging = FirebaseMessaging.instance;
  final ApiClient _apiClient = ApiClient();
  
  String? _currentToken;
  bool _isInitialized = false;

  /// Initialize Firebase Cloud Messaging
  Future<void> initialize() async {
    if (_isInitialized) return;

    try {
      // Request permissions (iOS)
      NotificationSettings settings = await _messaging.requestPermission(
        alert: true,
        badge: true,
        sound: true,
        provisional: false,
      );

      if (settings.authorizationStatus == AuthorizationStatus.authorized) {
        debugPrint('🔥 FCM: User granted permission');
        
        // Get FCM token
        await _getFCMToken();
        
        // Listen to token refresh
        FirebaseMessaging.instance.onTokenRefresh.listen(_onTokenRefresh);
        
        // Setup message handlers
        _setupMessageHandlers();
        
        _isInitialized = true;
        debugPrint('🔥 FCM: Service initialized successfully');
      } else {
        debugPrint('🔥 FCM: User declined or has not accepted permission');
      }
    } catch (e) {
      debugPrint('🔥 FCM: Error initializing: $e');
    }
  }

  /// Get and register FCM token with backend
  Future<void> _getFCMToken() async {
    try {
      String? token = await _messaging.getToken();
      if (token != null) {
        _currentToken = token;
        debugPrint('🔥 FCM Token: ${token.substring(0, 20)}...');
        
        // Register token with backend
        await _registerTokenWithBackend(token);
      }
    } catch (e) {
      debugPrint('🔥 FCM: Error getting token: $e');
    }
  }

  /// Register FCM token with backend
  Future<void> _registerTokenWithBackend(String token) async {
    try {
      final deviceId = await _getDeviceId();
      final platform = defaultTargetPlatform == TargetPlatform.android ? 'android' : 'ios';
      
      final response = await _apiClient.post(
        '/api/fcm/register',
        data: {
          'token': token,
          'device_id': deviceId,
          'platform': platform,
        },
      );

      if (response.statusCode == 200) {
        debugPrint('✅ FCM token registered successfully with backend');
      } else {
        debugPrint('❌ Failed to register FCM token: ${response.statusCode}');
        debugPrint('Response: ${response.body}');
      }
    } catch (e) {
      debugPrint('❌ Error registering token: $e');
    }
  }

  /// Handle token refresh
  void _onTokenRefresh(String token) {
    debugPrint('🔥 FCM: Token refreshed');
    _currentToken = token;
    _registerTokenWithBackend(token);
  }

  /// Setup message handlers for different app states
  void _setupMessageHandlers() {
    // Foreground messages
    FirebaseMessaging.onMessage.listen((RemoteMessage message) {
      debugPrint('🔥 FCM: Received foreground message');
      debugPrint('Title: ${message.notification?.title}');
      debugPrint('Body: ${message.notification?.body}');
      debugPrint('Data: ${message.data}');
      
      // Handle foreground notification display
      _handleForegroundMessage(message);
    });

    // App opened from notification (background/terminated)
    FirebaseMessaging.onMessageOpenedApp.listen((RemoteMessage message) {
      debugPrint('🔥 FCM: App opened from background notification');
      _handleNotificationTap(message);
    });

    // Check for notification that opened the app (when app was terminated)
    _checkInitialMessage();
  }

  /// Handle foreground notification display
  void _handleForegroundMessage(RemoteMessage message) {
    // You can show local notification here or update UI directly
    debugPrint('🔔 Handling foreground notification: ${message.notification?.title}');
    
    // Trigger notification service to refresh unread count
    // NotificationService().refreshUnreadCount();
  }

  /// Handle notification tap
  void _handleNotificationTap(RemoteMessage message) {
    debugPrint('🔔 Notification tapped: ${message.data}');
    
    // Extract transaction ID from notification data
    final transactionId = message.data['transaction_id'];
    if (transactionId != null) {
      // Navigate to transaction detail
      // You'll need to implement navigation here
      debugPrint('🔔 Should navigate to transaction: $transactionId');
    }
  }

  /// Check if app was opened from notification when terminated
  void _checkInitialMessage() async {
    RemoteMessage? initialMessage = await FirebaseMessaging.instance.getInitialMessage();
    if (initialMessage != null) {
      debugPrint('🔥 FCM: App opened from terminated state via notification');
      _handleNotificationTap(initialMessage);
    }
  }

  /// Get device ID (simplified version)
  Future<String> _getDeviceId() async {
    // You can use device_info_plus package for real device ID
    // For now, generate a simple identifier
    final timestamp = DateTime.now().millisecondsSinceEpoch;
    final platform = defaultTargetPlatform.name;
    return '${platform}_$timestamp';
  }

  /// Unregister FCM token from backend
  Future<void> unregisterToken() async {
    if (_currentToken == null) return;

    try {
      final response = await _apiClient.post(
        '/api/fcm/unregister',
        data: {'token': _currentToken},
      );

      if (response.statusCode == 200) {
        debugPrint('✅ FCM token unregistered successfully');
        _currentToken = null;
      } else {
        debugPrint('❌ Failed to unregister FCM token: ${response.statusCode}');
      }
    } catch (e) {
      debugPrint('❌ Error unregistering token: $e');
    }
  }

  /// Get current FCM token
  String? get currentToken => _currentToken;
}

// Background message handler (must be top-level function)
@pragma('vm:entry-point')
Future<void> _firebaseMessagingBackgroundHandler(RemoteMessage message) async {
  debugPrint('🔥 FCM: Handling background message: ${message.messageId}');
  debugPrint('Title: ${message.notification?.title}');
  debugPrint('Body: ${message.notification?.body}');
  
  // Handle background message
  // You can save to local storage, trigger local notifications, etc.
}
