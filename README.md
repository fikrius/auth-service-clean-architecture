# Authentication Service

A robust JWT-based authentication service built with Go, Gin, and GORM following Clean Architecture principles.

## 🚀 Features

- **JWT Authentication** - Secure token-based authentication
- **Refresh Token Rotation** - Enhanced security with automatic token refresh
- **Clean Architecture** - Well-structured codebase with clear separation of concerns
- **Database Agnostic** - Supports SQLite, MySQL, PostgreSQL through GORM
- **Password Hashing** - Secure bcrypt password hashing
- **Input Validation** - Comprehensive request validation
- **Middleware Support** - JWT middleware for protected routes

## 📋 Table of Contents

- [Features](#-features)
- [Project Structure](#-project-structure)
- [Installation](#-installation)
- [Usage](#-usage)
- [API Endpoints](#-api-endpoints)
- [Configuration](#-configuration)
- [Testing](#-testing)
- [Contributing](#-contributing)

## 🏗️ Project Structure

```
auth-service/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── config/
│   └── config.go                # Configuration management
├── internal/
│   ├── delivery/
│   │   └── http/
│   │       ├── handler.go       # HTTP handlers
│   │       └── middleware.go    # JWT middleware
│   ├── dto/
│   │   └── auth_dto.go         # Data Transfer Objects
│   ├── entity/
│   │   ├── user.go             # User entity
│   │   └── refresh_token.go    # Refresh token entity
│   ├── platform/
│   │   ├── db.go               # Database initialization
│   │   └── jwt.go              # JWT service
│   ├── repo/
│   │   ├── user_repo.go        # User repository interface
│   │   ├── refresh_repo.go     # Refresh token repository interface
│   │   └── gorm/
│   │       ├── user_repo_gorm.go    # User repository implementation
│   │       └── refresh_repo_gorm.go # Refresh token repository implementation
│   └── usecase/
│       └── auth_usecase.go     # Authentication business logic
├── go.mod
├── go.sum
└── README.md
```

## 🛠️ Installation

### Prerequisites

- Go 1.21+ installed
- Git

### Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/auth-service.git
   cd auth-service
   ```

2. **Install dependencies**
   ```bash
   go mod download
   go mod tidy
   ```

3. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

The server will start on `http://localhost:8080`

## 🎯 Usage

### Demo User

The application creates a demo user on first run:
- **Email**: `alice@example.com`
- **Password**: `secret123`

### Build and Run

```bash
# Development
go run cmd/server/main.go

# Production build
go build -o auth-service cmd/server/main.go
./auth-service
```

## 📡 API Endpoints

### Authentication

#### POST `/login`
Authenticate user and receive tokens.

**Request:**
```json
{
  "email": "alice@example.com",
  "password": "secret123"
}
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "dGhpc19pc19hX3JhbmRvbV90b2tlbg",
  "expires_in": 3600
}
```

#### POST `/refresh`
Refresh access token using refresh token.

**Request:**
```json
{
  "refresh_token": "dGhpc19pc19hX3JhbmRvbV90b2tlbg"
}
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "bmV3X3JhbmRvbV90b2tlbl9oZXJl",
  "expires_in": 3600
}
```

### Protected Routes

#### GET `/api/me`
Get current user information (requires JWT token).

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:**
```json
{
  "claims": {
    "sub": 1,
    "email": "alice@example.com",
    "role": "user",
    "exp": 1637123456
  }
}
```

## 🧪 Testing with cURL

### 1. Login
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "alice@example.com",
    "password": "secret123"
  }'
```

### 2. Access Protected Endpoint
```bash
curl -X GET http://localhost:8080/api/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### 3. Refresh Token
```bash
curl -X POST http://localhost:8080/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'
```

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `JWT_SECRET` | Secret key for JWT signing | `super-secret-change-me` |
| `ACCESS_TTL` | Access token lifetime | `15m` |
| `REFRESH_TTL` | Refresh token lifetime | `168h` (7 days) |
| `DB_DSN` | Database connection string | `auth_clean.db` |
| `PORT` | Server port | `8080` |

### Database Support

The service supports multiple databases through GORM:

- **SQLite** (default) - For development
- **MySQL** - For production
- **PostgreSQL** - For production

Change the database driver in `internal/platform/db.go`:

```go
// For MySQL
import "gorm.io/driver/mysql"
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

// For PostgreSQL  
import "gorm.io/driver/postgres"
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
```

## 🔐 Security Features

- **bcrypt Password Hashing** - Secure password storage
- **JWT Token Security** - Stateless authentication
- **Refresh Token Rotation** - Enhanced security through token rotation
- **SHA-256 Token Hashing** - Secure token storage in database
- **Input Validation** - Comprehensive request validation
- **SQL Injection Protection** - Parameterized queries through GORM

## 🧪 Testing

### Unit Tests
```bash
go test ./internal/...
```

### Integration Tests
```bash
go test ./... -tags=integration
```

### Load Testing
```bash
# Using hey (install: go install github.com/rakyll/hey@latest)
hey -n 1000 -c 10 -m POST -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret123"}' \
  http://localhost:8080/login
```

## 🏛️ Architecture

This project follows **Clean Architecture** principles:

- **Entity Layer** - Core business entities (User, RefreshToken)
- **Repository Layer** - Data access interfaces and implementations
- **Usecase Layer** - Business logic and application rules
- **Delivery Layer** - HTTP handlers and middleware
- **Platform Layer** - External concerns (Database, JWT)

### Dependencies Flow
```
Delivery -> Usecase -> Repository -> Entity
    ↓         ↓          ↓
Platform  Platform   Platform
```

## 📦 Dependencies

- **[Gin](https://github.com/gin-gonic/gin)** - HTTP web framework
- **[GORM](https://gorm.io/)** - ORM library
- **[JWT](https://github.com/golang-jwt/jwt)** - JWT implementation
- **[bcrypt](https://golang.org/x/crypto/bcrypt)** - Password hashing

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Code Style

- Follow Go conventions and best practices
- Add tests for new features
- Update documentation as needed
- Use meaningful commit messages

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Clean Architecture by Robert C. Martin
- Go community for excellent libraries
- GORM team for the fantastic ORM

---

**Built with ❤️ using Go**