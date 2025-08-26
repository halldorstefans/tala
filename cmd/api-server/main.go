package main

import (
	"log"

	"github.com/halldorstefans/tala/internal"

	_ "github.com/lib/pq"           // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

func main() {
	config := internal.GetConfigFromEnv()

	server, err := internal.NewServer(config)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}
	defer server.Close()

	log.Printf("Vehicle API Telemetry Server starting...")
	log.Printf("Database: %s", config.DatabaseType)

	if err := server.Run(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
