# Salary Advance Loan Service

A backend service in Go for a Salary Advance Loan system built using **Hexagonal Architecture** (Ports and Adapters pattern). The service focuses on secure authentication/authorization, data validation, and customer transaction rating.

## 🏗️ Architecture

This project follows **Hexagonal Architecture** with the following layers:

- **Domain Layer**: Core business logic, entities, and domain services
- **Application Layer**: Use cases and application services
- **Infrastructure Layer**: Adapters for database, file system, and HTTP
- **Web Layer**: HTTP handlers and routing

### Project Structure

```
├── cmd/
│   └── server/
│       └── main.go                # Application entry point
├── internal/
│   ├── application/
│   │   └── services/
│   │       └── auth_service.go    # Authentication business logic
│   ├── domain/
│   │   ├── entities/              # Core business entities
│   │   ├── ports/                 # Interfaces for adapters
│   │   ├── services/              # Domain services
│   │   └── state/                 # Shared state/logging
│   ├── glue/
│   │   ├── middleware/            # HTTP middleware
│   │   └── routing/               # HTTP routing
│   └── infrastructure/
│       ├── adapters/              # External system adapters
│       ├── config/                # Configuration loading
│       ├── database/              # DB access and migrations
│       ├── encryption/            # Password hashing utilities
│       ├── handlers/              # HTTP handlers
│       ├── jwt/                   # JWT utilities
│       └── logger/                # Logging setup
├── data/
│   ├── customers.json
│   ├── sample_customers.csv
│   └── transactions.json
├── scripts/
│   └── setup-db.sh                # DB setup script
├── bin/                           # Compiled binaries
├── .env.sample                    # Example environment config
├── .env                           # Actual environment config (user-provided)
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod / go.sum
└── README.md
```

The Salary Advance Loan Service enables organizations to validate customer data, authenticate users, and calculate customer ratings based on transaction history. It provides:

- **JWT-based authentication** with role-based access (admin/uploader) and apply login attempt threshold
- **Customer validation** against canonical data sources
- **Transaction-based rating system** (1-10 scale)
- **Security features**: rate limiting, bcrypt password hashing, and input validation
- **RESTful API** for integration with frontend or other services

---

## 🏗️ Project Structure

## 📚 Tech Stack

| Component        | Technology              |
| ---------------- | ----------------------- |
| Language         | Go 1.21+                |
| Framework        | Gin HTTP framework      |
| Database         | PostgreSQL 12+          |
| Authentication   | JWT with bcrypt         |
| Code Generation  | SQLC                    |
| Logging          | Zap                     |
| Containerization | Docker & Docker Compose |

---

## 📡 API Overview

**Base URL:** `http://localhost:8080/api/v1`

| Method | Endpoint                         | Description                     | Auth |
| ------ | -------------------------------- | ------------------------------- | ---- |
| POST   | `/auth/seed-admin`               | seed admin for simple start     | ❌   |
| POST   | `/auth/login`                    | User authentication             | ❌   |
| GET    | `/health`                        | Service health check            | ❌   |
| POST   | `/customers/validate`            | Validate customer data          | ✅   |
| POST   | `/customers/ratings`             | Calculate customer ratings      | ✅   |
| GET    | `/customers/ratings/:id`         | Get customer rating             | ✅   |
| GET    | `/customers/validation/:batchId` | Get validation results by batch | ✅   |
| POST   | `/users/create`                  | Create new user (admin only)    | ✅   |

**Note:**

- Endpoints marked with ✅ require a valid JWT token in the `Authorization: Bearer <token>` header.
- Role-based access: `admin` users have full access, `uploader` users are limited

## API Testing

- Use the `request.http` file with [VS Code REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) or JetBrains HTTP Client to test endpoints.
- Example requests for the provided endpoints are included.

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- sqlc (for database code generation)

## ⚙️ Makefile Targets

The `Makefile` provides convenient commands for development and deployment:

| Target                     | Description                                      |
| -------------------------- | ------------------------------------------------ |
| `make help`                | Show all available targets                       |
| `make deps`                | Download Go dependencies                         |
| `make build`               | Build the application binary                     |
| `make run`                 | Build and run the application                    |
| `make test`                | Run all unit tests                               |
| `make test-coverage`       | Run tests with coverage and generate HTML report |
| `make clean`               | Remove build artifacts and coverage files        |
| `make lint`                | Run code linter (golangci-lint)                  |
| `make generate-mocks`      | Generate mock implementations for interfaces     |
| `make docker-build`        | Build Docker image                               |
| `make docker-run`          | Run Docker container                             |
| `make install-tools`       | Install development tools (linter, mockgen)      |
| `make db-setup`            | Run database setup script                        |
| `make db-migrate`          | Run database migrations                          |
| `make db-reset`            | Drop, recreate, and migrate the database         |
| `make db-connect`          | Connect to the database via psql                 |
| `make dev-setup`           | Install tools, dependencies, and generate mocks  |
| `make prod-build`          | Production build for Linux (static binary)       |
| `make docker-compose-up`   | Start all services with docker-compose           |
| `make docker-compose-down` | Stop and remove all docker-compose services      |
| `make docker-compose-logs` | Show logs for docker-compose services            |

---

### Installation

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   cd loan-service

   Rename .env.sample to .env and modify the values by your own.

   AND then

   make build

   make db-setup - which is like migration for first start
   make run - start the server
   ```

2. **Install dependencies**

   ```bash
   go mod tidy
   ```

3. **Install sqlc**

   ```bash
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   ```

4. **Set up PostgreSQL database**

   ```bash
   # Run migration in one
   make db-setup

   OR

   # Create database
   createdb loan_service

   # Run migrations
   psql -d loan_service -f internal/infrastructure/database/schema/001_initial_schema.sql

   ```

5. **Set environment variables**

   ```bash
   Rename .env.sample to .env and modify the content and values
   ```

6. **Run the service**

   ```bash
   # Use Binary
   make build
   make run
   OR

   # Direct usage
   go run cmd/server/main.go
   ```

The service will start on `http://localhost:8080`

## 🔐 Authentication & Authorization

### Security Features

- **JWT-based authentication** with secure token validation
- **Password hashing** using bcrypt with salt
- **Rate limiting** for login attempts (5 attempts before temporary lockout)
- **Role-based access control** with two roles:

  - `admin`: Full access to all endpoints
  - `uploader`: Access to customer processing endpoints

  ```
  # Seed admin user
   curl -X POST http://localhost:8080/api/v1/auth/seed-admin
  ```

```

```

### Default Users

After running the `/see-admin` endpoint, a default admin user will be created. You can then create additional users using the `/users/create` endpoint, but this action is restricted to admin users only.

| Username | Password | Role  |
| -------- | -------- | ----- |
| admin    | admin123 | admin |

```

```

### Authentication Flow

1. **Login**: `POST /auth/login`

   ```json
   {
     "username": "admin",
     "password": "admin123"
   }
   ```

2. **Use token**: Include `Authorization: Bearer <token>` header in subsequent requests

```
Such as

curl -H "Authorization: Bearer <token>" /api/v1/customers/validate
```

## 📊 Data Validation

### Validation Process

The service validates customer data through the following process:

1. **Read Data Files**:

   - `customers.json`: Canonical customer list
   - `sample_customers.csv`: Sample customers to validate
   - `transactions.json`: Transaction history

2. **Validation Rules**:

   - **Account Number**: Must exist in canonical list and be numeric (10-20 digits)
   - **Customer Name**: Must match canonical list (case-insensitive, trimmed)

3. **Batch Processing**: Customers are processed in batches of 10 records

4. **Validation Output**: Each record gets a validation result with:
   - `record_index`: Position in the batch
   - `verified`: Boolean indicating validation status
   - `errors`: List of validation errors
   - `normalized_record`: Cleaned customer data (if verified)

### API Endpoints

- **Process Validation**: `POST /api/v1/customers/validate`
- **Get Validation Results**: `GET /api/v1/customers/validation/:batchId`

## 📈 Customer Rating System

### Rating Calculation

Customer ratings (1-10 scale) are calculated based on four weighted factors:

1. **Transaction Count Score** (25% weight):

   - 0-5 transactions: 1-5 points
   - 5+ transactions: 5 points

2. **Transaction Volume Score** (30% weight):

   - 0-100k: 1-3 points
   - 100k-500k: 3-4 points
   - 500k+: 4-5 points

3. **Transaction Duration Score** (25% weight):

   - 0-30 days: 1 point
   - 30-90 days: 2 points
   - 90-180 days: 3 points
   - 180+ days: 4-5 points

4. **Balance Stability Score** (20% weight):
   - Based on coefficient of variation of balance
   - Lower variation = higher score

### Synthetic Transaction Generation

For customers with no transaction history, the system generates synthetic transactions:

- 3-5 transactions over the last 6 months
- Amounts: 5-15% of current balance
- Ensures no negative balance

### API Endpoints

- **Calculate Ratings**: `POST /api/v1/customers/ratings?`
- **Get Customer Rating**: `GET /api/v1/customers/ratings/:customerId`

## 🗄️ Database Schema

### Tables

1. **customers**: Customer information
2. **users**: System users and authentication
3. **login_attempts**: Rate limiting for login attempts
4. **validation_results**: Customer validation results
5. **customer_ratings**: Calculated customer ratings

### Database Code Generation

The project uses [sqlc](https://sqlc.dev/) for type-safe database operations:

```bash
# Generate Go code from SQL queries
sqlc generate
```

## 🧪 Testing

### Unit Tests

Run unit tests:

```bash
go test ./...
```

### Integration Tests

Run integration tests (requires database):

```bash
go test -tags=integration ./...
```

## 📝 API Documentation

### Authentication Endpoints

#### POST /auth/login

Authenticate user and get JWT token.

**Request:**

```json
{
  "username": "admin",
  "password": "admin123"
}
```

**Response:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "bf2cb353-4864-4fb9-832a-713888373b90",
    "username": "user1",
    "role": "admin",
    "email": "amdin@gmail.com",
    "is_active": true,
    "createdAt": "2025-08-18T11:04:19.298559Z",
    "updatedAt": "2025-08-18T11:04:19.298559Z"
  },
  "expiresAt": "2025-08-19T12:51:30.046367+03:00"
}
```

### Customer Endpoints

#### POST /api/v1/customers/validate

Process customer validation from files.

**Headers:** `Authorization: Bearer <token>`

**Query parameters or a request body should normally be provided, but for now I’m just reading from a directory that already contains those files. Since the client hasn’t provided them yet, this is only for testing the logic:**

- `customers_file`: Path to customers.json
- `sample_customers_file`: Path to sample_customers.csv
- `transactions_file`: Path to transactions.json

**Response:**

```json
{
  "message": "Validation completed successfully",
  "results": [
    {
      "batch_id": "batch_1",
      "total_records": 10,
      "valid_records": 8,
      "invalid_records": 2,
      "has_errors": true,
      "error_details": "Batch contains invalid records: name does not match"
    }
  ]
}
```

#### POST /api/v1/customers/ratings

Calculate customer ratings.

**Headers:** `Authorization: Bearer <token>`

**Query Parameters:**

- `transactions_file`: Path to transactions.json

**Response:**

```json
{
  "message": "Ratings calculated successfully",
  "ratings": [
    {
      "customerId": "10359",
      "customerName": "MEHADI ALIYE MOHAMMED",
      "rating": 7.5,
      "transactionCount": 3,
      "totalVolume": 2500.0,
      "durationDays": 45,
      "stabilityScore": 4.2,
      "breakdown": {
        "countScore": 3.0,
        "volumeScore": 2.5,
        "durationScore": 2.0,
        "stabilityScore": 4.2
      }
    }
  ]
}
```

## 🚨 Security Measures

1. **Password Security**:

   - Passwords hashed with bcrypt (cost 10)
   - Salt automatically generated

2. **JWT Security**:

   - 24-hour token expiration
   - Secure signing with configurable secret
   - Token validation on all protected routes

3. **Rate Limiting**:

   - 5 failed login attempts before temporary lockout
   - Automatic reset on successful login

4. **Input Validation**:

   - JSON request validation
   - SQL injection prevention through parameterized queries
   - File path validation

5. **Authorization**:
   - Role-based access control
   - Admin users have access to all endpoints
   - Uploader users limited to customer processing

## 📊 Sample Data

The project includes sample data files in the `data/` directory:

- `customers.json`: 10 canonical customer records
- `sample_customers.csv`: 50 sample customers (including 2 with intentional errors)
- `transactions.json`: Sample transaction data

### Intentional Errors in Sample Data

The sample data includes two intentional errors for testing:

1. **Name Mismatch**: One customer has a name that doesn't match the canonical list
2. **Invalid Account Number**: One customer has an account number with incorrect format

#### Thank you
