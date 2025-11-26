# Car Logbook

## Overview
The Car Logbook project is a digital maintenance logbook for cars, designed to help users efficiently manage vehicle information and service records.

### Why?
- Record repairs, maintenance, and other tasks performed on your car.
- Keep a history of work done and parts used.
- Get reminders for upcoming planned repairs and maintenance.
- Attach pictures of work and parts.
- View the current status of the car.
- Receive notifications of potential upcoming issues.

### Technology
- Go (RESTful API)
- PostgreSQL database
- [go-chi/chi](https://github.com/go-chi/chi) for routing
- JWT authentication

## Setup Instructions

1. **Clone the repository:**
   ```sh
   git clone <repository-url>
   cd tala
   ```

2. **Install dependencies:**
   ```sh
   go mod tidy
   ```

3. **Configure environment variables:**
   - Copy `.env` and update with your PostgreSQL settings and JWT secret.
   - Example:
     ```
     ENV=dev
     DATABASE_TYPE=postgres
     DATABASE_HOST=localhost
     DATABASE_PORT=5432
     DATABASE_USER=talauser
     DATABASE_PASSWORD=talapass
     DATABASE_NAME=taladb
     DATABASE_SSLMODE=disable
     SERVER_PORT=8080
     JWT_SECRET=supersecretkey123!@randomlongstring
     ```

4. **Run database migrations:**
   ```sh
   go run cmd/db-migrate/main.go
   ```

5. **Start the API server:**
   ```sh
   go run cmd/api-server/main.go
   ```

## Usage

- The API provides endpoints for managing users, vehicles, jobs, and photos.
- All endpoints (except `/login`, `/register`, `/health`, and `/uploads/*`) require a JWT in the `Authorization: Bearer <token>` header.
- Example endpoints:
  - `POST /register` — Register a new user
  - `POST /login` — Login and receive JWT
  - `GET /vehicles` — List your vehicles
  - `POST /vehicles` — Add a vehicle
  - `GET /vehicles/{vehicleID}/jobs` — List jobs for a vehicle
  - `POST /vehicles/{vehicleID}/jobs` — Add a job to a vehicle
  - `POST /vehicles/{vehicleID}/photos` — Upload a vehicle photo
  - `POST /vehicles/{vehicleID}/jobs/{jobID}/photos` — Upload a job photo
  - `GET /uploads/*` — Access uploaded images

- Use tools like Postman or curl to interact with the API.

## Development

- Main server entrypoint: [cmd/api-server/main.go](cmd/api-server/main.go)
- Configuration: [internal/config/config.go](internal/config/config.go)
- Handlers: [internal/handlers/](internal/handlers/)
- Database: [internal/db/db.go](internal/db/db.go)
- Migrations: [migrations/001_init.sql](migrations/001_init.sql)

## Contributing
Contributions are welcome! Please submit a pull request or open an issue for any enhancements or bug fixes.

## License
This project is licensed under the MIT License. See the LICENSE file for more details.