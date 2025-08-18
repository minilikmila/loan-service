package services

import (
	"fmt"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	"loan-service/internal/domain/services"
	"time"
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
	batches := cs.validationSvc.CreateBatches(sampleCustomers, 10)
	var validationBatches []entities.ValidationBatch

	// Process each batch
	for i, batch := range batches {

		batchID := fmt.Sprintf("batch_%d", i+1)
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
	var results []entities.ValidationResult
	validCount := 0
	invalidCount := 0
	var errorDetails string

	// Validate each customer in the batch
	for i, customer := range customers {
		result := cs.validationSvc.ValidateCustomer(customer, canonicalCustomers)
		result.RecordIndex = i
		result.BatchID = batchID

		// Save validation result
		if err := cs.customerRepo.SaveValidationResult(result); err != nil {
			// Log error but continue processing
			fmt.Printf("Failed to save validation result: %v\n", err)
		}

		// Save verified customers to database
		if result.Verified && result.NormalizedRecord != nil {
			customer := *result.NormalizedRecord
			customer.CreatedAt = time.Now()
			customer.UpdatedAt = time.Now()

			if err := cs.customerRepo.SaveCustomer(customer); err != nil {
				fmt.Printf("Failed to save customer: %v\n", err)
			} else {
				validCount++
			}
		} else {
			invalidCount++
			if errorDetails == "" {
				errorDetails = fmt.Sprintf("Batch contains invalid records: %s", result.Errors[0])
			}
		}

		results = append(results, result)
	}

	return entities.ValidationBatch{
		BatchID:        batchID,
		TotalRecords:   len(customers),
		ValidRecords:   validCount,
		InvalidRecords: invalidCount,
		Results:        results,
		HasErrors:      invalidCount > 0,
		ErrorDetails:   errorDetails,
	}
}

// CalculateCustomerRatings calculates ratings for all customers
func (cs *CustomerService) CalculateCustomerRatings(transactionsFilePath string) ([]entities.CustomerRating, error) {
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
