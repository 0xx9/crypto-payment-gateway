package repository

import (
	"database/sql"
	"fmt"

	"github.com/crypto-payment-gateway/internal/models"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *Database
}

func NewUserRepository(db *Database) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	user.ID = uuid.New().String()
	
	query := `
		INSERT INTO users (id, email, api_key, api_secret, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
	`
	
	_, err := r.db.DB.Exec(query, user.ID, user.Email, user.APIKey, user.APISecret, user.Status)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	
	return nil
}

func (r *UserRepository) GetByID(id string) (*models.User, error) {
	user := &models.User{}
	
	query := `
		SELECT id, email, api_key, api_secret, status, created_at, updated_at
		FROM users WHERE id = $1
	`
	
	err := r.db.DB.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.APIKey, &user.APISecret,
		&user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return user, nil
}

func (r *UserRepository) GetByAPIKey(apiKey string) (*models.User, error) {
	user := &models.User{}
	
	query := `
		SELECT id, email, api_key, api_secret, status, created_at, updated_at
		FROM users WHERE api_key = $1
	`
	
	err := r.db.DB.QueryRow(query, apiKey).Scan(
		&user.ID, &user.Email, &user.APIKey, &user.APISecret,
		&user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return user, nil
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	user := &models.User{}
	
	query := `
		SELECT id, email, api_key, api_secret, status, created_at, updated_at
		FROM users WHERE email = $1
	`
	
	err := r.db.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.APIKey, &user.APISecret,
		&user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	
	return user, nil
}

func (r *UserRepository) Update(user *models.User) error {
	query := `
		UPDATE users 
		SET email = $1, status = $2, updated_at = NOW()
		WHERE id = $3
	`
	
	_, err := r.db.DB.Exec(query, user.Email, user.Status, user.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	
	return nil
}

func (r *UserRepository) Delete(id string) error {
	query := `DELETE FROM users WHERE id = $1`
	
	_, err := r.db.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	
	return nil
}
