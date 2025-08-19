# API Documentation

## Overview

The Salary Advance Loan Service provides a RESTful API for customer validation, rating calculation, and user management. The API follows REST principles and uses JWT authentication for secure access.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

All protected endpoints require a valid JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Endpoints

### Health Check

#### GET /health

Check if the service is running.

**Response:**

```json
{
  "status": "ok",
  "message": "Service is running"
}
```

### Authentication

#### POST /auth/seed-admin

Create a default admin user for initial setup.

**Response:**

```json
{
  "message": "Admin user created successfully",
  "user": {
    "username": "admin",
    "role": "admin"
  }
}
```

#### POST /auth/login

Authenticate a user and receive a JWT token.

**Request Body:**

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
    "username": "admin",
    "role": "admin",
    "email": "admin@gmail.com",
    "is_active": true,
    "createdAt": "2025-01-18T11:04:19.298559Z",
    "updatedAt": "2025-01-18T11:04:19.298559Z"
  },
  "expiresAt": "2025-01-19T12:51:30.046367+03:00"
}
```

### User Management

#### POST /users/create

Create a new user (Admin only).

**Headers:** `Authorization: Bearer <token>`

**Request Body:**

```json
{
  "username": "newuser",
  "password": "password123",
  "role": "uploader",
  "email": "user@example.com"
}
```

**Response:**

```json
{
  "message": "User created successfully",
  "user": {
    "id": "uuid-here",
    "username": "newuser",
    "role": "uploader",
    "email": "user@example.com",
    "is_active": true
  }
}
```

### Customer Management

#### POST /customers/validate

Process customer validation from data files.

**Headers:** `Authorization: Bearer <token>`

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

#### POST /customers/ratings

Calculate customer ratings based on transaction history.

**Headers:** `Authorization: Bearer <token>`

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

#### GET /customers/ratings/:customerId

Get a specific customer's rating.

**Headers:** `Authorization: Bearer <token>`

**Response:**

```json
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
```

#### GET /customers/validation/:batchId

Get validation results for a specific batch.

**Headers:** `Authorization: Bearer <token>`

**Response:**

```json
[
  {
    "record_index": 0,
    "verified": true,
    "errors": [],
    "normalized_record": {
      "customerName": "John Doe",
      "accountNo": "1234567890"
    }
  }
]
```

## Error Responses

All endpoints return consistent error responses:

```json
{
  "code": 1001,
  "message": "Bad request",
  "details": "Invalid input data"
}
```

### Common Error Codes

- `1001`: Bad Request - Invalid input data
- `1002`: Unauthorized - Missing or invalid authentication
- `1003`: Forbidden - Insufficient permissions
- `1004`: Not Found - Resource not found
- `1005`: Validation Error - Data validation failed
- `1006`: Internal Server Error - Unexpected server error

## Rate Limiting

The API implements rate limiting to prevent abuse:

- **Default**: 100 requests per minute per IP
- **Login endpoints**: 5 attempts before temporary lockout
- **Protected endpoints**: Rate limited based on user authentication

## Data Validation

### Customer Validation Rules

1. **Account Number**: Must be 10-20 digits and exist in canonical data
2. **Customer Name**: Must match canonical data (case-insensitive)
3. **Batch Processing**: Records processed in batches of 10

### Rating Calculation

Customer ratings (1-10 scale) are calculated based on:

1. **Transaction Count** (25%): 0-5+ transactions
2. **Transaction Volume** (30%): 0-500k+ currency units
3. **Transaction Duration** (25%): 0-180+ days
4. **Balance Stability** (20%): Based on balance variation

## Security

- JWT tokens expire after 24 hours
- Passwords are hashed using bcrypt
- Rate limiting prevents brute force attacks
- Role-based access control (admin/uploader)
- Input validation and sanitization
- SQL injection prevention through parameterized queries
