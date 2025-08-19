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
	title, message, notifType := s.generateNotificationContent(tx, oldStatus)

	metadata := map[string]interface{}{
		"transaction_status": tx.Status,
		"old_status":         oldStatus,
		"transaction_type":   tx.Type,
	}

	metadataJSON, _ := json.Marshal(metadata)

	notification := &models.Notification{
		UserGTIPID:    tx.GTIPID,
		TransactionID: &tx.ID,
		Title:         title,
		Message:       message,
		Type:          notifType,
		IsRead:        false,
		Metadata:      string(metadataJSON),
	}

	if err := s.db.Create(notification).Error; err != nil {
		log.Printf("Failed to create notification: %v", err)
		return err
	}

	log.Printf("✅ Notification created for user %s: %s", tx.GTIPID, title)

	// Send push notification if FCM service is available
	if s.fcmService != nil {
		if err := s.fcmService.SendNotificationToUser(tx.GTIPID, notification); err != nil {
			log.Printf("Failed to send push notification: %v", err)
			// Don't fail the whole operation just because push notification failed
		}
	}

	return nil
}

// generateNotificationContent menghasilkan konten notifikasi berdasarkan status transaksi
func (s *NotificationService) generateNotificationContent(tx *models.Transaction, oldStatus models.TransactionStatus) (string, string, models.NotificationType) {
	switch tx.Status {
	case models.TransactionStatusPending:
		return "Transaksi Menunggu Diproses",
			fmt.Sprintf("Transaksi \"%s\" sedang menunggu diproses.", tx.Description),
			models.NotificationTypeWarning

	case models.TransactionStatusApproved:
		return "Transaksi Disetujui",
			fmt.Sprintf("Transaksi \"%s\" telah disetujui!", tx.Description),
			models.NotificationTypeSuccess

	case models.TransactionStatusRecorded:
		return "Transaksi Dicatat",
			fmt.Sprintf("Transaksi \"%s\" telah berhasil dicatat.", tx.Description),
			models.NotificationTypeInfo

	case models.TransactionStatusRejected:
		return "Transaksi Ditolak",
			fmt.Sprintf("Transaksi \"%s\" ditolak. Silakan cek ulang data!", tx.Description),
			models.NotificationTypeError

	case models.TransactionStatusRevision:
		clarificationText := ""
		if tx.ClarificationNotes != "" {
			clarificationText = fmt.Sprintf(": %s", tx.ClarificationNotes)
		}
		return "Transaksi Butuh Klarifikasi",
			fmt.Sprintf("Transaksi \"%s\" memerlukan klarifikasi%s", tx.Description, clarificationText),
			models.NotificationTypeWarning

	case models.TransactionStatusSubmitted:
		return "Transaksi Selesai",
			fmt.Sprintf("Transaksi \"%s\" selesai diproses.", tx.Description),
			models.NotificationTypeSuccess

	default:
		return fmt.Sprintf("Status Transaksi: %s", tx.Status),
			fmt.Sprintf("Transaksi \"%s\" status terbaru: %s", tx.Description, tx.Status),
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
