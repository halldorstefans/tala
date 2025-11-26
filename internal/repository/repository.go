package repository

import (
	"context"

	"github.com/halldorstefans/tala/internal/models"
)

// Repository is a generic interface for CRUD operations
// T is the model type, e.g., User, Vehicle, etc.
type Repository[T any] interface {
	Create(ctx context.Context, entity *T) error
	GetAll(ctx context.Context) ([]*T, error)
	GetByID(ctx context.Context, id string) (*T, error)
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id string) error
}

// UserRepository implements Repository for User
type UserRepository interface {
	Repository[models.User]
	GetByEmail(ctx context.Context, email string) (*models.User, error)
}

// VehicleRepository implements Repository for Vehicle
type VehicleRepository interface {
	Repository[models.Vehicle]
	GetByOwnerID(ctx context.Context, ownerID string) ([]*models.Vehicle, error)
}

// JobRepository implements Repository for Job
type JobRepository interface {
	Repository[models.Job]
	GetByVehicleID(ctx context.Context, vehicleID string) ([]*models.Job, error)
	AddJobPhoto(ctx context.Context, photo *models.JobPhoto) error
	GetJobPhotosByJobID(ctx context.Context, jobID string) ([]*models.JobPhoto, error)
	GetJobPhotoByURL(ctx context.Context, url string) (*models.JobPhoto, error)
	DeleteJobPhoto(ctx context.Context, id string) error
	DeleteAllJobPhotosByJobID(ctx context.Context, jobID string) error
}

// PartRepository implements Repository for Part
type PartRepository interface {
	Repository[models.Part]
}

// JobPartRepository implements Repository for JobPart
type JobPartRepository interface {
	Repository[models.JobPart]
}
