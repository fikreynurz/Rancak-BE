package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

type ClientMeta struct {
	Raw             string
	AppName         string
	Platform        string
	PlatformVersion string
	AppVersion      string
}

func parseClientId(raw string) ClientMeta {
	m := ClientMeta{Raw: raw}
	if raw == "" {
		return m
	}

	parts := strings.Split(raw, "-")
	if len(parts) > 0 {
		m.AppName = parts[0]
	}
	if len(parts) > 1 {
		m.Platform = parts[1]
	}
	if len(parts) > 2 {
		m.PlatformVersion = parts[2]
	}
	if len(parts) > 3 {
		m.AppVersion = parts[3]
	}

	return m
}

// GTIPClientMiddleware middleware untuk memproses header GTIP-Client-Id
// Format header: {App_Name}-{PLATFORM}-{platform.version}-{app.version}
// Contoh: RANCAK-ANDROID-14-1.0.1, RANCAK-IOS-18.5-1.0.1
func GTIPClientMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		clientId := c.GetHeader("GTIP-Client-Id")
		clientMeta := parseClientId(clientId)

		// Simpan metadata client untuk digunakan di handler lain
		c.Set("clientMeta", clientMeta)

		c.Next()
	}
}
