package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// LogLevel represents the log level enum
type LogLevel int

const (
	TRACE     LogLevel = 1
	DEBUG     LogLevel = 2
	INFO      LogLevel = 3
	NOTICE    LogLevel = 4
	WARNING   LogLevel = 5
	ERROR     LogLevel = 6
	CRITICAL  LogLevel = 7
	ALERT     LogLevel = 8
	EMERGENCY LogLevel = 9
)

// HTTPMethod represents the HTTP method enum
type HTTPMethod int

const (
	GET    HTTPMethod = 1
	POST   HTTPMethod = 2
	PUT    HTTPMethod = 3
	PATCH  HTTPMethod = 4
	DELETE HTTPMethod = 5
)

// LogRequest represents the structure for sending logs to the logger endpoint
type LogRequest struct {
	Level           LogLevel    `json:"level"`
	Action          string      `json:"action"`
	Method          *HTTPMethod `json:"method,omitempty"`
	Details         string      `json:"details,omitempty"`
	URL             string      `json:"url,omitempty"`
	ElapsedTime     *uint32     `json:"elapsedTime,omitempty"`
	UserID          *uint32     `json:"userId,omitempty"`
	GuestUserID     *uint32     `json:"guestUserId,omitempty"`
	SessionID       *uint32     `json:"sessionId,omitempty"`
	TenantID        *uint32     `json:"tenantId,omitempty"`
	ClientID        string      `json:"clientId,omitempty"`
	RequestHeaders  string      `json:"requestHeaders,omitempty"`
	RequestBody     string      `json:"requestBody,omitempty"`
	ResponseHeaders string      `json:"responseHeaders,omitempty"`
	ResponseBody    string      `json:"responseBody,omitempty"`
	ResponseCode    *uint16     `json:"responseCode,omitempty"`
	ErrorCode       string      `json:"errorCode,omitempty"`
	ErrorMessage    string      `json:"errorMessage,omitempty"`
	StackTrace      string      `json:"stackTrace,omitempty"`
	Timestamp       string      `json:"timestamp"`
}

// LoggerService handles sending logs to external logger endpoint
type LoggerService struct {
	endpoint    string
	httpClient  *http.Client
	serviceName string
}

// NewLoggerService creates a new logger service
func NewLoggerService(endpoint, serviceName string) *LoggerService {
	return &LoggerService{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		serviceName: serviceName,
	}
}

// SendLog sends a log entry to the external logger endpoint
func (s *LoggerService) SendLog(logReq *LogRequest) error {
	// Set timestamp if not provided
	if logReq.Timestamp == "" {
		logReq.Timestamp = time.Now().Format("2006-01-02T15:04:05.000Z07:00")
	}

	// Ensure action follows the {serviceName}.{action} format
	if !strings.Contains(logReq.Action, ".") {
		logReq.Action = fmt.Sprintf("%s.%s", s.serviceName, logReq.Action)
	}

	jsonData, err := json.Marshal(logReq)
	if err != nil {
		return fmt.Errorf("failed to marshal log request: %w", err)
	}

	req, err := http.NewRequest("POST", s.endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send log: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("logger endpoint returned error status: %d", resp.StatusCode)
	}

	return nil
}

// Helper methods for different log levels

func (s *LoggerService) LogTrace(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   TRACE,
		Action:  action,
		Details: details,
	})
}

func (s *LoggerService) LogDebug(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   DEBUG,
		Action:  action,
		Details: details,
	})
}

func (s *LoggerService) LogInfo(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   INFO,
		Action:  action,
		Details: details,
	})
}

func (s *LoggerService) LogNotice(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   NOTICE,
		Action:  action,
		Details: details,
	})
}

func (s *LoggerService) LogWarning(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   WARNING,
		Action:  action,
		Details: details,
	})
}

func (s *LoggerService) LogError(action, details, errorCode, errorMessage, stackTrace string) error {
	return s.SendLog(&LogRequest{
		Level:        ERROR,
		Action:       action,
		Details:      details,
		ErrorCode:    errorCode,
		ErrorMessage: errorMessage,
		StackTrace:   stackTrace,
	})
}

func (s *LoggerService) LogCritical(action, details, errorMessage string) error {
	return s.SendLog(&LogRequest{
		Level:        CRITICAL,
		Action:       action,
		Details:      details,
		ErrorMessage: errorMessage,
	})
}

func (s *LoggerService) LogAlert(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   ALERT,
		Action:  action,
		Details: details,
	})
}

func (s *LoggerService) LogEmergency(action, details string) error {
	return s.SendLog(&LogRequest{
		Level:   EMERGENCY,
		Action:  action,
		Details: details,
	})
}

// HTTPMethodFromString converts HTTP method string to HTTPMethod enum
func HTTPMethodFromString(method string) *HTTPMethod {
	switch strings.ToUpper(method) {
	case "GET":
		m := GET
		return &m
	case "POST":
		m := POST
		return &m
	case "PUT":
		m := PUT
		return &m
	case "PATCH":
		m := PATCH
		return &m
	case "DELETE":
		m := DELETE
		return &m
	default:
		return nil
	}
}

// SanitizeRequestBody removes or masks sensitive data from request body
func SanitizeRequestBody(body string) string {
	if body == "" {
		return ""
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		// If it's not valid JSON, return as is (but this should be rare)
		return body
	}

	// List of sensitive fields to mask
	sensitiveFields := []string{
		"password", "token", "secret", "api_key", "apikey", "authorization",
		"credit_card", "card_number", "ssn", "social_security",
	}

	for _, field := range sensitiveFields {
		if _, exists := data[field]; exists {
			data[field] = "****"
		}
	}

	sanitized, err := json.Marshal(data)
	if err != nil {
		return body // Return original if marshaling fails
	}

	return string(sanitized)
}

// SanitizeHeaders removes or masks sensitive headers
func SanitizeHeaders(headers map[string][]string) string {
	if len(headers) == 0 {
		return ""
	}

	sanitized := make(map[string][]string)
	sensitiveHeaders := []string{
		"authorization", "cookie", "set-cookie", "x-api-key", "x-auth-token",
	}

	for key, values := range headers {
		lowerKey := strings.ToLower(key)
		isSensitive := false

		for _, sensitiveHeader := range sensitiveHeaders {
			if strings.Contains(lowerKey, sensitiveHeader) {
				isSensitive = true
				break
			}
		}

		if isSensitive {
			sanitized[key] = []string{"****"}
		} else {
			sanitized[key] = values
		}
	}

	jsonData, err := json.Marshal(sanitized)
	if err != nil {
		return ""
	}

	return string(jsonData)
}
