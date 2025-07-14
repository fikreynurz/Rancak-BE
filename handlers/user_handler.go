package handlers

import (
	"encoding/base64"
	"encoding/json"
	"finance-manager/middleware"
	"finance-manager/models"
	"finance-manager/services"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related requests
type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Logout handles user logout redirection to GTIP auth system
func (h *UserHandler) Logout(c *gin.Context) {
	// Redirect users to the GTIP logout endpoint
	logoutURL := "http://192.168.102.10:8120/logout?redirect_uri=/login"

	// If this is an API call, return the URL
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]string{
			"message": "To logout, please visit the GTIP logout page",
			"url":     logoutURL,
		},
		"Logout instructions",
	))
}

// Login handles user login redirection to GTIP auth system
func (h *UserHandler) Login(c *gin.Context) {
	// Redirect users to the GTIP authentication system
	loginURL := "http://192.168.102.10:8120/sign-in?app_id=64a94ab6-0440-42ba-843b-1ce0c6c4e221&redirect_uri=/&state=finance-mger"

	// If this is an API call, return the URL
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"message":      "Authentication is managed by GTIP system",
			"url":          loginURL,
			"instructions": "After successful login, include the token in all API requests with 'Authorization: Bearer YOUR_TOKEN' header",
		},
		"Login instructions",
	))
}

// GetProfile gets the profile of the authenticated user
func (h *UserHandler) GetProfile(c *gin.Context) {
	// Mengambil token dari header
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"No token provided",
			"Authorization header is required",
		))
		return
	}

	// Memastikan token dalam format yang benar
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Mengambil user agent
	clientUserAgent := c.Request.UserAgent()

	// Mengambil profil langsung dari GTIP
	profileResult, err := h.userService.GetProfileFromGTIP(tokenString, clientUserAgent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve user profile from GTIP",
			err.Error(),
		))
		return
	}

	// Memeriksa apakah request berhasil
	isSuccess, ok := profileResult["isSuccess"].(bool)
	if !ok || !isSuccess {
		message := "Unknown error"
		if msg, ok := profileResult["message"].(string); ok {
			message = msg
		}

		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to get profile from GTIP",
			message,
		))
		return
	}

	// Mengambil data profil dari response
	profileData, ok := profileResult["data"].(map[string]interface{})
	if !ok {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to parse profile data",
			"Profile data is not in the expected format",
		))
		return
	}

	// Get the userPk from the context set by the auth middleware
	userPk, exists := c.Get(models.GtipUserPkKey)
	if exists {
		// Add userPk to the profile data
		profileData["userPk"] = userPk
	}

	// Return data profil
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		profileData,
		"Profile retrieved successfully from GTIP",
	))
}

// UpdateProfile updates the profile of the authenticated user
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	// Mengambil token dari header
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"No token provided",
			"Authorization header is required",
		))
		return
	}

	// Memastikan token dalam format yang benar
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Parse input dari request body
	var input struct {
		FullName string `json:"fullName" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"fullName is required",
		))
		return
	}

	log.Printf("UpdateProfile: Updating profile for fullName: %s", input.FullName)

	// Mendapatkan URL auth dari env, default ke 192.168.102.10:3101
	authURL := os.Getenv("GTIP_AUTH_API_URL")
	if authURL == "" {
		authURL = "http://192.168.102.10:3101"
	}

	// Siapkan request body untuk GTIP
	requestBody := map[string]string{
		"fullName": input.FullName,
	}

	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to prepare request",
			err.Error(),
		))
		return
	}

	// Buat request ke GTIP API
	client := &http.Client{}
	req, err := http.NewRequest("PUT", authURL+"/api/auth/profile", strings.NewReader(string(requestBodyBytes)))
	if err != nil {
		log.Printf("UpdateProfile: Failed to create request: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create request",
			err.Error(),
		))
		return
	}

	// Set headers untuk request ke GTIP
	req.Header.Set("Authorization", "Bearer "+tokenString)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.Request.UserAgent())

	// Forward cookies dari request asli jika ada
	for _, cookie := range c.Request.Cookies() {
		req.AddCookie(cookie)
	}

	log.Printf("UpdateProfile: Making request to: %s", authURL+"/api/auth/profile")

	// Kirim request ke GTIP
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("UpdateProfile: Failed to connect to auth server: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to connect to authentication server",
			err.Error(),
		))
		return
	}
	defer resp.Body.Close()

	log.Printf("UpdateProfile: GTIP response status: %d", resp.StatusCode)

	// Baca response body dari GTIP
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("UpdateProfile: Failed to read response: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to read response",
			err.Error(),
		))
		return
	}

	log.Printf("UpdateProfile: GTIP response body: %s", string(body))

	// Forward cookies dari response GTIP ke client jika ada
	for _, cookie := range resp.Cookies() {
		log.Printf("UpdateProfile: Setting cookie from GTIP: %s=%s", cookie.Name, cookie.Value)
		http.SetCookie(c.Writer, cookie)
	}

	// Parse response JSON dari GTIP
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("UpdateProfile: Failed to parse JSON response: %v", err)
		// Jika tidak bisa parse JSON, tetap return response sebagai string
		c.JSON(resp.StatusCode, gin.H{
			"message": "Response from authentication server",
			"data":    string(body),
		})
		return
	}

	// Jika berhasil update, sinkronkan dengan database lokal
	if resp.StatusCode == 200 {
		log.Printf("UpdateProfile: Successfully updated profile")
		// Sinkronkan data yang sudah diupdate ke database lokal
		go h.syncUpdatedProfileToLocal(tokenString, c.Request.UserAgent())
	}

	// Forward response dari GTIP ke client dengan status code yang sama
	c.JSON(resp.StatusCode, result)
}

// syncUpdatedProfileToLocal menyinkronkan profil yang sudah diupdate ke database lokal
func (h *UserHandler) syncUpdatedProfileToLocal(token string, userAgent string) {
	// Ambil profil terbaru dari GTIP
	_, err := h.userService.GetProfileFromGTIP(token, userAgent)
	if err != nil {
		log.Printf("UpdateProfile: Failed to sync updated profile to local: %v", err)
		return
	}

	// Proses sinkronisasi sudah dihandle di GetProfileFromGTIP
	log.Printf("UpdateProfile: Successfully synced updated profile to local database")
}

// UpdateProfilePicture updates the profile picture of the authenticated user
func (h *UserHandler) UpdateProfilePicture(c *gin.Context) {
	// Mengambil token dari header
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"No token provided",
			"Authorization header is required",
		))
		return
	}

	// Memastikan token dalam format yang benar
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Parse multipart form untuk file upload
	err := c.Request.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Failed to parse multipart form",
			err.Error(),
		))
		return
	}

	// Ambil file dari form data
	file, fileHeader, err := c.Request.FormFile("profilePicture")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Profile picture file is required",
			"Please upload a profile picture file with field name 'profilePicture'",
		))
		return
	}
	defer file.Close()

	// Validasi tipe file
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/jpg":  true,
		"image/png":  true,
		"image/gif":  true,
	}

	// Baca header file untuk detect MIME type
	fileBytes := make([]byte, 512)
	_, err = file.Read(fileBytes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to read file",
			err.Error(),
		))
		return
	}

	// Reset file pointer ke awal
	file.Seek(0, 0)

	// Detect MIME type
	mimeType := http.DetectContentType(fileBytes)
	if !allowedTypes[mimeType] {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid file type",
			"Only JPEG, PNG, and GIF images are allowed",
		))
		return
	}

	// Validasi ukuran file (maksimal 5MB)
	if fileHeader.Size > 5<<20 {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"File too large",
			"Maximum file size is 5MB",
		))
		return
	}

	// Baca seluruh file content
	fullFileBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to read file content",
			err.Error(),
		))
		return
	}

	// Convert ke base64
	base64String := base64.StdEncoding.EncodeToString(fullFileBytes)

	log.Printf("UpdateProfilePicture: Updating profile picture - File: %s, Size: %d bytes, Type: %s, Base64 length: %d",
		fileHeader.Filename, fileHeader.Size, mimeType, len(base64String))

	// Mendapatkan URL auth dari env, default ke 192.168.102.10:3101
	authURL := os.Getenv("GTIP_AUTH_API_URL")
	if authURL == "" {
		authURL = "http://192.168.102.10:3101"
	}
	// Siapkan request body untuk GTIP
	requestBody := map[string]string{
		"imageBytes": base64String,
	}

	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to prepare request",
			err.Error(),
		))
		return
	}

	// Buat request ke GTIP API
	client := &http.Client{}
	req, err := http.NewRequest("PUT", authURL+"/api/auth/profile-picture", strings.NewReader(string(requestBodyBytes)))
	if err != nil {
		log.Printf("UpdateProfilePicture: Failed to create request: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create request",
			err.Error(),
		))
		return
	}

	// Set headers untuk request ke GTIP
	req.Header.Set("Authorization", "Bearer "+tokenString)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.Request.UserAgent())

	// Forward cookies dari request asli jika ada
	for _, cookie := range c.Request.Cookies() {
		req.AddCookie(cookie)
	}

	log.Printf("UpdateProfilePicture: Making request to: %s", authURL+"/api/auth/profile-picture")

	// Kirim request ke GTIP
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("UpdateProfilePicture: Failed to connect to auth server: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to connect to authentication server",
			err.Error(),
		))
		return
	}
	defer resp.Body.Close()

	log.Printf("UpdateProfilePicture: GTIP response status: %d", resp.StatusCode)

	// Baca response body dari GTIP
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("UpdateProfilePicture: Failed to read response: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to read response",
			err.Error(),
		))
		return
	}

	log.Printf("UpdateProfilePicture: GTIP response body: %s", string(body))

	// Forward cookies dari response GTIP ke client jika ada
	for _, cookie := range resp.Cookies() {
		log.Printf("UpdateProfilePicture: Setting cookie from GTIP: %s=%s", cookie.Name, cookie.Value)
		http.SetCookie(c.Writer, cookie)
	}

	// Parse response JSON dari GTIP
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("UpdateProfilePicture: Failed to parse JSON response: %v", err)
		// Jika tidak bisa parse JSON, tetap return response sebagai string
		c.JSON(resp.StatusCode, gin.H{
			"message": "Response from authentication server",
			"data":    string(body),
		})
		return
	}

	// Jika berhasil update, sinkronkan dengan database lokal
	if resp.StatusCode == 200 {
		log.Printf("UpdateProfilePicture: Successfully updated profile picture")
		// Sinkronkan data yang sudah diupdate ke database lokal
		go h.syncUpdatedProfileToLocal(tokenString, c.Request.UserAgent())
	}

	// Forward response dari GTIP ke client dengan status code yang sama
	c.JSON(resp.StatusCode, result)
}

// DebugAuth handles debug auth requests
func (h *UserHandler) DebugAuth(c *gin.Context) {
	token := c.Request.Header.Get("Authorization")

	c.JSON(http.StatusOK, gin.H{
		"token_received": token != "",
		"token_prefix":   strings.HasPrefix(token, "Bearer "),
		"token_length":   len(token),
		"headers":        c.Request.Header,
	})
}

// DebugToken parses and displays JWT token content
func (h *UserHandler) DebugToken(c *gin.Context) {
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No token provided"})
		return
	}

	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Parse token without validation
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token format"})
		return
	}

	// Decode payload (second part)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode token"})
		return
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse token claims"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token_claims": claims,
	})
}

// DebugGtipUser tries to get user data from GTIP by ID
func (h *UserHandler) DebugGtipUser(c *gin.Context) {
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No token provided"})
		return
	}

	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	clientUserAgent := c.Request.UserAgent()

	// Call GTIP API using services-get-user endpoint
	result, err := h.getGtipUserByToken(tokenString, clientUserAgent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Parse result as JSON
	var jsonResult map[string]interface{}
	json.Unmarshal([]byte(result), &jsonResult)

	c.JSON(http.StatusOK, gin.H{
		"gtip_response": jsonResult,
	})
}

// getGtipUserByToken mengambil data user dari GTIP menggunakan token
func (h *UserHandler) getGtipUserByToken(token string, userAgent string) (string, error) {
	log.Printf("Auth: Calling GTIP service to get user data")

	req, err := http.NewRequest(http.MethodGet, os.Getenv("API_URL_AUTH")+"/services-get-user", nil)
	if err != nil {
		return "", err
	}

	serviceSecret := middleware.GetServiceSecret("finance-manager")
	req.Header.Set("security-key", serviceSecret)
	req.Header.Set("client-user-agent", userAgent)
	req.Header.Set("token", token)
	req.Header.Set("GTIP-Tenant-Id", os.Getenv("GTIP_TENANT_ID"))

	log.Printf("Auth: Sending request to %s", os.Getenv("API_URL_AUTH")+"/services-get-user")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Printf("Auth: HTTP request failed: %v", err)
		return "", err
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("Auth: Failed to read response body: %v", err)
		return "", err
	}

	log.Printf("Auth: Response status code: %d", res.StatusCode)

	return string(resBody), nil
}

// DebugSecret is a debug endpoint for testing the service secret generation
func (h *UserHandler) DebugSecret(c *gin.Context) {
	// Only allow in development environment
	if os.Getenv("ENVIRONMENT") != "development" {
		c.JSON(http.StatusForbidden, models.NewErrorResponse(
			http.StatusForbidden,
			"Debug endpoints are only available in development",
			"Production mode active",
		))
		return
	}

	serviceName := c.DefaultQuery("service", "finance-manager")
	secret := middleware.GetServiceSecret(serviceName)

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]string{
			"service": serviceName,
			"secret":  secret,
		},
		"Service secret generated",
	))
}

// DebugUserRoles displays the current user roles from context
func (h *UserHandler) DebugUserRoles(c *gin.Context) {
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)
	userID := c.GetString(models.GtipUserIDKey)
	userEmail := c.GetString(models.GtipUserEmailKey)
	userPk := c.GetUint(models.GtipUserPkKey)

	c.JSON(http.StatusOK, gin.H{
		"user_id":           userID,
		"user_email":        userEmail,
		"user_pk":           userPk,
		"user_roles":        userRoles,
		"has_admin_role":    middleware.ContainsRole(userRoles, middleware.RoleAdmin),
		"has_client_role":   middleware.ContainsRole(userRoles, middleware.RoleClient),
		"has_recorder_role": middleware.ContainsRole(userRoles, middleware.RoleRecorder),
		"has_reviewer_role": middleware.ContainsRole(userRoles, middleware.RoleReviewer),
		"context_keys":      c.Keys,
	})
}

// ChangePassword handles password change requests and forwards them to GTIP auth system
func (h *UserHandler) ChangePassword(c *gin.Context) {
	log.Printf("ChangePassword: Starting password change process")

	// Mengambil token dari header
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"No token provided",
			"Authorization header is required",
		))
		return
	}

	// Memastikan token dalam format yang benar
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Parse input dari request body
	var input struct {
		CurrentPassword string `json:"currentPassword" binding:"required"`
		NewPassword     string `json:"newPassword" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"Both currentPassword and newPassword are required",
		))
		return
	}

	log.Printf("ChangePassword: Processing password change request")

	// Mendapatkan URL auth dari env, default ke 192.168.102.10:3101
	authURL := os.Getenv("GTIP_AUTH_API_URL")
	if authURL == "" {
		authURL = "http://192.168.102.10:3101"
	}

	// Siapkan request body untuk GTIP
	requestBody := map[string]string{
		"currentPassword": input.CurrentPassword,
		"newPassword":     input.NewPassword,
	}

	requestBodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to prepare request",
			err.Error(),
		))
		return
	}

	// Buat request ke GTIP API
	client := &http.Client{}
	req, err := http.NewRequest("PUT", authURL+"/api/v2/auth/change-password", strings.NewReader(string(requestBodyBytes)))
	if err != nil {
		log.Printf("ChangePassword: Failed to create request: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create request",
			err.Error(),
		))
		return
	}

	// Set headers untuk request ke GTIP
	req.Header.Set("Authorization", "Bearer "+tokenString)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.Request.UserAgent())

	// Forward cookies dari request asli jika ada
	for _, cookie := range c.Request.Cookies() {
		req.AddCookie(cookie)
	}

	log.Printf("ChangePassword: Making request to: %s", authURL+"/api/v2/auth/change-password")

	// Kirim request ke GTIP
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("ChangePassword: Failed to connect to auth server: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to connect to authentication server",
			err.Error(),
		))
		return
	}
	defer resp.Body.Close()

	log.Printf("ChangePassword: GTIP response status: %d", resp.StatusCode)

	// Baca response body dari GTIP
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("ChangePassword: Failed to read response: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to read response",
			err.Error(),
		))
		return
	}

	log.Printf("ChangePassword: GTIP response body: %s", string(body))

	// Forward cookies dari response GTIP ke client jika ada
	for _, cookie := range resp.Cookies() {
		log.Printf("ChangePassword: Setting cookie from GTIP: %s=%s", cookie.Name, cookie.Value)
		http.SetCookie(c.Writer, cookie)
	}

	// Parse response JSON dari GTIP
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("ChangePassword: Failed to parse JSON response: %v", err)
		// Jika tidak bisa parse JSON, tetap return response sebagai string
		c.JSON(resp.StatusCode, gin.H{
			"message": "Response from authentication server",
			"data":    string(body),
		})
		return
	}

	// Forward response dari GTIP ke client dengan status code yang sama
	c.JSON(resp.StatusCode, result)
}

// RefreshToken handles the token refresh flow with the GTIP auth system
func (h *UserHandler) RefreshToken(c *gin.Context) {
	log.Printf("RefreshToken: Starting token refresh process")

	// Struktur untuk menerima refresh token dari request body
	var input struct {
		RefreshToken string `json:"refreshToken" binding:"required"`
	}

	// Parse request body
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"RefreshToken is required in request body",
		))
		return
	}

	log.Printf("RefreshToken: Received token length: %d", len(input.RefreshToken))

	// Set refresh token cookie untuk backend golang
	expiryTime := time.Now().AddDate(0, 0, 30) // 30 hari dari sekarang

	// Mengambil domain cookie dari env, default ke localhost untuk development
	cookieDomain := os.Getenv("REFRESH_TOKEN_DOMAIN")
	if cookieDomain == "" {
		cookieDomain = "localhost" // Default untuk development
	}

	log.Printf("RefreshToken: Setting cookie for domain: %s", cookieDomain)

	// Set refreshToken cookie di response
	refreshCookie := &http.Cookie{
		Name:     "refreshToken",
		Value:    input.RefreshToken,
		Domain:   cookieDomain,
		Path:     "/",
		HttpOnly: true,
		Expires:  expiryTime,
		SameSite: http.SameSiteNoneMode,
		Secure:   false, // Set ke false untuk development localhost
	}
	http.SetCookie(c.Writer, refreshCookie)

	// Mendapatkan URL auth dari env, default ke 192.168.102.10:3101
	authURL := os.Getenv("GTIP_AUTH_API_URL")
	if authURL == "" {
		authURL = "http://192.168.102.10:3101"
	}

	// Siapkan request ke endpoint GTIP untuk mendapatkan access token
	client := &http.Client{}
	req, err := http.NewRequest("GET", authURL+"/api/v2.1/auth/access-token", nil)
	if err != nil {
		log.Printf("RefreshToken: Failed to create request: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to create request",
			err.Error(),
		))
		return
	}

	// Tambahkan cookie refresh token ke request
	req.AddCookie(refreshCookie)

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.Request.UserAgent())

	log.Printf("RefreshToken: Making request to: %s", authURL+"/api/v2.1/auth/access-token")

	// Kirim request
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("RefreshToken: Failed to connect to auth server: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to connect to authentication server",
			err.Error(),
		))
		return
	}
	defer resp.Body.Close()

	log.Printf("RefreshToken: GTIP response status: %d", resp.StatusCode)

	// Baca response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("RefreshToken: Failed to read response: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to read response",
			err.Error(),
		))
		return
	}

	log.Printf("RefreshToken: GTIP response body: %s", string(body))

	// Variabel untuk menyimpan access token
	var accessToken string

	// Forward semua cookies dari response GTIP ke client
	for _, cookie := range resp.Cookies() {
		log.Printf("RefreshToken: Setting cookie from GTIP: %s", cookie.Name)

		// Simpan nilai access token dari cookies jika ditemukan
		if cookie.Name == "accessToken" {
			accessToken = cookie.Value
			log.Printf("RefreshToken: Found accessToken in cookies (length: %d)", len(accessToken))
		}

		// Adjust cookie domain for frontend
		if cookieDomain != "" {
			cookie.Domain = cookieDomain
		}
		http.SetCookie(c.Writer, cookie)
	}

	// Parse response JSON
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("RefreshToken: Failed to parse JSON response: %v", err)
		// Jika tidak bisa parse JSON, tetap return response sebagai string
		c.JSON(resp.StatusCode, gin.H{
			"message": "Response from authentication server",
			"data":    string(body),
		})
		return
	}

	// Jika berhasil, tambahkan info tambahan
	if resp.StatusCode == 200 {
		log.Printf("RefreshToken: Successfully refreshed token")
		result["cookies_set"] = true
		result["timestamp"] = time.Now().Unix()

		// Tambahkan access token ke response body
		if accessToken != "" {
			result["accessToken"] = accessToken
			log.Printf("RefreshToken: Added accessToken to response body")
		} else {
			log.Printf("RefreshToken: Warning - accessToken not found in cookies")

			// Jika tidak ada dalam cookies, coba cari dalam response body
			if tokenData, ok := result["data"].(map[string]interface{}); ok {
				if token, exists := tokenData["accessToken"].(string); exists && token != "" {
					result["accessToken"] = token
					log.Printf("RefreshToken: Found and added accessToken from response body")
				}
			}
		}
	}

	// Forward response dari GTIP ke client dengan status code yang sama
	c.JSON(resp.StatusCode, result)
}

// GetAllUsers gets all users with pagination
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	// Get pagination parameters from query
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if err != nil || pageSize < 1 {
		pageSize = 10
	}

	// Maximum page size to prevent overloading
	if pageSize > 100 {
		pageSize = 100
	}

	// Get users from service
	users, total, err := h.userService.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve users",
			err.Error(),
		))
		return
	}

	// Return users with pagination info
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"users":       users,
			"total":       total,
			"page":        page,
			"pageSize":    pageSize,
			"totalPages":  (total + int64(pageSize) - 1) / int64(pageSize),
			"currentPage": page,
		},
		"Users retrieved successfully",
	))
}

// GetUserByID gets a specific user by ID
func (h *UserHandler) GetUserByID(c *gin.Context) {
	// Get user ID from path
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid user ID",
			err.Error(),
		))
		return
	}

	// Get user from service
	user, err := h.userService.GetUserWithRoles(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve user",
			err.Error(),
		))
		return
	}

	// Return user
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		user,
		"User retrieved successfully",
	))
}

// GetAllClients gets all users with CLIENT role
func (h *UserHandler) GetAllClients(c *gin.Context) {
	users, err := h.userService.GetAllClients()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve clients",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"clients": users,
			"count":   len(users),
		},
		"Clients retrieved successfully",
	))
}

// GetAllRecorders gets all users with RECORDER role
func (h *UserHandler) GetAllRecorders(c *gin.Context) {
	users, err := h.userService.GetAllRecorders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve recorders",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"recorders": users,
			"count":     len(users),
		},
		"Recorders retrieved successfully",
	))
}

// GetAllReviewers gets all users with REVIEWER role
func (h *UserHandler) GetAllReviewers(c *gin.Context) {
	users, err := h.userService.GetAllReviewers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve reviewers",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"reviewers": users,
			"count":     len(users),
		},
		"Reviewers retrieved successfully",
	))
}

// GetAllAdmins gets all users with ADMIN role
func (h *UserHandler) GetAllAdmins(c *gin.Context) {
	users, err := h.userService.GetAllAdmins()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Failed to retrieve admins",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]interface{}{
			"admins": users,
			"count":  len(users),
		},
		"Admins retrieved successfully",
	))
}

// getPageCount calculates the total number of pages
func getPageCount(total int64, pageSize int64) int {
	pages := int(total / pageSize)
	if total%pageSize > 0 {
		pages++
	}
	return pages
}
