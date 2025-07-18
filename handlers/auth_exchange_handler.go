package handlers

import (
	"finance-manager/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthExchangeHandler struct {
	AuthExchangeService *services.AuthExchangeService
}

func NewAuthExchangeHandler(service *services.AuthExchangeService) *AuthExchangeHandler {
	return &AuthExchangeHandler{AuthExchangeService: service}
}

func (h *AuthExchangeHandler) ExchangeToken(c *gin.Context) {
	var req struct {
		Token string `json:"token"`
	}

	if err := c.ShouldBindJSON(&req); err != nil || req.Token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing token"})
		return
	}

	data, err := h.AuthExchangeService.ExchangeToken(req.Token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to exchange token", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"accessToken":  data.AccessToken,
		"refreshToken": data.RefreshToken,
		"expiresIn":    data.ExpiresIn,
	})
}
