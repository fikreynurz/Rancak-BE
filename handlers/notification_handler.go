package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	notificationService *services.NotificationService
}

func NewNotificationHandler(notificationService *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// GetNotifications mendapatkan daftar notifikasi untuk user
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey) // Dari JWT middleware

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	onlyUnread := c.Query("only_unread") == "true"

	notifications, total, err := h.notificationService.GetNotificationsByUserGTIPID(gtipID, page, pageSize, onlyUnread)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get notifications",
			err.Error(),
		))
		return
	}

	response := map[string]interface{}{
		"items":     notifications,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		"Notifications retrieved successfully",
	))
}

// MarkAsRead menandai notifikasi sebagai sudah dibaca
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)
	notificationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid notification ID",
			"ID must be a number",
		))
		return
	}

	err = h.notificationService.MarkAsRead(uint(notificationID), gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to mark notification as read",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"Notification marked as read",
	))
}

// MarkAllAsRead menandai semua notifikasi sebagai sudah dibaca
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)

	err := h.notificationService.MarkAllAsRead(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to mark all notifications as read",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"All notifications marked as read",
	))
}

// GetUnreadCount mendapatkan jumlah notifikasi yang belum dibaca
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	gtipID := c.GetString(models.GtipUserIDKey)

	// Debug: cek apakah gtipID ada
	if gtipID == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			1001,
			"User GTIP ID not found in context",
			"Authentication required",
		))
		return
	}

	count, err := h.notificationService.GetUnreadCount(gtipID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			1002,
			"Failed to get unread count",
			err.Error(),
		))
		return
	}

	response := map[string]interface{}{
		"unread_count": count,
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		response,
		"Unread count retrieved successfully",
	))
}
