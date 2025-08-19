# Development Guide

## Project Structure

The project follows a clean hexagonal architecture with clear separation of concerns:

```
loan-service/
├── cmd/                    # Application entry points
│   └── server/            # Main server application
├── internal/              # Private application code
│   ├── application/       # Application services (use cases)
│   ├── domain/           # Core business logic and entities
│   ├── glue/             # Framework adapters and middleware
│   └── infrastructure/   # External system adapters
├── pkg/                   # Public packages that can be imported
│   ├── errors/           # Custom error types
│   └── utils/            # Utility functions
├── docs/                  # Documentation
├── scripts/               # Build and deployment scripts
└── data/                  # Sample data files
```

## Architecture Principles

### 1. Hexagonal Architecture (Ports and Adapters)

- **Domain Layer**: Contains business entities, interfaces (ports), and domain services
- **Application Layer**: Orchestrates use cases and business workflows
- **Infrastructure Layer**: Implements external system adapters (database, HTTP, etc.)
- **Glue Layer**: Connects different layers and handles cross-cutting concerns

### 2. Dependency Inversion

- High-level modules don't depend on low-level modules
- Both depend on abstractions (interfaces)
- Abstractions don't depend on details

### 3. Single Responsibility

- Each package has a single, well-defined purpose
- Functions and methods do one thing well
- Clear separation between different concerns

## Development Workflow

### 1. Setting Up Development Environment

```bash
# Install Go 1.21+
# Install required tools
make install-tools

# Setup development environment
make dev-setup
```

### 2. Code Organization

#### Adding New Features

1. **Domain Layer First**: Define entities and interfaces
2. **Application Layer**: Implement business logic
3. **Infrastructure Layer**: Create concrete implementations
4. **Glue Layer**: Wire everything together

#### Example: Adding a New Customer Field

```go
// 1. Update domain entity
// internal/domain/entities/customer.go
type Customer struct {
    // ... existing fields
    NewField string `json:"newField"`
}

// 2. Update repository interface
// internal/domain/ports/customer_repository.go
type CustomerRepository interface {
    // ... existing methods
    UpdateCustomerField(id string, field string) error
}

// 3. Implement in infrastructure
// internal/infrastructure/adapters/customer_repository.go
func (cra *CustomerRepositoryAdapter) UpdateCustomerField(id string, field string) error {
    // Implementation
}

// 4. Add to application service
// internal/application/services/customer_service.go
func (cs *CustomerService) UpdateCustomerField(id string, field string) error {
    return cs.customerRepo.UpdateCustomerField(id, field)
}

// 5. Add HTTP handler
// internal/infrastructure/handlers/customer_handler.go
func (ch *CustomerHandler) UpdateCustomerField(c *gin.Context) {
    // Handler implementation
}

// 6. Add route
// internal/glue/routing/routes.go
customerRoutes.PUT("/:id/field", customerHandler.UpdateCustomerField)
```

### 3. Testing Strategy

#### Unit Tests

- Test domain logic in isolation
- Mock external dependencies
- Focus on business rules and edge cases

```go
func TestCustomerValidation(t *testing.T) {
    // Arrange
    customer := entities.SampleCustomer{...}
    canonicalCustomers := []entities.Customer{...}

    // Act
    result := validationService.ValidateCustomer(customer, canonicalCustomers)

    // Assert
    assert.True(t, result.Verified)
}
```

#### Integration Tests

- Test component interactions
- Use test database
- Test full workflows

```go
func TestCustomerServiceIntegration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)

    // Test full workflow
    service := services.NewCustomerService(...)
    result, err := service.ProcessCustomerValidation(...)

    assert.NoError(t, err)
    assert.NotEmpty(t, result)
}
```

### 4. Error Handling

Use the custom error package for consistent error handling:

```go
import "loan-service/pkg/errors"

// In domain layer
if customer.AccountNo == "" {
    return errors.NewValidationError("account number is required")
}

// In handlers
if err != nil {
    if appErr, ok := err.(*errors.AppError); ok {
        c.JSON(appErr.StatusCode, appErr)
        return
    }
    c.JSON(http.StatusInternalServerError, errors.NewInternalError("unexpected error"))
    return
}
```

### 5. Logging

Use structured logging with the logger interface:

```go
// In services
logger.Info("Processing customer validation",
    "batchSize", len(customers),
    "customerCount", len(canonicalCustomers))

// In handlers
logger.Error("Failed to process request",
    "error", err.Error(),
    "userID", userID)
```

### 6. Configuration

Add new configuration options:

```go
// 1. Add to config struct
type Config struct {
    // ... existing fields
    NewFeature NewFeatureConfig
}

type NewFeatureConfig struct {
    Enabled bool
    Timeout time.Duration
}

// 2. Add constants
const (
    DefaultNewFeatureEnabled = true
    DefaultNewFeatureTimeout = 30 * time.Second
)

// 3. Load from environment
NewFeature: NewFeatureConfig{
    Enabled: getEnvAsBool("NEW_FEATURE_ENABLED", DefaultNewFeatureEnabled),
    Timeout: getEnvAsDuration("NEW_FEATURE_TIMEOUT", DefaultNewFeatureTimeout),
}
```

## Code Quality Standards

### 1. Go Conventions

- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Run `golangci-lint` for static analysis

### 2. Naming Conventions

- **Packages**: Lowercase, single word
- **Interfaces**: Single method interfaces end with `-er` (e.g., `Reader`)
- **Variables**: camelCase
- **Constants**: PascalCase for exported, camelCase for private

### 3. Documentation

- Document all exported functions and types
- Use complete sentences
- Include examples for complex functions

```go
// ProcessCustomerValidation processes customer validation from files.
// It reads customer data from JSON and CSV files, validates each record
// against canonical data, and returns validation results grouped by batches.
//
// Example:
//   results, err := service.ProcessCustomerValidation(
//       "customers.json",
//       "sample.csv",
//       "transactions.json",
//   )
func (cs *CustomerService) ProcessCustomerValidation(...) ([]entities.ValidationBatch, error) {
    // Implementation
}
```

### 4. Testing

- Aim for >80% code coverage
- Test both success and failure cases
- Use table-driven tests for multiple scenarios

```go
func TestValidationService_ValidateCustomer(t *testing.T) {
    tests := []struct {
        name     string
        customer entities.SampleCustomer
        want     bool
    }{
        {"valid customer", validCustomer, true},
        {"invalid account", invalidAccountCustomer, false},
        {"missing name", missingNameCustomer, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := validationService.ValidateCustomer(tt.customer, canonicalCustomers)
            assert.Equal(t, tt.want, result.Verified)
        })
    }
}
```

## Performance Considerations

### 1. Database Operations

- Use connection pooling
- Implement proper timeouts
- Use transactions for multiple operations
- Consider read replicas for heavy read workloads

### 2. Memory Management

- Avoid unnecessary allocations in hot paths
- Use object pools for frequently created objects
- Profile memory usage with `pprof`

### 3. Concurrency

- Use goroutines for I/O operations
- Implement proper error handling in goroutines
- Use channels for communication between goroutines
- Consider worker pools for CPU-intensive tasks

## Security Best Practices

### 1. Input Validation

- Validate all user inputs
- Use parameterized queries to prevent SQL injection
- Sanitize data before storage

### 2. Authentication & Authorization

- Implement proper JWT validation
- Use secure password hashing (bcrypt)
- Implement role-based access control
- Rate limit authentication attempts

### 3. Data Protection

- Encrypt sensitive data at rest
- Use HTTPS for all communications
- Implement proper logging without exposing sensitive data
- Regular security audits

## Deployment

### 1. Environment Configuration

- Use environment variables for configuration
- Never commit secrets to version control
- Use different configurations for different environments

### 2. Containerization

- Use multi-stage Docker builds
- Minimize container size
- Run as non-root user
- Health check endpoints

### 3. Monitoring

- Implement health checks
- Use structured logging
- Monitor key metrics (response time, error rate)
- Set up alerting for critical issues

## Troubleshooting

### Common Issues

1. **Database Connection**: Check connection string and network access
2. **JWT Issues**: Verify secret and expiration settings
3. **Rate Limiting**: Check configuration and Redis connectivity
4. **File Processing**: Verify file paths and permissions

### Debug Tools

- Use `pprof` for profiling
- Enable debug logging
- Use database query logging
- Monitor system resources

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes following the guidelines above
4. Add tests for new functionality
5. Update documentation
6. Submit a pull request

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
