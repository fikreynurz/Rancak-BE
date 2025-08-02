package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strings"
)

// UpdatePurchaseInvoiceWithGLImpact properly updates a purchase invoice expense account with GL impact
// This follows the ERPNext document lifecycle properly to ensure GL entries are updated:
// 1. Cancel the original document
// 2. Create an amended copy
// 3. Update the expense accounts in the amended copy
// 4. Submit the amended copy
//
// This ensures that all financial reports (Profit and Loss, etc) are properly updated
// Returns the name of the amended document upon success
func (s *ERPNextService) UpdatePurchaseInvoiceWithGLImpact(docType string, docName string, customAccount ...string) (string, error) {
	if docType != "Purchase Invoice" {
		return "", fmt.Errorf("this method only supports Purchase Invoice documents")
	}

	log.Printf("🔄 Starting GL-impacting update process for %s: %s", docType, docName)

	// 1. Fetch the document to get its current state
	doc, err := s.GetDocument(docType, docName)
	if err != nil {
		return "", fmt.Errorf("failed to fetch document: %w", err)
	}

	// Check if document is already submitted
	docStatus, ok := doc["docstatus"].(float64)
	if !ok || docStatus != 1 {
		return "", fmt.Errorf("document is not in submitted state (docstatus must be 1)")
	}

	// Get company information for proper account naming
	company, _ := doc["company"].(string)
	if company == "" {
		return "", fmt.Errorf("company field missing in document")
	}

	// Get company abbreviation
	abbr, err := s.GetCompanyAbbr(company)
	if err != nil {
		log.Printf("⚠️ Failed to get company abbreviation: %v, using 'C' as fallback", err)
		abbr = "C" // Default fallback
	}

	// 2. Cancel the document first
	log.Printf("🚫 Cancelling document %s: %s", docType, docName)
	endpoint := fmt.Sprintf("%s/method/frappe.client.cancel", s.BaseURL)
	payload := map[string]interface{}{
		"doctype": docType,
		"name":    docName,
	}
	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("cancel request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check cancel response
	body, _ := ioutil.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("failed to cancel document: %s", string(body))
	}

	// Parse cancel response
	var cancelResp map[string]interface{}
	if err := json.Unmarshal(body, &cancelResp); err != nil {
		return "", fmt.Errorf("failed to parse cancel response: %w", err)
	}

	// 3. Create amended copy
	log.Printf("📝 Creating amended copy of %s: %s", docType, docName)
	amendEndpoint := fmt.Sprintf("%s/method/frappe.client.make_amend", s.BaseURL)
	amendPayload := map[string]interface{}{
		"doctype": docType,
		"name":    docName,
	}
	amendJsonData, _ := json.Marshal(amendPayload)
	amendReq, _ := http.NewRequest("POST", amendEndpoint, bytes.NewBuffer(amendJsonData))
	amendReq.Header.Set("Content-Type", "application/json")
	amendReq.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	amendResp, err := s.Client.Do(amendReq)
	if err != nil {
		return "", fmt.Errorf("amend request failed: %w", err)
	}
	defer amendResp.Body.Close()

	// Check amend response
	amendBody, _ := ioutil.ReadAll(amendResp.Body)
	if amendResp.StatusCode >= 400 {
		return "", fmt.Errorf("failed to create amended document: %s", string(amendBody))
	}

	var amendResult map[string]interface{}
	if err := json.Unmarshal(amendBody, &amendResult); err != nil {
		return "", fmt.Errorf("failed to parse amend response: %w", err)
	}

	// Get amended document name
	var amendedName string
	if message, ok := amendResult["message"].(map[string]interface{}); ok {
		if name, ok := message["name"].(string); ok {
			amendedName = name
		}
	}

	if amendedName == "" {
		return "", fmt.Errorf("failed to get amended document name from response")
	}

	log.Printf("✅ Created amended document: %s", amendedName)

	// 4. Fetch the amended document to update its items
	amendedDoc, err := s.GetDocument(docType, amendedName)
	if err != nil {
		return "", fmt.Errorf("failed to fetch amended document: %w", err)
	}

	// 5. Update expense accounts in the amended document
	itemsRaw, ok := amendedDoc["items"].([]interface{})
	if !ok {
		return "", fmt.Errorf("items field missing or invalid in amended document")
	}

	// Target expense account
	targetAccount := fmt.Sprintf("Cost of Goods Sold - %s", abbr)
	if len(customAccount) > 0 && customAccount[0] != "" {
		targetAccount = customAccount[0]
	}

	// Track if any updates were made
	updated := false

	// Update expense accounts in all items
	for _, raw := range itemsRaw {
		item, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}

		oldAccount, _ := item["expense_account"].(string)
		if oldAccount == "" || strings.HasPrefix(oldAccount, "Stock In Hand") {
			item["expense_account"] = targetAccount
			updated = true
		}

		// Also ensure warehouse account linking

	}

	if updated {
		updatePayload := map[string]interface{}{
			"items": itemsRaw,
		}
		if err := s.UpdateDocument(docType, amendedName, updatePayload); err != nil {
			return "", fmt.Errorf("failed to update expense accounts in amended document: %w", err)
		}
		log.Printf("✅ Updated expense accounts to '%s' in amended document", targetAccount)
	} else {
		log.Printf("ℹ️ No items needed expense account updates")
	}

	// 6. Submit the amended document
	log.Printf("📤 Submitting amended document: %s", amendedName)
	submitEndpoint := fmt.Sprintf("%s/method/frappe.client.submit", s.BaseURL)
	submitPayload := map[string]interface{}{
		"doctype": docType,
		"name":    amendedName,
	}
	submitJsonData, _ := json.Marshal(submitPayload)
	submitReq, _ := http.NewRequest("POST", submitEndpoint, bytes.NewBuffer(submitJsonData))
	submitReq.Header.Set("Content-Type", "application/json")
	submitReq.Header.Set("Authorization", fmt.Sprintf("token %s:%s", s.APIKey, s.Secret))

	submitResp, err := s.Client.Do(submitReq)
	if err != nil {
		return "", fmt.Errorf("submit request failed: %w", err)
	}
	defer submitResp.Body.Close()

	// Check submit response
	submitBody, _ := ioutil.ReadAll(submitResp.Body)
	if submitResp.StatusCode >= 400 {
		return "", fmt.Errorf("failed to submit amended document: %s", string(submitBody))
	}

	log.Printf("✅ Successfully submitted amended document %s with updated expense accounts", amendedName)
	return amendedName, nil
}
