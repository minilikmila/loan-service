package ports

import "loan-service/internal/domain/entities"

// CustomerRepository defines the interface for customer data operations
type CustomerRepository interface {
	// SaveCustomer saves a customer to the database
	SaveCustomer(customer entities.Customer) error

	// GetCustomerByAccountNo retrieves a customer by account number
	GetCustomerByAccountNo(accountNo string) (*entities.Customer, error)

	// GetAllCustomers retrieves all customers
	GetAllCustomers() ([]entities.Customer, error)

	// SaveValidationResult saves a validation result
	SaveValidationResult(result entities.ValidationResult) error

	// GetValidationResults retrieves validation results for a batch
	GetValidationResults(batchID string) ([]entities.ValidationResult, error)

	// SaveCustomerRating saves a customer rating
	SaveCustomerRating(rating entities.CustomerRating) error

	// GetCustomerRating retrieves a customer rating
	GetCustomerRating(customerID string) (*entities.CustomerRating, error)
}
