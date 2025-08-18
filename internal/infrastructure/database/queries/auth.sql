-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: CreateUser :one
INSERT INTO users (username, password, role, created_at, updated_at) 
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: UpdateUser :one
UPDATE users SET 
    username = $2, 
    password = $3, 
    role = $4, 
    updated_at = $5 
WHERE id = $1 RETURNING *;

-- name: GetLoginAttempts :one
SELECT attempts FROM login_attempts WHERE username = $1;

-- name: IncrementLoginAttempts :exec
INSERT INTO login_attempts (username, attempts, last_attempt) 
VALUES ($1, 1, CURRENT_TIMESTAMP)
ON CONFLICT (username) DO UPDATE SET 
    attempts = login_attempts.attempts + 1,
    last_attempt = CURRENT_TIMESTAMP;

-- name: ResetLoginAttempts :exec
UPDATE login_attempts SET attempts = 0, last_attempt = CURRENT_TIMESTAMP 
WHERE username = $1; 