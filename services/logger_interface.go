package services

// LoggerInterface defines the interface for external loggers
type LoggerInterface interface {
	Log(entry interface{}) error
}
