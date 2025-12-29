// Package main - Security and Middleware
// This file contains middleware for CORS, security headers, and JWT authentication

package main

import (
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTSecret is the secret key used to sign and verify JWT tokens
// In production, this should be a long, random string loaded from environment variables
var JWTSecret = []byte(getEnvOrDefault("JWT_SECRET", "your-secret-key-change-in-production"))

// JWTExpirationTime is how long a JWT token remains valid (in hours)
const JWTExpirationTime = 24

// corsMiddleware adds CORS headers to allow requests from different origins
// CORS (Cross-Origin Resource Sharing) is important for APIs consumed by web browsers
// Security: In production, specify exact allowed origins instead of "*"
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Allow requests from any origin (less secure, restrict in production)
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

		// Specify which HTTP methods are allowed
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")

		// Specify which headers clients can send
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		// Allow credentials (cookies, auth headers) to be sent
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight requests (OPTIONS)
		// Browsers send these before actual requests for safety
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// securityHeadersMiddleware adds important security headers to every response
// These headers help protect against common web vulnerabilities
func securityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// X-Content-Type-Options: nosniff
		// Prevents browsers from MIME-sniffing (interpreting files as different types)
		// Example: prevents a .txt file from being executed as JavaScript
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")

		// X-Frame-Options: DENY
		// Prevents this site from being embedded in frames on other sites
		// Protects against clickjacking attacks
		c.Writer.Header().Set("X-Frame-Options", "DENY")

		// X-XSS-Protection: 1; mode=block
		// Enables browser's built-in XSS (Cross-Site Scripting) protection
		c.Writer.Header().Set("X-XSS-Protection", "1; mode=block")

		// Strict-Transport-Security (HSTS)
		// Forces browsers to always use HTTPS for this domain
		// max-age: 31536000 seconds = 1 year
		// includeSubDomains: applies to all subdomains
		c.Writer.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		// Content-Security-Policy
		// Restricts which resources can be loaded and executed
		// This is a basic policy; customize for your needs
		c.Writer.Header().Set("Content-Security-Policy", "default-src 'self'")

		// Referrer-Policy
		// Controls how much referrer information is shared when navigating away
		c.Writer.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions-Policy (formerly Feature-Policy)
		// Controls which browser features can be used
		c.Writer.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		c.Next()
	}
}

// GenerateToken creates a JWT token for the authenticated user
// The token contains the user's ID and username as claims
// Returns: token string, expiration time in seconds, and any error
func GenerateToken(userID string, username string) (string, int64, error) {
	// Calculate expiration time
	expirationTime := time.Now().Add(time.Hour * time.Duration(JWTExpirationTime))

	// Create claims (the data inside the token)
	claims := jwt.MapClaims{
		// "sub" (subject) - the user ID
		"sub": userID,

		// "username" - the user's username
		"username": username,

		// "iat" (issued at) - when the token was created
		"iat": time.Now().Unix(),

		// "exp" (expiration) - when the token expires
		"exp": expirationTime.Unix(),
	}

	// Create a new token with the HS256 signing method
	// HS256 uses a secret key that both the server knows
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Sign the token with our secret key
	// This produces a cryptographically signed JWT that cannot be forged
	tokenString, err := token.SignedString(JWTSecret)
	if err != nil {
		return "", 0, fmt.Errorf("failed to sign token: %w", err)
	}

	// Return token and how long until it expires (in seconds)
	return tokenString, expirationTime.Unix() - time.Now().Unix(), nil
}

// VerifyToken checks if a JWT token is valid
// Returns the token claims if valid, or an error if invalid/expired
func VerifyToken(tokenString string) (jwt.MapClaims, error) {
	// Parse the token with our secret key
	token, err := jwt.ParseWithClaims(
		tokenString,
		jwt.MapClaims{},
		func(token *jwt.Token) (interface{}, error) {
			// Verify the signing method is what we expect
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return JWTSecret, nil
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	// Extract and return the claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}

// authMiddleware verifies JWT tokens in request headers
// This middleware should be applied to protected routes
// The token should be in the Authorization header as: "Bearer <token>"
func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")

		// Check if header exists
		if authHeader == "" {
			c.JSON(401, ErrorResponse{
				Code:    "MISSING_TOKEN",
				Message: "Authorization header is missing",
			})
			c.Abort()
			return
		}

		// Extract the token from "Bearer <token>"
		// The Authorization header should be in format: "Bearer eyJhbGc..."
		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			c.JSON(401, ErrorResponse{
				Code:    "INVALID_TOKEN_FORMAT",
				Message: "Invalid token format. Use: Bearer <token>",
			})
			c.Abort()
			return
		}

		tokenString := authHeader[7:]

		// Verify the token
		claims, err := VerifyToken(tokenString)
		if err != nil {
			c.JSON(401, ErrorResponse{
				Code:    "INVALID_TOKEN",
				Message: "Invalid or expired token",
				Details: err.Error(),
			})
			c.Abort()
			return
		}

		// Store the claims in the context for use in handlers
		c.Set("user_id", claims["sub"])
		c.Set("username", claims["username"])

		c.Next()
	}
}

// getEnvOrDefault gets an environment variable or returns a default value
// This is a helper function for loading configuration
func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
