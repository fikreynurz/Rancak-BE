package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"log"

	"gorm.io/gorm"
)

type NotificationService struct {
	db              *gorm.DB
	userInfoService *UserInfoService
	fcmService      *FCMService
}

func NewNotificationService(db *gorm.DB, userInfoService *UserInfoService, fcmService *FCMService) *NotificationService {
	return &NotificationService{
		db:              db,
		userInfoService: userInfoService,
		fcmService:      fcmService,
	}
}

// CreateTransactionNotification membuat notifikasi berdasarkan perubahan status transaksi
func (s *NotificationService) CreateTransactionNotification(tx *models.Transaction, oldStatus models.TransactionStatus) error {
	// Skip if no actual status change
	if tx.Status == oldStatus {
		log.Printf("ℹ️ No status change for transaction %d (%s), skipping notification", tx.ID, tx.Status)
		return nil
	}

	log.Printf("📢 Creating notification for transaction %d: %s → %s", tx.ID, oldStatus, tx.Status)

	title, message, notifType := s.generateNotificationContent(tx, oldStatus)

	metadata := map[string]interface{}{
		"transaction_status": tx.Status,
		"old_status":         oldStatus,
		"transaction_type":   tx.Type,
	}

	metadataJSON, _ := json.Marshal(metadata)

	// Always notify the user who created the transaction (customer)
	// Only users have mobile devices with FCM, not admin/recorder/reviewer
	targetUserGTIPID := tx.GTIPID

	// Skip if target user is empty
	if targetUserGTIPID == "" {
		log.Printf("⚠️ No target user for notification (tx %d, status %s)", tx.ID, tx.Status)
		return nil
	}

	log.Printf("🎯 Target user for notification: %s", targetUserGTIPID)

	notification := &models.Notification{
		UserGTIPID:    targetUserGTIPID,
		TransactionID: &tx.ID,
		Title:         title,
		Message:       message,
		Type:          notifType,
		IsRead:        false,
		Metadata:      string(metadataJSON),
	}

	if err := s.db.Create(notification).Error; err != nil {
		log.Printf("❌ Failed to create notification: %v", err)
		return err
	}

	log.Printf("✅ Notification created for user %s: %s", targetUserGTIPID, title)

	// Send FCM push notification
	if s.fcmService != nil {
		log.Printf("🔥 FCM: Sending notification to user %s: %s", targetUserGTIPID, title)
		if err := s.fcmService.SendNotificationToUser(targetUserGTIPID, notification); err != nil {
			log.Printf("❌ Failed to send push notification: %v", err)
			// Don't fail the whole operation just because push notification failed
		}
	} else {
		log.Printf("⚠️ FCM service not available, skipping push notification")
	}

	return nil
}

// generateNotificationContent menghasilkan konten notifikasi berdasarkan status transaksi
func (s *NotificationService) generateNotificationContent(tx *models.Transaction, oldStatus models.TransactionStatus) (string, string, models.NotificationType) {
	switch tx.Status {
	case models.TransactionStatusPending:
		return "Transaksi Menunggu Diproses",
			fmt.Sprintf("Transaksi \"%s\" telah dibuat dan menunggu diproses oleh admin.", tx.Description),
			models.NotificationTypeWarning

	case models.TransactionStatusAssigned:
		if oldStatus == models.TransactionStatusClarificationNeeded {
			return "Klarifikasi Selesai",
				fmt.Sprintf("Transaksi \"%s\" - klarifikasi telah diselesaikan dan sedang diproses kembali.", tx.Description),
				models.NotificationTypeInfo
		}
		return "Transaksi Sedang Diproses",
			fmt.Sprintf("Transaksi \"%s\" telah ditugaskan ke tim dan sedang dalam proses pencatatan.", tx.Description),
			models.NotificationTypeInfo

	case models.TransactionStatusRecorded:
		return "Transaksi Telah Dicatat",
			fmt.Sprintf("Transaksi \"%s\" telah dicatat dan sedang menunggu review dari reviewer.", tx.Description),
			models.NotificationTypeInfo

	case models.TransactionStatusApproved:
		return "Transaksi Disetujui",
			fmt.Sprintf("Selamat! Transaksi \"%s\" telah disetujui dan akan segera diproses ke ERPNext.", tx.Description),
			models.NotificationTypeSuccess

	case models.TransactionStatusSubmitted:
		return "Transaksi Selesai",
			fmt.Sprintf("Transaksi \"%s\" telah selesai diproses dan berhasil dikirim ke sistem ERPNext.", tx.Description),
			models.NotificationTypeSuccess

	case models.TransactionStatusRejected:
		return "Transaksi Ditolak",
			fmt.Sprintf("Maaf, transaksi \"%s\" ditolak. Silakan periksa kembali data dan dokumen Anda.", tx.Description),
			models.NotificationTypeError

	case models.TransactionStatusRevision:
		return "Transaksi Butuh Perbaikan",
			fmt.Sprintf("Transaksi \"%s\" memerlukan perbaikan. Tim perlu melakukan pemeriksaan ulang pada transaksi.", tx.Description),
			models.NotificationTypeWarning

	case models.TransactionStatusClarificationNeeded:
		clarificationText := ""
		if tx.ClarificationNotes != "" {
			clarificationText = fmt.Sprintf("\n\nCatatan: %s", tx.ClarificationNotes)
		}
		return "Butuh Klarifikasi Data",
			fmt.Sprintf("Transaksi \"%s\" memerlukan klarifikasi tambahan dari Anda. Mohon lengkapi data atau dokumen yang diperlukan.%s", tx.Description, clarificationText),
			models.NotificationTypeWarning

	default:
		return fmt.Sprintf("Update Transaksi: %s", tx.Status),
			fmt.Sprintf("Status terbaru transaksi \"%s\": %s", tx.Description, tx.Status),
			models.NotificationTypeInfo
	}
}

// GetNotificationsByUserGTIPID mengambil notifikasi untuk user tertentu
func (s *NotificationService) GetNotificationsByUserGTIPID(gtipID string, page, pageSize int, onlyUnread bool) ([]models.Notification, int64, error) {
	var notifications []models.Notification
	var total int64

	offset := (page - 1) * pageSize
	// Use standardized column name gt_ip_id. Keep alias in struct json tag for backward compat.
	query := s.db.Model(&models.Notification{}).Where("gt_ip_id = ?", gtipID)

	if onlyUnread {
		query = query.Where("is_read = ?", false)
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get notifications with pagination
	err := query.
		Preload("Transaction").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&notifications).Error

	return notifications, total, err
}

// MarkAsRead menandai notifikasi sebagai sudah dibaca
func (s *NotificationService) MarkAsRead(notificationID uint, userGTIPID string) error {
	return s.db.Model(&models.Notification{}).
		Where("id = ? AND gt_ip_id = ?", notificationID, userGTIPID).
		Update("is_read", true).Error
}

// MarkAllAsRead menandai semua notifikasi user sebagai sudah dibaca
func (s *NotificationService) MarkAllAsRead(userGTIPID string) error {
	return s.db.Model(&models.Notification{}).
		Where("gt_ip_id = ? AND is_read = ?", userGTIPID, false).
		Update("is_read", true).Error
}

// GetUnreadCount mendapatkan jumlah notifikasi yang belum dibaca
func (s *NotificationService) GetUnreadCount(userGTIPID string) (int64, error) {
	var count int64
	err := s.db.Model(&models.Notification{}).
		Where("gt_ip_id = ? AND is_read = ?", userGTIPID, false).
		Count(&count).Error
	return count, err
}
