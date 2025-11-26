package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/halldorstefans/tala/internal/models"
)

type jobRepository struct {
	db *sql.DB
}

func NewJobRepository(db *sql.DB) JobRepository {
	return &jobRepository{db: db}
}

func (r *jobRepository) Create(ctx context.Context, entity *models.Job) error {
	query := `INSERT INTO jobs (
		vehicle_id, title, start_date, completion_date, status, odometer, category, description, cost
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		entity.VehicleID,
		entity.Title,
		entity.StartDate,
		entity.CompletionDate,
		entity.Status,
		entity.Odometer,
		entity.Category,
		entity.Description,
		entity.Cost,
	).Scan(&entity.ID, &entity.CreatedAt, &entity.UpdatedAt)
	if err != nil {
		return fmt.Errorf("Create: failed to insert job: %w", err)
	}
	return nil
}

func (r *jobRepository) GetAll(ctx context.Context) ([]*models.Job, error) {
	query := `SELECT id, vehicle_id, title, start_date, completion_date, status, odometer, category, description, cost, created_at, updated_at FROM jobs ORDER BY completion_date DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetAll: failed to query jobs: %w", err)
	}
	defer rows.Close()

	var records []*models.Job
	for rows.Next() {
		var rec models.Job
		if err := rows.Scan(
			&rec.ID,
			&rec.VehicleID,
			&rec.Title,
			&rec.StartDate,
			&rec.CompletionDate,
			&rec.Status,
			&rec.Odometer,
			&rec.Category,
			&rec.Description,
			&rec.Cost,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("GetAll: failed to convert job: %w", err)
		}
		records = append(records, &rec)
	}
	return records, nil
}

func (r *jobRepository) GetByID(ctx context.Context, id string) (*models.Job, error) {
	query := `SELECT id, vehicle_id, title, start_date, completion_date, status, odometer, category, description, cost, created_at, updated_at FROM jobs WHERE id = $1`
	rec := &models.Job{}
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&rec.ID,
		&rec.VehicleID,
		&rec.Title,
		&rec.StartDate,
		&rec.CompletionDate,
		&rec.Status,
		&rec.Odometer,
		&rec.Category,
		&rec.Description,
		&rec.Cost,
		&rec.CreatedAt,
		&rec.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("GetByID: failed to query job with id %s: %w", id, err)
	}
	return rec, nil
}

func (r *jobRepository) Update(ctx context.Context, entity *models.Job) error {
	query := `UPDATE jobs SET
		vehicle_id = $1,
		title = $2,
		start_date = $3,
		completion_date = $4,
		status = $5,
		odometer = $6,
		category = $7,
		description = $8,
		cost = $9
	WHERE id = $10`
	_, err := r.db.ExecContext(ctx, query,
		entity.VehicleID,
		entity.Title,
		entity.StartDate,
		entity.CompletionDate,
		entity.Status,
		entity.Odometer,
		entity.Category,
		entity.Description,
		entity.Cost,
		entity.ID,
	)
	if err != nil {
		return fmt.Errorf("Update: failed to update job with id %s: %w", entity.ID, err)
	}
	return nil
}

func (r *jobRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM jobs WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Delete: failed to delete job with id %s: %w", id, err)
	}
	return nil
}

func (r *jobRepository) GetByVehicleID(ctx context.Context, vehicleID string) ([]*models.Job, error) {
	query := `SELECT id, vehicle_id, title, start_date, completion_date, status, odometer, category, description, cost, created_at, updated_at FROM jobs WHERE vehicle_id = $1 ORDER BY completion_date DESC`
	rows, err := r.db.QueryContext(ctx, query, vehicleID)
	if err != nil {
		return nil, fmt.Errorf("GetByVehicleID: failed to query jobs for vehicle_id %s: %w", vehicleID, err)
	}
	defer rows.Close()

	var records []*models.Job
	for rows.Next() {
		var rec models.Job
		if err := rows.Scan(
			&rec.ID,
			&rec.VehicleID,
			&rec.Title,
			&rec.StartDate,
			&rec.CompletionDate,
			&rec.Status,
			&rec.Odometer,
			&rec.Category,
			&rec.Description,
			&rec.Cost,
			&rec.CreatedAt,
			&rec.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("GetByVehicleID: failed to convert job: %w", err)
		}
		records = append(records, &rec)
	}
	return records, nil
}

func (r *jobRepository) AddJobPhoto(ctx context.Context, entity *models.JobPhoto) error {
	query := `INSERT INTO job_photos (job_id, url, caption) VALUES ($1, $2, $3) RETURNING id, created_at`
	var id string
	var createdAt string
	err := r.db.QueryRowContext(ctx, query, entity.JobID, entity.URL, entity.Caption).Scan(&id, &createdAt)
	if err != nil {
		return fmt.Errorf("AddJobPhoto: failed to insert job photo: %w", err)
	}
	return nil
}

func (r *jobRepository) GetJobPhotosByJobID(ctx context.Context, jobID string) ([]*models.JobPhoto, error) {
	query := `SELECT id, job_id, url, caption, created_at, updated_at FROM job_photos WHERE job_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.QueryContext(ctx, query, jobID)
	if err != nil {
		return nil, fmt.Errorf("GetJobPhotosByJobID: failed to query job photos for job_id %s: %w", jobID, err)
	}
	defer rows.Close()

	var photos []*models.JobPhoto
	for rows.Next() {
		var photo models.JobPhoto
		if err := rows.Scan(
			&photo.ID,
			&photo.JobID,
			&photo.URL,
			&photo.Caption,
			&photo.CreatedAt,
			&photo.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("GetJobPhotosByJobID: failed to convert job photo: %w", err)
		}
		photos = append(photos, &photo)
	}
	return photos, nil
}

func (r *jobRepository) GetJobPhotoByURL(ctx context.Context, url string) (*models.JobPhoto, error) {
	query := `SELECT id, job_id, url, caption, created_at, updated_at FROM job_photos WHERE url = $1`
	photo := &models.JobPhoto{}
	if err := r.db.QueryRowContext(ctx, query, url).Scan(
		&photo.ID,
		&photo.JobID,
		&photo.URL,
		&photo.Caption,
		&photo.CreatedAt,
		&photo.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("GetJobPhotoByID: failed to query job photo with url %s: %w", url, err)
	}
	return photo, nil
}

func (r *jobRepository) DeleteJobPhoto(ctx context.Context, id string) error {
	query := `DELETE FROM job_photos WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("DeleteJobPhoto: failed to delete job photo with id %s: %w", id, err)
	}
	return nil
}

func (r *jobRepository) DeleteAllJobPhotosByJobID(ctx context.Context, jobID string) error {
	query := `DELETE FROM job_photos WHERE job_id = $1`
	_, err := r.db.ExecContext(ctx, query, jobID)
	if err != nil {
		return fmt.Errorf("DeleteAllJobPhotosByJobID: failed to delete job photos for job_id %s: %w", jobID, err)
	}
	return nil
}
