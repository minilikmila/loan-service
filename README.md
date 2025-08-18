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
loan-service/
├── cmd/server/                 # Application entry point
├── internal/
│   ├── domain/                 # Domain layer
│   │   ├── entities/           # Business entities
│   │   ├── ports/              # Interface definitions
│   │   └── services/           # Domain services
│   ├── application/            # Application layer
│   │   └── services/           # Application services
│   └── infrastructure/         # Infrastructure layer
│       ├── adapters/           # Repository and service adapters
│       ├── database/           # Database schema and queries
│       └── handlers/           # HTTP handlers
├── data/                       # Sample data files
└── docs/                       # Documentation
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- sqlc (for database code generation)

### Installation

1. **Clone the repository**

   ```bash
   git clone <repository-url>
   cd loan-service
   ```

2. **Install dependencies**

   ```bash
   go mod tidy
   ```

3. **Install sqlc**

   ```bash
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   ```

4. **Generate database code**

   ```bash
   sqlc generate
   ```

5. **Set up PostgreSQL database**

   ```bash
   # Create database
   createdb loan_service

   # Run migrations
   psql -d loan_service -f internal/infrastructure/database/schema/001_initial_schema.sql
   ```

6. **Set environment variables**

   ```bash
   export DATABASE_URL="postgres://username:password@localhost:5432/loan_service?sslmode=disable"
   export JWT_SECRET="your-secret-key-change-in-production"
   export PORT="8080"
   ```

7. **Run the service**
   ```bash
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

### Default Users

The system comes with two default users:

| Username | Password    | Role     |
| -------- | ----------- | -------- |
| admin    | admin123    | admin    |
| uploader | uploader123 | uploader |

### Authentication Flow

1. **Login**: `POST /auth/login`

   ```json
   {
     "username": "admin",
     "password": "admin123"
   }
   ```

2. **Use token**: Include `Authorization: Bearer <token>` header in subsequent requests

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

- **Process Validation**: `POST /api/v1/customers/validate?customers_file=...&sample_customers_file=...&transactions_file=...`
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

- **Calculate Ratings**: `POST /api/v1/customers/ratings?transactions_file=...`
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
    "id": 1,
    "username": "admin",
    "role": "admin"
  },
  "expiresAt": 1735689600
}
```

### Customer Endpoints

#### POST /api/v1/customers/validate

Process customer validation from files.

**Headers:** `Authorization: Bearer <token>`

**Query Parameters:**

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

## 🔧 Configuration

### Environment Variables

| Variable       | Default                                                                  | Description                |
| -------------- | ------------------------------------------------------------------------ | -------------------------- |
| `PORT`         | 8080                                                                     | Server port                |
| `DATABASE_URL` | postgres://postgres:password@localhost:5432/loan_service?sslmode=disable | Database connection string |
| `JWT_SECRET`   | your-secret-key-change-in-production                                     | JWT signing secret         |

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

## 🛠️ Development

### Adding New Features

1. **Domain Layer**: Add entities and domain services
2. **Application Layer**: Add use cases and application services
3. **Infrastructure Layer**: Add adapters for external dependencies
4. **Web Layer**: Add HTTP handlers and routes

### Database Changes

1. **Add SQL migration** in `internal/infrastructure/database/schema/`
2. **Add SQL queries** in `internal/infrastructure/database/queries/`
3. **Generate code**: `sqlc generate`
4. **Update adapters** to use new generated code

## 📄 License

This project is licensed under the MIT License.

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📞 Support

For questions or support, please contact the development team.
