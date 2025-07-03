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
	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Get user with company
	user, err := h.userService.GetUserWithCompany(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve user profile",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		user,
		"Profile retrieved successfully",
	))
}

// UpdateProfile updates the profile of the authenticated user
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Get existing user
	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve user",
			err.Error(),
		))
		return
	}

	// Parse input
	var input struct {
		PhoneNumber string `json:"phoneNumber"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Update user
	user.PhoneNumber = input.PhoneNumber

	if err := h.userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not update profile",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		user,
		"Profile updated successfully",
	))
}

// GetAllUsers gets all users (admin only)
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))

	// Get users
	users, total, err := h.userService.GetAllUsers(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve users",
			err.Error(),
		))
		return
	}
	// Create pagination
	pagination := models.Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalRows:  int(total),
		TotalPages: getPageCount(total, int64(pageSize)),
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		models.PaginatedResponse{
			Data:       users,
			Pagination: pagination,
		},
		"Users retrieved successfully",
	))
}

// GetUsersByRole gets users by role
func (h *UserHandler) GetUsersByRole(c *gin.Context) {
	role := c.Query("role")
	if role == "" {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			"Role parameter is required",
		))
		return
	}

	// Get users
	users, err := h.userService.GetUsersByRole(role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve users",
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		users,
		"Users retrieved successfully",
	))
}

// CreateCompany creates a company for a user
func (h *UserHandler) CreateCompany(c *gin.Context) {
	// Get user ID from context
	userID := c.GetUint(models.GtipUserPkKey)

	// Get user
	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not retrieve user",
			err.Error(),
		))
		return
	}

	// Parse input
	var input struct {
		Name        string `json:"name" binding:"required"`
		Address     string `json:"address"`
		PhoneNumber string `json:"phoneNumber"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Create company
	company := models.Company{
		Name:        input.Name,
		Address:     input.Address,
		PhoneNumber: input.PhoneNumber,
	}

	// Update user with company
	user.Company = company

	if err := h.userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Could not create company",
			err.Error(),
		))
		return
	}
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		company,
		"Company created successfully",
	))
}

// UpdateUserRole updates a user's role (admin only)
func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	// Hanya admin yang bisa mengakses endpoint ini
	userRoles := c.GetStringSlice(models.GtipUserRoleKey)

	// Cek apakah user memiliki role admin
	isAdmin := false
	for _, role := range userRoles {
		if role == middleware.RoleAdmin || role == middleware.RoleSuperAdmin {
			isAdmin = true
			break
		}
	}

	if !isAdmin {
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
		return
	}

	var input struct {
		UserID string `json:"userId" binding:"required"`
		Role   string `json:"role" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid input",
			err.Error(),
		))
		return
	}

	// Validasi role
	validRoles := []string{
		middleware.RoleClient,
		middleware.RoleRecorder,
		middleware.RoleReviewer,
		middleware.RoleAdmin,
	}

	isValidRole := false
	for _, role := range validRoles {
		if input.Role == role {
			isValidRole = true
			break
		}
	}

	if !isValidRole {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			http.StatusBadRequest,
			"Invalid role",
			"The provided role is not valid",
		))
		return
	}

	// Periksa apakah user ada di database lokal
	_, err := h.userService.GetUserByGTIPID(input.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse(
			http.StatusNotFound,
			"User not found",
			"No user found with the provided ID",
		))
		return
	}

	// Karena kita sekarang menggunakan GTIP untuk role,
	// kita perlu memanggil API GTIP untuk mengubah role user
	// Ini hanya placeholder, implementasi sebenarnya tergantung pada API GTIP

	c.JSON(http.StatusOK, models.NewSuccessResponse(
		gin.H{
			"userId":        input.UserID,
			"message":       "Role management is now handled by GTIP system. Please contact your GTIP administrator to change user roles.",
			"requestedRole": input.Role,
		},
		"Role update information",
	))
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

// getPageCount calculates the total number of pages
func getPageCount(total int64, pageSize int64) int {
	pages := int(total / pageSize)
	if total%pageSize > 0 {
		pages++
	}
	return pages
}
