package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type DatabaseConfig struct {
	Type     string
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type ServerConfig struct {
	Port           int
	AllowedOrigins []string
}

type Config struct {
	Environment string
	Database    DatabaseConfig
	Server      ServerConfig
	JWTSecret   string
}

func LoadConfig() (*Config, error) {
	// Load .env file if present
	_ = godotenv.Load()

	env := getEnv("ENV", "")
	dbType := getEnv("DATABASE_TYPE", "")
	dbHost := getEnv("DATABASE_HOST", "")
	dbPortStr := getEnv("DATABASE_PORT", "")
	dbUser := getEnv("DATABASE_USER", "")
	dbPassword := getEnv("DATABASE_PASSWORD", "")
	dbName := getEnv("DATABASE_NAME", "")
	dbSSLMode := getEnv("DATABASE_SSLMODE", "")
	serverPortStr := getEnv("SERVER_PORT", "")
	allowedOriginsStr := getEnv("SERVER_ALLOWED_ORIGINS", "")
	jwSecret := getEnv("JWT_SECRET", "")

	var errs []string

	if env == "" {
		errs = append(errs, "ENV is required")
	}
	if dbType == "" {
		errs = append(errs, "DATABASE_TYPE is required")
	}
	if dbHost == "" {
		errs = append(errs, "DATABASE_HOST is required")
	}
	dbPort, err := strconv.Atoi(dbPortStr)
	if dbPortStr == "" {
		errs = append(errs, "DATABASE_PORT is required")
	} else if err != nil || dbPort <= 0 || dbPort > 65535 {
		errs = append(errs, "DATABASE_PORT must be a valid port number")
	}
	if dbUser == "" {
		errs = append(errs, "DATABASE_USER is required")
	}
	if dbName == "" {
		errs = append(errs, "DATABASE_NAME is required")
	}
	if dbSSLMode == "" {
		errs = append(errs, "DATABASE_SSLMODE is required")
	}
	serverPort, err := strconv.Atoi(serverPortStr)
	if serverPortStr == "" {
		errs = append(errs, "SERVER_PORT is required")
	} else if err != nil || serverPort <= 0 || serverPort > 65535 {
		errs = append(errs, "SERVER_PORT must be a valid port number")
	}
	if jwSecret == "" {
		errs = append(errs, "JWT_SECRET is required")
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("config validation errors:\n- %s",
			strings.Join(errs, "\n- "))
	}

	cfg := &Config{
		Environment: env,
		Database: DatabaseConfig{
			Type:     dbType,
			Host:     dbHost,
			Port:     dbPort,
			User:     dbUser,
			Password: dbPassword,
			DBName:   dbName,
			SSLMode:  dbSSLMode,
		},
		Server: ServerConfig{
			Port:           serverPort,
			AllowedOrigins: strings.Split(allowedOriginsStr, ","),
		},
		JWTSecret: jwSecret,
	}
	return cfg, nil
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
