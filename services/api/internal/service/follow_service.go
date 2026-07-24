package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// FollowService manages follow relationships.
type FollowService struct {
	follows  *repository.FollowRepository
	users    *repository.UserRepository
	vehicles *repository.VehicleRepository
}

func NewFollowService(follows *repository.FollowRepository, users *repository.UserRepository, vehicles *repository.VehicleRepository) *FollowService {
	return &FollowService{follows: follows, users: users, vehicles: vehicles}
}

func (s *FollowService) FollowUser(ctx context.Context, firebaseUID string, targetUserID uuid.UUID) error {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		return err
	}
	if user.ID == targetUserID {
		return apperrors.BadRequest("cannot follow yourself")
	}
	if _, err := s.users.GetByID(ctx, targetUserID); err != nil {
		return err
	}
	return s.follows.Follow(ctx, user.ID, domain.FollowableTypeUser, targetUserID)
}

func (s *FollowService) UnfollowUser(ctx context.Context, firebaseUID string, targetUserID uuid.UUID) error {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		return err
	}
	return s.follows.Unfollow(ctx, user.ID, domain.FollowableTypeUser, targetUserID)
}

func (s *FollowService) FollowVehicle(ctx context.Context, firebaseUID string, vehicleID uuid.UUID) error {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		return err
	}
	if _, err := s.vehicles.GetByID(ctx, vehicleID); err != nil {
		return err
	}
	return s.follows.Follow(ctx, user.ID, domain.FollowableTypeVehicle, vehicleID)
}

func (s *FollowService) UnfollowVehicle(ctx context.Context, firebaseUID string, vehicleID uuid.UUID) error {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		return err
	}
	return s.follows.Unfollow(ctx, user.ID, domain.FollowableTypeVehicle, vehicleID)
}
