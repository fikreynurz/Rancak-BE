package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run test_erpnext_pl.go <company_name>")
	}

	companyName := os.Args[1]
	baseURL := "http://192.168.1.14:8000" // Sesuaikan dengan ERPNext URL Anda
	apiKey := "your_api_key"              // Sesuaikan dengan API key Anda
	secret := "your_secret"               // Sesuaikan dengan secret Anda

	// Test berbagai format request P&L
	testCases := []map[string]interface{}{
		// Format 1: Menggunakan from_date dan to_date
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":   companyName,
				"from_date": "2025-08-01",
				"to_date":   "2025-08-31",
			},
		},
		// Format 2: Menggunakan period_start_date dan period_end_date
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":           companyName,
				"period_start_date": "2025-08-01",
				"period_end_date":   "2025-08-31",
				"periodicity":       "Monthly",
			},
		},
		// Format 3: Dengan fiscal year
		{
			"report_name": "Profit and Loss Statement",
			"filters": map[string]interface{}{
				"company":     companyName,
				"from_date":   "2025-08-01",
				"to_date":     "2025-08-31",
				"fiscal_year": "2025",
			},
		},
	}

	endpoints := []string{
		baseURL + "/api/method/frappe.desk.query_report.run",
		baseURL + "/method/frappe.desk.query_report.run",
	}

	for i, payload := range testCases {
		for j, endpoint := range endpoints {
			fmt.Printf("\n=== Test Case %d, Endpoint %d ===\n", i+1, j+1)
			fmt.Printf("Endpoint: %s\n", endpoint)
			fmt.Printf("Payload: %+v\n", payload)

			body, _ := json.Marshal(payload)
			req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, secret))

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("Request failed: %v\n", err)
				continue
			}

			respBody, _ := ioutil.ReadAll(resp.Body)
			resp.Body.Close()

			fmt.Printf("Status: %d\n", resp.StatusCode)
			if len(respBody) > 500 {
				fmt.Printf("Response (first 500 chars): %s...\n", string(respBody[:500]))
			} else {
				fmt.Printf("Response: %s\n", string(respBody))
			}

			// Try to parse as JSON to see structure
			var jsonResp map[string]interface{}
			if err := json.Unmarshal(respBody, &jsonResp); err == nil {
				if message, ok := jsonResp["message"]; ok {
					fmt.Printf("Message field found: %+v\n", message)
				}
				if result, ok := jsonResp["result"]; ok {
					fmt.Printf("Result field found: %+v\n", result)
				}
			}
		}
	}
}
