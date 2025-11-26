# Car Logbook

## Overview
The Car Logbook project is a digital maintenance logbook for cars, designed to help users efficiently manage vehicle information and service records. 

### Why?
I want to be able to record the repairs, maintenance, and other tasks I perform on my car in a simple manner.
I want to be able to keep a history of what I have done and parts I have used.
I want to be reminded of upcoming planned repairs and maintenance in the future.
I want to be able to take/attach pictures of the work done and the parts used.
I want to be able to view the current status of the car. E.g. battery voltage, location, etc.
If applicable, I want to be notified of any potential upcoming issues.

### Technology
This application utilizes a PostgreSQL database to store data and provides a RESTful API for interaction.

## Setup Instructions
1. **Clone the repository:**
   ```
   git clone <repository-url>
   cd car-logbook
   ```

2. **Install dependencies:**
   ```
   go mod tidy
   ```

3. **Configure the database:**
   Update the `internal/config.go` file with your PostgreSQL connection settings.

4. **Run database migrations:**
   ```
   go run cmd/db-migrate/main.go
   ```

5. **Start the API server:**
   ```
   go run cmd/api-server/main.go
   ```

## Usage
- The API provides endpoints for managing vehicles and service records. You can use tools like Postman or curl to interact with the API.
- Refer to the API documentation for detailed information on available endpoints and their usage.

## Contributing
Contributions are welcome! Please submit a pull request or open an issue for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.