package db

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/halldorstefans/tala/internal/config"
)

var db *sql.DB

func InitDB(config *config.Config) error {
	var err error
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Database.Host,
		config.Database.Port,
		config.Database.User,
		config.Database.Password,
		config.Database.DBName,
		config.Database.SSLMode,
	)
	db, err = sql.Open(config.Database.Type, connStr)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("error connecting to the database: %w", err)
	}

	fmt.Println("Database connection established")
	return nil
}

func GetDB() *sql.DB {
	return db
}

func CloseDB() {
	if err := db.Close(); err != nil {
		log.Fatalf("Error closing the database: %v", err)
	}
	fmt.Println("Database connection closed")
}
