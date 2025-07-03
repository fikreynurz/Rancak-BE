package services

import (
	"finance-manager/models"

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

// GetUserWithCompany gets a user with their company information
func (s *UserService) GetUserWithCompany(id uint) (*models.User, error) {
	var user models.User
	err := s.db.Preload("Company").First(&user, id).Error
	return &user, err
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
	err := s.db.Preload("Company").
		Order("id desc").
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
