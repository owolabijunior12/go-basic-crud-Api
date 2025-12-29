# CRUD API in Go - Learning Guide

A comprehensive, production-ready REST API built with Go, featuring user authentication, CRUD operations, and security best practices.

## 🎯 Key Learning Points

### Security Features Implemented

1. **Password Hashing with bcrypt**
   - Passwords are never stored in plaintext
   - Uses bcrypt with cost factor of 10 for secure hashing
   - See: `user_controller.go` - `CreateUser()` function

2. **JWT Authentication**
   - Token-based authentication for API requests
   - Tokens expire after 24 hours
   - Verified on protected routes
   - See: `security.go` - `GenerateToken()` and `VerifyToken()`

3. **Security Headers**
   - X-Content-Type-Options: Prevents MIME-type sniffing
   - X-Frame-Options: Prevents clickjacking
   - Strict-Transport-Security: Forces HTTPS
   - Content-Security-Policy: Restricts resource loading
   - See: `security.go` - `securityHeadersMiddleware()`

4. **CORS Configuration**
   - Cross-Origin Resource Sharing properly configured
   - Allows requests from approved origins
   - See: `security.go` - `corsMiddleware()`

5. **SQL Injection Prevention**
   - Uses parameterized queries with GORM
   - Never concatenates user input into SQL
   - See: any controller file - database queries use `?` placeholders

6. **Input Validation**
   - Struct tags validate request data
   - Type checking and format validation
   - See: `models.go` - `CreateUserRequest`, `CreatePostRequest`

## 📁 Project Structure

```
go-crud-api/
├── main.go                 # Application entry point, routing setup
├── models.go              # Data structures (User, Post, requests)
├── user_controller.go     # User CRUD operations
├── post_controller.go     # Post CRUD operations
├── security.go            # Auth, JWT, security headers
├── go.mod                 # Go module dependencies
└── .env                   # Configuration (create this file)
```

## 🚀 Getting Started

### Prerequisites
- Go 1.21 or higher installed
- Basic understanding of REST APIs
- Familiarity with JSON

### Installation

1. **Clone/Create the project**
   ```bash
   cd path/to/go basic crud Api
   ```

2. **Download dependencies**
   ```bash
   go mod download
   ```

3. **Create .env file** (optional but recommended)
   ```
   PORT=8080
   JWT_SECRET=your-very-secret-key-change-this-in-production
   ```

4. **Run the application**
   ```bash
   go run .
   ```
   or use `go build` to create an executable

5. **Test the API**
   ```bash
   # Create a user
   curl -X POST http://localhost:8080/api/users \
     -H "Content-Type: application/json" \
     -d '{"username":"john","email":"john@example.com","password":"password123"}'

   # Login
   curl -X POST http://localhost:8080/api/users/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"john","password":"password123"}'

   # Get all users
   curl http://localhost:8080/api/users
   ```

## 📚 API Endpoints

### User Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/users` | Create new user |
| GET | `/api/users` | List all users (paginated) |
| GET | `/api/users/:id` | Get user by ID |
| PUT | `/api/users/:id` | Update user |
| DELETE | `/api/users/:id` | Delete user |
| POST | `/api/users/auth/login` | Login & get JWT token |

### Post Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/posts` | Create new post |
| GET | `/api/posts` | List all published posts |
| GET | `/api/posts/:id` | Get post by ID |
| PUT | `/api/posts/:id` | Update post |
| DELETE | `/api/posts/:id` | Delete post |
| GET | `/api/posts/user/:userID` | Get posts by user |

## 🔐 Security Best Practices Explained

### 1. Password Security
```go
// ❌ NEVER do this:
user.Password = req.Password  // Storing plaintext!

// ✅ Always do this:
hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
user.Password = string(hashedPassword)  // Store hash only
```

### 2. Authentication
```go
// Send login request
POST /api/users/auth/login
{"username": "john", "password": "password123"}

// Response includes JWT token
{"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...", "user": {...}}

// Use token in future requests
GET /api/users
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 3. Input Validation
Requests are validated using struct tags before processing:
```go
type CreateUserRequest struct {
    Username string `binding:"required,min=3,max=100"`  // Min 3 chars
    Email    string `binding:"required,email"`          // Valid email
    Password string `binding:"required,min=8"`          // Min 8 chars
}
```

### 4. Error Handling
- Never expose internal error details to clients
- Log detailed errors server-side
- Return generic error messages for security
- See example: `user_controller.go` - `CreateUser()` - username exists check

## 💡 Key Concepts

### GORM (Object-Relational Mapping)
GORM handles database operations with type safety:
```go
// Create
db.Create(&user)

// Read
db.First(&user, "id = ?", userID)

// Update
db.Save(&user)

// Delete
db.Delete(&user)
```

### Middleware
Functions that process requests before reaching handlers:
- corsMiddleware: Handles cross-origin requests
- securityHeadersMiddleware: Adds security headers
- authMiddleware: Verifies JWT tokens (available for protected routes)

### Pagination
Efficiently handle large datasets:
```go
// Query with limit and offset
offset := (page - 1) * limit
db.Offset(offset).Limit(limit).Find(&users)
```

## 🔧 Production Improvements

To make this production-ready, add:

1. **Database** - Use PostgreSQL/MySQL instead of SQLite
   ```go
   // Replace SQLite with PostgreSQL
   import "gorm.io/driver/postgres"
   db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
   ```

2. **Environment Variables** - Load database credentials securely
   ```go
   dbURL := os.Getenv("DATABASE_URL")
   ```

3. **Logging** - Structured logging for debugging
   ```go
   import "log/slog"
   slog.Info("User created", "user_id", user.ID)
   ```

4. **Rate Limiting** - Prevent abuse
   ```go
   import "github.com/gin-contrib/ratelimit"
   ```

5. **HTTPS** - Always use TLS in production
   ```go
   router.RunTLS(":443", "cert.pem", "key.pem")
   ```

6. **Authorization** - Implement role-based access control (RBAC)
   - Admin users
   - User ownership checks
   - Permission levels

7. **Testing** - Write unit and integration tests
   ```bash
   go test ./...
   ```

8. **API Documentation** - Use Swagger/OpenAPI
   ```go
   import "github.com/swaggo/gin-swagger"
   ```

## 📖 File-by-File Breakdown

### main.go
- Server initialization
- Route setup
- Database connection
- Middleware application

### models.go
- User model with validation
- Post model with relationships
- Request/Response DTOs
- Pagination helpers

### user_controller.go
- User CRUD operations (Create, Read, Update, Delete)
- Authentication login
- Password hashing and verification
- Input validation

### post_controller.go
- Post CRUD operations
- View count tracking
- User filtering
- Draft/publish workflow

### security.go
- JWT token generation and verification
- CORS configuration
- Security headers
- Middleware functions

## 🐛 Testing

Create a `test.sh` file to test all endpoints:

```bash
#!/bin/bash

# Create user
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123","full_name":"Test User"}'

# Login
RESPONSE=$(curl -s -X POST http://localhost:8080/api/users/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}')

TOKEN=$(echo $RESPONSE | grep -o '"token":"[^"]*' | cut -d'"' -f4)

echo "Token: $TOKEN"

# Create post (requires token)
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"My First Post","content":"This is my first post content","user_id":"USER_ID_HERE","published":true}'
```

## 🎓 Learn More

- GORM Documentation: https://gorm.io
- Gin Web Framework: https://gin-gonic.com
- JWT-Go: https://github.com/golang-jwt/jwt
- bcrypt: https://pkg.go.dev/golang.org/x/crypto/bcrypt

## 📝 Notes

- The code is heavily commented for learning purposes
- Each function includes its purpose and security considerations
- Error messages are generic for security but log details server-side
- Database migrations happen automatically with GORM
- The API uses SQLite by default (fine for development, use PostgreSQL for production)

---

**Happy Learning! 🚀**
