package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type FCMHandler struct {
	fcmService *services.FCMService
}

func NewFCMHandler(fcmService *services.FCMService) *FCMHandler {
	return &FCMHandler{fcmService: fcmService}
}

type RegisterTokenRequest struct {
	Token    string `json:"token" binding:"required"`
	DeviceID string `json:"device_id" binding:"required"`
	Platform string `json:"platform" binding:"required"` // android, ios, web
}

type UnregisterTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

// RegisterToken registers a new FCM token for push notifications
func (h *FCMHandler) RegisterToken(c *gin.Context) {
	startTime := time.Now()
	log.Printf("🔥 FCM: Registration request received")

	var req RegisterTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("❌ FCM: Invalid request data: %v", err)
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid request data",
			err.Error(),
		))
		return
	}

	// Get user GTIP ID from context (set by auth middleware)
	userGTIPID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		log.Printf("❌ FCM: User not authenticated")
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"",
		))
		return
	}

	gtipID := userGTIPID.(string)
	log.Printf("🔥 FCM: Registering token for user %s", gtipID)

	err := h.fcmService.RegisterToken(gtipID, req.Token, req.DeviceID, req.Platform)
	if err != nil {
		log.Printf("❌ FCM: Failed to register token: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to register FCM token",
			err.Error(),
		))
		return
	}

	duration := time.Since(startTime)
	log.Printf("✅ FCM: Token registered successfully in %v", duration)

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"FCM token registered successfully",
	))
}

// UnregisterToken deactivates an FCM token
func (h *FCMHandler) UnregisterToken(c *gin.Context) {
	var req UnregisterTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid request data",
			err.Error(),
		))
		return
	}

	err := h.fcmService.UnregisterToken(req.Token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to unregister FCM token",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		nil,
		"FCM token unregistered successfully",
	))
}

// TestPushNotification sends a test push notification to user's devices
func (h *FCMHandler) TestPushNotification(c *gin.Context) {
	startTime := time.Now()
	log.Printf("🧪 FCM: Test push notification request received")

	// Get user GTIP ID from context (set by auth middleware)
	userGTIPID, exists := c.Get(models.GtipUserIDKey)
	if !exists {
		log.Printf("❌ FCM: User not authenticated for test")
		c.JSON(http.StatusUnauthorized, models.NewErrorResponse(
			http.StatusUnauthorized,
			"User not authenticated",
			"",
		))
		return
	}

	gtipID := userGTIPID.(string)
	log.Printf("🧪 FCM: Sending test notification to user %s", gtipID)

	// Send test push notification
	if err := h.fcmService.TestPushNotification(gtipID); err != nil {
		log.Printf("❌ FCM: Error sending test notification: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to send test push notification",
			err.Error(),
		))
		return
	}

	duration := time.Since(startTime)
	log.Printf("✅ FCM: Test notification sent successfully in %v", duration)

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{"user_gtip_id": gtipID},
		"Test push notification sent successfully",
	))
}
