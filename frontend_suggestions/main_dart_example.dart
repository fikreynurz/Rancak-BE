import 'package:firebase_core/firebase_core.dart';
import 'package:firebase_messaging/firebase_messaging.dart';
import 'package:flutter/material.dart';

// Import your existing services
import 'services/fcm_service.dart';
import 'services/notifications/notification_service.dart';

// Background message handler
@pragma('vm:entry-point')
Future<void> _firebaseMessagingBackgroundHandler(RemoteMessage message) async {
  await Firebase.initializeApp();
  debugPrint('🔥 Background FCM message: ${message.notification?.title}');
}

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  
  // Initialize Firebase
  await Firebase.initializeApp();
  
  // Set background message handler
  FirebaseMessaging.onBackgroundMessage(_firebaseMessagingBackgroundHandler);
  
  runApp(MyApp());
}

class MyApp extends StatefulWidget {
  @override
  _MyAppState createState() => _MyAppState();
}

class _MyAppState extends State<MyApp> {
  @override
  void initState() {
    super.initState();
    _initializeServices();
  }

  Future<void> _initializeServices() async {
    try {
      // Initialize FCM service
      await FCMService().initialize();
      
      // Start notification polling service
      NotificationService().startPolling();
      
      debugPrint('✅ All services initialized');
    } catch (e) {
      debugPrint('❌ Error initializing services: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    // Your existing app widget
    return MaterialApp(
      title: 'Your App',
      home: YourHomeWidget(),
    );
  }
}
