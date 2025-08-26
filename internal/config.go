package internal

import "os"

// getConfigFromEnv loads configuration from environment variables
func GetConfigFromEnv() Config {
	config := Config{
		DatabaseType: getEnv("DB_TYPE", "sqlite3"),
		DatabaseURL:  getEnv("DB_URL", "telemetry.db"),
		MQTTBroker:   getEnv("MQTT_BROKER", "test.mosquitto.org:1883"),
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
