package handlers

import (
	"finance-manager/models"
	"finance-manager/services"
	"net/http"
	"strconv"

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

// Login handles user login (this is a placeholder as we're using GTIP auth)
func (h *UserHandler) Login(c *gin.Context) {
	// This is a placeholder for login handling
	// In the real app, we'll redirect to GTIP login page
	c.JSON(http.StatusOK, models.NewSuccessResponse(
		map[string]string{
			"message": "Please use the GTIP authentication system",
			"url":     "http://192.168.102.10:8120/sign-in?app_id=64a94ab6-0440-42ba-843b-1ce0c6c4e221&redirect_uri=/&state=finance-mger",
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

// getPageCount calculates the total number of pages
func getPageCount(total int64, pageSize int64) int {
	pages := int(total / pageSize)
	if total%pageSize > 0 {
		pages++
	}
	return pages
}
