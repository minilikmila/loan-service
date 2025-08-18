-- name: CreateCustomer :one
INSERT INTO customers (
    customer_name, mobile, account_no, branch_name, product_name, 
    customer_id, branch_code, customer_balance, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetCustomerByAccountNo :one
SELECT * FROM customers WHERE account_no = $1;

-- name: GetAllCustomers :many
SELECT * FROM customers ORDER BY id;

-- name: CreateValidationResult :one
INSERT INTO validation_results (
    batch_id, record_index, verified, errors, normalized_record
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetValidationResults :many
SELECT * FROM validation_results WHERE batch_id = $1 ORDER BY record_index;

-- name: CreateCustomerRating :one
INSERT INTO customer_ratings (
    customer_id, customer_name, rating, transaction_count, total_volume,
    duration_days, stability_score, breakdown
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) ON CONFLICT (customer_id) DO UPDATE SET
    customer_name = EXCLUDED.customer_name,
    rating = EXCLUDED.rating,
    transaction_count = EXCLUDED.transaction_count,
    total_volume = EXCLUDED.total_volume,
    duration_days = EXCLUDED.duration_days,
    stability_score = EXCLUDED.stability_score,
    breakdown = EXCLUDED.breakdown,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: GetCustomerRating :one
SELECT * FROM customer_ratings WHERE customer_id = $1; 