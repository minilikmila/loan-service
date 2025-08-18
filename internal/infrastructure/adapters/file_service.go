package adapters

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	"os"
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
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var customers []entities.Customer
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&customers); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	return customers, nil
}

// ReadSampleCustomersFromCSV reads sample customer data from a CSV file
func (fsa *FileServiceAdapter) ReadSampleCustomersFromCSV(filePath string) ([]entities.SampleCustomer, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	var customers []entities.SampleCustomer

	// Skip header row
	for i, record := range records {
		if i == 0 {
			continue
		}

		if len(record) >= 2 {
			customer := entities.SampleCustomer{
				CustomerName: record[0],
				AccountNo:    record[1],
			}
			customers = append(customers, customer)
		}
	}

	return customers, nil
}

// ReadTransactionsFromJSON reads transaction data from a JSON file
func (fsa *FileServiceAdapter) ReadTransactionsFromJSON(filePath string) ([]entities.Transaction, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var transactions []entities.Transaction
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&transactions); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %w", err)
	}

	return transactions, nil
}

// WriteValidationResults writes validation results to a JSON file
func (fsa *FileServiceAdapter) WriteValidationResults(results []entities.ValidationBatch, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}
