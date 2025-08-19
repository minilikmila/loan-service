package services

import (
	"fmt"
	"loan-service/internal/domain/entities"
	"math"
	"sort"
	"time"
)

// RatingService handles customer rating calculation
type RatingService struct{}

// NewRatingService creates a new rating service
func NewRatingService() *RatingService {
	return &RatingService{}
}

// CalculateCustomerRating calculates a customer's rating based on transaction data
func (rs *RatingService) CalculateCustomerRating(customer entities.Customer, transactions []entities.Transaction) entities.CustomerRating {
	// Filter transactions for this customer
	customerTransactions := rs.filterTransactionsForCustomer(customer.AccountNo, transactions)

	// Generate synthetic transactions if none exist
	if len(customerTransactions) == 0 {
		customerTransactions = rs.generateSyntheticTransactions(customer)
	}

	// Calculate rating components
	countScore := rs.calculateCountScore(len(customerTransactions))
	volumeScore := rs.calculateVolumeScore(customerTransactions)
	durationScore := rs.calculateDurationScore(customerTransactions)
	stabilityScore := rs.calculateStabilityScore(customerTransactions, customer.CustomerBalance)

	// Calculate weighted rating (1-10 scale)
	rating := rs.calculateWeightedRating(countScore, volumeScore, durationScore, stabilityScore)

	return entities.CustomerRating{
		CustomerID:       customer.CustomerID,
		CustomerName:     customer.CustomerName,
		Rating:           rating,
		TransactionCount: len(customerTransactions),
		TotalVolume:      rs.calculateTotalVolume(customerTransactions),
		DurationDays:     rs.calculateDurationDays(customerTransactions),
		StabilityScore:   stabilityScore,
		Breakdown: entities.RatingBreakdown{
			CountScore:     countScore,
			VolumeScore:    volumeScore,
			DurationScore:  durationScore,
			StabilityScore: stabilityScore,
		},
	}
}

// filterTransactionsForCustomer filters transactions for a specific customer
func (rs *RatingService) filterTransactionsForCustomer(accountNo string, transactions []entities.Transaction) []entities.Transaction {
	var customerTransactions []entities.Transaction
	for _, transaction := range transactions {
		if transaction.FromAccount == accountNo {
			customerTransactions = append(customerTransactions, transaction)
		}
	}
	return customerTransactions
}

// generateSyntheticTransactions generates synthetic transactions for customers with no history
func (rs *RatingService) generateSyntheticTransactions(customer entities.Customer) []entities.Transaction {
	var transactions []entities.Transaction
	currentBalance := customer.CustomerBalance

	// Generate 3-5 synthetic transactions over the last 6 months
	numTransactions := 3 + (int(customer.CustomerBalance) % 3) // 3-5 transactions

	for i := 0; i < numTransactions; i++ {
		// Calculate transaction amount (5-15% of balance, but ensure no negative balance)
		percentage := entities.MinTransactionAmount + (float64(i) * 0.02) // 5%, 7%, 9%, 11%, 13%
		amount := currentBalance * percentage

		// Ensure we don't go below 20% of original balance
		maxAmount := currentBalance * 0.8
		if amount > maxAmount {
			amount = maxAmount
		}

		// Ensure we don't go negative
		if amount > currentBalance {
			amount = currentBalance * 0.1 // Use 10% if balance is too low
		}

		// Create transaction
		transaction := entities.Transaction{
			ID:              generateUUID(),
			FromAccount:     customer.AccountNo,
			ToAccount:       nil,
			Amount:          fmt.Sprintf("%.2f", amount),
			Remark:          stringPtr("Synthetic transaction"),
			TransactionType: "Synthetic",
			RequestID:       fmt.Sprintf("SYN%d", i+1),
			Reference:       generateUUID(),
			TransactionDate: fmt.Sprintf("%d", time.Now().AddDate(0, -i*2, 0).UnixMilli()),
			CreatedAt:       time.Now(),
		}

		transactions = append(transactions, transaction)
		currentBalance -= amount
	}

	return transactions
}

// calculateCountScore calculates score based on number of transactions
func (rs *RatingService) calculateCountScore(count int) float64 {
	// Score based on transaction count: 0-5 transactions = 1-5 points, 5+ = 5 points
	if count >= entities.MaxTransactionCount {
		return 5.0
	}
	return math.Max(entities.MinRating, float64(count))
}

// calculateVolumeScore calculates score based on total transaction volume
func (rs *RatingService) calculateVolumeScore(transactions []entities.Transaction) float64 {
	totalVolume := rs.calculateTotalVolume(transactions)

	// Score based on volume: 0-100k = 1-3 points, 100k-500k = 3-4 points, 500k+ = 4-5 points
	if totalVolume >= entities.HighTransactionVolume {
		return 5.0
	} else if totalVolume >= entities.MaxTransactionVolume {
		return 3.0 + (totalVolume-entities.MaxTransactionVolume)/200000 // 3-4 points
	} else {
		return 1.0 + (totalVolume / 50000) // 1-3 points
	}
}

// calculateDurationScore calculates score based on transaction duration
func (rs *RatingService) calculateDurationScore(transactions []entities.Transaction) float64 {
	durationDays := rs.calculateDurationDays(transactions)

	// Score based on duration: 0-30 days = 1 point, 30-90 days = 2 points, 90-180 days = 3 points, 180+ days = 4-5 points
	if durationDays >= entities.LongDurationDays {
		return 5.0
	} else if durationDays >= entities.MediumDurationDays {
		return 3.0 + float64(durationDays-entities.MediumDurationDays)/90 // 3-4 points
	} else if durationDays >= entities.ShortDurationDays {
		return 2.0 + float64(durationDays-entities.ShortDurationDays)/60 // 2-3 points
	} else {
		return 1.0
	}
}

// calculateStabilityScore calculates score based on balance stability
func (rs *RatingService) calculateStabilityScore(transactions []entities.Transaction, currentBalance float64) float64 {
	if len(transactions) == 0 {
		return 2.5 // Neutral score for no transactions
	}

	// Calculate balance variations
	var balances []float64
	runningBalance := currentBalance

	for i := len(transactions) - 1; i >= 0; i-- {
		amount := transactions[i].TransactionAmount()
		runningBalance += amount // Reverse the transaction
		balances = append(balances, runningBalance)
	}

	// Calculate coefficient of variation (lower is better)
	if len(balances) < 2 {
		return 2.5
	}

	mean := rs.calculateMean(balances)
	stdDev := rs.calculateStdDev(balances, mean)

	if mean == 0 {
		return 2.5
	}

	cv := stdDev / mean

	// Score based on coefficient of variation: 0-0.1 = 5 points, 0.1-0.3 = 3-5 points, 0.3+ = 1-3 points
	if cv <= 0.1 {
		return 5.0
	} else if cv <= 0.3 {
		return 5.0 - (cv-0.1)*10 // 5-3 points
	} else {
		return math.Max(entities.MinRating, 3.0-(cv-0.3)*5) // 3-1 points
	}
}

// calculateWeightedRating calculates the final weighted rating
func (rs *RatingService) calculateWeightedRating(countScore, volumeScore, durationScore, stabilityScore float64) float64 {
	// Weighted average using constants from the constants file
	weightedSum := countScore*entities.TransactionCountWeight +
		volumeScore*entities.TransactionVolumeWeight +
		durationScore*entities.TransactionDurationWeight +
		stabilityScore*entities.BalanceStabilityWeight

	// Scale to 1-10 range
	return math.Max(entities.MinRating, math.Min(entities.MaxRating, weightedSum*2))
}

// Helper functions
func (rs *RatingService) calculateTotalVolume(transactions []entities.Transaction) float64 {
	var total float64
	for _, transaction := range transactions {
		total += transaction.TransactionAmount()
	}
	return total
}

func (rs *RatingService) calculateDurationDays(transactions []entities.Transaction) int {
	if len(transactions) < 2 {
		return 0
	}

	// Sort by date
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].TransactionDateTime().Before(transactions[j].TransactionDateTime())
	})

	firstDate := transactions[0].TransactionDateTime()
	lastDate := transactions[len(transactions)-1].TransactionDateTime()

	return int(lastDate.Sub(firstDate).Hours() / 24)
}

func (rs *RatingService) calculateMean(values []float64) float64 {
	var sum float64
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func (rs *RatingService) calculateStdDev(values []float64, mean float64) float64 {
	var sum float64
	for _, value := range values {
		sum += math.Pow(value-mean, 2)
	}
	return math.Sqrt(sum / float64(len(values)))
}

// Helper functions for generating synthetic data
func generateUUID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func stringPtr(s string) *string {
	return &s
}
