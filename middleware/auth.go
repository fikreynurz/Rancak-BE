package middleware

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"finance-manager/models"
	"finance-manager/utils"
	"fmt"
	"io"
	mathRand "math/rand" // Use an alias for math/rand
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Initialize math/rand
func init() {
	mathRand.Seed(time.Now().UnixNano())
}

// Role constants for the application
const (
	RoleClient     string = "CEKK_USER" // Client who uploads transactions
	RoleRecorder   string = "CEK2_RECO" // Person who records transactions
	RoleReviewer   string = "CEK2_REVI" // Person who reviews transactions
	RoleAdmin      string = "CEK2_ADMI" // Admin user
	RoleSuperAdmin string = "CEK2_SUPE" // Super Admin
)

// GtipUser represents a user from the GTIP system
type GtipUser struct {
	ID         string   `json:"id"`
	FullName   string   `json:"fullName"`
	Phone      string   `json:"phone"`
	Email      string   `json:"email"`
	Roles      []string `json:"roles"`
	RoleNames  []string `json:"roleNames"`
	RoleCodes  []string `json:"roleCodes"`
	RoleLevels []int    `json:"roleLevels"`
	Tenant     string   `json:"tenant"`
	Avatar     string   `json:"avatar"`
	PK         uint     `json:"pk"`
	TenantPK   uint     `json:"tenantPk"`
}

// AuthMiddleware handles authentication and authorization
type AuthMiddleware struct {
	db *gorm.DB
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(db *gorm.DB) *AuthMiddleware {
	return &AuthMiddleware{db: db}
}

// GtipProtectedHandler middleware validates GTIP token
func (a *AuthMiddleware) GtipProtectedHandler(c *gin.Context) {
	tokenString := c.Request.Header.Get("Authorization")
	if tokenString == "" {
		InfoLogger.Printf("Auth failed: No Authorization header")
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.TokenRequiredError))
		c.Abort()
		return
	}

	InfoLogger.Printf("Auth: Processing token")
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Decode token untuk mendapatkan ID pengguna
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		ErrorLogger.Printf("Auth failed: Invalid token format")
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
		c.Abort()
		return
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		ErrorLogger.Printf("Auth failed: Could not decode token payload: %v", err)
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
		c.Abort()
		return
	}

	var claims struct {
		ID         string `json:"id"`
		DeviceName string `json:"deviceName"`
		FullName   string `json:"fullName"`
		Exp        int64  `json:"exp"`
		Iat        int64  `json:"iat"`
	}

	if err := json.Unmarshal(payload, &claims); err != nil {
		ErrorLogger.Printf("Auth failed: Could not parse token claims: %v", err)
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
		c.Abort()
		return
	}

	// Just get the client user agent, we don't need userID here since
	// gtipGetUserAndSession uses the token directly
	clientUserAgent := c.Request.UserAgent()

	// Panggil GTIP API untuk mendapatkan info user lengkap termasuk role
	result, err := gtipGetUserAndSession(tokenString, clientUserAgent)
	if err != nil {
		ErrorLogger.Printf("Auth failed: Error calling GTIP service: %v", err)
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
		c.Abort()
		return
	}

	var jsonResult map[string]interface{}
	err = json.Unmarshal([]byte(result), &jsonResult)
	if err != nil {
		ErrorLogger.Printf("Auth failed: Error unmarshalling result: %v", err)
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Internal server error",
			err.Error(),
		))
		c.Abort()
		return
	}

	if jsonResult["isSuccess"] == false {
		ErrorLogger.Printf("Auth failed: GTIP service returned error: %v", jsonResult["message"])
		c.JSON(http.StatusUnauthorized, jsonResult)
		c.Abort()
		return
	}

	// Parse data array dari response
	dataArray, ok := jsonResult["data"].([]interface{})
	if !ok {
		ErrorLogger.Printf("Auth failed: Invalid response format from GTIP service - data is not an array")
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Internal server error",
			"Invalid response format from authentication service",
		))
		c.Abort()
		return
	}

	// Format respons mungkin berbeda, pastikan kita ambil data user yang benar
	var userData map[string]interface{}

	if len(dataArray) >= 2 {
		// Format respons adalah array dengan elemen pertama = sesi, kedua = user
		userData, ok = dataArray[1].(map[string]interface{})
	} else if len(dataArray) == 1 {
		// Periksa apakah ini data user
		if _, hasRoles := dataArray[0].(map[string]interface{})["roles"]; hasRoles {
			userData, ok = dataArray[0].(map[string]interface{})
		}
	}

	if userData == nil || !ok {
		ErrorLogger.Printf("Auth failed: Could not find user data in response")
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse(
			http.StatusInternalServerError,
			"Internal server error",
			"Invalid user data format from authentication service",
		))
		c.Abort()
		return
	}

	// Ekstrak data dari user
	userID, _ := userData["id"].(string)
	email, _ := userData["email"].(string)
	pk, _ := userData["pk"].(float64)
	tenantPk, _ := userData["tenantPk"].(float64)
	roleCodes, _ := userData["roleCodes"].([]interface{})

	// Extract tenant information
	tenantName := ""
	tenantID := ""

	// Extract tenant information based on the actual API response structure
	if tenant, ok := userData["tenant"].(string); ok {
		tenantName = tenant
	}
	if tenantIDField, ok := userData["tenantId"].(string); ok {
		tenantID = tenantIDField
	}

	InfoLogger.Printf("Auth: Extracted tenant info - Name: %s, ID: %s", tenantName, tenantID)

	// Convert role codes dari interface{} ke string
	roleCodesStr := make([]string, 0)
	for _, rc := range roleCodes {
		if rcStr, ok := rc.(string); ok {
			roleCodesStr = append(roleCodesStr, rcStr)
		}
	}

	InfoLogger.Printf("Auth: User authenticated - ID: %s, Email: %s, Roles: %v",
		userID, email, roleCodesStr)

	// Simpan data user ke context
	c.Set(models.GtipUserIDKey, userID)
	c.Set(models.GtipUserEmailKey, email)
	c.Set(models.GtipUserPkKey, uint(pk))
	c.Set(models.GtipUserTenantPKKey, int64(tenantPk)) // Add TenantPK to context
	c.Set(models.GtipUserRoleKey, roleCodesStr)
	c.Set(models.GtipUserTenantIDKey, tenantID)

	// Sinkronisasi user dengan database lokal
	gtipUser := GtipUser{
		ID:        userID,
		Email:     email,
		FullName:  userData["fullName"].(string),
		PK:        uint(pk),
		TenantPK:  uint(tenantPk),
		RoleCodes: roleCodesStr,
		Tenant:    tenantName, // Use the extracted tenant name
	}
	if phone, ok := userData["phone"].(string); ok {
		gtipUser.Phone = phone
	}

	// Sync user and get the local user ID
	localUser := a.syncUserWithDatabase(gtipUser, tenantID)

	// Update context with local user ID and tenant ID
	c.Set(models.GtipUserPkKey, localUser.ID)
	c.Set(models.GtipUserTenantIDKey, localUser.TenantID)
	// Ensure TenantPK from GTIP is authoritative
	c.Set(models.GtipUserTenantPKKey, int64(tenantPk))

	c.Next()
}

// syncUserWithDatabase ensures user exists in our database
func (a *AuthMiddleware) syncUserWithDatabase(gtipUser GtipUser, tenantID string) *models.User {
	var user models.User
	result := a.db.Where("gt_ip_id = ?", gtipUser.ID).First(&user)

	// Get tenant information
	tenantName := gtipUser.Tenant

	// If user doesn't exist in our database, create them
	if result.Error != nil {
		newUser := models.User{
			GTIPID:      gtipUser.ID,
			FullName:    gtipUser.FullName,
			Email:       gtipUser.Email,
			PhoneNumber: gtipUser.Phone,
			TenantName:  tenantName,
			TenantID:    tenantID,
			// Don't set Role here since we're using GTIP roles
		}
		a.db.Create(&newUser)
		return &newUser
	} else {
		// Update user info in case it changed
		user.FullName = gtipUser.FullName
		user.Email = gtipUser.Email
		user.PhoneNumber = gtipUser.Phone
		user.TenantName = tenantName
		user.TenantID = tenantID
		a.db.Save(&user)
		return &user
	}
}

// GtipRolesGuard middleware checks if user has required roles
func (a *AuthMiddleware) GtipRolesGuard(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowedRoles := roles
		userRoles := c.GetStringSlice(models.GtipUserRoleKey)

		InfoLogger.Printf("RoleGuard: Checking if user roles %v match allowed roles %v", userRoles, allowedRoles)

		if matchRoles(allowedRoles, userRoles) {
			c.Next()
		} else {
			ErrorLogger.Printf("RoleGuard: Access denied - user roles %v do not match allowed roles %v", userRoles, allowedRoles)
			c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
			c.Abort()
			return
		}
	}
}

// matchRoles checks if any of the user roles match the allowed roles
func matchRoles(allowedRoles []string, userRoles []string) bool {
	for _, allowedRole := range allowedRoles {
		for _, userRole := range userRoles {
			if allowedRole == userRole {
				return true
			}
		}
	}
	return false
}

// ContainsRole checks if a role exists in the roles slice
func ContainsRole(roles []string, role string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

// nodekey is a helper function for generating service secrets
func nodekey(serviceName string) string {
	randomKeyLen := mathRand.Intn(21) + 10
	randomKey := utils.GenerateRandomString(randomKeyLen)
	b64, err := encryptToBase64([]byte(lpad(randomKey, "1", 32)), []byte(serviceName))
	if err != nil {
		fmt.Println(err.Error())
	}

	return randomKey + string(b64) + strconv.FormatInt(int64(randomKeyLen), 36)
}

// lpad pads a string to the left with a padding character
func lpad(s string, pad string, plength int) string {
	for i := len(s); i < plength; i++ {
		s = pad + s
	}
	return s
}

// base64Encode encodes binary data to base64
func base64Encode(input []byte) ([]byte, error) {
	eb := make([]byte, base64.StdEncoding.EncodedLen(len(input)))
	base64.StdEncoding.Encode(eb, input)
	return eb, nil
}

// encryptToBase64 encrypts data and encodes the result to base64
func encryptToBase64(key, text []byte) ([]byte, error) {
	enc, err := encrypt(key, text)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	b64, err := base64Encode(enc)
	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	return b64, nil
}

// encrypt encrypts data using AES-CFB
func encrypt(key, text []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	b := base64.StdEncoding.EncodeToString(text)
	ciphertext := make([]byte, aes.BlockSize+len(b))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}
	cfb := cipher.NewCFBEncrypter(block, iv)
	cfb.XORKeyStream(ciphertext[aes.BlockSize:], []byte(b))
	return ciphertext, nil
}

// GetServiceSecret generates a service secret for API authentication
func GetServiceSecret(serviceName string) string {
	right := nodekey(serviceName)
	prePayload := serviceName + "|" + right
	allkey := nodekey(prePayload)
	return "go#" + allkey
}

// gtipGetUserAndSession validates a token and gets user information
func gtipGetUserAndSession(token string, userAgent string) (string, error) {
	InfoLogger.Printf("Auth: Calling GTIP service to validate token")

	req, err := http.NewRequest(http.MethodGet, os.Getenv("API_URL_AUTH")+"/services-get-user", nil)
	if err != nil {
		return "", err
	}

	serviceSecret := GetServiceSecret("finance-manager")
	req.Header.Set("security-key", serviceSecret)
	req.Header.Set("client-user-agent", userAgent)
	req.Header.Set("token", token)
	req.Header.Set("GTIP-Tenant-Id", os.Getenv("GTIP_TENANT_ID"))

	InfoLogger.Printf("Auth: Sending request to %s", os.Getenv("API_URL_AUTH")+"/services-get-user")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		ErrorLogger.Printf("Auth: HTTP request failed: %v", err)
		return "", err
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		ErrorLogger.Printf("Auth: Failed to read response body: %v", err)
		return "", err
	}

	InfoLogger.Printf("Auth: Response status code: %d", res.StatusCode)

	return string(resBody), nil
}

// GtipGetUserById is exported function to get user data from GTIP by ID
// This function is kept for compatibility but should be deprecated in favor of gtipGetUserAndSession
func GtipGetUserById(userID string, token string, userAgent string) (string, error) {
	InfoLogger.Printf("Auth: Calling GTIP service to get user data for ID: %s", userID)

	// Coba endpoint untuk mendapatkan user berdasarkan ID
	req, err := http.NewRequest(http.MethodGet, os.Getenv("API_URL_AUTH")+"/users/"+userID, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("GTIP-Tenant-Id", os.Getenv("GTIP_TENANT_ID"))
	req.Header.Set("User-Agent", userAgent)

	InfoLogger.Printf("Auth: Sending request to %s", os.Getenv("API_URL_AUTH")+"/users/"+userID)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		ErrorLogger.Printf("Auth: HTTP request failed: %v", err)
		return "", err
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		ErrorLogger.Printf("Auth: Failed to read response body: %v", err)
		return "", err
	}

	InfoLogger.Printf("Auth: Response status code: %d", res.StatusCode)

	return string(resBody), nil
}

// gtipGetUserById is internal function used by middleware
func gtipGetUserById(userID string, token string, userAgent string) (string, error) {
	return GtipGetUserById(userID, token, userAgent)
}
