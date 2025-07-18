// services/auth_service.go
package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
)

type AuthService struct {
	AccountHubBaseURL string
}

func NewAuthService() *AuthService {
	return &AuthService{
		AccountHubBaseURL: os.Getenv("ACCOUNT_HUB_BASE_URL"),
	}
}

func (s *AuthService) ExchangeToken(token string) (string, string, map[string]interface{}, error) {
	body, _ := json.Marshal(map[string]string{
		"token": token,
	})

	// ganti URL dengan /v2/auth/access-token kalau itu endpointnya
	resp, err := http.Post(s.AccountHubBaseURL+"/v2/auth/access-token", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", "", nil, err
	}
	defer resp.Body.Close()

	var res struct {
		IsSuccess bool   `json:"isSuccess"`
		Message   string `json:"message"`
		Data      struct {
			AccessToken  string `json:"accessToken"`
			RefreshToken string `json:"refreshToken"`
			// tambahkan field sesuai response sebenarnya
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", "", nil, err
	}

	if !res.IsSuccess {
		return "", "", nil, errors.New(res.Message)
	}

	// opsional: fetch user profile
	profile, err := s.GetUserProfile(res.Data.AccessToken)
	if err != nil {
		return "", "", nil, err
	}

	return res.Data.AccessToken, res.Data.RefreshToken, profile, nil
}

func (s *AuthService) GetUserProfile(accessToken string) (map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", s.AccountHubBaseURL+"/auth/profile", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var res struct {
		IsSuccess bool                   `json:"isSuccess"`
		Message   string                 `json:"message"`
		Data      map[string]interface{} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}

	if !res.IsSuccess {
		return nil, errors.New(res.Message)
	}

	return res.Data, nil
}
