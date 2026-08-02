package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// UserService handles user profile business logic.
type UserService struct {
	users *repository.UserRepository
}

// NewUserService creates a UserService.
func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

// GetMe returns the authenticated user's profile, upserting on first access.
func (s *UserService) GetMe(ctx context.Context, claims domain.AuthClaims, authProvider string) (*domain.User, error) {
	user, err := s.users.GetByFirebaseUID(ctx, claims.Sub)
	if err == nil {
		return user, nil
	}
	if !errorsIsNotFound(err) {
		return nil, err
	}
	return s.users.UpsertFromClaims(ctx, claims, authProvider, nil)
}

// SyncProfile upserts profile fields from the client after login.
func (s *UserService) SyncProfile(ctx context.Context, claims domain.AuthClaims, authProvider string, input domain.SyncProfileInput) (*domain.User, error) {
	return s.users.UpsertFromClaims(ctx, claims, authProvider, &input)
}

// GetByID returns a public user profile by ID (no email/phone).
func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.Email = ""
	user.Phone = nil
	user.EmailVerified = false
	return user, nil
}

// UpdateMe updates the authenticated user's profile.
func (s *UserService) UpdateMe(ctx context.Context, claims domain.AuthClaims, in domain.UpdateProfileInput) (*domain.User, error) {
	return s.users.UpdateProfile(ctx, claims.Sub, in.Name, in.Phone, in.AvatarURL)
}

func errorsIsNotFound(err error) bool {
	if ae, ok := err.(*apperrors.AppError); ok {
		return ae.Code == "NOT_FOUND"
	}
	return false
}
