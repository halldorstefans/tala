package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/halldorstefans/tala/internal/models"
)

// vehicleRepository implements VehicleRepository
// It uses *sql.DB for database operations

type vehicleRepository struct {
	db *sql.DB
}

func NewVehicleRepository(db *sql.DB) VehicleRepository {
	return &vehicleRepository{db: db}
}

func (r *vehicleRepository) Create(ctx context.Context, entity *models.Vehicle) error {
	query := `INSERT INTO vehicles (
		owner_id, make, model, year, vin, registration_number, colour, nickname, odometer, purchase_date, notes, photo_url
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	RETURNING id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		entity.OwnerID,
		entity.Make,
		entity.Model,
		entity.Year,
		entity.VIN,
		entity.RegistrationNumber,
		entity.Colour,
		entity.Nickname,
		entity.Odometer,
		entity.PurchaseDate,
		entity.Notes,
		entity.PhotoURL,
	).Scan(&entity.ID, &entity.CreatedAt, &entity.UpdatedAt)
	if err != nil {
		return fmt.Errorf("Create: failed to create vehicle: %w", err)
	}
	return nil
}

func (r *vehicleRepository) GetAll(ctx context.Context) ([]*models.Vehicle, error) {
	query := `SELECT id, owner_id, make, model, year, vin, registration_number, colour, nickname, odometer, purchase_date, notes, photo_url, created_at, updated_at FROM vehicles`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetAll: failed to query vehicles: %w", err)
	}
	defer rows.Close()

	var vehicles []*models.Vehicle
	for rows.Next() {
		var v models.Vehicle
		if err := rows.Scan(
			&v.ID,
			&v.OwnerID,
			&v.Make,
			&v.Model,
			&v.Year,
			&v.VIN,
			&v.RegistrationNumber,
			&v.Colour,
			&v.Nickname,
			&v.Odometer,
			&v.PurchaseDate,
			&v.Notes,
			&v.PhotoURL,
			&v.CreatedAt,
			&v.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("GetAll: failed to convert vehicle: %w", err)
		}
		vehicles = append(vehicles, &v)
	}
	return vehicles, nil
}

func (r *vehicleRepository) GetByID(ctx context.Context, id string) (*models.Vehicle, error) {
	query := `SELECT id, owner_id, make, model, year, vin, registration_number, colour, nickname, odometer, purchase_date, notes, photo_url, created_at, updated_at FROM vehicles WHERE id = $1`
	v := &models.Vehicle{}
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&v.ID,
		&v.OwnerID,
		&v.Make,
		&v.Model,
		&v.Year,
		&v.VIN,
		&v.RegistrationNumber,
		&v.Colour,
		&v.Nickname,
		&v.Odometer,
		&v.PurchaseDate,
		&v.Notes,
		&v.PhotoURL,
		&v.CreatedAt,
		&v.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("GetByID: failed to get vehicle by id %s: %w", id, err)
	}
	return v, nil
}

func (r *vehicleRepository) Update(ctx context.Context, entity *models.Vehicle) error {
	query := `UPDATE vehicles SET
		make = $1,
		model = $2,
		year = $3,
		vin = $4,
		registration_number = $5,
		colour = $6,
		nickname = $7,
		odometer = $8,
		purchase_date = $9,
		notes = $10,
		photo_url = $11
	WHERE id = $12`
	_, err := r.db.ExecContext(ctx, query,
		entity.Make,
		entity.Model,
		entity.Year,
		entity.VIN,
		entity.RegistrationNumber,
		entity.Colour,
		entity.Nickname,
		entity.Odometer,
		entity.PurchaseDate,
		entity.Notes,
		entity.PhotoURL,
		entity.ID,
	)
	if err != nil {
		return fmt.Errorf("Update: failed to update vehicle with id %s: %w", entity.ID, err)
	}
	return nil
}

func (r *vehicleRepository) Delete(ctx context.Context, id string) error {
	query := "DELETE FROM vehicles WHERE id = $1"
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Delete: failed to delete vehicle with id %s: %w", id, err)
	}
	return nil
}

func (r *vehicleRepository) GetByOwnerID(ctx context.Context, ownerID string) ([]*models.Vehicle, error) {
	query := `SELECT id, owner_id, make, model, year, vin, registration_number, colour, nickname, odometer, purchase_date, notes, photo_url, created_at, updated_at FROM vehicles WHERE owner_id = $1`
	rows, err := r.db.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("GetByOwnerID: failed to query vehicles by owner id %s: %w", ownerID, err)
	}
	defer rows.Close()

	var vehicles []*models.Vehicle
	for rows.Next() {
		var v models.Vehicle
		if err := rows.Scan(
			&v.ID,
			&v.OwnerID,
			&v.Make,
			&v.Model,
			&v.Year,
			&v.VIN,
			&v.RegistrationNumber,
			&v.Colour,
			&v.Nickname,
			&v.Odometer,
			&v.PurchaseDate,
			&v.Notes,
			&v.PhotoURL,
			&v.CreatedAt,
			&v.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("GetByOwnerID: failed to convert vehicle: %w", err)
		}
		vehicles = append(vehicles, &v)
	}
	return vehicles, nil
}
