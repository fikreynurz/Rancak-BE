package models

import (
	"time"

	"gorm.io/gorm"
)

// FCMToken represents an FCM token for push notifications
type FCMToken struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	UserGTIPID string         `json:"user_gtip_id" gorm:"column:gt_ip_id;not null;index"`
	Token      string         `json:"token" gorm:"not null;unique"`
	DeviceID   string         `json:"device_id" gorm:"not null"`
	Platform   string         `json:"platform" gorm:"not null"` // android, ios, web
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	LastUsed   time.Time      `json:"last_used"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}
