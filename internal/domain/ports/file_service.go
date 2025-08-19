package ports

import "loan-service/internal/domain/entities"

// FileService defines the interface for file operations
type FileService interface {
	// ReadCustomersFromJSON reads customer data from a JSON file
	ReadCustomersFromJSON(filePath string) ([]entities.Customer, error)

	// ReadSampleCustomersFromCSV reads sample customer data from a CSV file
	ReadSampleCustomersFromCSV(filePath string) ([]entities.SampleCustomer, error)

	// ReadTransactionsFromJSON reads transaction data from a JSON file
	ReadTransactionsFromJSON(filePath string) ([]entities.Transaction, error)

	// WriteValidationResults writes validation results to a file
	WriteValidationResults(results []entities.ValidationBatch, filePath string) error

	// WriteCustomerRatings writes customer ratings to a file
	WriteCustomerRatings(filePath string, ratings []entities.CustomerRating) error

	// ValidateFileExists checks if a file exists and is readable
	ValidateFileExists(filePath string) error

	// GetFileSize returns the size of a file in bytes
	GetFileSize(filePath string) (int64, error)
}
