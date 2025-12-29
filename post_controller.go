// Package main - Post Controller
// Handles all HTTP request/response logic for post endpoints
// Similar to UserController but manages Post resources

package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PostController manages post-related HTTP operations
type PostController struct {
	// db is the database connection used for all database operations
	db *gorm.DB
}

// NewPostController creates and returns a new PostController instance
func NewPostController(db *gorm.DB) *PostController {
	return &PostController{db: db}
}

// CreatePost handles POST /api/posts
// Creates a new post with the provided information
func (pc *PostController) CreatePost(c *gin.Context) {
	var req CreatePostRequest

	// Validate request data
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Verify the user exists before creating a post
	// Foreign key constraints would handle this at the DB level,
	// but checking first gives us better error messages
	var user User
	if err := pc.db.First(&user, "id = ?", req.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "USER_NOT_FOUND",
				Message: "Specified user does not exist",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to validate user",
		})
		return
	}

	// Create the post object
	post := Post{
		Title:   req.Title,
		Content: req.Content,
		UserID:  req.UserID,
	}

	// Set published status if provided, otherwise defaults to false (draft)
	if req.Published != nil {
		post.Published = *req.Published
	}

	// Save to database
	if err := pc.db.Create(&post).Error; err != nil {
		log.Printf("Error creating post: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to create post",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Post created successfully",
		"post":    post,
	})
}

// GetAllPosts handles GET /api/posts
// Returns a paginated list of all posts (only published posts)
// Security: Consider adding filters for active users, privacy settings, etc.
func (pc *PostController) GetAllPosts(c *gin.Context) {
	var pagination PaginationQuery

	// Parse pagination parameters
	if err := c.ShouldBindQuery(&pagination); err != nil {
		pagination.Page = 1
		pagination.Limit = 10
	}

	if pagination.Page < 1 {
		pagination.Page = 1
	}
	if pagination.Limit < 1 {
		pagination.Limit = 10
	}

	var posts []Post
	var total int64

	// Count total published posts
	if err := pc.db.Model(&Post{}).Where("published = ?", true).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch posts",
		})
		return
	}

	// Query only published posts with pagination
	offset := (pagination.Page - 1) * pagination.Limit
	if err := pc.db.Where("published = ?", true).
		Offset(offset).
		Limit(pagination.Limit).
		Order("created_at DESC").
		Preload("User"). // Load the User object for each post
		Find(&posts).Error; err != nil {
		log.Printf("Error fetching posts: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch posts",
		})
		return
	}

	totalPages := (int(total) + pagination.Limit - 1) / pagination.Limit

	c.JSON(http.StatusOK, PaginatedResponse{
		Data:       posts,
		Total:      total,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalPages: totalPages,
	})
}

// GetPostByID handles GET /api/posts/:id
// Returns a single post by its ID
func (pc *PostController) GetPostByID(c *gin.Context) {
	id := c.Param("id")

	var post Post

	// Query for the post and preload the related user
	if err := pc.db.Preload("User").First(&post, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "Post not found",
			})
			return
		}
		log.Printf("Error fetching post: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch post",
		})
		return
	}

	// Increment view count when a post is viewed
	// This would typically be done async in production
	if err := pc.db.Model(&post).Update("view_count", gorm.Expr("view_count + ?", 1)).Error; err != nil {
		log.Printf("Error updating view count: %v\n", err)
		// Don't fail the request if view count update fails
	}

	c.JSON(http.StatusOK, gin.H{"post": post})
}

// UpdatePost handles PUT /api/posts/:id
// Updates specific fields of a post
// Security: Should verify the requester is the post owner or an admin
func (pc *PostController) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	var req UpdatePostRequest

	// Validate request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Code:    "VALIDATION_ERROR",
			Message: "Invalid request data",
			Details: err.Error(),
		})
		return
	}

	// Fetch the existing post
	var post Post
	if err := pc.db.First(&post, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "Post not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch post",
		})
		return
	}

	// Update only the provided fields
	if req.Title != nil {
		post.Title = *req.Title
	}
	if req.Content != nil {
		post.Content = *req.Content
	}
	if req.Published != nil {
		post.Published = *req.Published
	}

	// Save changes
	if err := pc.db.Save(&post).Error; err != nil {
		log.Printf("Error updating post: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to update post",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post updated successfully",
		"post":    post,
	})
}

// DeletePost handles DELETE /api/posts/:id
// Removes a post from the database
// Security: Should verify the requester is the post owner or an admin
func (pc *PostController) DeletePost(c *gin.Context) {
	id := c.Param("id")

	// Check if post exists
	var post Post
	if err := pc.db.First(&post, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "Post not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to delete post",
		})
		return
	}

	// Delete the post
	if err := pc.db.Delete(&post).Error; err != nil {
		log.Printf("Error deleting post: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to delete post",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Post deleted successfully",
	})
}

// GetPostsByUserID handles GET /api/posts/user/:userID
// Returns all published posts created by a specific user
func (pc *PostController) GetPostsByUserID(c *gin.Context) {
	userID := c.Param("userID")
	var pagination PaginationQuery

	// Parse pagination parameters
	if err := c.ShouldBindQuery(&pagination); err != nil {
		pagination.Page = 1
		pagination.Limit = 10
	}

	if pagination.Page < 1 {
		pagination.Page = 1
	}
	if pagination.Limit < 1 {
		pagination.Limit = 10
	}

	// Verify the user exists
	var user User
	if err := pc.db.First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to validate user",
		})
		return
	}

	var posts []Post
	var total int64

	// Count total published posts by this user
	if err := pc.db.Model(&Post{}).
		Where("user_id = ? AND published = ?", userID, true).
		Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch posts",
		})
		return
	}

	// Query posts with pagination
	offset := (pagination.Page - 1) * pagination.Limit
	if err := pc.db.Where("user_id = ? AND published = ?", userID, true).
		Offset(offset).
		Limit(pagination.Limit).
		Order("created_at DESC").
		Preload("User").
		Find(&posts).Error; err != nil {
		log.Printf("Error fetching user posts: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Code:    "INTERNAL_ERROR",
			Message: "Failed to fetch posts",
		})
		return
	}

	totalPages := (int(total) + pagination.Limit - 1) / pagination.Limit

	c.JSON(http.StatusOK, PaginatedResponse{
		Data:       posts,
		Total:      total,
		Page:       pagination.Page,
		Limit:      pagination.Limit,
		TotalPages: totalPages,
	})
}
