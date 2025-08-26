package internal

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

type Database struct {
	conn   *sql.DB
	config Config
}

func NewDB(config Config) (*Database, error) {
	// Initialize database
	conn, err := sql.Open(config.DatabaseType, config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &Database{
		conn:   conn,
		config: config,
	}

	// Initialize database schema
	if err := db.initDatabase(); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	return db, nil
}

// initDatabase creates the necessary tables
func (d *Database) initDatabase() error {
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
	if d.config.DatabaseType == "postgres" {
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

	_, err := d.conn.Exec(schema)
	return err
}

// getTelemetryData retrieves telemetry data with optional filtering
func (d *Database) getTelemetryData(deviceID string, startTime, endTime time.Time, limit int) ([]TelemetryData, error) {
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

	rows, err := d.conn.Query(query, args...)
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

// getDevices retrieves device data
func (d *Database) getDevices() ([]DeviceInfo, error) {
	query := `
	SELECT DISTINCT device_id, 
		COUNT(*) as record_count,
		MIN(timestamp) as first_seen,
		MAX(timestamp) as last_seen
	FROM telemetry_data 
	GROUP BY device_id 
	ORDER BY last_seen DESC
	`

	rows, err := d.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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

	return devices, nil
}

// storeTelemetryData inserts telemetry data into the database
func (d *Database) StoreTelemetryData(data TelemetryData) error {
	query := `
	INSERT INTO telemetry_data (
		device_id, timestamp,
		gps_latitude, gps_longitude, gps_altitude, gps_speed, gps_heading, gps_satellites, gps_hdop,
		imu_accel_x, imu_accel_y, imu_accel_z, imu_gyro_x, imu_gyro_y, imu_gyro_z, imu_mag_x, imu_mag_y, imu_mag_z,
		battery_voltage, battery_current, battery_temperature, battery_state_of_charge
	) VALUES (
		$0, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22
	)`

	_, err := d.conn.Exec(query,
		data.DeviceID, data.Timestamp,
		data.GPS.Latitude, data.GPS.Longitude, data.GPS.Altitude, data.GPS.Speed, data.GPS.Heading, data.GPS.Satellites, data.GPS.HDOP,
		data.IMU.AccelX, data.IMU.AccelY, data.IMU.AccelZ, data.IMU.GyroX, data.IMU.GyroY, data.IMU.GyroZ, data.IMU.MagX, data.IMU.MagY, data.IMU.MagZ,
		data.Battery.Voltage, data.Battery.Current, data.Battery.Temperature, data.Battery.StateOfCharge,
	)
	return err
}

// Close closes the server connections
func (d *Database) Close() error {
	if d.conn != nil {
		return d.conn.Close()
	}
	return nil
}
