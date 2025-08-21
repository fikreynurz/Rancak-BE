package handlers

import (
	"bytes"
	"encoding/json"
	"finance-manager/middleware"
	"finance-manager/services"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles health-related endpoints
type HealthHandler struct {
	erpNextService *services.ERPNextService
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(erpNextService *services.ERPNextService) *HealthHandler {
	return &HealthHandler{
		erpNextService: erpNextService,
	}
}

// TestConnection is a simple endpoint to check if the API is up and running
func (h *HealthHandler) TestConnection(c *gin.Context) {
	// Ambil metadata client dari middleware GTIP-Client-Id
	var clientMeta middleware.ClientMeta
	if meta, exists := c.Get("clientMeta"); exists {
		clientMeta = meta.(middleware.ClientMeta)
	}

	responseData := gin.H{
		"service": "Finance Manager API",
		"version": "1.0.0",
	}

	// Tambahkan informasi GTIP-Client-Id jika ada
	if clientMeta.Raw != "" {
		responseData["gtip_client"] = gin.H{
			"raw":              clientMeta.Raw,
			"app_name":         clientMeta.AppName,
			"platform":         clientMeta.Platform,
			"platform_version": clientMeta.PlatformVersion,
			"app_version":      clientMeta.AppVersion,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "API connection is working",
		"data":    responseData,
	})
}

// TestERPNextConnection is an endpoint to check if the connection to ERPNext is working
func (h *HealthHandler) TestERPNextConnection(c *gin.Context) {
	connected, err := h.erpNextService.TestConnection()

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"message": "ERPNext connection failed",
			"data": gin.H{
				"service":   "ERPNext",
				"connected": false,
				"error":     err.Error(),
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "ERPNext connection is working",
		"data": gin.H{
			"service":   "ERPNext",
			"connected": connected,
		},
	})
}

// TestERPNextDocTypes is an endpoint to fetch DocTypes from ERPNext with automatic authentication
func (h *HealthHandler) TestERPNextDocTypes(c *gin.Context) {
	// Get configuration from ERPNext service
	baseURL := h.erpNextService.BaseURL
	apiKey := h.erpNextService.APIKey
	apiSecret := h.erpNextService.Secret

	// Create the URL for fetching DocTypes
	url := fmt.Sprintf("%s/api/method/frappe.desk.reportview.get_doctypes", baseURL)

	// Create a new HTTP request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to create request",
			"error":   err.Error(),
		})
		return
	}

	// Add authorization headers using the ERPNext credentials
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, apiSecret))

	// Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to connect to ERPNext",
			"error":   err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to read response",
			"error":   err.Error(),
		})
		return
	}

	// Parse the JSON response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to parse response",
			"error":   err.Error(),
			"raw":     string(body),
		})
		return
	}

	// Return the response
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "ERPNext DocTypes retrieved successfully",
		"data": gin.H{
			"docTypes": result["message"],
		},
	})
}

// TestERPNextDocumentFields fetches fields for a specific DocType from ERPNext with automatic authentication
func (h *HealthHandler) TestERPNextDocumentFields(c *gin.Context) {
	// Get the DocType from query parameters, default to "Purchase Invoice"
	docType := c.DefaultQuery("doctype", "Purchase Invoice")

	// Get configuration from ERPNext service
	baseURL := h.erpNextService.BaseURL
	apiKey := h.erpNextService.APIKey
	apiSecret := h.erpNextService.Secret

	// Create the URL for fetching DocType fields
	url := fmt.Sprintf("%s/api/resource/DocType/%s", baseURL, docType)

	// Create a new HTTP request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to create request",
			"error":   err.Error(),
		})
		return
	}

	// Add authorization headers using the ERPNext credentials
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, apiSecret))

	// Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to connect to ERPNext",
			"error":   err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to read response",
			"error":   err.Error(),
		})
		return
	}

	// Parse the JSON response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to parse response",
			"error":   err.Error(),
			"raw":     string(body),
		})
		return
	}

	// Extract the fields if available
	fields := []interface{}{}
	if data, ok := result["data"].(map[string]interface{}); ok {
		if fieldsList, ok := data["fields"].([]interface{}); ok {
			fields = fieldsList
		}
	}

	// Return the response
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("ERPNext %s fields retrieved successfully", docType),
		"data": gin.H{
			"docType": docType,
			"fields":  fields,
			"raw":     result,
		},
	})
}

// TestERPNextCreateDocument creates a test document in ERPNext with automatic authentication
func (h *HealthHandler) TestERPNextCreateDocument(c *gin.Context) {
	// Get the DocType from query parameters, default to "Purchase Invoice"
	docType := c.DefaultQuery("doctype", "Purchase Invoice")

	// Log what doctype was requested
	fmt.Printf("TestERPNextCreateDocument called with doctype: %s\n", docType)

	// Get configuration from ERPNext service
	baseURL := h.erpNextService.BaseURL
	apiKey := h.erpNextService.APIKey
	apiSecret := h.erpNextService.Secret

	// Create a simple document payload based on the DocType
	var payload map[string]interface{}

	switch docType {
	case "Purchase Invoice":
		payload = map[string]interface{}{
			"doctype":      "Purchase Invoice",
			"company":      "PT. GTI",
			"supplier":     "PT Rancak Supplier",
			"due_date":     c.DefaultQuery("due_date", "2025-08-10"),
			"posting_date": c.DefaultQuery("posting_date", "2025-07-11"),
			"credit_to":    "Creditors - GTI",
			"update_stock": 1,
			"items": []map[string]interface{}{
				{
					"item_code":                     "TEST-ITEM-001",
					"item_name":                     "Test Item",
					"description":                   "Test Item for API testing",
					"qty":                           1,
					"rate":                          1000,
					"uom":                           "Nos",
					"stock_uom":                     "Nos",
					"conversion_factor":             1.0,
					"expense_account":               "Cost of Goods Sold - GTI",
					"stock_received_but_not_billed": "Stock Received But Not Billed - GTI",
					"amount":                        1000,
				},
			},
			"total": 1000,
		}
	case "Sales Invoice":
		payload = map[string]interface{}{
			"doctype":      "Sales Invoice",
			"company":      "PT. GTI",
			"customer":     "PT Rancak Customer",
			"due_date":     c.DefaultQuery("due_date", "2025-08-10"),
			"posting_date": c.DefaultQuery("posting_date", "2025-07-11"),
			"debit_to":     "Debtors - GTI",
			"update_stock": 1,
			"items": []map[string]interface{}{
				{
					"item_code":         "TEST-ITEM-001",
					"item_name":         "Test Item",
					"description":       "Test Item for API testing",
					"qty":               1,
					"rate":              1500,
					"uom":               "Nos",
					"stock_uom":         "Nos",
					"conversion_factor": 1.0,
					"expense_account":   "Cost of Goods Sold - GTI",
					"income_account":    "Sales - GTI",
					"amount":            1500,
				},
			},
			"total": 1500,
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Unsupported DocType for test creation",
			"data": gin.H{
				"docType": docType,
				"supported": []string{
					"Purchase Invoice",
					"Sales Invoice",
				},
			},
		})
		return
	}

	// Convert payload to JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to create document payload",
			"error":   err.Error(),
		})
		return
	}

	// Create the URL for document creation
	url := fmt.Sprintf("%s/api/resource/%s", baseURL, docType)

	// Create a new HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonData))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to create request",
			"error":   err.Error(),
		})
		return
	}

	// Add authorization headers using the ERPNext credentials
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, apiSecret))

	// Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to connect to ERPNext",
			"error":   err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to read response",
			"error":   err.Error(),
		})
		return
	}

	// Check if creation was successful
	if resp.StatusCode >= 400 {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"message": "Failed to create document in ERPNext",
			"data": gin.H{
				"statusCode": resp.StatusCode,
				"response":   string(body),
			},
		})
		return
	}

	// Parse the JSON response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to parse response",
			"error":   err.Error(),
			"raw":     string(body),
		})
		return
	}

	// Extract document name for submission
	var docName string
	if data, ok := result["data"].(map[string]interface{}); ok {
		if name, ok := data["name"].(string); ok {
			docName = name
		}
	}

	if docName == "" {
		c.JSON(http.StatusOK, gin.H{
			"status":  "partial",
			"message": "Document created but name not found in response",
			"data": gin.H{
				"docType":   docType,
				"response":  result,
				"submitURL": "Not available without document name",
			},
		})
		return
	}

	// If submission flag is set, try to submit the document
	shouldSubmit := c.DefaultQuery("submit", "false") == "true"

	if shouldSubmit {
		// Try using the correct endpoint for document submission
		// Add run_method as a query parameter instead of in the body
		submitURL := fmt.Sprintf("%s/api/method/frappe.client.submit?doctype=%s&name=%s&run_method=submit", baseURL, docType, docName)

		// Empty payload as parameters are in URL
		submitPayload := map[string]interface{}{}

		// Convert to JSON
		submitData, err := json.Marshal(submitPayload)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"status":  "partial",
				"message": "Document created but submission payload creation failed",
				"data": gin.H{
					"docType":      docType,
					"docName":      docName,
					"createResult": result,
					"submitError":  err.Error(),
				},
			})
			return
		}

		// Log the submission attempt
		log.Printf("Attempting to submit document %s: %s using URL: %s", docType, docName, submitURL)
		log.Printf("Submission payload: %s", string(submitData))

		// Create a new HTTP request for submission
		submitReq, err := http.NewRequest("POST", submitURL, bytes.NewBuffer(submitData))
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"status":  "partial",
				"message": "Document created but submission request failed",
				"data": gin.H{
					"docType":      docType,
					"docName":      docName,
					"createResult": result,
					"submitError":  err.Error(),
					"submitURL":    submitURL,
				},
			})
			return
		}

		// Add authorization headers using the ERPNext credentials
		submitReq.Header.Set("Content-Type", "application/json")
		submitReq.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, apiSecret))

		// Execute the submission request
		submitResp, err := client.Do(submitReq)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"status":  "partial",
				"message": "Document created but submission request failed",
				"data": gin.H{
					"docType":      docType,
					"docName":      docName,
					"createResult": result,
					"submitError":  err.Error(),
					"submitURL":    submitURL,
				},
			})
			return
		}
		defer submitResp.Body.Close()

		// Read the submission response body
		submitBody, err := ioutil.ReadAll(submitResp.Body)
		if err != nil {
			c.JSON(http.StatusOK, gin.H{
				"status":  "partial",
				"message": "Document created but failed to read submission response",
				"data": gin.H{
					"docType":      docType,
					"docName":      docName,
					"createResult": result,
					"submitError":  err.Error(),
				},
			})
			return
		}

		// Check submission status
		if submitResp.StatusCode >= 400 {
			c.JSON(http.StatusOK, gin.H{
				"status":  "partial",
				"message": "Document created but submission failed",
				"data": gin.H{
					"docType":        docType,
					"docName":        docName,
					"createResult":   result,
					"submitStatus":   submitResp.StatusCode,
					"submitResponse": string(submitBody),
				},
			})
			return
		}

		// Parse the submission JSON response
		var submitResult map[string]interface{}
		if err := json.Unmarshal(submitBody, &submitResult); err != nil {
			c.JSON(http.StatusOK, gin.H{
				"status":  "partial",
				"message": "Document created but failed to parse submission response",
				"data": gin.H{
					"docType":        docType,
					"docName":        docName,
					"createResult":   result,
					"submitResponse": string(submitBody),
					"parseError":     err.Error(),
				},
			})
			return
		}

		// Return full success response
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Document created and submitted successfully",
			"data": gin.H{
				"docType":      docType,
				"docName":      docName,
				"createResult": result,
				"submitResult": submitResult,
			},
		})
	} else {
		// Return creation success only
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Document created successfully",
			"data": gin.H{
				"docType":   docType,
				"docName":   docName,
				"result":    result,
				"submitURL": fmt.Sprintf("%s/api/resource/%s/%s/submit", baseURL, docType, docName),
				"tip":       "Add ?submit=true to the URL to automatically submit the document",
			},
		})
	}
}

// TestSubmitDocument is an endpoint to test document submission methods
func (h *HealthHandler) TestSubmitDocument(c *gin.Context) {
	// Get the DocType and Name from query parameters
	docType := c.DefaultQuery("doctype", "")
	docName := c.DefaultQuery("name", "")

	if docType == "" || docName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Missing required parameters",
			"data": gin.H{
				"required": []string{"doctype", "name"},
			},
		})
		return
	}

	log.Printf("Attempting to submit document: %s - %s", docType, docName)

	// Get configuration from ERPNext service
	baseURL := h.erpNextService.BaseURL
	apiKey := h.erpNextService.APIKey
	apiSecret := h.erpNextService.Secret

	// Try approach 1: Direct resource endpoint
	submitURL := fmt.Sprintf("%s/api/resource/%s/%s/submit", baseURL, docType, docName)
	log.Printf("Trying direct submit URL: %s", submitURL)

	// Create a new HTTP request
	req, err := http.NewRequest("POST", submitURL, bytes.NewBuffer([]byte("{}")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to create direct submit request",
			"error":   err.Error(),
		})
		return
	}

	// Add authorization headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, apiSecret))

	// Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to connect to ERPNext",
			"error":   err.Error(),
		})
		return
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to read response",
			"error":   err.Error(),
		})
		return
	}

	// Check if submission was successful
	if resp.StatusCode >= 400 {
		// Try approach 2: Method API with doc parameter
		log.Printf("Direct endpoint failed. Trying frappe.client.submit with doc parameter...")

		// Prepare the URL and payload for the second approach
		submitURL2 := fmt.Sprintf("%s/api/method/frappe.client.submit", baseURL)
		payload := map[string]interface{}{
			"doc": map[string]interface{}{
				"doctype": docType,
				"name":    docName,
			},
		}

		jsonData, err := json.Marshal(payload)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to create payload for method API",
				"error":   err.Error(),
				"attempt1": gin.H{
					"url":        submitURL,
					"response":   string(body),
					"statusCode": resp.StatusCode,
				},
			})
			return
		}

		// Create request for the second approach
		req2, err := http.NewRequest("POST", submitURL2, bytes.NewBuffer(jsonData))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to create method API request",
				"error":   err.Error(),
				"attempt1": gin.H{
					"url":        submitURL,
					"response":   string(body),
					"statusCode": resp.StatusCode,
				},
			})
			return
		}

		// Add headers
		req2.Header.Set("Content-Type", "application/json")
		req2.Header.Set("Authorization", fmt.Sprintf("token %s:%s", apiKey, apiSecret))

		// Execute the second request
		resp2, err := client.Do(req2)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to connect to ERPNext for second attempt",
				"error":   err.Error(),
				"attempt1": gin.H{
					"url":        submitURL,
					"response":   string(body),
					"statusCode": resp.StatusCode,
				},
			})
			return
		}
		defer resp2.Body.Close()

		// Read the second response
		body2, err := ioutil.ReadAll(resp2.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Failed to read response from second attempt",
				"error":   err.Error(),
				"attempt1": gin.H{
					"url":        submitURL,
					"response":   string(body),
					"statusCode": resp.StatusCode,
				},
			})
			return
		}

		// Check if second attempt was successful
		if resp2.StatusCode >= 400 {
			c.JSON(http.StatusOK, gin.H{
				"status":  "error",
				"message": "Both submission attempts failed",
				"data": gin.H{
					"docType": docType,
					"docName": docName,
					"attempt1": gin.H{
						"url":        submitURL,
						"response":   string(body),
						"statusCode": resp.StatusCode,
					},
					"attempt2": gin.H{
						"url":        submitURL2,
						"response":   string(body2),
						"statusCode": resp2.StatusCode,
					},
				},
			})
			return
		}

		// Second attempt succeeded
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Document submitted successfully with method API",
			"data": gin.H{
				"docType":  docType,
				"docName":  docName,
				"method":   "frappe.client.submit",
				"response": string(body2),
			},
		})
		return
	}

	// First attempt succeeded
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Document submitted successfully with direct API",
		"data": gin.H{
			"docType":  docType,
			"docName":  docName,
			"method":   "direct resource endpoint",
			"response": string(body),
		},
	})
}

// TestWorkflowSubmitDocument is an endpoint to test document submission using the workflow method
func (h *HealthHandler) TestWorkflowSubmitDocument(c *gin.Context) {
	// Get the DocType and Name from query parameters
	docType := c.DefaultQuery("doctype", "")
	docName := c.DefaultQuery("name", "")

	if docType == "" || docName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Missing required parameters",
			"data": gin.H{
				"required": []string{"doctype", "name"},
			},
		})
		return
	}

	log.Printf("Attempting to submit document using workflow method: %s - %s", docType, docName)

	// Call the SubmitDocumentUsingWorkflow method on the ERPNextService
	err := h.erpNextService.SubmitDocumentUsingWorkflow(docType, docName)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "error",
			"message": "Failed to submit document using workflow",
			"data": gin.H{
				"docType": docType,
				"docName": docName,
				"error":   err.Error(),
			},
		})
		return
	}

	// Submission was successful
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Document submitted successfully using workflow method",
		"data": gin.H{
			"docType": docType,
			"docName": docName,
		},
	})
}
