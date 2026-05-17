package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// UserRepository persists users.
type UserRepository struct {
	db *postgres.DB
}

// NewUserRepository returns a PostgreSQL-backed user repository.
func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) requireDB() error {
	if r == nil || r.db == nil || r.db.Pool == nil {
		return apperrors.Internal("database not available", apperrors.ErrInternal)
	}
	return nil
}

// GetByCognitoSub returns a user by Cognito subject.
func (r *UserRepository) GetByCognitoSub(ctx context.Context, cognitoSub string) (*domain.User, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, cognito_sub, name, email, phone, avatar_url, auth_provider,
		       email_verified, role, created_at, updated_at
		FROM users
		WHERE cognito_sub = $1
	`
	row := r.db.Pool.QueryRow(ctx, q, cognitoSub)
	return scanUser(row)
}

// GetByID returns a user by primary key.
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, cognito_sub, name, email, phone, avatar_url, auth_provider,
		       email_verified, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	row := r.db.Pool.QueryRow(ctx, q, id)
	return scanUser(row)
}

// UpdateProfile updates mutable user fields.
func (r *UserRepository) UpdateProfile(ctx context.Context, cognitoSub string, name *string, phone, avatarURL *string) (*domain.User, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	u, err := r.GetByCognitoSub(ctx, cognitoSub)
	if err != nil {
		return nil, err
	}
	if name != nil && *name != "" {
		u.Name = *name
	}
	if phone != nil {
		u.Phone = phone
	}
	if avatarURL != nil {
		u.AvatarURL = avatarURL
	}
	const q = `
		UPDATE users SET name=$2, phone=$3, avatar_url=$4, updated_at=NOW()
		WHERE cognito_sub=$1
		RETURNING id, cognito_sub, name, email, phone, avatar_url, auth_provider,
		          email_verified, role, created_at, updated_at
	`
	return scanUser(r.db.Pool.QueryRow(ctx, q, cognitoSub, u.Name, u.Phone, u.AvatarURL))
}

// UpsertFromClaims creates or updates a user from Cognito token claims.
func (r *UserRepository) UpsertFromClaims(ctx context.Context, claims domain.AuthClaims, authProvider string, input *domain.SyncProfileInput) (*domain.User, error) {
	if err := r.requireDB(); err != nil {
		return nil, err
	}
	name := claims.Name
	if name == "" {
		name = claims.Email
	}
	var avatarURL *string
	if input != nil {
		if input.Name != nil && *input.Name != "" {
			name = *input.Name
		}
		if input.AvatarURL != nil {
			avatarURL = input.AvatarURL
		}
	}

	const q = `
		INSERT INTO users (cognito_sub, name, email, avatar_url, auth_provider, email_verified, role)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (cognito_sub) DO UPDATE SET
			name = EXCLUDED.name,
			email = EXCLUDED.email,
			avatar_url = COALESCE(EXCLUDED.avatar_url, users.avatar_url),
			auth_provider = EXCLUDED.auth_provider,
			email_verified = EXCLUDED.email_verified,
			updated_at = NOW()
		RETURNING id, cognito_sub, name, email, phone, avatar_url, auth_provider,
		          email_verified, role, created_at, updated_at
	`
	row := r.db.Pool.QueryRow(ctx, q,
		claims.Sub, name, claims.Email, avatarURL, authProvider, claims.EmailVerified, domain.RoleUser,
	)
	return scanUser(row)
}

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.CognitoSub, &u.Name, &u.Email, &u.Phone, &u.AvatarURL,
		&u.AuthProvider, &u.EmailVerified, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}
	return &u, nil
}
