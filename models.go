// Package main - Database models
// This file defines the data structures (models) for our application
// Models are mapped to database tables by GORM

package main

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User represents a user in the system
// GORM tags define how the struct maps to database columns
// json tags define how the struct is serialized/deserialized to JSON
type User struct {
	// ID - Unique identifier for the user
	// primaryKey tells GORM this is the primary key
	// type:uuid means the database column type is TEXT to store UUID
	ID string `gorm:"primaryKey;type:uuid" json:"id"`

	// Username - Unique username for login
	// uniqueIndex creates a unique constraint on this column
	// The combination with a partial index would require unique constraint
	Username string `gorm:"uniqueIndex;not null;size:100" json:"username"`

	// Email - User's email address
	// uniqueIndex creates a unique constraint
	// Email is used for notifications and password resets
	Email string `gorm:"uniqueIndex;not null;size:255" json:"email"`

	// Password - Hashed password (never store plaintext!)
	// This field is NOT included in JSON output due to "-" tag for security
	// The password is hashed using bcrypt before storing
	Password string `gorm:"not null" json:"-"`

	// FullName - User's full name
	FullName string `gorm:"size:255" json:"full_name"`

	// IsActive - Whether the user account is active
	// Allows soft deletion and account deactivation
	IsActive bool `gorm:"default:true" json:"is_active"`

	// CreatedAt - Timestamp when the user was created
	// GORM automatically sets this field
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// UpdatedAt - Timestamp when the user was last updated
	// GORM automatically updates this field
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Posts - One-to-Many relationship with Post model
	// This field allows us to access all posts by a user
	// foreignKey specifies which field in Post references this User
	Posts []Post `gorm:"foreignKey:UserID" json:"posts,omitempty"`
}

// BeforeCreate is a GORM hook that runs before creating a new user
// We use this to generate a UUID for new users
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Generate a new UUID if ID is not already set
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

// Post represents a blog post or content item created by a user
// Posts have a many-to-one relationship with Users
type Post struct {
	// ID - Unique identifier for the post
	ID string `gorm:"primaryKey;type:uuid" json:"id"`

	// Title - The title of the post
	// This is required and has a maximum length
	Title string `gorm:"not null;size:255" json:"title"`

	// Content - The full content/body of the post
	// This can be longer than title
	Content string `gorm:"type:longtext" json:"content"`

	// UserID - Foreign key reference to the User who created this post
	// This creates the many-to-one relationship
	// index speeds up queries filtering by UserID
	UserID string `gorm:"index;not null;type:uuid" json:"user_id"`

	// User - The User object that created this post
	// GORM loads this automatically when you query a Post
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// Published - Whether the post is published (visible to others)
	// Allows for draft/publish workflow
	Published bool `gorm:"default:false" json:"published"`

	// ViewCount - Number of times the post has been viewed
	// Useful for analytics and popularity tracking
	ViewCount int `gorm:"default:0" json:"view_count"`

	// CreatedAt - When the post was created
	// GORM automatically sets this
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// UpdatedAt - When the post was last modified
	// GORM automatically updates this
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// BeforeCreate hook for Post model
func (p *Post) BeforeCreate(tx *gorm.DB) error {
	// Generate UUID for new posts
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}

// CreateUserRequest is the struct for receiving user creation data from API clients
// Only includes fields that should be provided by the client
// Password validation and hashing happens in the controller
type CreateUserRequest struct {
	// Username - Unique username (required)
	Username string `json:"username" binding:"required,min=3,max=100"`

	// Email - Valid email address (required)
	Email string `json:"email" binding:"required,email"`

	// Password - Plain text password (required)
	// Minimum length enforced for security
	Password string `json:"password" binding:"required,min=8"`

	// FullName - User's display name (optional)
	FullName string `json:"full_name"`
}

// UpdateUserRequest is the struct for updating user data
// All fields are optional except ID (which is in the URL)
type UpdateUserRequest struct {
	// Email - New email (optional)
	Email *string `json:"email" binding:"omitempty,email"`

	// FullName - New full name (optional)
	FullName *string `json:"full_name"`

	// IsActive - Whether the user should be active (optional)
	IsActive *bool `json:"is_active"`
}

// LoginRequest is used when a user wants to authenticate
type LoginRequest struct {
	// Username or Email - Either can be used for login
	Username string `json:"username" binding:"required"`

	// Password - The plaintext password to verify
	Password string `json:"password" binding:"required"`
}

// LoginResponse contains the JWT token issued after successful authentication
type LoginResponse struct {
	// Token - JWT token to include in Authorization header for future requests
	Token string `json:"token"`

	// User - The authenticated user's information
	User User `json:"user"`

	// ExpiresIn - Token expiration time in seconds
	ExpiresIn int64 `json:"expires_in"`
}

// CreatePostRequest is the struct for creating a new post
type CreatePostRequest struct {
	// Title - Post title (required)
	Title string `json:"title" binding:"required,min=3,max=255"`

	// Content - Post body content (required)
	Content string `json:"content" binding:"required,min=10"`

	// UserID - Who is creating this post (required)
	UserID string `json:"user_id" binding:"required"`

	// Published - Whether the post should be published immediately
	Published *bool `json:"published"`
}

// UpdatePostRequest is for updating existing posts
type UpdatePostRequest struct {
	// Title - New title (optional)
	Title *string `json:"title" binding:"omitempty,min=3,max=255"`

	// Content - New content (optional)
	Content *string `json:"content" binding:"omitempty,min=10"`

	// Published - Update publication status (optional)
	Published *bool `json:"published"`
}

// PaginationQuery is used for list endpoints to support pagination
type PaginationQuery struct {
	// Page - The page number (1-indexed)
	// Default is 1
	Page int `form:"page" binding:"omitempty,min=1"`

	// Limit - How many items per page
	// Default is 10, maximum is 100
	Limit int `form:"limit" binding:"omitempty,min=1,max=100"`
}

// PaginatedResponse wraps a list of items with pagination metadata
type PaginatedResponse struct {
	// Data - The actual items in this page
	Data interface{} `json:"data"`

	// Total - Total number of items across all pages
	Total int64 `json:"total"`

	// Page - Current page number
	Page int `json:"page"`

	// Limit - Items per page
	Limit int `json:"limit"`

	// TotalPages - Total number of pages available
	TotalPages int `json:"total_pages"`
}

// ErrorResponse is the standard error format for the API
type ErrorResponse struct {
	// Code - Machine-readable error code
	Code string `json:"code"`

	// Message - Human-readable error message
	Message string `json:"message"`

	// Details - Additional error details (optional)
	Details interface{} `json:"details,omitempty"`
}
