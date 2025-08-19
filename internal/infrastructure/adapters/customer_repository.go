package adapters

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"loan-service/internal/domain/entities"
	"loan-service/internal/domain/ports"
	db "loan-service/internal/infrastructure/database/generated"
	"strconv"
	"time"

	"github.com/sqlc-dev/pqtype"
)

const (
	// DefaultTimeout is the default context timeout for database operations
	DefaultTimeout = 30 * time.Second
	// FloatPrecision is the precision for float formatting
	FloatPrecision = "%.2f"
)

// CustomerRepositoryAdapter implements the CustomerRepository port
type CustomerRepositoryAdapter struct {
	db      *sql.DB
	queries *db.Queries
}

// NewCustomerRepositoryAdapter creates a new customer repository adapter
func NewCustomerRepositoryAdapter(dbConn *sql.DB) ports.CustomerRepository {
	return &CustomerRepositoryAdapter{
		db:      dbConn,
		queries: db.New(dbConn),
	}
}

// SaveCustomer saves a customer to the database
func (cra *CustomerRepositoryAdapter) SaveCustomer(customer entities.Customer) error {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	params := db.CreateCustomerParams{
		CustomerName:    customer.CustomerName,
		Mobile:          customer.Mobile,
		AccountNo:       customer.AccountNo,
		BranchName:      customer.BranchName,
		ProductName:     customer.ProductName,
		CustomerID:      customer.CustomerID,
		BranchCode:      customer.BranchCode,
		CustomerBalance: fmt.Sprintf(FloatPrecision, customer.CustomerBalance),
		CreatedAt:       sql.NullTime{Time: customer.CreatedAt, Valid: true},
		UpdatedAt:       sql.NullTime{Time: customer.UpdatedAt, Valid: true},
	}

	_, err := cra.queries.CreateCustomer(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create customer: %w", err)
	}
	return nil
}

// GetCustomerByAccountNo retrieves a customer by account number
func (cra *CustomerRepositoryAdapter) GetCustomerByAccountNo(accountNo string) (*entities.Customer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	customer, err := cra.queries.GetCustomerByAccountNo(ctx, accountNo)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer by account number %s: %w", accountNo, err)
	}

	balance, err := strconv.ParseFloat(customer.CustomerBalance, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse customer balance: %w", err)
	}

	return &entities.Customer{
		ID:              int(customer.ID),
		CustomerName:    customer.CustomerName,
		Mobile:          customer.Mobile,
		AccountNo:       customer.AccountNo,
		BranchName:      customer.BranchName,
		ProductName:     customer.ProductName,
		CustomerID:      customer.CustomerID,
		BranchCode:      customer.BranchCode,
		CustomerBalance: balance,
		CreatedAt:       customer.CreatedAt.Time,
		UpdatedAt:       customer.UpdatedAt.Time,
	}, nil
}

// GetAllCustomers retrieves all customers
func (cra *CustomerRepositoryAdapter) GetAllCustomers() ([]entities.Customer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	customers, err := cra.queries.GetAllCustomers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all customers: %w", err)
	}

	var result []entities.Customer
	for _, customer := range customers {
		balance, err := strconv.ParseFloat(customer.CustomerBalance, 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse customer balance for customer %s: %w", customer.CustomerID, err)
		}

		result = append(result, entities.Customer{
			ID:              int(customer.ID),
			CustomerName:    customer.CustomerName,
			Mobile:          customer.Mobile,
			AccountNo:       customer.AccountNo,
			BranchName:      customer.BranchName,
			ProductName:     customer.ProductName,
			CustomerID:      customer.CustomerID,
			BranchCode:      customer.BranchCode,
			CustomerBalance: balance,
			CreatedAt:       customer.CreatedAt.Time,
			UpdatedAt:       customer.UpdatedAt.Time,
		})
	}

	return result, nil
}

// SaveValidationResult saves a validation result
func (cra *CustomerRepositoryAdapter) SaveValidationResult(result entities.ValidationResult) error {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	// Marshal errors to JSON
	errorsJSON, err := json.Marshal(result.Errors)
	if err != nil {
		return fmt.Errorf("failed to marshal errors: %w", err)
	}

	// Create NullRawMessage for errors
	errorsNullRawMessage := pqtype.NullRawMessage{RawMessage: errorsJSON, Valid: true}

	// Create NullRawMessage for normalized record
	var normalizedRecordJSON pqtype.NullRawMessage
	if result.NormalizedRecord != nil {
		normalizedRecordData, err := json.Marshal(result.NormalizedRecord)
		if err != nil {
			return fmt.Errorf("failed to marshal normalized record: %w", err)
		}
		normalizedRecordJSON = pqtype.NullRawMessage{RawMessage: normalizedRecordData, Valid: true}
	}

	// Prepare parameters for the database query
	params := db.CreateValidationResultParams{
		BatchID:          result.BatchID,
		RecordIndex:      int32(result.RecordIndex),
		Verified:         result.Verified,
		Errors:           errorsNullRawMessage,
		NormalizedRecord: normalizedRecordJSON,
	}

	// Execute the query
	_, err = cra.queries.CreateValidationResult(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create validation result: %w", err)
	}
	return nil
}

// GetValidationResults retrieves validation results for a batch
func (cra *CustomerRepositoryAdapter) GetValidationResults(batchID string) ([]entities.ValidationResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	results, err := cra.queries.GetValidationResults(ctx, batchID)
	if err != nil {
		return nil, fmt.Errorf("failed to get validation results for batch %s: %w", batchID, err)
	}

	var validationResults []entities.ValidationResult
	for _, result := range results {
		var errors []string
		if result.Errors.RawMessage != nil {
			if err := json.Unmarshal(result.Errors.RawMessage, &errors); err != nil {
				return nil, fmt.Errorf("failed to unmarshal errors: %w", err)
			}
		}

		var normalizedRecord *entities.Customer
		if result.NormalizedRecord.RawMessage != nil {
			normalizedRecord = &entities.Customer{}
			if err := json.Unmarshal(result.NormalizedRecord.RawMessage, normalizedRecord); err != nil {
				return nil, fmt.Errorf("failed to unmarshal normalized record: %w", err)
			}
		}

		validationResults = append(validationResults, entities.ValidationResult{
			RecordIndex:      int(result.RecordIndex),
			Verified:         result.Verified,
			Errors:           errors,
			NormalizedRecord: normalizedRecord,
		})
	}

	return validationResults, nil
}

// SaveCustomerRating saves a customer rating
func (cra *CustomerRepositoryAdapter) SaveCustomerRating(rating entities.CustomerRating) error {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	breakdownJSON, err := json.Marshal(rating.Breakdown)
	if err != nil {
		return fmt.Errorf("failed to marshal breakdown: %w", err)
	}

	params := db.CreateCustomerRatingParams{
		CustomerID:       rating.CustomerID,
		CustomerName:     rating.CustomerName,
		Rating:           fmt.Sprintf(FloatPrecision, rating.Rating),
		TransactionCount: int32(rating.TransactionCount),
		TotalVolume:      fmt.Sprintf(FloatPrecision, rating.TotalVolume),
		DurationDays:     int32(rating.DurationDays),
		StabilityScore:   fmt.Sprintf(FloatPrecision, rating.StabilityScore),
		Breakdown:        breakdownJSON,
	}

	_, err = cra.queries.CreateCustomerRating(ctx, params)
	if err != nil {
		return fmt.Errorf("failed to create customer rating: %w", err)
	}
	return nil
}

// GetCustomerRating retrieves a customer rating
func (cra *CustomerRepositoryAdapter) GetCustomerRating(customerID string) (*entities.CustomerRating, error) {
	ctx, cancel := context.WithTimeout(context.Background(), DefaultTimeout)
	defer cancel()

	rating, err := cra.queries.GetCustomerRating(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get customer rating for customer %s: %w", customerID, err)
	}

	var breakdown entities.RatingBreakdown
	if err := json.Unmarshal(rating.Breakdown, &breakdown); err != nil {
		return nil, fmt.Errorf("failed to unmarshal breakdown: %w", err)
	}

	ratingValue, err := strconv.ParseFloat(rating.Rating, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse rating value: %w", err)
	}

	totalVolume, err := strconv.ParseFloat(rating.TotalVolume, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse total volume: %w", err)
	}

	stabilityScore, err := strconv.ParseFloat(rating.StabilityScore, 64)
	if err != nil {
		return nil, fmt.Errorf("failed to parse stability score: %w", err)
	}

	return &entities.CustomerRating{
		CustomerID:       rating.CustomerID,
		CustomerName:     rating.CustomerName,
		Rating:           ratingValue,
		TransactionCount: int(rating.TransactionCount),
		TotalVolume:      totalVolume,
		DurationDays:     int(rating.DurationDays),
		StabilityScore:   stabilityScore,
		Breakdown:        breakdown,
	}, nil
}
