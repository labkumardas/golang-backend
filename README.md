# Go REST API Backend

A professional, scalable REST API backend built with Go, featuring clean architecture, JWT authentication, and MongoDB integration.

## 🏗️ Architecture

This project follows **Clean Architecture** with a **Layered Architecture** pattern:

```
HTTP Request → Router → Controller → Service → Repository → Database
```

**Design Patterns Used:**
- Repository Pattern
- Dependency Injection
- Factory Pattern
- Middleware Pattern
- DTO (Data Transfer Objects)

## ✨ Features

- ✅ **User Management** - Create and list users
- ✅ **Authentication** - JWT-based authentication with email/password login
- ✅ **Password Security** - Bcrypt password hashing
- ✅ **CORS Support** - Cross-origin resource sharing enabled
- ✅ **Error Handling** - Centralized error handling with consistent response format
- ✅ **Request Logging** - Request/response logging middleware
- ✅ **Hot Reload** - Air for automatic rebuild on file changes
- ✅ **Protected Routes** - JWT middleware for protected endpoints

## 🛠️ Tech Stack

- **Language:** Go 1.23.3
- **Framework:** Gin (HTTP framework)
- **Database:** MongoDB
- **Authentication:** JWT (golang-jwt/jwt)
- **Password Hashing:** Bcrypt
- **Environment:** dotenv for configuration
- **Hot Reload:** Air

## 📋 Prerequisites

- Go 1.23.3 or higher
- MongoDB running locally or remote
- Air (for development)

## 🚀 Installation

### 1. Clone the repository
```bash
git clone <repository-url>
cd golang-backend
```

### 2. Install dependencies
```bash
go mod download
go mod tidy
```

### 3. Install Air (for hot reload)
```bash
go install github.com/cosmtrek/air@latest
```

### 4. Configure environment variables
Edit `.env` file:
```env
PORT=8080
MONGO_URI=mongodb://localhost:27017
DB_NAME=goRestAPi
JWT_SECRET=your_jwt_secret_key_here
CORS_ORIGINS=*
```

### 5. Start MongoDB
```bash
# Using local MongoDB
mongod

# Or using Docker
docker run -d -p 27017:27017 mongo
```

## 🏃 Running the Project

### Development (with auto-reload)
```bash
air
```

### Production
```bash
go build -o app cmd/server/main.go
./app
```

## 📚 API Endpoints

### User Management

#### Create User
```
POST /api/users
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}

Response: 201 Created
{
  "code": 201,
  "message": "User created successfully",
  "isSuccess": true,
  "data": {
    "id": "...",
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

#### List Users
```
GET /api/users

Response: 200 OK
{
  "code": 200,
  "message": "Users retrieved successfully",
  "isSuccess": true,
  "data": [
    {
      "id": "...",
      "name": "John Doe",
      "email": "john@example.com"
    }
  ]
}
```

### Authentication

#### Login
```
POST /api/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}

Response: 200 OK
{
  "code": 200,
  "message": "Login successful",
  "isSuccess": true,
  "data": {
    "id": "...",
    "name": "John Doe",
    "email": "john@example.com",
    "token": "eyJhbGc..."
  }
}
```

#### Get Profile (Protected)
```
GET /api/profile
Authorization: Bearer <token>

Response: 200 OK
{
  "code": 200,
  "message": "Profile retrieved",
  "isSuccess": true,
  "data": {
    "userID": "...",
    "email": "john@example.com"
  }
}
```

## 📁 Project Structure

```
golang-backend/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── config/
│   ├── config.go                # Configuration management
│   └── mongo.go                 # MongoDB connection
├── middleware/
│   ├── auth.go                  # JWT authentication middleware
│   ├── cors.go                  # CORS middleware (deprecated)
│   ├── error.go                 # Error handling middleware
│   └── logger.go                # Request logging middleware
├── modules/
│   ├── user/
│   │   ├── controller.go        # HTTP handlers
│   │   ├── service.go           # Business logic interface
│   │   ├── service_impl.go      # Business logic implementation
│   │   ├── repository.go        # Data access interface
│   │   ├── repository_impl.go   # MongoDB operations
│   │   ├── model.go             # Database model
│   │   ├── dto.go               # Request/Response DTOs
│   │   └── route.go             # Route registration
│   └── auth/
│       ├── controller.go
│       ├── service.go
│       ├── service_impl.go
│       ├── repository.go
│       ├── repository_impl.go
│       ├── model.go
│       ├── dto.go
│       ├── errors.go
│       └── route.go
├── pkg/
│   ├── response/
│   │   └── response.go          # Response formatting
│   ├── auth/
│   │   └── jwt.go               # JWT token handling
│   ├── cors/
│   │   └── cors.go              # CORS configuration
│   ├── utils/
│   │   ├── constants.go         # Message constants
│   │   └── password.go          # Password hashing
│   └── logger/
│       └── logger.go            # Application logger
├── routes/
│   └── routes.go                # Main route setup
├── .env                         # Environment variables
├── .air.toml                    # Air configuration
├── go.mod                       # Go modules
└── README.md                    # This file
```

## 🔐 Security Features

- **Password Hashing:** All passwords are hashed using bcrypt
- **JWT Authentication:** Secure token-based authentication
- **Email Validation:** Prevents duplicate email registration
- **CORS:** Configurable cross-origin access
- **Error Handling:** Proper HTTP status codes and error messages

## 🎯 Response Format

All API responses follow a consistent format:

```json
{
  "code": 200,
  "message": "Success message",
  "isSuccess": true,
  "data": {}
}
```

**Status Codes:**
- `200` - Success
- `201` - Created
- `400` - Bad Request (validation error, duplicate email, etc.)
- `401` - Unauthorized (invalid/missing token)
- `404` - Not Found
- `500` - Internal Server Error

## 🧪 Testing with Postman

1. **Create User**
   - POST `/api/users`
   - Body: `{ "name": "John", "email": "john@example.com", "password": "pass123" }`

2. **Get Token**
   - POST `/api/login`
   - Body: `{ "email": "john@example.com", "password": "pass123" }`
   - Copy the `token` from response

3. **Access Protected Route**
   - GET `/api/profile`
   - Headers: `Authorization: Bearer <token>`

## 📝 Environment Variables

```env
PORT              # Server port (default: 8080)
MONGO_URI         # MongoDB connection string
DB_NAME           # Database name
JWT_SECRET        # Secret key for JWT signing
CORS_ORIGINS      # Allowed CORS origins (use * for all)
```

## 🚀 Development Workflow

1. **Edit code** - Make changes to `.go` files
2. **Auto-rebuild** - Air automatically detects changes and rebuilds
3. **Test API** - Use Postman or curl to test endpoints
4. **Check logs** - View request logs and errors in terminal

## 📦 Dependencies

Major dependencies:
- `github.com/gin-gonic/gin` - HTTP framework
- `go.mongodb.org/mongo-driver` - MongoDB driver
- `github.com/golang-jwt/jwt/v5` - JWT authentication
- `golang.org/x/crypto/bcrypt` - Password hashing
- `github.com/joho/godotenv` - Environment variables

## 🤝 Contributing

This is a learning/development project. Feel free to extend with:
- More modules (orders, products, etc.)
- Database migrations
- Unit tests
- API documentation (Swagger)
- Caching layer (Redis)

## 📄 License

MIT License

---

**Happy Coding! 🎉**
