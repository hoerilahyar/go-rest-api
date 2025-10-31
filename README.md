# Go REST API

A robust, production-ready REST API built with Go (Golang) featuring JWT authentication, RBAC authorization, and MySQL database integration.

---

## 🚀 Features

### 🔐 Authentication & Authorization

* JWT-based authentication
* Role-Based Access Control (RBAC)
* User registration, login, logout
* Secure password hashing with bcrypt

### 🛡️ Security

* JWT token with expiration
* Password hashing
* RBAC middleware
* Input validation

### 📊 Database

* MySQL integration
* Raw SQL queries (no ORM)
* Connection pooling
* Automatic migrations

### 📋 API Features

* RESTful design
* Structured JSON responses
* Comprehensive error handling
* Health check endpoints
* Request validation

### 🛠️ Development

* Hot reload with Air
* Environment configuration
* Structured logging
* Comprehensive health checks

---

## 📁 Project Structure

```
go-rest-api/
├── cmd/
│   └── api/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── handlers/
│   │   ├── auth.go          # Authentication handlers
│   │   ├── user.go          # User management handlers
│   │   ├── health.go        # Health check handlers
│   │   └── middleware.go    # Auth & RBAC middleware
│   ├── models/
│   │   ├── user.go          # User model
│   │   └── role.go          # Role & permission model
│   ├── repository/
│   │   └── user.go          # Data access layer (raw SQL)
│   ├── service/
│   │   ├── auth.go          # Business logic for auth
│   │   └── user.go          # Business logic for users
│   ├── response/
│   │   ├── response.go      # Standardized response format
│   │   └── error_codes.go   # Global error codes
│   └── routes/
│       └── routes.go        # Route definitions
├── pkg/
│   └── database/
│       └── database.go      # Database connection & setup
├── migrations/
│   └── 001_create_tables.sql # Database schema
├── .env.example              # Environment variables template
├── .air.toml                 # Hot reload configuration
├── go.mod
└── README.md
```

---

## 🏁 Quick Start

### Prerequisites

* Go 1.21 or higher
* MySQL 5.7+ or 8.0+
* Git

### Installation

1. Clone the repository:

```bash
git clone <repository-url>
cd go-rest-api
```

2. Install dependencies:

```bash
go mod download
go mod tidy
```

3. Setup environment variables:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=go_rest_api
JWT_SECRET=your-super-secret-jwt-key
PORT=8080
```

4. Setup MySQL database:

```sql
CREATE DATABASE go_rest_api;
```

The application will automatically create tables on first run.

5. Run the application:

```bash
# Development with hot reload
air

# Or run directly
go run cmd/api/main.go

# Or build and run
go build -o bin/main ./cmd/api
./bin/main
```

The API will be available at `http://localhost:8080`.

---

## 📋 API Documentation

### Authentication Endpoints

**Register User**

```
POST /auth/register
```

Body:

```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Login**

```
POST /auth/login
```

Body:

```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

Response:

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "<JWT_TOKEN>",
    "type": "Bearer"
  },
  "timestamp": 1705314600000
}
```

**Logout**

```
POST /auth/logout
```

Headers: `Authorization: Bearer <token>`

---

### User Management Endpoints

**Get User Profile**

```
GET /users/profile
```

Headers: `Authorization: Bearer <token>`
Access: All authenticated users

**Get All Users**

```
GET /users/
```

Headers: `Authorization: Bearer <token>`
Access: Admin only

**Update User**

```
PUT /users/:id
```

Headers: `Authorization: Bearer <token>`
Access: Admin only

**Delete User**

```
DELETE /users/:id
```

Headers: `Authorization: Bearer <token>`
Access: Admin only

---

### Health Check Endpoints

**Comprehensive Health Check**

```
GET /health
```

**Simple Health Check**

```
GET /health/simple
```

**Liveness Probe**

```
GET /health/live
```

**Readiness Probe**

```
GET /health/ready
```

---

## 🔐 RBAC Roles & Permissions

**Default Roles**

* **Admin**

  * users:read
  * users:write
  * users:delete
  * profile:read
  * profile:write

* **User**

  * profile:read
  * profile:write

Add custom roles:

```sql
INSERT INTO roles (name, permissions) VALUES
('manager', '["users:read", "profile:read", "profile:write"]');
```

---

## 🛠️ Development

**Using Air for Hot Reload**

```bash
go install github.com/cosmtrek/air@latest
air
```

**Running Tests**

```bash
go test ./...
```

**Building for Production**

```bash
go build -o bin/main ./cmd/api
```

**Database Migrations**

```bash
mysql -u root -p go_rest_api < migrations/001_create_tables.sql
```

---

## 📊 Response Format

**Success Response**

```json
{
  "success": true,
  "message": "Operation successful",
  "data": {...},
  "timestamp": 1705314600000
}
```

**Error Response**

```json
{
  "success": false,
  "message": "Error message",
  "error_code": "ERR_0001",
  "error": "Detailed error description",
  "timestamp": 1705314600000
}
```

---

## 🔧 Configuration

**Environment Variables**

| Variable    | Default     | Description     |
| ----------- | ----------- | --------------- |
| DB_HOST     | localhost   | MySQL host      |
| DB_PORT     | 3306        | MySQL port      |
| DB_USER     | root        | MySQL username  |
| DB_PASSWORD | -           | MySQL password  |
| DB_NAME     | go_rest_api | Database name   |
| JWT_SECRET  | -           | JWT signing key |
| PORT        | 8080        | Server port     |

**JWT Configuration**

* Expiration: 24 hours
* Algorithm: HS256

---

## 🐛 Troubleshooting

**Common Issues**

* Database connection refused: check MySQL and `.env`
* Port already in use: change `PORT` in `.env`
* JWT token invalid: check `JWT_SECRET` and Authorization header

**Logs**

* Server startup
* Database connections
* API requests
* Error details

---

## 🚀 Deployment

**Docker**

```dockerfile
FROM golang:1.21-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main ./cmd/api
EXPOSE 8080
CMD ["./main"]
```

**Environment Setup for Production**

* Use strong JWT secret
* Production MySQL database
* Proper CORS settings
* Reverse proxy (nginx)
* SSL/TLS

---

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/...`)
3. Commit changes (`git commit -m "Add feature"`)
4. Push branch (`git push origin feature/...`)
5. Open a Pull Request

---

## 📄 License

MIT License

---

## 🙏 Acknowledgments

* Gin Web Framework
* JWT Go
* Go MySQL Driver
* Air for hot reload
