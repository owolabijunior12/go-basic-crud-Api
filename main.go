// Package main - Entry point for the CRUD API application
// This file initializes the server, sets up routes, and starts the HTTP listener
package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// Load environment variables from .env file
	// This allows us to configure the app without hardcoding sensitive values
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Get configuration from environment or use defaults
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize the database
	// This creates a SQLite database and runs migrations
	db := initDatabase()

	// Initialize the Gin router
	// Gin is a lightweight HTTP web framework for Go
	router := gin.Default()

	// Apply global middleware for security and logging
	// CORS middleware handles cross-origin requests
	// SecurityHeaders middleware adds important security headers
	router.Use(corsMiddleware())
	router.Use(securityHeadersMiddleware())

	// Initialize controllers with the database
	userController := NewUserController(db)
	postController := NewPostController(db)

	// Define API routes
	// Group routes by resource type for better organization
	setupUserRoutes(router, userController)
	setupPostRoutes(router, postController)

	// Health check endpoint - useful for load balancers and monitoring
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// Start the server
	log.Printf("Starting server on port %s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}

// initDatabase initializes the SQLite database and runs migrations
// Returns a *gorm.DB instance ready for use
func initDatabase() *gorm.DB {
	// Open SQLite database
	// SQLite is a lightweight, file-based SQL database perfect for development
	db, err := gorm.Open(sqlite.Open("api.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v\n", err)
	}

	// Auto migrate models to create/update database tables
	// This automatically creates tables if they don't exist
	if err := db.AutoMigrate(&User{}, &Post{}); err != nil {
		log.Fatalf("Failed to run migrations: %v\n", err)
	}

	log.Println("Database initialized successfully")
	return db
}

// setupUserRoutes defines all user-related API endpoints
// All routes follow RESTful conventions for consistency
func setupUserRoutes(router *gin.Engine, controller *UserController) {
	// Create a route group for /api/users endpoints
	users := router.Group("/api/users")
	{
		// POST /api/users - Create a new user
		users.POST("", controller.CreateUser)

		// GET /api/users - List all users (with pagination)
		users.GET("", controller.GetAllUsers)

		// GET /api/users/:id - Get a specific user by ID
		users.GET("/:id", controller.GetUserByID)

		// PUT /api/users/:id - Update a user
		users.PUT("/:id", controller.UpdateUser)

		// DELETE /api/users/:id - Delete a user
		users.DELETE("/:id", controller.DeleteUser)

		// POST /api/users/auth/login - User login (returns JWT token)
		users.POST("/auth/login", controller.Login)
	}
}

// setupPostRoutes defines all post-related API endpoints
// Posts are examples of resources that belong to users
func setupPostRoutes(router *gin.Engine, controller *PostController) {
	// Create a route group for /api/posts endpoints
	posts := router.Group("/api/posts")
	{
		// POST /api/posts - Create a new post
		posts.POST("", controller.CreatePost)

		// GET /api/posts - List all posts with pagination
		posts.GET("", controller.GetAllPosts)

		// GET /api/posts/:id - Get a specific post by ID
		posts.GET("/:id", controller.GetPostByID)

		// PUT /api/posts/:id - Update a post
		posts.PUT("/:id", controller.UpdatePost)

		// DELETE /api/posts/:id - Delete a post
		posts.DELETE("/:id", controller.DeletePost)

		// GET /api/posts/user/:userID - Get all posts by a specific user
		posts.GET("/user/:userID", controller.GetPostsByUserID)
	}
}
