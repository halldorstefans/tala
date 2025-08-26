package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/lib/pq"           // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// TelemetryData represents the complete telemetry payload
type TelemetryData struct {
	ID        int64     `json:"id" db:"id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	GPS       GPSData   `json:"gps" db:"gps"`
	IMU       IMUData   `json:"imu" db:"imu"`
	Battery   Battery   `json:"battery" db:"battery"`
}

// GPSData represents GPS/GNSS data
type GPSData struct {
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Altitude   float64 `json:"altitude"`
	Speed      float64 `json:"speed"`
	Heading    float64 `json:"heading"`
	Satellites int     `json:"satellites"`
	HDOP       float64 `json:"hdop"`
}

// IMUData represents inertial measurement unit data
type IMUData struct {
	AccelX float64 `json:"accel_x"`
	AccelY float64 `json:"accel_y"`
	AccelZ float64 `json:"accel_z"`
	GyroX  float64 `json:"gyro_x"`
	GyroY  float64 `json:"gyro_y"`
	GyroZ  float64 `json:"gyro_z"`
	MagX   float64 `json:"mag_x"`
	MagY   float64 `json:"mag_y"`
	MagZ   float64 `json:"mag_z"`
}

// Battery represents battery monitoring data
type Battery struct {
	Voltage       float64 `json:"voltage"`
	Current       float64 `json:"current"`
	Temperature   float64 `json:"temperature"`
	StateOfCharge float64 `json:"state_of_charge"`
}

// Config holds application configuration
type Config struct {
	DatabaseType string
	DatabaseURL  string
	MQTTBroker   string
	MQTTTopic    string
	HTTPPort     string
}

// Server represents the main application server
type Server struct {
	db     *sql.DB
	config Config
	mqtt   mqtt.Client
}

// NewServer creates a new server instance
func NewServer(config Config) (*Server, error) {
	// Initialize database
	db, err := sql.Open(config.DatabaseType, config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	server := &Server{
		db:     db,
		config: config,
	}

	// Initialize database schema
	if err := server.initDatabase(); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Initialize MQTT client
	if err := server.initMQTT(); err != nil {
		return nil, fmt.Errorf("failed to initialize MQTT: %w", err)
	}

	return server, nil
}

// initDatabase creates the necessary tables
func (s *Server) initDatabase() error {
	schema := `
	CREATE TABLE IF NOT EXISTS telemetry_data (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		device_id TEXT NOT NULL,
		timestamp DATETIME NOT NULL,
		-- GPS data
		gps_latitude REAL,
		gps_longitude REAL,
		gps_altitude REAL,
		gps_speed REAL,
		gps_heading REAL,
		gps_satellites INTEGER,
		gps_hdop REAL,
		-- IMU data
		imu_accel_x REAL,
		imu_accel_y REAL,
		imu_accel_z REAL,
		imu_gyro_x REAL,
		imu_gyro_y REAL,
		imu_gyro_z REAL,
		imu_mag_x REAL,
		imu_mag_y REAL,
		imu_mag_z REAL,
		-- Battery data
		battery_voltage REAL,
		battery_current REAL,
		battery_temperature REAL,
		battery_state_of_charge REAL
	);
	
	CREATE INDEX IF NOT EXISTS idx_device_timestamp ON telemetry_data(device_id, timestamp);
	CREATE INDEX IF NOT EXISTS idx_timestamp ON telemetry_data(timestamp);
	`

	// Adjust schema for PostgreSQL
	if s.config.DatabaseType == "postgres" {
		schema = `
		CREATE TABLE IF NOT EXISTS telemetry_data (
			id SERIAL PRIMARY KEY,
			device_id TEXT NOT NULL,
			timestamp TIMESTAMP NOT NULL,
			-- GPS data
			gps_latitude REAL,
			gps_longitude REAL,
			gps_altitude REAL,
			gps_speed REAL,
			gps_heading REAL,
			gps_satellites INTEGER,
			gps_hdop REAL,
			-- IMU data
			imu_accel_x REAL,
			imu_accel_y REAL,
			imu_accel_z REAL,
			imu_gyro_x REAL,
			imu_gyro_y REAL,
			imu_gyro_z REAL,
			imu_mag_x REAL,
			imu_mag_y REAL,
			imu_mag_z REAL,
			-- Battery data
			battery_voltage REAL,
			battery_current REAL,
			battery_temperature REAL,
			battery_state_of_charge REAL
		);
		
		CREATE INDEX IF NOT EXISTS idx_device_timestamp ON telemetry_data(device_id, timestamp);
		CREATE INDEX IF NOT EXISTS idx_timestamp ON telemetry_data(timestamp);
		`
	}

	_, err := s.db.Exec(schema)
	return err
}

// initMQTT initializes the MQTT client and subscribes to telemetry topic
func (s *Server) initMQTT() error {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(s.config.MQTTBroker)
	opts.SetClientID("telemetry-server")
	opts.SetDefaultPublishHandler(s.mqttMessageHandler)

	s.mqtt = mqtt.NewClient(opts)
	if token := s.mqtt.Connect(); token.Wait() && token.Error() != nil {
		return token.Error()
	}

	// Subscribe to telemetry topic
	if token := s.mqtt.Subscribe(s.config.MQTTTopic, 0, nil); token.Wait() && token.Error() != nil {
		return token.Error()
	}

	log.Printf("Connected to MQTT broker and subscribed to topic: %s", s.config.MQTTTopic)
	return nil
}

// mqttMessageHandler processes incoming MQTT messages
func (s *Server) mqttMessageHandler(client mqtt.Client, msg mqtt.Message) {
	var data TelemetryData
	if err := json.Unmarshal(msg.Payload(), &data); err != nil {
		log.Printf("Error unmarshaling telemetry data: %v", err)
		return
	}

	// Set timestamp if not provided
	if data.Timestamp.IsZero() {
		data.Timestamp = time.Now()
	}

	if err := s.storeTelemetryData(data); err != nil {
		log.Printf("Error storing telemetry data: %v", err)
	}
}

// storeTelemetryData inserts telemetry data into the database
func (s *Server) storeTelemetryData(data TelemetryData) error {
	query := `
	INSERT INTO telemetry_data (
		device_id, timestamp,
		gps_latitude, gps_longitude, gps_altitude, gps_speed, gps_heading, gps_satellites, gps_hdop,
		imu_accel_x, imu_accel_y, imu_accel_z, imu_gyro_x, imu_gyro_y, imu_gyro_z, imu_mag_x, imu_mag_y, imu_mag_z,
		battery_voltage, battery_current, battery_temperature, battery_state_of_charge
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22
	)`

	_, err := s.db.Exec(query,
		data.DeviceID, data.Timestamp,
		data.GPS.Latitude, data.GPS.Longitude, data.GPS.Altitude, data.GPS.Speed, data.GPS.Heading, data.GPS.Satellites, data.GPS.HDOP,
		data.IMU.AccelX, data.IMU.AccelY, data.IMU.AccelZ, data.IMU.GyroX, data.IMU.GyroY, data.IMU.GyroZ, data.IMU.MagX, data.IMU.MagY, data.IMU.MagZ,
		data.Battery.Voltage, data.Battery.Current, data.Battery.Temperature, data.Battery.StateOfCharge,
	)
	return err
}

// getTelemetryData retrieves telemetry data with optional filtering
func (s *Server) getTelemetryData(deviceID string, startTime, endTime time.Time, limit int) ([]TelemetryData, error) {
	query := `
	SELECT id, device_id, timestamp,
		gps_latitude, gps_longitude, gps_altitude, gps_speed, gps_heading, gps_satellites, gps_hdop,
		imu_accel_x, imu_accel_y, imu_accel_z, imu_gyro_x, imu_gyro_y, imu_gyro_z, imu_mag_x, imu_mag_y, imu_mag_z,
		battery_voltage, battery_current, battery_temperature, battery_state_of_charge
	FROM telemetry_data
	WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	if deviceID != "" {
		query += fmt.Sprintf(" AND device_id = $%d", argIndex)
		args = append(args, deviceID)
		argIndex++
	}

	if !startTime.IsZero() {
		query += fmt.Sprintf(" AND timestamp >= $%d", argIndex)
		args = append(args, startTime)
		argIndex++
	}

	if !endTime.IsZero() {
		query += fmt.Sprintf(" AND timestamp <= $%d", argIndex)
		args = append(args, endTime)
		argIndex++
	}

	query += " ORDER BY timestamp DESC"

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, limit)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []TelemetryData
	for rows.Next() {
		var data TelemetryData
		err := rows.Scan(
			&data.ID, &data.DeviceID, &data.Timestamp,
			&data.GPS.Latitude, &data.GPS.Longitude, &data.GPS.Altitude, &data.GPS.Speed, &data.GPS.Heading, &data.GPS.Satellites, &data.GPS.HDOP,
			&data.IMU.AccelX, &data.IMU.AccelY, &data.IMU.AccelZ, &data.IMU.GyroX, &data.IMU.GyroY, &data.IMU.GyroZ, &data.IMU.MagX, &data.IMU.MagY, &data.IMU.MagZ,
			&data.Battery.Voltage, &data.Battery.Current, &data.Battery.Temperature, &data.Battery.StateOfCharge,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, data)
	}

	return results, nil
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

	data, err := s.getTelemetryData(deviceID, startTime, endTime, limit)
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

	data, err := s.getTelemetryData(deviceID, time.Time{}, time.Time{}, 1)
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
	query := `
	SELECT DISTINCT device_id, 
		COUNT(*) as record_count,
		MIN(timestamp) as first_seen,
		MAX(timestamp) as last_seen
	FROM telemetry_data 
	GROUP BY device_id 
	ORDER BY last_seen DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		log.Printf("Error retrieving devices: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type DeviceInfo struct {
		DeviceID    string    `json:"device_id"`
		RecordCount int       `json:"record_count"`
		FirstSeen   time.Time `json:"first_seen"`
		LastSeen    time.Time `json:"last_seen"`
	}

	var devices []DeviceInfo
	for rows.Next() {
		var device DeviceInfo
		err := rows.Scan(&device.DeviceID, &device.RecordCount, &device.FirstSeen, &device.LastSeen)
		if err != nil {
			log.Printf("Error scanning device row: %v", err)
			continue
		}
		devices = append(devices, device)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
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
	if s.mqtt != nil {
		s.mqtt.Disconnect(250)
	}
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// getConfigFromEnv loads configuration from environment variables
func getConfigFromEnv() Config {
	config := Config{
		DatabaseType: getEnv("DB_TYPE", "sqlite3"),
		DatabaseURL:  getEnv("DB_URL", "telemetry.db"),
		MQTTBroker:   getEnv("MQTT_BROKER", "tcp://localhost:1883"),
		MQTTTopic:    getEnv("MQTT_TOPIC", "vehicle/telemetry"),
		HTTPPort:     getEnv("HTTP_PORT", "8080"),
	}

	return config
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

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
