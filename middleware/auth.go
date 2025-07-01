package middleware

import (
	"encoding/json"
	"finance-manager/models"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Role constants for the application
const (
	RoleClient     string = "CEKK_USER" // Client who uploads transactions
	RoleRecorder   string = "CEK2_RECO" // Person who records transactions
	RoleReviewer   string = "CEK2_REVI" // Person who reviews transactions
	RoleAdmin      string = "CEK2_ADMI" // Admin user
	RoleSuperAdmin string = "CEK2_ADMI" // Super Admin
)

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
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.TokenRequiredError))
		c.Abort()
		return
	}

	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	clientUserAgent := c.Request.UserAgent()

	result, err := gtipGetUserAndSession(tokenString, clientUserAgent)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
		c.Abort()
		return
	}

	var jsonResult map[string]interface{}
	json.Unmarshal([]byte(result), &jsonResult)
	if jsonResult["isSuccess"] == false {
		c.JSON(http.StatusUnauthorized, jsonResult)
		c.Abort()
		return
	}

	var bodyData []interface{} = jsonResult["data"].([]interface{})
	var userData map[string]interface{} = bodyData[1].(map[string]interface{})
	userDataJson, _ := json.Marshal(userData)

	var gtipUser GtipUser
	json.Unmarshal(userDataJson, &gtipUser)

	// Save user info to context
	c.Set(models.GtipUserPkKey, gtipUser.PK)
	c.Set(models.GtipUserEmailKey, gtipUser.Email)
	c.Set(models.GtipUserRoleKey, gtipUser.RoleCodes)

	// Check if user exists in our database
	a.syncUserWithDatabase(gtipUser)

	c.Next()
}

// GtipRolesGuard middleware checks if user has required roles
func (a *AuthMiddleware) GtipRolesGuard(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowedRoles := roles
		userRoles := c.GetStringSlice(models.GtipUserRoleKey)

		if matchRoles(allowedRoles, userRoles) {
			c.Next()
		} else {
			c.JSON(http.StatusUnauthorized, models.GetResponseErrorNamed(nil, models.UnauthorizedRoleError))
			c.Abort()
			return
		}
	}
}

// syncUserWithDatabase ensures the user exists in our database
func (a *AuthMiddleware) syncUserWithDatabase(gtipUser GtipUser) {
	// Here you would check if user exists and create/update as needed
	// This is a simplified version
	var user models.User
	result := a.db.Where("gtip_id = ?", gtipUser.ID).First(&user)

	if result.Error != nil {
		// User doesn't exist, create
		newUser := models.User{
			GTIPID:   gtipUser.ID,
			Email:    gtipUser.Email,
			FullName: gtipUser.Fullname,
		}
		a.db.Create(&newUser)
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

// GtipUser represents a user in the GTIP system
type GtipUser struct {
	ID         string   `json:"id"`
	Fullname   string   `json:"fullName"`
	Phone      string   `json:"phone"`
	Email      string   `json:"email"`
	Roles      []string `json:"roles"`
	RoleNames  []string `json:"roleNames"`
	RoleCodes  []string `json:"roleCodes"`
	RoleLevels []int    `json:"roleLevels"`
	Tenant     string   `json:"tenant"`
	Avatar     string   `json:"avatar"`
	PK         uint     `json:"pk"`
	TenantPk   uint     `json:"tenantPk"`
}

// gtipGetUserAndSession retrieves user info from GTIP
func gtipGetUserAndSession(token string, userAgent string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, os.Getenv("API_URL_AUTH")+"/services-get-user", nil)
	if err != nil {
		return "", err
	}

	serviceSecret := GetServiceSecret("financial-manager")
	req.Header.Set("security-key", serviceSecret)
	req.Header.Set("client-user-agent", userAgent)
	req.Header.Set("token", token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	return string(resBody), nil
}

// GetServiceSecret generates a service secret for GTIP
func GetServiceSecret(serviceName string) string {
	// Import from auth_gtip.go or implement here
	// This is a placeholder for the actual implementation
	return "service-secret"
}
