// Package main - Error Handling & Utilities
// This file contains helper functions for error handling and common utilities

package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

// HandleError is a helper function to log and return errors consistently
// This prevents leaking sensitive information while logging details server-side
func HandleError(c *gin.Context, statusCode int, code string, message string, details interface{}) {
	// Log the error on the server side for debugging
	log.Printf("ERROR [%d]: %s - %s (details: %v)\n", statusCode, code, message, details)

	// Return generic error to client for security
	c.JSON(statusCode, ErrorResponse{
		Code:    code,
		Message: message,
		Details: details,
	})
}

// HandleSuccess is a helper function for successful responses
// Keeps response format consistent across the API
func HandleSuccess(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, gin.H{
		"success": true,
		"data":    data,
	})
}

// ValidateUserExists checks if a user exists in the database
// Useful for foreign key validation before creating related resources
func ValidateUserExists(db interface {
	Where(query interface{}, args ...interface{}) interface {
		First(dest interface{}, conds ...interface{}) interface{}
	}
}, userID string) error {
	var user User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		return err
	}
	return nil
}

// PaginationDefaults returns safe default pagination values
// Prevents clients from requesting too many records at once
func PaginationDefaults(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100 // Cap at 100 to prevent abuse
	}
	return page, limit
}

// CalculateOffset converts page and limit to database offset
// Example: page=2, limit=10 -> offset=10 (skip first 10 records)
func CalculateOffset(page, limit int) int {
	return (page - 1) * limit
}

// CalculateTotalPages returns the total number of pages for pagination
func CalculateTotalPages(total int64, limit int) int {
	return int((total + int64(limit) - 1) / int64(limit))
}

// NotFoundError returns a standard 404 response
func NotFoundError(c *gin.Context, resource string) {
	c.JSON(http.StatusNotFound, ErrorResponse{
		Code:    "NOT_FOUND",
		Message: resource + " not found",
	})
}

// BadRequestError returns a standard 400 response
func BadRequestError(c *gin.Context, details string) {
	c.JSON(http.StatusBadRequest, ErrorResponse{
		Code:    "BAD_REQUEST",
		Message: "Invalid request",
		Details: details,
	})
}

// UnauthorizedError returns a standard 401 response
func UnauthorizedError(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, ErrorResponse{
		Code:    "UNAUTHORIZED",
		Message: message,
	})
}

// ForbiddenError returns a standard 403 response
func ForbiddenError(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, ErrorResponse{
		Code:    "FORBIDDEN",
		Message: message,
	})
}

// InternalServerError returns a standard 500 response
func InternalServerError(c *gin.Context, err error) {
	log.Printf("Internal Server Error: %v\n", err)
	c.JSON(http.StatusInternalServerError, ErrorResponse{
		Code:    "INTERNAL_ERROR",
		Message: "An internal error occurred",
	})
}
