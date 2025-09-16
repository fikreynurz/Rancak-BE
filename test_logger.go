package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"d:1Fikri1Kampus1PKLProjectRancakappproject1-Rancak-BE/config"
	"d:1Fikri1Kampus1PKLProjectRancakappproject1-Rancak-BE/services"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Test basic connectivity first
	fmt.Println("🚀 Testing Logger Service...")
	fmt.Println("📍 Endpoint:", os.Getenv("LOGGER_ENDPOINT"))
	fmt.Println("🏢 Service Name:", os.Getenv("LOGGER_SERVICE_NAME"))
	fmt.Println("✅ Logging Enabled:", os.Getenv("ENABLE_LOGGING"))

	// Initialize logger service
	loggerService, err := services.NewLoggerService()
	if err != nil {
		log.Fatalf("❌ Failed to initialize logger service: %v", err)
	}

	fmt.Println("\n📝 Running test scenarios...\n")

	// Test 1: Info Level Log
	fmt.Println("Test 1: Info Level Log")
	testRequest1 := &services.LogRequest{
		Level:  services.INFO,
		Action: "test.connectivity",
		Detail: "Testing basic connectivity to external logger",
		Method: services.GET,
		UserID: nil,
		Data:   nil,
	}

	jsonData1, _ := json.MarshalIndent(testRequest1, "", "  ")
	fmt.Printf("Sending: %s\n", string(jsonData1))

	if err := loggerService.SendLog(testRequest1); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}

	// Test 2: Error Level Log with User ID
	fmt.Println("\nTest 2: Error Level Log with User ID")
	userID := uint32(12345)
	testRequest2 := &services.LogRequest{
		Level:  services.ERROR,
		Action: "test.error_simulation",
		Detail: "Simulating error condition for testing purposes",
		Method: services.POST,
		UserID: &userID,
		Data: map[string]interface{}{
			"error_code":    "TEST_ERROR",
			"error_message": "This is a test error",
			"timestamp":     "2024-01-15T10:30:00Z",
		},
	}

	jsonData2, _ := json.MarshalIndent(testRequest2, "", "  ")
	fmt.Printf("Sending: %s\n", string(jsonData2))

	if err := loggerService.SendLog(testRequest2); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}

	// Test 3: Warning Level with Sensitive Data (should be sanitized)
	fmt.Println("\nTest 3: Warning Level with Sensitive Data")
	testRequest3 := &services.LogRequest{
		Level:  services.WARNING,
		Action: "test.sensitive_data",
		Detail: "Testing data sanitization feature",
		Method: services.PUT,
		UserID: &userID,
		Data: map[string]interface{}{
			"username":     "test_user",
			"password":     "secret123",        // Should be masked
			"api_key":      "sk-1234567890",    // Should be masked
			"token":        "bearer_token",     // Should be masked
			"credit_card":  "4111111111111111", // Should be masked
			"normal_field": "visible_data",
		},
	}

	jsonData3, _ := json.MarshalIndent(testRequest3, "", "  ")
	fmt.Printf("Sending: %s\n", string(jsonData3))

	if err := loggerService.SendLog(testRequest3); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success! (Check if sensitive fields were masked)")
	}

	// Test 4: Critical Level Log
	fmt.Println("\nTest 4: Critical Level Log")
	testRequest4 := &services.LogRequest{
		Level:  services.CRITICAL,
		Action: "test.critical_event",
		Detail: "Testing critical level logging with system information",
		Method: services.DELETE,
		UserID: nil,
		Data: map[string]interface{}{
			"system":    "Finance Manager API",
			"version":   "1.0.0",
			"env":       "testing",
			"cpu_usage": "75%",
			"memory":    "2.4GB",
		},
	}

	jsonData4, _ := json.MarshalIndent(testRequest4, "", "  ")
	fmt.Printf("Sending: %s\n", string(jsonData4))

	if err := loggerService.SendLog(testRequest4); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}

	// Test 5: Debug Level with Large Data
	fmt.Println("\nTest 5: Debug Level with Large Data")
	largeData := make(map[string]interface{})
	for i := 0; i < 10; i++ {
		largeData[fmt.Sprintf("field_%d", i)] = fmt.Sprintf("value_%d_with_some_long_content", i)
	}

	testRequest5 := &services.LogRequest{
		Level:  services.DEBUG,
		Action: "test.large_data",
		Detail: "Testing with larger data payload",
		Method: services.POST,
		UserID: &userID,
		Data:   largeData,
	}

	jsonData5, _ := json.MarshalIndent(testRequest5, "", "  ")
	fmt.Printf("Sending: %s\n", string(jsonData5))

	if err := loggerService.SendLog(testRequest5); err != nil {
		fmt.Printf("❌ Failed: %v\n", err)
	} else {
		fmt.Println("✅ Success!")
	}

	fmt.Println("\n🎉 All tests completed!")
	fmt.Println("\n📊 Next Steps:")
	fmt.Println("1. Check the external logger endpoint to see if logs were received")
	fmt.Println("2. Verify that sensitive data was properly masked")
	fmt.Println("3. Confirm log levels and methods are correctly mapped")
	fmt.Println("4. Test the HTTP middleware by making actual API calls")
}
