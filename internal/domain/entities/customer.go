package entities

import "time"

// Customer represents a customer in the domain
type Customer struct {
	ID              int       `json:"id"`
	CustomerName    string    `json:"customerName"`
	Mobile          string    `json:"mobile"`
	AccountNo       string    `json:"accountNo"`
	BranchName      string    `json:"branchName"`
	ProductName     string    `json:"productName"`
	CustomerID      string    `json:"customerId"`
	BranchCode      string    `json:"branchCode"`
	CustomerBalance float64   `json:"customerBalance"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// CustomerRating represents a customer's calculated rating
type CustomerRating struct {
	CustomerID       string          `json:"customerId"`
	CustomerName     string          `json:"customerName"`
	Rating           float64         `json:"rating"`
	TransactionCount int             `json:"transactionCount"`
	TotalVolume      float64         `json:"totalVolume"`
	DurationDays     int             `json:"durationDays"`
	StabilityScore   float64         `json:"stabilityScore"`
	Breakdown        RatingBreakdown `json:"breakdown"`
}

// RatingBreakdown shows how the rating was calculated
type RatingBreakdown struct {
	CountScore     float64 `json:"countScore"`
	VolumeScore    float64 `json:"volumeScore"`
	DurationScore  float64 `json:"durationScore"`
	StabilityScore float64 `json:"stabilityScore"`
}
