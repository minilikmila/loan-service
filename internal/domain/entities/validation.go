package entities

// ValidationResult represents the result of validating a customer record
type ValidationResult struct {
	RecordIndex      int       `json:"record_index"`
	Verified         bool      `json:"verified"`
	Errors           []string  `json:"errors"`
	BatchID          string    `json:"batch_id"`
	NormalizedRecord *Customer `json:"normalized_record,omitempty"`
}

// ValidationBatch represents a batch of validation results
type ValidationBatch struct {
	BatchID        string             `json:"batch_id"`
	TotalRecords   int                `json:"total_records"`
	ValidRecords   int                `json:"valid_records"`
	InvalidRecords int                `json:"invalid_records"`
	Results        []ValidationResult `json:"results"`
	HasErrors      bool               `json:"has_errors"`
	ErrorDetails   string             `json:"error_details,omitempty"`
}

// SampleCustomer represents a customer from the sample data
type SampleCustomer struct {
	CustomerName string `json:"customerName"`
	AccountNo    string `json:"accountNo"`
}
