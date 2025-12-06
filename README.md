# CRM Backend System

A RESTful API backend for Customer Relationship Management (CRM) built with Go, following Clean Architecture principles.

## 🏗️ Architecture

This project implements **Clean Architecture** with clear separation of concerns:

```
crm-backend/
├── cmd/                    # Application entry points
│   └── api/
│       └── main.go        # Main application
├── internal/              # Private application code
│   ├── domain/           # Business entities & interfaces
│   ├── usecase/          # Business logic layer
│   ├── repository/       # Data access layer
│   └── delivery/         # Presentation layer (HTTP handlers)
│       └── http/
│           ├── handlers/
│           └── middleware/
└── pkg/                   # Public reusable packages
    ├── logger/           # Logging utility
    └── utils/            # Helper functions (JWT, password)
```

### Layer Responsibilities

| Layer | Purpose | Dependencies |
|-------|---------|--------------|
| **Domain** | Business entities and rules | None (pure Go) |
| **Use Case** | Business logic orchestration | Domain only |
| **Repository** | Database operations | Domain + Database driver |
| **Delivery** | HTTP request/response handling | Use Case + Web framework |

## ✨ Key Features

### 🔒 Security
- **JWT Authentication**: Secure token-based authentication
- **Password Hashing**: bcrypt encryption for user passwords
- **Middleware Protection**: Route-level access control
- **CORS Support**: Configurable cross-origin resource sharing

### 🎯 Clean Architecture Benefits
- **Independent of Frameworks**: Business logic doesn't depend on Echo
- **Testable**: Easy to write unit tests without external dependencies
- **Independent of Database**: Can switch from PostgreSQL to MongoDB easily
- **Maintainable**: Clear boundaries between layers

### 📦 API Features
- RESTful API design
- JSON request/response format
- Input validation
- Structured error handling
- Request logging
- Pagination support

## 🛠️ Tech Stack

- **Language**: Go 1.24+
- **Web Framework**: Echo v4
- **Database**: PostgreSQL 15
- **Authentication**: JWT (golang-jwt/jwt)
- **Password Hashing**: bcrypt
- **Containerization**: Docker & Docker Compose
- **Database Driver**: lib/pq

## 📋 Prerequisites

- Go 1.24 or higher
- PostgreSQL 15
- Docker & Docker Compose 

## 🚀 Getting Started

### Option 1: Docker (Recommended)

1. **Clone the repository**
```bash
git clone github.com/Godthnw/crm-backend-go.git
cd crm-backend
```

2. **Start with Docker Compose**
```bash
docker-compose up -d
```

The API will be available at `http://localhost:8080`

### Option 2: Local Development

1. **Clone the repository**
```bash
git clone github.com/Godthnw/crm-backend-go.git
cd crm-backend
```

2. **Install dependencies**
```bash
go mod download
```

3. **Set up PostgreSQL database**
```sql
CREATE DATABASE crm_db;
```

4. **Run database migrations**
```sql
CREATE TABLE customers (
    id VARCHAR(36) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    phone VARCHAR(50),
    company VARCHAR(255),
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id VARCHAR(36) PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE logs (
    id SERIAL PRIMARY KEY,
    level VARCHAR(50) NOT NULL,
    message TEXT NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
```

5. **Configure environment variables**
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=your_db_user
export DB_PASSWORD=your_db_password
export DB_NAME=crm_db
export JWT_SECRET=your-secret-key
```

6. **Run the application**
```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

## 📚 API Documentation

### Authentication

#### Register a new user
```http
POST /api/v1/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123",
  "name": "John Doe"
}
```

**Response:**
```json
{
  "message": "User registered successfully"
}
```

#### Login
```http
POST /api/v1/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Customer Management (Protected Routes)

All customer endpoints require JWT authentication. Include the token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

#### Create a customer
```http
POST /api/v1/customers
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Acme Corporation",
  "email": "contact@acme.com",
  "phone": "+1234567890",
  "company": "Acme Corp",
  "status": "active"
}
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Acme Corporation",
  "email": "contact@acme.com",
  "phone": "+1234567890",
  "company": "Acme Corp",
  "status": "active",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### Get customer by ID
```http
GET /api/v1/customers/:id
Authorization: Bearer <token>
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Acme Corporation",
  "email": "contact@acme.com",
  "phone": "+1234567890",
  "company": "Acme Corp",
  "status": "active",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### List all customers
```http
GET /api/v1/customers?limit=10&offset=0
Authorization: Bearer <token>
```

**Response:**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Acme Corporation",
    "email": "contact@acme.com",
    "phone": "+1234567890",
    "company": "Acme Corp",
    "status": "active",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
]
```

#### Update a customer
```http
PUT /api/v1/customers/:id
Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Acme Corporation Updated",
  "email": "new-contact@acme.com",
  "phone": "+1234567890",
  "company": "Acme Corp",
  "status": "active"
}
```

#### Delete a customer
```http
DELETE /api/v1/customers/:id
Authorization: Bearer <token>
```

**Response:**
```json
{
  "message": "Customer deleted successfully"
}
```

## 🧪 Testing

### Run all tests
```bash
go test ./...
```

### Run tests with coverage
```bash
go test -cover ./...
```

### Run specific package tests
```bash
go test ./internal/usecase
```

### Example: Testing Use Case
```go
package usecase_test

import (
    "crm-backend/internal/domain"
    "crm-backend/internal/usecase"
    "testing"
)

// Mock Repository
type MockCustomerRepository struct {
    customers map[string]*domain.Customer
}

func (m *MockCustomerRepository) Create(customer *domain.Customer) error {
    m.customers[customer.ID] = customer
    return nil
}

func TestCreateCustomer(t *testing.T) {
    // Arrange
    mockRepo := &MockCustomerRepository{customers: make(map[string]*domain.Customer)}
    uc := usecase.NewCustomerUseCase(mockRepo)
    
    customer := &domain.Customer{
        Name:  "Test Customer",
        Email: "test@example.com",
    }
    
    // Act
    err := uc.CreateCustomer(customer)
    
    // Assert
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
}
```

## 🐳 Docker Deployment

### Build Docker image
```bash
docker build -t crm-backend:latest .
```

### Run with Docker Compose
```bash
docker-compose up -d
```

### Stop services
```bash
docker-compose down
```

### View logs
```bash
docker-compose logs -f app
```

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `DB_USER` | Database user | user |
| `DB_PASSWORD` | Database password | password |
| `DB_NAME` | Database name | crm_db |
| `JWT_SECRET` | Secret key for JWT | your-secret-key |
| `PORT` | Application port | 8080 |

## 📊 Project Structure Explained

### Domain Layer (`internal/domain/`)
- Contains core business entities (Customer, User)
- Defines repository interfaces
- No external dependencies (pure Go)

### Use Case Layer (`internal/usecase/`)
- Implements business logic and rules
- Orchestrates data flow between layers
- Depends only on domain interfaces

### Repository Layer (`internal/repository/`)
- Implements data access logic
- Handles database operations
- Implements domain repository interfaces

### Delivery Layer (`internal/delivery/`)
- Handles HTTP requests and responses
- Validates input data
- Converts between HTTP format and domain models

### Middleware (`internal/delivery/http/middleware/`)
- JWT authentication
- Request logging
- CORS handling
- Error recovery

### Utils (`pkg/utils/`)
- JWT token generation and validation
- Password hashing and verification
- Other reusable utilities

## 🎯 Design Patterns Used

- **Repository Pattern**: Abstraction layer for data access
- **Dependency Injection**: Loose coupling between components
- **Interface Segregation**: Small, focused interfaces
- **Clean Architecture**: Separation of concerns and independence

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 🔐 Security Considerations

- JWT tokens expire after 24 hours
- Passwords are hashed using bcrypt (cost factor: 14)
- SQL injection prevention through parameterized queries
- CORS configured for specific origins
- Sensitive data excluded from JSON responses

## 👤 Author

**Your Name**
- GitHub: [@Godthnw](https://github.com/Godthnw)
- LinkedIn: [Thanawat-kit](www.linkedin.com/in/thanawat-kit)
- Email: tkittisupjaroen@gmail.com

## 🙏 Acknowledgments

- Clean Architecture
- Echo framework documentation
- Go best practices from the community

---
