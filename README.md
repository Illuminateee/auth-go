# Auth Go Service

A robust authentication and user management service built with Go, following clean architecture principles.

## 🚀 Features

- **User Authentication**: Sign up, login, logout functionality
- **JWT Tokens**: Access tokens and refresh tokens
- **Rate Limiting**: Configurable request rate limiting
- **Clean Architecture**: Separation of concerns with clean architecture
- **PostgreSQL**: Reliable data storage
- **Redis**: Fast token storage and caching
- **Docker Support**: Easy deployment with Docker Compose
- **Security**: Password hashing with bcrypt, JWT token validation
- **Middleware**: Authentication and rate limiting middleware

## 🏗️ Architecture

This project follows clean architecture principles:

```
├── cmd/server/              # Application entry point
├── internal/
│   ├── config/             # Configuration management
│   ├── domain/
│   │   ├── entity/         # Business entities
│   │   └── repository/     # Repository interfaces
│   ├── usecase/            # Business logic
│   ├── infrastructure/     # External implementations
│   │   ├── database/       # PostgreSQL implementations
│   │   ├── redis/          # Redis implementations
│   │   └── jwt/            # JWT service
│   └── delivery/
│       └── http/           # HTTP handlers and routes
│           ├── handler/    # Request handlers
│           └── middleware/ # HTTP middleware
├── migrations/             # Database migrations
└── docker-compose.yml      # Docker services
```

## 🛠️ Tech Stack

- **Go 1.25.1**: Programming language
- **Gin**: HTTP web framework
- **GORM**: Object-Relational Mapping (ORM) library
- **PostgreSQL**: Primary database
- **Redis**: Token storage and caching
- **JWT**: Authentication tokens
- **Docker**: Containerization
- **bcrypt**: Password hashing

## 📋 Prerequisites

- Go 1.25.1 or higher
- Docker and Docker Compose
- Make (optional)

## 🚀 Quick Start

1. **Clone the repository**
   ```bash
   git clone https://github.com/Illuminateee/auth-go.git
   cd auth-go
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env file with your configurations
   ```

3. **Start the services with Docker**
   ```bash
   docker-compose up -d
   ```

4. **Install Go dependencies**
   ```bash
   go mod download
   ```

5. **Run the application**
   ```bash
   go run cmd/server/main.go
   ```

The API will be available at `http://localhost:8000`

## 🔧 Configuration

Environment variables can be configured in `.env` file:

```env
# Application Configuration
APP_ENV=development
APP_PORT=8000

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=auth_user
DB_PASSWORD=auth_password
DB_NAME=auth_db
DB_SSL_MODE=disable

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=

# JWT Configuration
JWT_SECRET_KEY=your-super-secret-jwt-key-change-this-in-production
JWT_ACCESS_TOKEN_DURATION=15m
JWT_REFRESH_TOKEN_DURATION=24h

# Rate Limiting
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1h
```

## 📚 API Documentation

### Base URL
```
http://localhost:8000/api/v1
```

### Authentication Endpoints

#### 1. User Signup
```http
POST /auth/signup
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  },
  "message": "User created successfully"
}
```

#### 2. User Login
```http
POST /auth/login
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 900
  },
  "message": "Login successful"
}
```

#### 3. Refresh Token
```http
POST /auth/refresh
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### 4. User Logout
```http
POST /auth/logout
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Protected Endpoints

These endpoints require an `Authorization: Bearer <access_token>` header.

#### 5. Get User Profile
```http
GET /user/profile
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "is_active": true,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  },
  "message": "Profile retrieved successfully"
}
```

### Health Check
```http
GET /health
```

## 🐳 Docker Support

The project includes a complete Docker setup:

### Services included:
- **PostgreSQL**: Database server
- **Redis**: Token storage
- **Adminer**: Database management interface (http://localhost:8080)

### Commands:
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Rebuild and start
docker-compose up -d --build
```

## 🔒 Security Features

- **Password Hashing**: Uses bcrypt for secure password storage
- **JWT Tokens**: Stateless authentication with access and refresh tokens
- **Rate Limiting**: Token bucket algorithm with per-IP tracking (configurable via `RATE_LIMIT_REQUESTS` and `RATE_LIMIT_WINDOW`)
- **CORS**: Configurable cross-origin resource sharing
- **Input Validation**: Request validation using Gin binding
- **SQL Injection Protection**: Using prepared statements

### Rate Limiting Details

The service implements intelligent rate limiting using a token bucket algorithm:

- **Per-IP Tracking**: Each client IP gets its own rate limit bucket
- **Automatic Cleanup**: Old client entries are cleaned up automatically
- **Thread Safe**: Concurrent request handling with mutex protection
- **HTTP 429 Response**: Returns proper status code when limits exceeded
- **Configurable**: Adjust limits via environment variables

For detailed rate limiting documentation, see [RATE_LIMITING.md](docs/RATE_LIMITING.md)

## 🗄️ Database

The service uses GORM as the ORM layer for PostgreSQL:

- **Auto Migration**: Database schema is automatically created and updated
- **Soft Deletes**: Records are marked as deleted, not physically removed
- **UUID Support**: Uses PostgreSQL UUID extension
- **Relationship Management**: Easy handling of model associations
- **Type Safety**: Compile-time checking of database operations

### Key Features:
- Automatic schema migration on startup
- Soft delete support for all models
- Context-aware database operations
- Built-in connection pooling and query optimization

For detailed GORM migration information, see [GORM_MIGRATION.md](docs/GORM_MIGRATION.md)

## 🧪 Testing

Run tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## 📈 Development

### Adding New Features

1. **Domain Layer**: Add entities in `internal/domain/entity/`
2. **Repository**: Add interfaces in `internal/domain/repository/`
3. **Use Cases**: Implement business logic in `internal/usecase/`
4. **Infrastructure**: Add external service implementations
5. **Delivery**: Add HTTP handlers in `internal/delivery/http/`

### Database Migrations

Add new migration files in the `migrations/` directory:
```sql
-- migrations/002_add_new_table.sql
CREATE TABLE new_table (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    -- columns here
);
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

For support, please open an issue in the GitHub repository or contact the maintainers.

## 🙏 Acknowledgments

- Clean Architecture by Robert C. Martin
- Go community for excellent packages
- Contributors and maintainers