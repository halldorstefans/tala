package main

import (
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
	db     *internal.Database
	config internal.Config
	mqtt   mqtt.Client
}

func NewIngress(config internal.Config) (*Ingress, error) {
	// Initialize database
	database, err := internal.NewDB(config)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	ingress := &Ingress{
		db:     database,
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

	if err := i.db.StoreTelemetryData(data); err != nil {
		log.Printf("Error storing telemetry data: %v", err)
	}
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
