package adapters

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
)

// FileServiceAdapter implements the FileService port
type FileServiceAdapter struct{}

// NewFileServiceAdapter creates a new file service adapter
func NewFileServiceAdapter() ports.FileService {
	return &FileServiceAdapter{}
}

// ReadCustomersFromJSON reads customer data from a JSON file
func (fsa *FileServiceAdapter) ReadCustomersFromJSON(filePath string) ([]entities.Customer, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open customers file: %w", err)
	}
	defer file.Close()

	var customers []entities.Customer
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&customers); err != nil {
		return nil, fmt.Errorf("failed to decode customers JSON: %w", err)
	}

	return customers, nil
}

// ReadSampleCustomersFromCSV reads sample customer data from a CSV file
func (fsa *FileServiceAdapter) ReadSampleCustomersFromCSV(filePath string) ([]entities.SampleCustomer, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sample customers file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// Validate header
	if len(header) < 2 || header[0] != "customerName" || header[1] != "accountNo" {
		return nil, fmt.Errorf("invalid CSV header format, expected: customerName,accountNo")
	}

	var customers []entities.SampleCustomer
	lineNumber := 1 // Start from 1 since we already read the header

	for {
		lineNumber++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV line %d: %w", lineNumber, err)
		}

		if len(record) < 2 {
			return nil, fmt.Errorf("invalid CSV record at line %d: insufficient fields", lineNumber)
		}

		customer := entities.SampleCustomer{
			CustomerName: record[0],
			AccountNo:    record[1],
		}

		customers = append(customers, customer)
	}

	return customers, nil
}

// ReadTransactionsFromJSON reads transaction data from a JSON file
func (fsa *FileServiceAdapter) ReadTransactionsFromJSON(filePath string) ([]entities.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open transactions file: %w", err)
	}
	defer file.Close()

	var transactions []entities.Transaction
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&transactions); err != nil {
		return nil, fmt.Errorf("failed to decode transactions JSON: %w", err)
	}

	return transactions, nil
}

// WriteValidationResults writes validation results to a JSON file
func (fsa *FileServiceAdapter) WriteValidationResults(results []entities.ValidationBatch, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create validation results file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return fmt.Errorf("failed to encode validation results: %w", err)
	}

	return nil
}

// WriteCustomerRatings writes customer ratings to a JSON file
func (fsa *FileServiceAdapter) WriteCustomerRatings(filePath string, ratings []entities.CustomerRating) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create customer ratings file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(ratings); err != nil {
		return fmt.Errorf("failed to encode customer ratings: %w", err)
	}

	return nil
}

// ValidateFileExists checks if a file exists and is readable
func (fsa *FileServiceAdapter) ValidateFileExists(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("file does not exist or is not readable: %w", err)
	}
	defer file.Close()

	// Try to get file info to ensure it's a regular file
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory, not a file: %s", filePath)
	}

	if info.Size() == 0 {
		return fmt.Errorf("file is empty: %s", filePath)
	}

	return nil
}

// GetFileSize returns the size of a file in bytes
func (fsa *FileServiceAdapter) GetFileSize(filePath string) (int64, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to get file info: %w", err)
	}
	return info.Size(), nil
}
