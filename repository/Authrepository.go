package repository

import (
	"context"
	"database/sql"

	"All-App/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) UpsertByProvider(ctx context.Context, user *model.AuthUser) (*model.AuthUser, error) {
	query := `
		INSERT INTO users (provider, provider_user_id, email, name)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (provider, provider_user_id)
		DO UPDATE SET
			email = EXCLUDED.email,
			name = EXCLUDED.name,
			updated_at = NOW()
		RETURNING id, provider, provider_user_id, email, name, created_at, updated_at
	`
	var saved model.AuthUser
	err := r.db.QueryRowContext(
		ctx,
		query,
		user.Provider,
		user.ProviderUserID,
		user.Email,
		user.Name,
	).Scan(
		&saved.ID,
		&saved.Provider,
		&saved.ProviderUserID,
		&saved.Email,
		&saved.Name,
		&saved.CreatedAt,
		&saved.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.AuthUser, error) {
	query := `
		SELECT id, provider, provider_user_id, email, name, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u model.AuthUser
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Provider,
		&u.ProviderUserID,
		&u.Email,
		&u.Name,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
