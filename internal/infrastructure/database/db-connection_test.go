package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

func TestDatabaseConnection(t *testing.T) {
	// Database connection parameters
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "password")
	dbname := getEnv("DB_NAME", "payrol_db")
	sslmode := getEnv("DB_SSL_MODE", "disable")

	// Create connection string
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	fmt.Printf("Connecting to database: %s:%s/%s\n", host, port, dbname)

	// Connect to database
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}

	fmt.Println("✅ Successfully connected to PostgreSQL database")

	// Check if tables exist
	tables := []string{"users", "customers", "transactions", "validation_logs", "customer_ratings"}

	for _, table := range tables {
		var exists bool
		query := `SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)`

		err := db.QueryRow(query, table).Scan(&exists)
		if err != nil {
			log.Printf("❌ Error checking table %s: %v", table, err)
			continue
		}

		if exists {
			fmt.Printf("✅ Table '%s' exists\n", table)
		} else {
			fmt.Printf("❌ Table '%s' does not exist\n", table)
		}
	}

	// Check default users
	fmt.Println("\nChecking default users...")
	rows, err := db.Query("SELECT username, role FROM users")
	if err != nil {
		log.Printf("❌ Error querying users: %v", err)
	} else {
		defer rows.Close()
		userCount := 0
		for rows.Next() {
			var username, role string
			if err := rows.Scan(&username, &role); err != nil {
				log.Printf("❌ Error scanning user: %v", err)
				continue
			}
			fmt.Printf("✅ User: %s (Role: %s)\n", username, role)
			userCount++
		}
		if userCount == 0 {
			fmt.Println("❌ No users found in database")
		}
	}

	fmt.Println("\n🎉 Database connection test completed!")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
