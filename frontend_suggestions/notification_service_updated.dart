import 'dart:async';
import 'package:flutter/foundation.dart';
import 'notification_repository.dart';
import '../fcm_service.dart';

class NotificationService extends ChangeNotifier {
  static final NotificationService _instance = NotificationService._internal();
  factory NotificationService() => _instance;
  NotificationService._internal();

  final NotificationRepository _repository = NotificationRepository();
  final FCMService _fcmService = FCMService();
  
  int _unreadCount = 0;
  int get unreadCount => _unreadCount;

  Timer? _pollingTimer;
  bool _isPolling = false;
  bool _isInitialized = false;
  
  static const Duration _pollingInterval = Duration(seconds: 30);

  /// Initialize the service
  Future<void> initialize() async {
    if (_isInitialized) return;
    
    try {
      // Initialize FCM service
      await _fcmService.initialize();
      
      // Initial unread count load
      await refreshUnreadCount();
      
      _isInitialized = true;
      debugPrint('🔔 NotificationService: Initialized');
    } catch (e) {
      debugPrint('🔔 NotificationService: Error initializing: $e');
    }
  }

  /// Start polling for notification updates
  void startPolling() {
    if (_isPolling) return;
    
    _isPolling = true;
    debugPrint('🔔 NotificationService: Starting polling');
    
    // Ensure service is initialized
    if (!_isInitialized) {
      initialize();
    }
    
    // Setup periodic polling
    _pollingTimer = Timer.periodic(_pollingInterval, (_) {
      refreshUnreadCount();
    });
  }

  /// Stop polling for notification updates
  void stopPolling() {
    if (!_isPolling) return;
    
    _isPolling = false;
    _pollingTimer?.cancel();
    _pollingTimer = null;
    debugPrint('🔔 NotificationService: Stopped polling');
  }

  /// Manually refresh unread count
  Future<void> refreshUnreadCount() async {
    try {
      final count = await _repository.getUnreadCount();
      if (count != _unreadCount) {
        final oldCount = _unreadCount;
        _unreadCount = count;
        notifyListeners();
        
        debugPrint('🔔 NotificationService: Unread count updated: $oldCount → $count');
        
        // If count increased, potentially show notification
        if (count > oldCount && oldCount > 0) {
          _onNewNotificationReceived(count - oldCount);
        }
      }
    } catch (e) {
      debugPrint('🔔 NotificationService: Error refreshing unread count: $e');
    }
  }

  /// Called when new notifications are detected
  void _onNewNotificationReceived(int newCount) {
    debugPrint('🔔 NotificationService: $newCount new notification(s) received');
    // FCM push notifications will handle the display
    // This is just for badge count updates
  }

  /// Mark notification as read and update count
  Future<bool> markAsRead(int notificationId) async {
    try {
      final success = await _repository.markAsRead(notificationId);
      if (success && _unreadCount > 0) {
        _unreadCount--;
        notifyListeners();
      }
      return success;
    } catch (e) {
      debugPrint('🔔 NotificationService: Error marking as read: $e');
      return false;
    }
  }

  /// Mark all notifications as read
  Future<bool> markAllAsRead() async {
    try {
      final success = await _repository.markAllAsRead();
      if (success) {
        _unreadCount = 0;
        notifyListeners();
      }
      return success;
    } catch (e) {
      debugPrint('🔔 NotificationService: Error marking all as read: $e');
      return false;
    }
  }

  /// Register for FCM notifications after login
  Future<void> registerAfterLogin() async {
    try {
      await _fcmService.initialize();
      debugPrint('🔔 NotificationService: FCM registered after login');
    } catch (e) {
      debugPrint('🔔 NotificationService: Error registering FCM after login: $e');
    }
  }

  /// Unregister FCM token (call on logout)
  Future<void> unregisterOnLogout() async {
    try {
      await _fcmService.unregisterToken();
      stopPolling();
      _unreadCount = 0;
      notifyListeners();
      debugPrint('🔔 NotificationService: Unregistered on logout');
    } catch (e) {
      debugPrint('🔔 NotificationService: Error unregistering on logout: $e');
    }
  }

  @override
  void dispose() {
    stopPolling();
    super.dispose();
  }
}
