package services

import (
	"loan-service/internal/domain/entities"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidationService_ValidateCustomer(t *testing.T) {
	// Setup test data
	canonicalCustomers := []entities.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			CustomerID:   "10359",
		},
		{
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "1050001032701",
			CustomerID:   "10327",
		},
	}

	vs := NewValidationService()

	tests := []struct {
		name           string
		sampleCustomer entities.SampleCustomer
		expectedValid  bool
		expectedErrors []string
	}{
		{
			name: "valid customer - exact match",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "1050001035901",
			},
			expectedValid:  true,
			expectedErrors: []string{},
		},
		{
			name: "valid customer - case insensitive",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "mehadi aliye mohammed",
				AccountNo:    "1050001035901",
			},
			expectedValid:  true,
			expectedErrors: []string{},
		},
		{
			name: "valid customer - with whitespace",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "  MEHADI ALIYE MOHAMMED  ",
				AccountNo:    "1050001035901",
			},
			expectedValid:  true,
			expectedErrors: []string{},
		},
		{
			name: "invalid account number - non-numeric",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "ABC123456789",
			},
			expectedValid:  false,
			expectedErrors: []string{"account number format is invalid"},
		},
		{
			name: "invalid account number - too short",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "123456789",
			},
			expectedValid:  false,
			expectedErrors: []string{"account number format is invalid"},
		},
		{
			name: "invalid account number - too long",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "123456789012345678901",
			},
			expectedValid:  false,
			expectedErrors: []string{"account number format is invalid"},
		},
		{
			name: "invalid account number - does not exist",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "9999999999999",
			},
			expectedValid:  false,
			expectedErrors: []string{"account number does not exist in canonical list"},
		},
		{
			name: "invalid name - does not match",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "INVALID CUSTOMER NAME",
				AccountNo:    "1050001035901",
			},
			expectedValid:  false,
			expectedErrors: []string{"name does not match canonical record"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := vs.ValidateCustomer(tt.sampleCustomer, canonicalCustomers)

			assert.Equal(t, tt.expectedValid, result.Verified)
			assert.ElementsMatch(t, tt.expectedErrors, result.Errors)

			if tt.expectedValid {
				assert.NotNil(t, result.NormalizedRecord)
				assert.Equal(t, tt.sampleCustomer.AccountNo, result.NormalizedRecord.AccountNo)
			} else {
				assert.Nil(t, result.NormalizedRecord)
			}
		})
	}
}

func TestValidationService_ValidateAccountNumberFormat(t *testing.T) {
	vs := NewValidationService()

	tests := []struct {
		name          string
		accountNo     string
		expectedValid bool
	}{
		{"valid 10 digits", "1234567890", true},
		{"valid 15 digits", "123456789012345", true},
		{"valid 20 digits", "12345678901234567890", true},
		{"too short 9 digits", "123456789", false},
		{"too long 21 digits", "123456789012345678901", false},
		{"contains letters", "ABC123456789", false},
		{"contains special chars", "123-456-789", false},
		{"empty string", "", false},
		{"mixed alphanumeric", "123ABC456", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := vs.ValidateAccountNumberFormat(tt.accountNo)
			assert.Equal(t, tt.expectedValid, result)
		})
	}
}

func TestValidationService_CreateBatches(t *testing.T) {
	vs := NewValidationService()

	customers := []entities.SampleCustomer{
		{CustomerName: "Customer1", AccountNo: "1234567890"},
		{CustomerName: "Customer2", AccountNo: "1234567891"},
		{CustomerName: "Customer3", AccountNo: "1234567892"},
		{CustomerName: "Customer4", AccountNo: "1234567893"},
		{CustomerName: "Customer5", AccountNo: "1234567894"},
	}

	tests := []struct {
		name      string
		batchSize int
		expected  int
	}{
		{"batch size 2", 2, 3},   // 2, 2, 1
		{"batch size 3", 3, 2},   // 3, 2
		{"batch size 5", 5, 1},   // 5
		{"batch size 10", 10, 1}, // 5
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			batches := vs.CreateBatches(customers, tt.batchSize)
			assert.Len(t, batches, tt.expected)

			// Verify total customers across all batches
			totalCustomers := 0
			for _, batch := range batches {
				totalCustomers += len(batch)
			}
			assert.Equal(t, len(customers), totalCustomers)
		})
	}
}

func TestValidationService_ValidateBatch(t *testing.T) {
	vs := NewValidationService()

	canonicalCustomers := []entities.Customer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
			CustomerID:   "10359",
		},
		{
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "1050001032701",
			CustomerID:   "10327",
		},
	}

	sampleBatch := []entities.SampleCustomer{
		{
			CustomerName: "MEHADI ALIYE MOHAMMED",
			AccountNo:    "1050001035901",
		},
		{
			CustomerName: "INVALID NAME",
			AccountNo:    "1050001032701",
		},
		{
			CustomerName: "USMAN AHMED UMER",
			AccountNo:    "ABC123456789",
		},
	}

	batch := vs.ValidateBatch(sampleBatch, canonicalCustomers)

	assert.Equal(t, 3, batch.TotalRecords)
	assert.Equal(t, 1, batch.ValidRecords)
	assert.Equal(t, 2, batch.InvalidRecords)
	assert.True(t, batch.HasErrors)
	assert.Contains(t, batch.ErrorDetails, "name does not match")
	assert.Len(t, batch.Results, 3)

	// Check individual results
	assert.True(t, batch.Results[0].Verified)
	assert.False(t, batch.Results[1].Verified)
	assert.False(t, batch.Results[2].Verified)
}
