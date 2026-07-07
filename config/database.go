package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	maxAttempts = 3
	retryDelay  = 5 * time.Second
)

// ConnectDatabase loads environment variables, then connects to PostgreSQL
// using GORM with a retry mechanism (3 attempts, 5s delay between attempts).
// It returns the *gorm.DB instance, or an error if all attempts fail.
func ConnectDatabase() (*gorm.DB, error) {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: could not load .env file, relying on OS env: %v", err)
	}

	dsn := buildDSN()

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		log.Printf("connecting to database (attempt %d/%d)...", attempt, maxAttempts)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:         logger.Default.LogMode(logger.Warn),
			TranslateError: true,
		})
		if err == nil {
			log.Println("database connected successfully")
			return db, nil
		}
		log.Printf("attempt %d/%d failed: %v", attempt, maxAttempts, err)
		if attempt < maxAttempts {
			log.Printf("retrying in %v...", retryDelay)
			time.Sleep(retryDelay)
		}
	}

	return nil, fmt.Errorf("failed to connect to database after %d attempts: %w", maxAttempts, err)
}

// buildDSN assembles a PostgreSQL DSN from environment variables.
func buildDSN() string {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")

	if sslmode == "" {
		sslmode = "disable"
	}

	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		host, port, user, password, dbname, sslmode,
	)
}
