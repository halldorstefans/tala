package internal

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Server represents the main application server
type Server struct {
	db     *Database
	config Config
}

// NewServer creates a new server instance
func NewServer(config Config) (*Server, error) {
	// Initialize database
	database, err := NewDB(config)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	server := &Server{
		db:     database,
		config: config,
	}

	return server, nil
}

// HTTP Handlers

// handleGetTelemetry handles GET /api/telemetry requests
func (s *Server) handleGetTelemetry(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")
	limitStr := r.URL.Query().Get("limit")

	var startTime, endTime time.Time
	var limit int
	var err error

	if startTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			http.Error(w, "Invalid start_time format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	if endTimeStr != "" {
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			http.Error(w, "Invalid end_time format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	if limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 0 {
			http.Error(w, "Invalid limit parameter", http.StatusBadRequest)
			return
		}
	}

	data, err := s.db.getTelemetryData(deviceID, startTime, endTime, limit)
	if err != nil {
		log.Printf("Error retrieving telemetry data: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// handleGetLatestTelemetry handles GET /api/telemetry/latest requests
func (s *Server) handleGetLatestTelemetry(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")

	data, err := s.db.getTelemetryData(deviceID, time.Time{}, time.Time{}, 1)
	if err != nil {
		log.Printf("Error retrieving latest telemetry data: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if len(data) == 0 {
		http.Error(w, "No data found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data[0])
}

// handleGetDevices handles GET /api/devices requests
func (s *Server) handleGetDevices(w http.ResponseWriter, r *http.Request) {

	data, err := s.db.getDevices()
	if err != nil {
		log.Printf("Error retrieving devices: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// setupRoutes configures the HTTP routes
func (s *Server) setupRoutes() http.Handler {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// API routes
	r.Route("/api", func(r chi.Router) {
		r.Get("/telemetry", s.handleGetTelemetry)
		r.Get("/telemetry/latest", s.handleGetLatestTelemetry)
		r.Get("/devices", s.handleGetDevices)
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return r
}

// Run starts the server
func (s *Server) Run() error {
	router := s.setupRoutes()

	log.Printf("Server starting on port %s", s.config.HTTPPort)
	return http.ListenAndServe(":"+s.config.HTTPPort, router)
}

// Close closes the server connections
func (s *Server) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
