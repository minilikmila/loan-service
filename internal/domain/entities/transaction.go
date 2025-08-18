package entities

import (
	"fmt"
	"time"
)

// Transaction represents a financial transaction
type Transaction struct {
	ID                  string    `json:"id"`
	FromAccount         string    `json:"fromAccount"`
	ToAccount           *string   `json:"toAccount"`
	Amount              string    `json:"amount"`
	Remark              *string   `json:"remark"`
	TransactionType     string    `json:"transactionType"`
	RequestID           string    `json:"requestId"`
	Reference           string    `json:"reference"`
	ThirdPartyReference *string   `json:"thirdPartyReference"`
	InstitutionID       *string   `json:"institutionId"`
	ClearedBalance      *string   `json:"clearedBalance"`
	TransactionDate     string    `json:"transactionDate"`
	BillerID            *string   `json:"billerId"`
	CreatedAt           time.Time `json:"createdAt"`
}

// TransactionAmount returns the transaction amount as float64
func (t *Transaction) TransactionAmount() float64 {
	amount, _ := parseFloat(t.Amount)
	return amount
}

// TransactionDateTime returns the transaction date as time.Time
func (t *Transaction) TransactionDateTime() time.Time {
	timestamp, _ := parseInt64(t.TransactionDate)
	return time.Unix(timestamp/1000, 0)
}

// Helper functions for parsing
func parseFloat(s string) (float64, error) {
	var result float64
	_, err := fmt.Sscanf(s, "%f", &result)
	return result, err
}

func parseInt64(s string) (int64, error) {
	var result int64
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}
