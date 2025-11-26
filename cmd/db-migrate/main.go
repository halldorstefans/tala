package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/halldorstefans/tala/internal/config"
	"github.com/halldorstefans/tala/internal/db"
	_ "github.com/lib/pq"
)

func main() {
	//TODO: Use golang-migrate or similar for prod migrations?
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	if err := db.InitDB(cfg); err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.CloseDB()

	sqlDB := db.GetDB()
	// Run migrations
	if err := runMigrations(sqlDB); err != nil {
		log.Fatalf("Error running migrations: %v", err)
	}

	fmt.Println("Migrations applied successfully!")
}

func runMigrations(db *sql.DB) error {
	migrationPath := filepath.Join("migrations", "001_init.sql")
	migrationBytes, err := os.ReadFile(migrationPath)
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}
	migrationSQL := string(migrationBytes)
	// Split and execute each statement individually for multi-statement SQL
	/*
		statements := strings.Split(migrationSQL, ";")
		for _, stmt := range statements {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			_, err := db.Exec(stmt)
			if err != nil {
				return fmt.Errorf("migration failed on statement: %s\nerror: %w", stmt, err)
			}
		}
	*/
	_, err = db.Exec(migrationSQL)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}
	return nil
}
