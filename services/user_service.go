package services

import (
	"encoding/json"
	"finance-manager/models"
	"fmt"
	"io"
	"net/http"

	"gorm.io/gorm"
)

// UserService handles user operations
type UserService struct {
	db *gorm.DB
}

// NewUserService creates a new user service
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// GetUserByGTIPID retrieves a user by GTIP ID
func (s *UserService) GetUserByGTIPID(gtipID string) (*models.User, error) {
	var user models.User
	result := s.db.Where("gt_ip_id = ?", gtipID).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// GetUserByID gets a user by their ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := s.db.First(&user, id).Error
	return &user, err
}

// CreateUser creates a new user
func (s *UserService) CreateUser(user *models.User) error {
	return s.db.Create(user).Error
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(user *models.User) error {
	return s.db.Save(user).Error
}

// GetUserWithDetails gets a user with all their details
func (s *UserService) GetUserWithDetails(id uint) (*models.User, error) {
	var user models.User
	err := s.db.First(&user, id).Error
	return &user, err
}

// GetProfileFromGTIP retrieves user profile directly from GTIP account hub
func (s *UserService) GetProfileFromGTIP(token string, userAgent string) (map[string]interface{}, error) {
	// Endpoint untuk mengambil profile dari GTIP
	apiURL := "http://192.168.102.10:3101/api/auth/profile"

	// Membuat request
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	// Menambahkan headers yang diperlukan
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", userAgent)

	// Mengirim request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Membaca response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parsing JSON response
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	// Jika request berhasil, sinkronkan data pengguna
	isSuccess, ok := result["isSuccess"].(bool)
	if ok && isSuccess && result["data"] != nil {
		if userData, ok := result["data"].(map[string]interface{}); ok {
			go s.syncUserFromGTIP(userData)
		}
	}

	return result, nil
}

// syncUserFromGTIP menyinkronkan data pengguna dari GTIP ke database lokal
func (s *UserService) syncUserFromGTIP(userData map[string]interface{}) error {
	gtipID, ok := userData["id"].(string)
	if !ok || gtipID == "" {
		return fmt.Errorf("invalid GTIP user ID")
	}

	// Cari user berdasarkan GTIP ID
	var user models.User
	result := s.db.Where("gt_ip_id = ?", gtipID).First(&user)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			// Jika user tidak ditemukan, buat user baru
			newUser := models.User{
				GTIPID: gtipID,
			} // Set data dari GTIP
			if fullName, ok := userData["fullName"].(string); ok {
				newUser.FullName = fullName
			}
			if email, ok := userData["email"].(string); ok {
				newUser.Email = email
			}
			if phone, ok := userData["phone"].(string); ok {
				newUser.PhoneNumber = phone
			}
			// Tambahkan data tenant
			if tenant, ok := userData["tenant"].(string); ok {
				newUser.TenantName = tenant
			}
			if tenantId, ok := userData["tenantId"].(string); ok {
				newUser.TenantID = tenantId
			}

			// Tambahkan data role
			if roles, ok := userData["roles"].([]interface{}); ok && len(roles) > 0 {
				// Gunakan role pertama atau jika ada role spesifik (seperti "USER", "ADMIN", dll.)
				if len(roles) > 0 {
					if roleStr, ok := roles[0].(string); ok {
						newUser.Role = roleStr
					}
				}

				// Cek untuk role yang lebih spesifik yang mungkin dibutuhkan
				for _, role := range roles {
					if roleStr, ok := role.(string); ok {
						// Prioritaskan role yang lebih spesifik seperti ADMIN, RECORDER, REVIEWER
						if roleStr == "ADMIN" || roleStr == "RECORDER" || roleStr == "REVIEWER" || roleStr == "CLIENT" {
							newUser.Role = roleStr
							break
						}
					}
				}
			}

			return s.db.Create(&newUser).Error
		}
		return result.Error
	}
	// Update data user yang sudah ada
	if fullName, ok := userData["fullName"].(string); ok {
		user.FullName = fullName
	}
	if email, ok := userData["email"].(string); ok {
		user.Email = email
	}
	if phone, ok := userData["phone"].(string); ok {
		user.PhoneNumber = phone
	}
	// Update data tenant
	if tenant, ok := userData["tenant"].(string); ok {
		user.TenantName = tenant
	}
	if tenantId, ok := userData["tenantId"].(string); ok {
		user.TenantID = tenantId
	}

	// Update data role
	if roles, ok := userData["roles"].([]interface{}); ok && len(roles) > 0 {
		// Default menggunakan role pertama
		if len(roles) > 0 {
			if roleStr, ok := roles[0].(string); ok {
				user.Role = roleStr
			}
		}

		// Cek untuk role yang lebih spesifik
		for _, role := range roles {
			if roleStr, ok := role.(string); ok {
				// Prioritaskan role yang lebih spesifik seperti ADMIN, RECORDER, REVIEWER
				if roleStr == "ADMIN" || roleStr == "RECORDER" || roleStr == "REVIEWER" || roleStr == "CLIENT" {
					user.Role = roleStr
					break
				}
			}
		}
	}

	return s.db.Save(&user).Error
}

// GetAllUsers gets all users with pagination
func (s *UserService) GetAllUsers(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	offset := (page - 1) * pageSize

	// Count total
	if err := s.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	// Get paginated users
	err := s.db.Order("id desc").
		Offset(offset).
		Limit(pageSize).
		Find(&users).Error

	return users, total, err
}

// GetUsersByRole gets users by role
func (s *UserService) GetUsersByRole(role string) ([]models.User, error) {
	var users []models.User
	err := s.db.Where("role = ?", role).Find(&users).Error
	return users, err
}

// GetUserWithRoles gets a single user by ID with all their roles
func (s *UserService) GetUserWithRoles(id uint) (*models.User, error) {
	var user models.User
	err := s.db.First(&user, id).Error
	return &user, err
}

// GetAllClients gets all users with CLIENT role
func (s *UserService) GetAllClients() ([]models.User, error) {
	return s.GetUsersByRole("CEKK_USER")
}

// GetAllRecorders gets all users with RECORDER role
func (s *UserService) GetAllRecorders() ([]models.User, error) {
	return s.GetUsersByRole("CEK2_RECO")
}

// GetAllReviewers gets all users with REVIEWER role
func (s *UserService) GetAllReviewers() ([]models.User, error) {
	return s.GetUsersByRole("CEK2_REVI")
}

// GetAllAdmins gets all users with ADMIN role
func (s *UserService) GetAllAdmins() ([]models.User, error) {
	return s.GetUsersByRole("CEK2_ADMI")
}
