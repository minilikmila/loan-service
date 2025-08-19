package services

import (
	"fmt"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	"loan-service/internal/domain/services"
	"time"
)

const (
	// BatchSize defines the number of customers to process in each batch
	BatchSize = 10
	// DefaultBatchIDPrefix is the prefix for batch IDs
	DefaultBatchIDPrefix = "batch_"
)

// CustomerService handles customer-related business logic
type CustomerService struct {
	customerRepo  ports.CustomerRepository
	fileService   ports.FileService
	validationSvc *services.ValidationService
	ratingSvc     *services.RatingService
}

// NewCustomerService creates a new customer service
func NewCustomerService(
	customerRepo ports.CustomerRepository,
	fileService ports.FileService,
	validationSvc *services.ValidationService,
	ratingSvc *services.RatingService,
) *CustomerService {
	return &CustomerService{
		customerRepo:  customerRepo,
		fileService:   fileService,
		validationSvc: validationSvc,
		ratingSvc:     ratingSvc,
	}
}

// ProcessCustomerValidation processes customer validation from files
func (cs *CustomerService) ProcessCustomerValidation(
	customersFilePath string,
	sampleCustomersFilePath string,
	transactionsFilePath string,
) ([]entities.ValidationBatch, error) {
	// Validate that all required files exist
	if err := cs.fileService.ValidateFileExists(customersFilePath); err != nil {
		return nil, fmt.Errorf("customers file validation failed: %w", err)
	}
	if err := cs.fileService.ValidateFileExists(sampleCustomersFilePath); err != nil {
		return nil, fmt.Errorf("sample customers file validation failed: %w", err)
	}
	if err := cs.fileService.ValidateFileExists(transactionsFilePath); err != nil {
		return nil, fmt.Errorf("transactions file validation failed: %w", err)
	}

	// Read data files
	canonicalCustomers, err := cs.fileService.ReadCustomersFromJSON(customersFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read customers file: %w", err)
	}

	sampleCustomers, err := cs.fileService.ReadSampleCustomersFromCSV(sampleCustomersFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read sample customers file: %w", err)
	}

	transactions, err := cs.fileService.ReadTransactionsFromJSON(transactionsFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read transactions file: %w", err)
	}

	// Create batches
	batches := cs.validationSvc.CreateBatches(sampleCustomers, BatchSize)
	var validationBatches []entities.ValidationBatch

	// Process each batch
	for i, batch := range batches {
		batchID := fmt.Sprintf("%s%d", DefaultBatchIDPrefix, i+1)
		validationBatch := cs.processBatch(batchID, batch, canonicalCustomers, transactions)
		validationBatches = append(validationBatches, validationBatch)
	}

	return validationBatches, nil
}

// processBatch processes a single batch of customers
func (cs *CustomerService) processBatch(
	batchID string,
	customers []entities.SampleCustomer,
	canonicalCustomers []entities.Customer,
	transactions []entities.Transaction,
) entities.ValidationBatch {
	// Use the new validation service method for batch validation
	validationBatch := cs.validationSvc.ValidateBatch(customers, canonicalCustomers)
	validationBatch.BatchID = batchID

	// Save validation results and verified customers to database
	for i, result := range validationBatch.Results {
		// Set the batch ID and record index
		result.BatchID = batchID
		result.RecordIndex = i

		// Save validation result
		if err := cs.customerRepo.SaveValidationResult(result); err != nil {
			// Log error but continue processing
			fmt.Printf("Failed to save validation result for batch %s, record %d: %v\n", batchID, i, err)
		}

		// Save verified customers to database
		if result.Verified && result.NormalizedRecord != nil {
			customer := *result.NormalizedRecord
			customer.CreatedAt = time.Now()
			customer.UpdatedAt = time.Now()

			if err := cs.customerRepo.SaveCustomer(customer); err != nil {
				fmt.Printf("Failed to save customer %s from batch %s: %v\n", customer.CustomerID, batchID, err)
			}
		}
	}

	return validationBatch
}

// CalculateCustomerRatings calculates ratings for all customers
func (cs *CustomerService) CalculateCustomerRatings(transactionsFilePath string) ([]entities.CustomerRating, error) {
	// Validate transactions file exists
	if err := cs.fileService.ValidateFileExists(transactionsFilePath); err != nil {
		return nil, fmt.Errorf("transactions file validation failed: %w", err)
	}

	// Get all customers from database
	customers, err := cs.customerRepo.GetAllCustomers()
	if err != nil {
		return nil, fmt.Errorf("failed to get customers: %w", err)
	}

	// Read transactions
	transactions, err := cs.fileService.ReadTransactionsFromJSON(transactionsFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read transactions file: %w", err)
	}

	var ratings []entities.CustomerRating

	// Calculate rating for each customer
	for _, customer := range customers {
		rating := cs.ratingSvc.CalculateCustomerRating(customer, transactions)

		// Save rating to database
		if err := cs.customerRepo.SaveCustomerRating(rating); err != nil {
			fmt.Printf("Failed to save rating for customer %s: %v\n", customer.CustomerID, err)
		}

		ratings = append(ratings, rating)
	}

	return ratings, nil
}

// GetCustomerRating retrieves a customer's rating
func (cs *CustomerService) GetCustomerRating(customerID string) (*entities.CustomerRating, error) {
	return cs.customerRepo.GetCustomerRating(customerID)
}

// GetValidationResults retrieves validation results for a batch
func (cs *CustomerService) GetValidationResults(batchID string) ([]entities.ValidationResult, error) {
	return cs.customerRepo.GetValidationResults(batchID)
}

// GetValidationSummary provides a summary of all validation batches
func (cs *CustomerService) GetValidationSummary() (map[string]interface{}, error) {
	// This would typically query the database for summary statistics
	// For now, return a placeholder implementation
	return map[string]interface{}{
		"total_batches_processed": 0,
		"total_records_processed": 0,
		"total_valid_records":     0,
		"total_invalid_records":   0,
		"validation_success_rate": 0.0,
	}, nil
}
