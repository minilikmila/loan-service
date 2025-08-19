package handlers

import (
	"loan-service/internal/application/services"
	"loan-service/internal/domain/state"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CustomerHandler handles customer-related HTTP requests
type CustomerHandler struct {
	customerService *services.CustomerService
	logger          state.Logger
}

// NewCustomerHandler creates a new customer handler
func NewCustomerHandler(customerService *services.CustomerService, logger state.Logger) *CustomerHandler {
	return &CustomerHandler{
		customerService: customerService,
		logger:          logger,
	}
}

// ProcessValidation handles customer validation requests
func (ch *CustomerHandler) ProcessValidation(c *gin.Context) {
	ch.logger.Info("Processing customer validation")
	// Get file paths from request body or query parameters
	customersFile := "data/customers.json"                         // c.Query("customers_file")
	sampleCustomersFile := "data/sample_customers_with_errors.csv" // c.Query("sample_customers_file")
	transactionsFile := "data/transactions.json"                   // c.Query("transactions_file")

	if customersFile == "" || sampleCustomersFile == "" || transactionsFile == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "All file paths are required"})
		return
	}

	// Process validation
	results, err := ch.customerService.ProcessCustomerValidation(
		customersFile,
		sampleCustomersFile,
		transactionsFile,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Validation completed successfully",
		"results": results,
	})
}

// CalculateRatings handles customer rating calculation requests
func (ch *CustomerHandler) CalculateRatings(c *gin.Context) {
	ch.logger.Info("Calculating customer ratings")
	transactionsFile := "data/transactions.json" // c.Query("transactions_file")
	if transactionsFile == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Transactions file path is required"})
		return
	}

	// Calculate ratings
	ratings, err := ch.customerService.CalculateCustomerRatings(transactionsFile)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Ratings calculated successfully",
		"ratings": ratings,
	})
}

// GetCustomerRating retrieves a specific customer's rating
func (ch *CustomerHandler) GetCustomerRating(c *gin.Context) {
	customerID := c.Param("customerId")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Customer ID is required"})
		return
	}

	rating, err := ch.customerService.GetCustomerRating(customerID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer rating not found"})
		return
	}

	c.JSON(http.StatusOK, rating)
}

// GetValidationResults retrieves validation results for a batch
func (ch *CustomerHandler) GetValidationResults(c *gin.Context) {
	batchID := c.Param("batchId")
	if batchID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Batch ID is required"})
		return
	}

	results, err := ch.customerService.GetValidationResults(batchID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Validation results not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"batch_id": batchID,
		"results":  results,
	})
}
