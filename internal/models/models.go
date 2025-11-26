package models

import (
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Vehicle struct {
	ID                 string    `json:"id"`
	OwnerID            string    `json:"owner_id"`
	Make               string    `json:"make"`
	Model              string    `json:"model"`
	Year               int       `json:"year"`
	VIN                string    `json:"vin"`
	RegistrationNumber string    `json:"registration_number"`
	Colour             string    `json:"colour"`
	Nickname           string    `json:"nickname"`
	Odometer           int       `json:"odometer"`
	PurchaseDate       time.Time `json:"purchase_date"`
	Notes              string    `json:"notes"`
	PhotoURL           string    `json:"photo_url"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type Job struct {
	ID             string    `json:"id"`
	VehicleID      string    `json:"vehicle_id"`
	Title          string    `json:"title"`
	StartDate      time.Time `json:"start_date"`
	CompletionDate time.Time `json:"completion_date"`
	Status         string    `json:"status"` // planned, in_progress, completed
	Odometer       int       `json:"odometer"`
	Category       string    `json:"category"`
	Description    string    `json:"description"`
	Cost           float64   `json:"cost"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type JobPhoto struct {
	ID        string    `json:"id"`
	JobID     string    `json:"job_id"`
	URL       string    `json:"url"`
	Caption   string    `json:"caption"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Part struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	PartNumber string    `json:"part_number"`
	Brand      string    `json:"brand"`
	Supplier   string    `json:"supplier"`
	Notes      string    `json:"notes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type JobPart struct {
	ID           string    `json:"id"`
	JobID        string    `json:"job_id"`
	PartID       string    `json:"part_id"`
	UnitCost     float64   `json:"unit_cost"`
	Quantity     int       `json:"quantity"`
	TotalCost    float64   `json:"total_cost"`
	PurchaseDate time.Time `json:"purchase_date"`
	CreatedAt    time.Time `json:"created_at"`
}
