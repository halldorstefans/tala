package main

import (
	"log"

	_ "github.com/lib/pq"           // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

func main() {
	config := getConfigFromEnv()

	server, err := NewServer(config)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}
	defer server.Close()

	log.Printf("Vehicle Telemetry Server starting...")
	log.Printf("Database: %s", config.DatabaseType)
	log.Printf("MQTT Broker: %s", config.MQTTBroker)
	log.Printf("MQTT Topic: %s", config.MQTTTopic)

	if err := server.Run(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
