package config

// Config holds the application configuration
type Config struct {
	// Database
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// ERPNext
	ERPNextBaseURL string
	ERPNextAPIKey  string
	ERPNextSecret  string

	// Auth
	APIURLAuth        string
	APIURLTransaction string
	APIURLOpenFile    string

	// Firebase
	FirebaseServiceAccountPath string
	FirebaseProjectID          string

	// App
	AppName      string
	AppVersion   string
	Environment  string
	ServerPort   string
	AllowOrigins []string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		// Database
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "finance_manager"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),

		// ERPNext
		ERPNextBaseURL: getEnv("ERPNEXT_BASE_URL", "http://192.168.102.128:8085/api"),
		ERPNextAPIKey:  getEnv("ERPNEXT_API_KEY", "ce51716b447f65a"),
		ERPNextSecret:  getEnv("ERPNEXT_API_SECRET", "e8195ce297558ad"),

		// Auth
		APIURLAuth:        getEnv("API_URL_AUTH", "http://192.168.102.10:3101/api/auth"),
		APIURLTransaction: getEnv("API_URL_TRANSACTION", "http://192.168.102.10:3105/api/transactions"),
		APIURLOpenFile:    getEnv("API_URL_OPEN_FILE", "https://g6rak.xyz.co.id/api/files/open"),

		// Firebase
		FirebaseServiceAccountPath: getEnv("FIREBASE_SERVICE_ACCOUNT_PATH", ""),
		FirebaseProjectID:          getEnv("FIREBASE_PROJECT_ID", ""),

		// App
		AppName:      getEnv("APP_NAME", "Financial Record Manager"),
		AppVersion:   getEnv("APP_VERSION", "1.0.0"),
		Environment:  getEnv("ENVIRONMENT", "development"),
		ServerPort:   getEnv("PORT", "8080"),
		AllowOrigins: []string{"*"},
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	value, exists := getEnvOk(key)
	if !exists {
		return defaultValue
	}
	return value
}

// getEnvOk gets an environment variable if it exists
func getEnvOk(key string) (string, bool) {
	value, exists := LookupEnv(key)
	return value, exists
}
