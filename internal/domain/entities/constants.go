package entities

import "time"

// Validation constants
const (
	// MinAccountNumberLength is the minimum length for account numbers
	MinAccountNumberLength = 10
	// MaxAccountNumberLength is the maximum length for account numbers
	MaxAccountNumberLength = 20
)

// Rating constants
const (
	// MinRating is the minimum possible rating
	MinRating = 1.0
	// MaxRating is the maximum possible rating
	MaxRating = 10.0

	// Rating weights for different factors
	TransactionCountWeight    = 0.25 // 25%
	TransactionVolumeWeight   = 0.30 // 30%
	TransactionDurationWeight = 0.25 // 25%
	BalanceStabilityWeight    = 0.20 // 20%

	// Transaction count thresholds
	MinTransactionCount = 0
	MaxTransactionCount = 5

	// Transaction volume thresholds (in currency units)
	MinTransactionVolume  = 0.0
	MaxTransactionVolume  = 100000.0
	HighTransactionVolume = 500000.0

	// Transaction duration thresholds (in days)
	MinDurationDays    = 0
	ShortDurationDays  = 30
	MediumDurationDays = 90
	LongDurationDays   = 180
)

// Time constants
const (
	// DefaultTransactionPeriod is the default period for synthetic transactions
	DefaultTransactionPeriod = 6 * 30 * 24 * time.Hour // 6 months
	// MinTransactionAmount is the minimum transaction amount as percentage of balance
	MinTransactionAmount = 0.05 // 5%
	// MaxTransactionAmount is the maximum transaction amount as percentage of balance
	MaxTransactionAmount = 0.15 // 15%
)

// UserRole represents user roles
const (
	RoleAdmin    = "admin"
	RoleUploader = "uploader"
)
