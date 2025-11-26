package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/halldorstefans/tala/internal/auth"
	"github.com/halldorstefans/tala/internal/config"
	"github.com/halldorstefans/tala/internal/db"
	"github.com/halldorstefans/tala/internal/server"

	_ "github.com/lib/pq" // PostgreSQL driver
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	log.Printf("Loaded config: %s", cfg.SafeString())

	auth.SetJWTSecret(cfg.JWTSecret)

	if err := db.InitDB(cfg); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	defer db.CloseDB()

	serverHandler := server.SetupRoutes(cfg)
	log.Printf("Server started on %d...", cfg.Server.Port)

	if err := http.ListenAndServe(":"+strconv.Itoa(cfg.Server.Port), serverHandler); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
