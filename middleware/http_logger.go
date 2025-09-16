package middleware

import (
	"bytes"
	"finance-manager/services"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// HTTPLoggerMiddleware creates a middleware that logs HTTP requests/responses to external logger
func HTTPLoggerMiddleware(loggerService *services.LoggerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Record start time
		startTime := time.Now()

		// Read and restore request body
		var requestBody string
		if c.Request.Body != nil {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				requestBody = string(bodyBytes)
				// Restore the body for further processing
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}
		}

		// Create a response writer wrapper to capture response
		responseWriter := &responseWriterWrapper{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = responseWriter

		// Process request
		c.Next()

		// Calculate elapsed time
		elapsedTime := uint32(time.Since(startTime).Milliseconds())

		// Get response details
		responseCode := uint16(c.Writer.Status())
		responseBody := responseWriter.body.String()

		// Determine log level based on response code
		var logLevel services.LogLevel
		switch {
		case responseCode >= 500:
			logLevel = services.ERROR
		case responseCode >= 400:
			logLevel = services.NOTICE
		default:
			logLevel = services.INFO
		}

		// Get HTTP method
		httpMethod := services.HTTPMethodFromString(c.Request.Method)

		// Get user information from context (if available)
		var userID *uint32
		var tenantID *uint32
		var clientID string

		// Try to get GTIP user info from context
		if gtipUser, exists := c.Get("gtip_user"); exists {
			if userMap, ok := gtipUser.(map[string]interface{}); ok {
				if id, exists := userMap["user_id"]; exists {
					if idFloat, ok := id.(float64); ok {
						uid := uint32(idFloat)
						userID = &uid
					}
				}
				if tid, exists := userMap["tenant_id"]; exists {
					if tidFloat, ok := tid.(float64); ok {
						tid32 := uint32(tidFloat)
						tenantID = &tid32
					}
				}
			}
		}

		// Get client ID from header
		clientID = c.GetHeader("GTIP-Client-Id")

		// Sanitize request and response data
		sanitizedRequestBody := services.SanitizeRequestBody(requestBody)
		sanitizedRequestHeaders := services.SanitizeHeaders(c.Request.Header)

		// Only log response body for errors to reduce log volume
		var sanitizedResponseBody string
		if responseCode >= 400 {
			sanitizedResponseBody = services.SanitizeRequestBody(responseBody)
		}

		// Generate action name based on endpoint
		action := generateActionName(c.Request.Method, c.FullPath())

		// Create log request
		logReq := &services.LogRequest{
			Level:           logLevel,
			Action:          action,
			Method:          httpMethod,
			Details:         generateLogDetails(c.Request.Method, c.FullPath(), responseCode),
			URL:             c.Request.RequestURI,
			ElapsedTime:     &elapsedTime,
			UserID:          userID,
			TenantID:        tenantID,
			ClientID:        clientID,
			RequestHeaders:  sanitizedRequestHeaders,
			RequestBody:     sanitizedRequestBody,
			ResponseHeaders: "", // Usually not needed unless error
			ResponseBody:    sanitizedResponseBody,
			ResponseCode:    &responseCode,
		}

		// Add error information if response indicates error
		if responseCode >= 400 {
			logReq.ErrorCode = strconv.Itoa(int(responseCode))
			if responseCode >= 500 {
				logReq.ErrorMessage = "Internal server error occurred"
			} else {
				logReq.ErrorMessage = "Client error occurred"
			}
		}

		// Send log asynchronously to avoid blocking the request
		go func() {
			if err := loggerService.SendLog(logReq); err != nil {
				// Log locally if external logging fails (fallback)
				// You might want to use a local logger here
				// log.Printf("Failed to send log to external service: %v", err)
			}
		}()
	}
}

// responseWriterWrapper wraps gin.ResponseWriter to capture response body
type responseWriterWrapper struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriterWrapper) Write(data []byte) (int, error) {
	// Write to both the original response and our buffer
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

// generateActionName creates an action name based on HTTP method and path
func generateActionName(method, path string) string {
	// Remove parameter placeholders and convert to action format
	cleanPath := strings.ReplaceAll(path, "/:", "_")
	cleanPath = strings.ReplaceAll(cleanPath, "/", ".")
	cleanPath = strings.Trim(cleanPath, ".")

	// Convert method to action verb
	var actionVerb string
	switch strings.ToUpper(method) {
	case "GET":
		if strings.Contains(cleanPath, "id") || strings.Contains(cleanPath, "Id") {
			actionVerb = "get"
		} else {
			actionVerb = "list"
		}
	case "POST":
		actionVerb = "create"
	case "PUT", "PATCH":
		actionVerb = "update"
	case "DELETE":
		actionVerb = "delete"
	default:
		actionVerb = strings.ToLower(method)
	}

	// Clean up path for action name
	if cleanPath == "" || cleanPath == "api" {
		return actionVerb
	}

	// Remove common prefixes
	cleanPath = strings.TrimPrefix(cleanPath, "api.")

	return actionVerb + "_" + cleanPath
}

// generateLogDetails creates human-readable log details
func generateLogDetails(method, path string, responseCode uint16) string {
	return strings.ToUpper(method) + " " + path + " - " + strconv.Itoa(int(responseCode))
}
