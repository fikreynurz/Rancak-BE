package services

import (
	"context"
	"finance-manager/models"
	"fmt"
	"log"
	"strings"
	"time"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
	"gorm.io/gorm"
)

type FCMService struct {
	db     *gorm.DB
	client *messaging.Client
}

func NewFCMService(db *gorm.DB, serviceAccountPath string, projectID string) (*FCMService, error) {
	var client *messaging.Client

	log.Printf("🔥 FCM Service Init - Path: %s, ProjectID: %s", serviceAccountPath, projectID)

	if serviceAccountPath != "" && projectID != "" {
		config := &firebase.Config{
			ProjectID: projectID,
		}
		opt := option.WithCredentialsFile(serviceAccountPath)
		app, err := firebase.NewApp(context.Background(), config, opt)
		if err != nil {
			log.Printf("❌ Failed to initialize Firebase app: %v", err)
		} else {
			client, err = app.Messaging(context.Background())
			if err != nil {
				log.Printf("❌ Failed to initialize Firebase messaging client: %v", err)
			} else {
				log.Printf("✅ Firebase messaging client initialized successfully")
			}
		}
	} else {
		log.Printf("⚠️ Firebase service account path or project ID not configured - FCM will not work")
	}

	return &FCMService{
		db:     db,
		client: client,
	}, nil
}

// RegisterToken registers a new FCM token for a user (IDEMPOTENT)
func (s *FCMService) RegisterToken(userGTIPID, token, deviceID, platform string) error {
	log.Printf("🔥 FCM: Registering token for user %s, device %s", userGTIPID, deviceID)

	// Check if token already exists - if yes, just update the metadata
	var existing models.FCMToken
	err := s.db.Where("token = ?", token).First(&existing).Error

	if err == nil {
		// Token exists, update it
		updates := map[string]interface{}{
			"gt_ip_id":  userGTIPID,
			"device_id": deviceID,
			"platform":  platform,
			"is_active": true,
			"last_used": time.Now(),
		}

		err = s.db.Model(&existing).Updates(updates).Error
		if err != nil {
			log.Printf("❌ FCM: Failed to update existing token: %v", err)
			return err
		}
		log.Printf("✅ FCM: Updated existing token for user %s", userGTIPID)
		return nil
	}

	// Token doesn't exist, create new one
	fcmToken := &models.FCMToken{
		UserGTIPID: userGTIPID,
		Token:      token,
		DeviceID:   deviceID,
		Platform:   platform,
		IsActive:   true,
		LastUsed:   time.Now(),
	}

	err = s.db.Create(fcmToken).Error
	if err != nil {
		// Handle race condition: token might have been created between check and insert
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "1062") {
			log.Printf("⚠️ FCM: Token already exists (race condition), treating as success")
			return nil
		}
		log.Printf("❌ FCM: Failed to create new token: %v", err)
		return err
	}

	log.Printf("✅ FCM: Created new token for user %s", userGTIPID)
	return nil
}

// UnregisterToken deactivates an FCM token
func (s *FCMService) UnregisterToken(token string) error {
	return s.db.Model(&models.FCMToken{}).
		Where("token = ?", token).
		Update("is_active", false).Error
}

// SendNotificationToUser sends a push notification to all active devices of a user
func (s *FCMService) SendNotificationToUser(userGTIPID string, notification *models.Notification) error {
	if s.client == nil {
		log.Printf("⚠️ FCM client not initialized, skipping push notification for user %s", userGTIPID)
		return nil
	}

	// Ambil token per platform
	var toks []models.FCMToken
	if err := s.db.Where("gt_ip_id = ? AND is_active = ?", userGTIPID, true).Find(&toks).Error; err != nil {
		return fmt.Errorf("failed to get FCM tokens: %w", err)
	}
	if len(toks) == 0 {
		log.Printf("No active FCM tokens for user %s", userGTIPID)
		return nil
	}

	var androidTokens, iosTokens []string
	for _, t := range toks {
		switch t.Platform {
		case "android":
			androidTokens = append(androidTokens, t.Token)
		case "ios":
			iosTokens = append(iosTokens, t.Token)
		}
	}

	// Payload data konsisten dengan frontend
	data := map[string]string{
		"type":         string(notification.Type),
		"title":        notification.Title,
		"body":         notification.Message,
		"message":      notification.Message,  // fallback
		"metadata":     notification.Metadata, // json string
		"click_action": "FLUTTER_NOTIFICATION_CLICK",
	}
	if notification.TransactionID != nil {
		data["transaction_id"] = fmt.Sprintf("%d", *notification.TransactionID)
	}

	ctx := context.Background()

	// Log target summary
	log.Printf("FCM target: %d android, %d ios tokens (user=%s)", len(androidTokens), len(iosTokens), userGTIPID)

	// ANDROID: DATA-ONLY (no Notification block!) - Send per token to avoid /batch endpoint
	if len(androidTokens) > 0 {
		androidSuccess := 0
		androidFailed := 0
		for _, tok := range androidTokens {
			_, err := s.client.Send(ctx, &messaging.Message{
				Data:  data,
				Token: tok,
				Android: &messaging.AndroidConfig{
					Priority: "high",
				},
			})
			if err != nil {
				androidFailed++
				log.Printf("FCM Android token %s failed: %v", tok, err)
				if messaging.IsRegistrationTokenNotRegistered(err) || messaging.IsInvalidArgument(err) {
					_ = s.UnregisterToken(tok)
					log.Printf("🗑️ Deactivated invalid FCM token: %s", tok)
				}
			} else {
				androidSuccess++
				log.Printf("FCM Android token %s ok", tok)
			}
		}
		log.Printf("FCM Android: %d ok, %d fail", androidSuccess, androidFailed)
	}

	// iOS: Notification + Data - Send per token to avoid /batch endpoint
	if len(iosTokens) > 0 {
		iosSuccess := 0
		iosFailed := 0
		for _, tok := range iosTokens {
			_, err := s.client.Send(ctx, &messaging.Message{
				Notification: &messaging.Notification{
					Title: notification.Title,
					Body:  notification.Message,
				},
				Data:  data,
				Token: tok,
				APNS: &messaging.APNSConfig{
					Headers: map[string]string{"apns-priority": "10"},
					Payload: &messaging.APNSPayload{
						Aps: &messaging.Aps{
							Alert: &messaging.ApsAlert{
								Title: notification.Title,
								Body:  notification.Message,
							},
							Sound: "default",
						},
					},
				},
			})
			if err != nil {
				iosFailed++
				log.Printf("FCM iOS token %s failed: %v", tok, err)
				if messaging.IsRegistrationTokenNotRegistered(err) || messaging.IsInvalidArgument(err) {
					_ = s.UnregisterToken(tok)
					log.Printf("🗑️ Deactivated invalid FCM token: %s", tok)
				}
			} else {
				iosSuccess++
				log.Printf("FCM iOS token %s ok", tok)
			}
		}
		log.Printf("FCM iOS: %d ok, %d fail", iosSuccess, iosFailed)
	}

	return nil
}

// CleanupExpiredTokens removes old and inactive tokens
func (s *FCMService) CleanupExpiredTokens() error {
	// Remove tokens not used for 30 days
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	return s.db.Where("last_used < ? OR is_active = ?", thirtyDaysAgo, false).
		Delete(&models.FCMToken{}).Error
}

// TestPushNotification sends a test notification to user's devices
func (s *FCMService) TestPushNotification(gtipID string) error {
	if s.client == nil {
		log.Printf("⚠️ FCM client not initialized, skipping test push notification for user %s", gtipID)
		return nil
	}

	log.Printf("🔥 FCM: Sending test notification to user %s", gtipID)

	// Get all active FCM tokens for user split by platform
	var toks []models.FCMToken
	result := s.db.Where("gt_ip_id = ? AND is_active = ?", gtipID, true).Find(&toks)
	if result.Error != nil {
		return fmt.Errorf("failed to get user FCM tokens: %v", result.Error)
	}

	if len(toks) == 0 {
		log.Printf("⚠️ FCM: No active tokens found for user %s", gtipID)
		return fmt.Errorf("no active FCM tokens found for user")
	}

	var androidTokens, iosTokens []string
	for _, t := range toks {
		switch t.Platform {
		case "android":
			androidTokens = append(androidTokens, t.Token)
		case "ios":
			iosTokens = append(iosTokens, t.Token)
		}
	}

	log.Printf("🔥 FCM: Found %d Android, %d iOS tokens for user %s", len(androidTokens), len(iosTokens), gtipID)

	// Create FCM message data
	data := map[string]string{
		"type":           "test",
		"title":          "🧪 Test Push Notification",
		"body":           "Jika Anda melihat notifikasi ini, push notifications sudah bekerja dengan baik!",
		"message":        "Jika Anda melihat notifikasi ini, push notifications sudah bekerja dengan baik!",
		"click_action":   "FLUTTER_NOTIFICATION_CLICK",
		"test_timestamp": fmt.Sprintf("%d", time.Now().Unix()),
	}

	log.Printf("🔥 FCM target: %d android, %d ios tokens (user=%s)", len(androidTokens), len(iosTokens), gtipID)

	ctx := context.Background()

	// ANDROID: DATA-ONLY (no Notification block!) - Send per token to avoid /batch endpoint
	if len(androidTokens) > 0 {
		androidSuccess := 0
		androidFailed := 0
		for _, tok := range androidTokens {
			_, err := s.client.Send(ctx, &messaging.Message{
				Data:  data,
				Token: tok,
				Android: &messaging.AndroidConfig{
					Priority: "high",
				},
			})
			if err != nil {
				androidFailed++
				log.Printf("FCM Test Android token %s failed: %v", tok, err)
				if messaging.IsRegistrationTokenNotRegistered(err) || messaging.IsInvalidArgument(err) {
					_ = s.UnregisterToken(tok)
					log.Printf("🗑️ Deactivated invalid FCM token: %s", tok)
				}
			} else {
				androidSuccess++
				log.Printf("FCM Test Android token %s ok", tok)
			}
		}
		log.Printf("FCM Test Android: %d ok, %d fail", androidSuccess, androidFailed)
	}

	// iOS: Notification + Data - Send per token to avoid /batch endpoint
	if len(iosTokens) > 0 {
		iosSuccess := 0
		iosFailed := 0
		for _, tok := range iosTokens {
			_, err := s.client.Send(ctx, &messaging.Message{
				Notification: &messaging.Notification{
					Title: "🧪 Test Push Notification",
					Body:  "Jika Anda melihat notifikasi ini, push notifications sudah bekerja dengan baik!",
				},
				Data:  data,
				Token: tok,
				APNS: &messaging.APNSConfig{
					Headers: map[string]string{"apns-priority": "10"},
					Payload: &messaging.APNSPayload{
						Aps: &messaging.Aps{
							Alert: &messaging.ApsAlert{
								Title: "🧪 Test Push Notification",
								Body:  "Jika Anda melihat notifikasi ini, push notifications sudah bekerja dengan baik!",
							},
							Badge: func() *int { i := 1; return &i }(),
							Sound: "default",
						},
					},
				},
			})
			if err != nil {
				iosFailed++
				log.Printf("FCM Test iOS token %s failed: %v", tok, err)
				if messaging.IsRegistrationTokenNotRegistered(err) || messaging.IsInvalidArgument(err) {
					_ = s.UnregisterToken(tok)
					log.Printf("🗑️ Deactivated invalid FCM token: %s", tok)
				}
			} else {
				iosSuccess++
				log.Printf("FCM Test iOS token %s ok", tok)
			}
		}
		log.Printf("FCM Test iOS: %d ok, %d fail", iosSuccess, iosFailed)
	}

	if len(androidTokens) > 0 || len(iosTokens) > 0 {
		return nil
	} else {
		return fmt.Errorf("all test notifications failed to send")
	}
}
