package models

import (
	"time"

	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationTypeSuccess NotificationType = "success"
	NotificationTypeWarning NotificationType = "warning"
	NotificationTypeError   NotificationType = "error"
	NotificationTypeInfo    NotificationType = "info"
)

type Notification struct {
	ID            uint             `json:"id" gorm:"primaryKey"`
	UserGTIPID    string           `json:"user_gtip_id" gorm:"column:user_gtip_id;not null;index"`
	TransactionID *uint            `json:"transaction_id" gorm:"index"`
	Title         string           `json:"title" gorm:"not null"`
	Message       string           `json:"message" gorm:"not null"`
	Type          NotificationType `json:"type" gorm:"default:'info'"`
	IsRead        bool             `json:"is_read" gorm:"default:false;index"`
	Metadata      string           `json:"metadata" gorm:"type:text"` // JSON string untuk data tambahan
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	DeletedAt     gorm.DeletedAt   `json:"-" gorm:"index"`

	// Relasi
	Transaction *Transaction `json:"transaction,omitempty" gorm:"foreignKey:TransactionID"`
}

// NotificationDTO untuk response dengan data user
type NotificationDTO struct {
	Notification
	UserName string `json:"user_name,omitempty"`
}
