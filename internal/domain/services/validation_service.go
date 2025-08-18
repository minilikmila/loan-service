package services

import (
	"loan-service/internal/domain/entities"
	"strings"
)

// ValidationService handles customer validation logic
type ValidationService struct{}

// NewValidationService creates a new validation service
func NewValidationService() *ValidationService {
	return &ValidationService{}
}

// ValidateCustomer validates a sample customer against the canonical customer list
func (vs *ValidationService) ValidateCustomer(sampleCustomer entities.SampleCustomer, canonicalCustomers []entities.Customer) entities.ValidationResult {
	result := entities.ValidationResult{
		RecordIndex: 0, // Will be set by caller
		Verified:    false,
		Errors:      []string{},
	}

	// Find matching customer by account number
	var matchingCustomer *entities.Customer
	for _, customer := range canonicalCustomers {
		if customer.AccountNo == sampleCustomer.AccountNo {
			matchingCustomer = &customer
			break
		}
	}

	// Check if account number exists
	if matchingCustomer == nil {
		result.Errors = append(result.Errors, "account number does not match")
		return result
	}

	// Check if name matches (case-insensitive, trimmed)
	normalizedSampleName := strings.TrimSpace(strings.ToUpper(sampleCustomer.CustomerName))
	normalizedCanonicalName := strings.TrimSpace(strings.ToUpper(matchingCustomer.CustomerName))

	if normalizedSampleName != normalizedCanonicalName {
		result.Errors = append(result.Errors, "name does not match")
		return result
	}

	// If we reach here, validation passed
	result.Verified = true
	result.NormalizedRecord = matchingCustomer

	return result
}

// ValidateAccountNumberFormat validates the format of an account number
func (vs *ValidationService) ValidateAccountNumberFormat(accountNo string) bool {
	// Account number should be numeric and have a reasonable length
	if len(accountNo) < 10 || len(accountNo) > 20 {
		return false
	}

	// Check if all characters are digits
	for _, char := range accountNo {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

// CreateBatches splits customers into batches for processing
func (vs *ValidationService) CreateBatches(customers []entities.SampleCustomer, batchSize int) [][]entities.SampleCustomer {
	var batches [][]entities.SampleCustomer

	for i := 0; i < len(customers); i += batchSize {
		end := i + batchSize
		if end > len(customers) {
			end = len(customers)
		}
		batches = append(batches, customers[i:end])
	}

	return batches
}
