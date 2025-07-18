package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
)

type AuthExchangeService struct {
	AccountHubBaseURL string
	TenantID          string
	HTTPClient        *http.Client
}

func NewAuthExchangeService() *AuthExchangeService {
	return &AuthExchangeService{
		AccountHubBaseURL: os.Getenv("ACCOUNT_HUB_BASE_URL"), // contoh: http://192.168.102.10:3101/api
		TenantID:          "7f28da82-715e-4d94-b704-314a6ebd29bb",
		HTTPClient:        &http.Client{},
	}
}

type ExchangeResponse struct {
	AccessToken           string `json:"accessToken"`
	ExpiresIn             int    `json:"expiresIn"`
	RefreshToken          string `json:"refreshToken"`
	RefreshTokenExpiresIn int    `json:"refreshTokenExpiresIn"`
}

func (s *AuthExchangeService) ExchangeToken(refreshToken string) (*ExchangeResponse, error) {
	url := fmt.Sprintf("%s/v2/auth/access-token", s.AccountHubBaseURL)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+refreshToken)
	req.Header.Set("GTIP-Tenant-Id", s.TenantID)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		IsSuccess bool              `json:"isSuccess"`
		Message   string            `json:"message"`
		Data      *ExchangeResponse `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if !result.IsSuccess || result.Data == nil {
		return nil, errors.New(result.Message)
	}

	return result.Data, nil
}
