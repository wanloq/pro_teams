package storage

import (
    "database/sql"
    "fmt"
    "log"
    "os"

    _ "github.com/lib/pq" // PostgreSQL driver
)

var db *sql.DB

// InitializeDatabase sets up the database connection
func InitializeDatabase() {
    var err error
    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASSWORD"),
        os.Getenv("DB_NAME"),
    )

    db, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatalf("Failed to connect to the database: %v", err)
    }

    if err = db.Ping(); err != nil {
        log.Fatalf("Failed to ping the database: %v", err)
    }

    log.Println("Database connection established")
}

// GetDB returns the database connection
func GetDB() *sql.DB {
    return db
}

// CloseDatabase closes the database connection
func CloseDatabase() {
    if err := db.Close(); err != nil {
        log.Fatalf("Failed to close the database: %v", err)
    }
}