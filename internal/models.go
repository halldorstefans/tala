package internal

import (
	"time"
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

type DeviceInfo struct {
	DeviceID    string    `json:"device_id"`
	RecordCount int       `json:"record_count"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

// Config holds application configuration
type Config struct {
	DatabaseType string
	DatabaseURL  string
	MQTTBroker   string
	MQTTTopic    string
	HTTPPort     string
}
