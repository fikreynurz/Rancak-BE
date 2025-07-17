package services

import (
	"fmt"
	"io"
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
