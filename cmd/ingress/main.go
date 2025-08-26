package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/halldorstefans/tala/internal"
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// Server represents the main application server
type Ingress struct {
	db     *sql.DB
	config internal.Config
	mqtt   mqtt.Client
}

func NewIngress(config internal.Config) (*Ingress, error) {
	// Initialize database
	db, err := sql.Open(config.DatabaseType, config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	ingress := &Ingress{
		db:     db,
		config: config,
	}

	// Initialize MQTT client
	if err := ingress.initMQTT(); err != nil {
		return nil, fmt.Errorf("failed to initialize MQTT: %w", err)
	}

	return ingress, nil
}

// initMQTT initializes the MQTT client and subscribes to telemetry topic
func (i *Ingress) initMQTT() error {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(i.config.MQTTBroker)
	opts.SetClientID("telemetry-server")
	opts.SetDefaultPublishHandler(i.mqttMessageHandler)

	i.mqtt = mqtt.NewClient(opts)
	if token := i.mqtt.Connect(); token.Wait() && token.Error() != nil {
		return token.Error()
	}

	// Subscribe to telemetry topic
	if token := i.mqtt.Subscribe(i.config.MQTTTopic, 0, nil); token.Wait() && token.Error() != nil {
		return token.Error()
	}

	log.Printf("Connected to MQTT broker and subscribed to topic: %s", i.config.MQTTTopic)
	return nil
}

// mqttMessageHandler processes incoming MQTT messages
func (i *Ingress) mqttMessageHandler(client mqtt.Client, msg mqtt.Message) {
	var data internal.TelemetryData
	if err := json.Unmarshal(msg.Payload(), &data); err != nil {
		log.Printf("Error unmarshaling telemetry data: %v", err)
		return
	}

	// Set timestamp if not provided
	if data.Timestamp.IsZero() {
		data.Timestamp = time.Now()
	}

	if err := i.storeTelemetryData(data); err != nil {
		log.Printf("Error storing telemetry data: %v", err)
	}
}

// storeTelemetryData inserts telemetry data into the database
func (i *Ingress) storeTelemetryData(data internal.TelemetryData) error {
	query := `
	INSERT INTO telemetry_data (
		device_id, timestamp,
		gps_latitude, gps_longitude, gps_altitude, gps_speed, gps_heading, gps_satellites, gps_hdop,
		imu_accel_x, imu_accel_y, imu_accel_z, imu_gyro_x, imu_gyro_y, imu_gyro_z, imu_mag_x, imu_mag_y, imu_mag_z,
		battery_voltage, battery_current, battery_temperature, battery_state_of_charge
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22
	)`

	_, err := i.db.Exec(query,
		data.DeviceID, data.Timestamp,
		data.GPS.Latitude, data.GPS.Longitude, data.GPS.Altitude, data.GPS.Speed, data.GPS.Heading, data.GPS.Satellites, data.GPS.HDOP,
		data.IMU.AccelX, data.IMU.AccelY, data.IMU.AccelZ, data.IMU.GyroX, data.IMU.GyroY, data.IMU.GyroZ, data.IMU.MagX, data.IMU.MagY, data.IMU.MagZ,
		data.Battery.Voltage, data.Battery.Current, data.Battery.Temperature, data.Battery.StateOfCharge,
	)
	return err
}

func main() {
	config := internal.GetConfigFromEnv()

	client, err := NewIngress(config)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	log.Printf("Vehicle MQTT Telemetry Server starting...")
	log.Printf("Database: %s", config.DatabaseType)
	log.Printf("MQTT Broker: %s", config.MQTTBroker)
	log.Printf("MQTT Topic: %s", config.MQTTTopic)

	log.Println("Started. Press Ctrl+C to exit.")

	// Wait for interrupt signal
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM)
	<-sigs

	fmt.Println("Disconnecting...")
	client.mqtt.Disconnect(250)

}
