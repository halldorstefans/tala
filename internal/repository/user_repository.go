package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/halldorstefans/tala/internal/models"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, entity *models.User) error {
	query := `INSERT INTO users (email, password_hash, first_name, last_name) VALUES ($1, $2, $3, $4) RETURNING id`
	err := r.db.QueryRowContext(ctx, query, entity.Email, entity.PasswordHash, entity.FirstName, entity.LastName).Scan(&entity.ID)
	if err != nil {
		return fmt.Errorf("Create: failed to create user: %w", err)
	}
	return nil
}

func (r *userRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	query := `SELECT id, email, password_hash, first_name, last_name, created_at, updated_at FROM users`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetAll: failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("GetAll: failed to convert user: %w", err)
		}
		users = append(users, &u)
	}
	return users, nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	query := `SELECT id, email, password_hash, first_name, last_name, created_at, updated_at FROM users WHERE id = $1`
	u := &models.User{}
	if err := r.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.CreatedAt, &u.UpdatedAt); err != nil {
		return nil, fmt.Errorf("GetByID: failed to get user by id %s: %w", id, err)
	}
	return u, nil
}

func (r *userRepository) Update(ctx context.Context, entity *models.User) error {
	query := `UPDATE users SET email = $1, password_hash = $2, first_name = $3, last_name = $4 WHERE id = $5`
	_, err := r.db.ExecContext(ctx, query, entity.Email, entity.PasswordHash, entity.FirstName, entity.LastName, entity.ID)
	if err != nil {
		return fmt.Errorf("Update: failed to update user with id %s: %w", entity.ID, err)
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("Delete: failed to delete user with id %s: %w", id, err)
	}
	return nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, first_name, last_name, created_at, updated_at FROM users WHERE email = $1`
	u := &models.User{}
	if err := r.db.QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName, &u.CreatedAt, &u.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		return nil, fmt.Errorf("GetByEmail: failed to get user by email %s: %w", email, err)
	}
	return u, nil
}
