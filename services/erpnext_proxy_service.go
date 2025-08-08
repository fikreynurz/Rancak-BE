package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type ERPNextProxyService struct {
	BaseURL    string
	AuthToken  string
	HTTPClient *http.Client
}

func NewERPNextProxyService() *ERPNextProxyService {
	return &ERPNextProxyService{
		BaseURL:    os.Getenv("ERPNEXT_BASE_URL"), // e.g. http://polbantech.com:8080/api
		AuthToken:  os.Getenv("ERPNEXT_TOKEN"),    // e.g. token 171e95814bd0d32:xxxx
		HTTPClient: &http.Client{},
	}
}

func (s *ERPNextProxyService) ProxyRequest(path string, query string) ([]byte, error) {
	url := fmt.Sprintf("%s%s?%s", s.BaseURL, path, query)
	log.Printf("[DEBUG] ERPNext Proxy: Making request to %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Printf("[ERROR] ERPNext Proxy: Failed to create request: %v", err)
		return nil, err
	}

	req.Header.Set("Authorization", s.AuthToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		log.Printf("[ERROR] ERPNext Proxy: HTTP request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("[ERROR] ERPNext Proxy: Bad response status %d. Response: %s", resp.StatusCode, string(bodyBytes))
		return nil, fmt.Errorf("ERPNext API returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[ERROR] ERPNext Proxy: Failed to read response body: %v", err)
		return nil, err
	}

	log.Printf("[DEBUG] ERPNext Proxy: Response received successfully, size: %d bytes", len(bodyBytes))
	return bodyBytes, nil
}

func (s *ERPNextProxyService) ProxyPostRequest(path string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s%s", s.BaseURL, path)

	// Serialize body to JSON
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", s.AuthToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func (s *ERPNextProxyService) GetItemByCode(itemCode string) ([]byte, error) {
	url := fmt.Sprintf("%s/resource/Item/%s", s.BaseURL, itemCode)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", s.AuthToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
