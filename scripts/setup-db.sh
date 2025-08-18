#!/bin/bash

# Database setup script for Salary Advance Loan Service
# This script creates the database and applies the schema

set -e

# Default database configuration
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-milaPassword}
DB_NAME=${DB_NAME:-loan-service}

echo "Setting up database for Salary Advance Loan Service..."
echo "Host: $DB_HOST"
echo "Port: $DB_PORT"
echo "User: $DB_USER"
echo "Database: $DB_NAME"

# Create database if it doesn't exist
echo "Creating database '$DB_NAME' if it doesn't exist..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d postgres -c "CREATE DATABASE $DB_NAME;" 2>/dev/null || echo "Database already exists or error occurred"

# Apply schema
echo "Applying database schema..."
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f internal/infrastructure/database/schema/001_initial_schema.sql

echo "Database setup completed successfully!"
echo ""
echo "You can now run the application with:"
echo "go run cmd/rest/main.go" 