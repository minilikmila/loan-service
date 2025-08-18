package services

import (
	"loan-service/internal/domain/entities"
	"testing"
)

func TestValidationService_ValidateCustomer(t *testing.T) {
	vs := NewValidationService()

	// Create canonical customers
	canonicalCustomers := []entities.Customer{
		{
			ID:              1,
			CustomerName:    "MEHADI ALIYE MOHAMMED",
			AccountNo:       "1050001035901",
			CustomerBalance: 282180.89,
		},
		{
			ID:              2,
			CustomerName:    "USMAN AHMED UMER",
			AccountNo:       "1050001032701",
			CustomerBalance: 45837.54,
		},
	}

	tests := []struct {
		name           string
		sampleCustomer entities.SampleCustomer
		expectedValid  bool
		expectedErrors []string
	}{
		{
			name: "Valid customer - exact match",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "1050001035901",
			},
			expectedValid:  true,
			expectedErrors: nil,
		},
		{
			name: "Valid customer - case insensitive",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "mehadi aliye mohammed",
				AccountNo:    "1050001035901",
			},
			expectedValid:  true,
			expectedErrors: nil,
		},
		{
			name: "Valid customer - with spaces",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "  MEHADI ALIYE MOHAMMED  ",
				AccountNo:    "1050001035901",
			},
			expectedValid:  true,
			expectedErrors: nil,
		},
		{
			name: "Invalid - account number does not match",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "MEHADI ALIYE MOHAMMED",
				AccountNo:    "9999999999999",
			},
			expectedValid:  false,
			expectedErrors: []string{"account number does not match"},
		},
		{
			name: "Invalid - name does not match",
			sampleCustomer: entities.SampleCustomer{
				CustomerName: "WRONG NAME",
				AccountNo:    "1050001035901",
			},
			expectedValid:  false,
			expectedErrors: []string{"name does not match"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := vs.ValidateCustomer(tt.sampleCustomer, canonicalCustomers)

			if result.Verified != tt.expectedValid {
				t.Errorf("Expected verified=%v, got %v", tt.expectedValid, result.Verified)
			}

			if len(result.Errors) != len(tt.expectedErrors) {
				t.Errorf("Expected %d errors, got %d", len(tt.expectedErrors), len(result.Errors))
			}

			for i, expectedError := range tt.expectedErrors {
				if i >= len(result.Errors) {
					t.Errorf("Expected error '%s' not found", expectedError)
					continue
				}
				if result.Errors[i] != expectedError {
					t.Errorf("Expected error '%s', got '%s'", expectedError, result.Errors[i])
				}
			}

			if result.Verified && result.NormalizedRecord == nil {
				t.Error("Expected normalized record for valid customer")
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
		{"Valid 13 digits", "1050001035901", true},
		{"Valid 10 digits", "1234567890", true},
		{"Valid 20 digits", "12345678901234567890", true},
		{"Invalid - too short", "123456789", false},
		{"Invalid - too long", "123456789012345678901", false},
		{"Invalid - contains letters", "105000103590A", false},
		{"Invalid - contains special chars", "105000103590!", false},
		{"Invalid - empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := vs.ValidateAccountNumberFormat(tt.accountNo)
			if result != tt.expectedValid {
				t.Errorf("Expected %v for account number '%s', got %v", tt.expectedValid, tt.accountNo, result)
			}
		})
	}
}

func TestValidationService_CreateBatches(t *testing.T) {
	vs := NewValidationService()

	customers := []entities.SampleCustomer{
		{CustomerName: "Customer 1", AccountNo: "123"},
		{CustomerName: "Customer 2", AccountNo: "456"},
		{CustomerName: "Customer 3", AccountNo: "789"},
		{CustomerName: "Customer 4", AccountNo: "012"},
		{CustomerName: "Customer 5", AccountNo: "345"},
	}

	batches := vs.CreateBatches(customers, 2)

	expectedBatchCount := 3 // 5 customers / 2 per batch = 3 batches
	if len(batches) != expectedBatchCount {
		t.Errorf("Expected %d batches, got %d", expectedBatchCount, len(batches))
	}

	// Check first batch
	if len(batches[0]) != 2 {
		t.Errorf("Expected first batch to have 2 customers, got %d", len(batches[0]))
	}

	// Check last batch
	if len(batches[2]) != 1 {
		t.Errorf("Expected last batch to have 1 customer, got %d", len(batches[2]))
	}
}
