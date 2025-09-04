package services

import (
	"finance-manager/models"

	"gorm.io/gorm"
)

// UserInfoService provides methods to get user information
type UserInfoService struct {
	db *gorm.DB
}

// NewUserInfoService creates a new UserInfoService
func NewUserInfoService(db *gorm.DB) *UserInfoService {
	return &UserInfoService{
		db: db,
	}
}

// GetFullNameByGTIPID retrieves a user's full name by GTIP ID
func (s *UserInfoService) GetFullNameByGTIPID(gtipID string) (string, error) {
	var user models.User
	if err := s.db.Where("gt_ip_id = ?", gtipID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return gtipID, nil // Jika user tidak ditemukan, kembalikan GTIP ID sebagai fallback
		}
		return "", err
	}
	return user.FullName, nil
}

// GetUserByGTIPID retrieves a user by GTIP ID
func (s *UserInfoService) GetUserByGTIPID(gtipID string) (*models.User, error) {
	var user models.User
	if err := s.db.Where("gt_ip_id = ?", gtipID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserMapByGTIPIDs retrieves multiple users' full names by their GTIP IDs
// Returns a map of GTIP ID -> Full Name
func (s *UserInfoService) GetUserMapByGTIPIDs(gtipIDs []string) (map[string]string, error) {
	var users []models.User
	userMap := make(map[string]string)

	if len(gtipIDs) == 0 {
		return userMap, nil
	}

	if err := s.db.Where("gt_ip_id IN ?", gtipIDs).Find(&users).Error; err != nil {
		return nil, err
	}

	for _, user := range users {
		userMap[user.GTIPID] = user.FullName
	}

	// Untuk GTIP ID yang tidak ditemukan, gunakan ID-nya sendiri sebagai nama
	for _, id := range gtipIDs {
		if _, exists := userMap[id]; !exists {
			userMap[id] = id
		}
	}

	return userMap, nil
}

// GetUserEmailsMapByGTIPIDs retrieves multiple users' email addresses by their GTIP IDs
// Returns a map of GTIP ID -> Email
func (s *UserInfoService) GetUserEmailsMapByGTIPIDs(gtipIDs []string) (map[string]string, error) {
	var users []models.User
	userMap := make(map[string]string)

	if len(gtipIDs) == 0 {
		return userMap, nil
	}

	if err := s.db.Where("gt_ip_id IN ?", gtipIDs).Find(&users).Error; err != nil {
		return nil, err
	}

	for _, user := range users {
		userMap[user.GTIPID] = user.Email
	}

	// Untuk GTIP ID yang tidak ditemukan, gunakan ID-nya sendiri sebagai nama
	for _, id := range gtipIDs {
		if _, exists := userMap[id]; !exists {
			userMap[id] = id
		}
	}

	return userMap, nil
}

// GetUserNamesMap is an alias for GetUserMapByGTIPIDs
// It retrieves multiple users' full names by their GTIP IDs
// Returns a map of GTIP ID -> Full Name
func (s *UserInfoService) GetUserNamesMap(gtipIDs []string) (map[string]string, error) {
	return s.GetUserMapByGTIPIDs(gtipIDs)
}

// GetUserNamesMap is an alias for GetUserMapByGTIPIDs
// It retrieves multiple users' full names by their GTIP IDs
// Returns a map of GTIP ID -> Full Name
func (s *UserInfoService) GetUserEmailsMap(gtipIDs []string) (map[string]string, error) {
	return s.GetUserEmailsMapByGTIPIDs(gtipIDs)
}
