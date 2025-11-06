package config

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"CRUD-todo-go/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Global DB connection instance
var DB *gorm.DB

// ConnectDatabase sets up the GORM connection to MySQL
func ConnectDatabase() {
	// Retrieve DB credentials from environment variables
	dbUser := getEnv("DB_USER", "user")
	dbPassword := getEnv("DB_PASSWORD", "password")
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "loan_db")
	dbCharset := getEnv("DB_CHARSET", "utf8mb4")
	dbLoc := getEnv("DB_LOC", "Local")

	// Construct the Data Source Name (DSN)
	// URL-escape the location (time zone) component
	locEscaped := url.QueryEscape(dbLoc)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=%s&timeout=10s&readTimeout=30s&writeTimeout=30s",
		dbUser, dbPassword, dbHost, dbPort, dbName, dbCharset, locEscaped)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		// Show SQL queries in debug mode
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatalf("Failed to get generic database object: %v", err)
	}

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Set connection pooling limits (best practice)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Database connection successfully established.")

	// Run migrations to create or update tables
	err = DB.AutoMigrate(&models.Loan{})
	if err != nil {
		log.Fatalf("Failed to run migrations for Loan model: %v", err)
	}
	log.Println("Database migrations complete.")
}
func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
