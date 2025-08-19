package services

import (
	"loan-service/internal/domain/entities"
	"loan-service/pkg/utils"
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

	// First, validate account number format
	if !vs.ValidateAccountNumberFormat(sampleCustomer.AccountNo) {
		result.Errors = append(result.Errors, "account number format is invalid")
		return result
	}

	// Find matching customer by account number
	var matchingCustomer *entities.Customer
	for _, customer := range canonicalCustomers {
		if customer.AccountNo == sampleCustomer.AccountNo {
			matchingCustomer = &customer
			break
		}
	}

	// Check if account number exists in canonical list
	if matchingCustomer == nil {
		result.Errors = append(result.Errors, "account number does not exist in canonical list")
		return result
	}

	// Check if name matches (case-insensitive, trimmed)
	normalizedSampleName := utils.NormalizeString(sampleCustomer.CustomerName)
	normalizedCanonicalName := utils.NormalizeString(matchingCustomer.CustomerName)

	if normalizedSampleName != normalizedCanonicalName {
		result.Errors = append(result.Errors, "name does not match canonical record")
		return result
	}

	// If we reach here, validation passed
	result.Verified = true
	result.NormalizedRecord = matchingCustomer

	return result
}

// ValidateAccountNumberFormat validates the format of an account number
func (vs *ValidationService) ValidateAccountNumberFormat(accountNo string) bool {
	// Use constants from the constants file
	if !utils.IsValidLength(accountNo, entities.MinAccountNumberLength, entities.MaxAccountNumberLength) {
		return false
	}

	// Check if all characters are digits
	if !utils.IsNumeric(accountNo) {
		return false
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

// ValidateBatch validates a batch of customers and returns batch-level information
func (vs *ValidationService) ValidateBatch(batch []entities.SampleCustomer, canonicalCustomers []entities.Customer) entities.ValidationBatch {
	var results []entities.ValidationResult
	validCount := 0
	invalidCount := 0
	var errorDetails string

	for i, customer := range batch {
		result := vs.ValidateCustomer(customer, canonicalCustomers)
		result.RecordIndex = i

		if result.Verified {
			validCount++
		} else {
			invalidCount++
			if errorDetails == "" && len(result.Errors) > 0 {
				errorDetails = result.Errors[0]
			}
		}

		results = append(results, result)
	}

	return entities.ValidationBatch{
		TotalRecords:   len(batch),
		ValidRecords:   validCount,
		InvalidRecords: invalidCount,
		Results:        results,
		HasErrors:      invalidCount > 0,
		ErrorDetails:   errorDetails,
	}
}
