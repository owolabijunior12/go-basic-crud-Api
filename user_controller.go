// Package main - User Controller
// Handles all HTTP request/response logic for user endpoints
// Controllers act as the bridge between HTTP and business logic

package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserController manages user-related HTTP operations
type UserController struct {
	// db is the database connection used for all database operations
	db *gorm.DB
}

// NewUserController creates and returns a new UserController instance
// Dependency injection of the database connection
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{db: db}
}

// CreateUser handles POST /api/users
// Creates a new user with the provided information
// Security: Passwords are hashed using bcrypt before storage
func (uc *UserController) CreateUser(c *gin.Context) {
	var req CreateUserRequest

	// Bind and validate the request data against the struct tags
	// If validation fails, Gin automatically returns a 400 error
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Check if username already exists (avoid duplicates)
	var existingUser User
	if err := uc.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		// Username already exists
		c.JSON(http.StatusConflict, ErrorResponse{
			Code:    "USERNAME_EXISTS",
			Message: "Username already taken",
		})
		return
	}

	// Check if email already exists (avoid duplicates)
	if err := uc.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, ErrorResponse{
			Code:    "EMAIL_EXISTS",
			Message: "Email already in use",
		})
		return
	}

	// Hash the password using bcrypt
	// bcrypt automatically handles salt generation and hashing
	// Cost of 10 provides good security/performance balance (try 12 for very high security)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		log.Printf("Error hashing password: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to create user",
		})
		return
	}

	// Create the new user object
	user := User{
		Username:  req.Username,
		Email:     req.Email,
		Password:  string(hashedPassword), // Store the hashed password, not plaintext!
		FullName:  req.FullName,
		IsActive:  true,
	}

	// Save to database
	if err := uc.db.Create(&user).Error; err != nil {
		log.Printf("Error creating user: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to create user",
		})
		return
	}

	// Respond with the created user (password is excluded by JSON tag)
	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user":    user,
	})
}

// GetAllUsers handles GET /api/users
// Returns a paginated list of all users
// Security: Consider adding authentication/authorization in production
func (uc *UserController) GetAllUsers(c *gin.Context) {
	var pagination PaginationQuery

	// Parse pagination parameters from query string
	// Defaults: page=1, limit=10
	if err := c.ShouldBindQuery(&pagination); err != nil {
		pagination.Page = 1
		pagination.Limit = 10
	}

	// Set defaults if not provided
	if pagination.Page < 1 {
		pagination.Page = 1
	}
	if pagination.Limit < 1 {
		pagination.Limit = 10
	}

	var users []User
	var total int64

	// Count total number of users for pagination metadata
	if err := uc.db.Model(&User{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch users",
		})
		return
	}

	// Query users with pagination
	// Offset calculates how many records to skip: (page - 1) * limit
	// Limit specifies how many records to return
	// Order by CreatedAt DESC to show newest users first
	offset := (pagination.Page - 1) * pagination.Limit
	if err := uc.db.Offset(offset).Limit(pagination.Limit).Order("created_at DESC").Find(&users).Error; err != nil {
		log.Printf("Error fetching users: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch users",
		})
		return
	}

	// Calculate total pages for the response
	totalPages := (int(total) + pagination.Limit - 1) / pagination.Limit

	c.JSON(http.StatusOK, PaginatedResponse{
		Data:       users,
		Total:      total,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalPages: totalPages,
	})
}

// GetUserByID handles GET /api/users/:id
// Returns a single user by their ID
func (uc *UserController) GetUserByID(c *gin.Context) {
	// Get the ID from the URL parameter
	id := c.Param("id")

	var user User

	// Query for the user by ID
	if err := uc.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "User not found",
			})
			return
		}
		log.Printf("Error fetching user: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

// UpdateUser handles PUT /api/users/:id
// Updates specific fields of a user
// Security: Should check if requester is the user or an admin
func (uc *UserController) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req UpdateUserRequest

	// Bind the request data
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Fetch the existing user
	var user User
	if err := uc.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch user",
		})
		return
	}

	// Update only the provided fields
	// Pointer fields allow us to distinguish between "not provided" and "set to empty"
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.FullName != nil {
		user.FullName = *req.FullName
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	// Save changes to database
	if err := uc.db.Save(&user).Error; err != nil {
		log.Printf("Error updating user: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to update user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"user":    user,
	})
}

// DeleteUser handles DELETE /api/users/:id
// Removes a user from the database
// Security: Should check if requester is the user or an admin
func (uc *UserController) DeleteUser(c *gin.Context) {
	id := c.Param("id")

	// Check if user exists first
	var user User
	if err := uc.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to delete user",
		})
		return
	}

	// Delete the user
	if err := uc.db.Delete(&user).Error; err != nil {
		log.Printf("Error deleting user: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to delete user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}

// Login handles POST /api/users/auth/login
// Authenticates a user and returns a JWT token
// Security: JWT tokens should be sent in the Authorization header for subsequent requests
func (uc *UserController) Login(c *gin.Context) {
	var req LoginRequest

	// Validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Find user by username or email
	var user User
	if err := uc.db.Where("username = ? OR email = ?", req.Username, req.Username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Don't specify whether username or password is wrong for security
			c.JSON(http.StatusUnauthorized, ErrorResponse{
				Code:    "AUTH_FAILED",
				Message: "Invalid credentials",
			})
			return
		}
		log.Printf("Error during login: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Authentication failed",
		})
		return
	}

	// Verify password using bcrypt
	// CompareHashAndPassword safely compares the hashed password with the provided password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    "AUTH_FAILED",
			Message: "Invalid credentials",
		})
		return
	}

	// Check if user account is active
	if !user.IsActive {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Code:    "ACCOUNT_INACTIVE",
			Message: "Account is disabled",
		})
		return
	}

	// Generate JWT token for the authenticated user
	token, expiresIn, err := GenerateToken(user.ID, user.Username)
	if err != nil {
		log.Printf("Error generating token: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to generate authentication token",
		})
		return
	}

	// Return successful login response
	c.JSON(http.StatusOK, LoginResponse{
		Token:     token,
		User:      user,
		ExpiresIn: expiresIn,
	})
}
