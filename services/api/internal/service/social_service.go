package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// SocialService handles comments, likes, groups, notifications.
type SocialService struct {
	social *repository.SocialRepository
	users  *repository.UserRepository
}

func NewSocialService(social *repository.SocialRepository, users *repository.UserRepository) *SocialService {
	return &SocialService{social: social, users: users}
}

func (s *SocialService) resolveUser(ctx context.Context, firebaseUID string) (*domain.User, error) {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.Unauthorized("user profile not synced")
		}
		return nil, err
	}
	return user, nil
}

func (s *SocialService) CreateComment(ctx context.Context, firebaseUID, targetType string, targetID uuid.UUID, in domain.CreateCommentInput) (*domain.Comment, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	if in.Body == "" {
		return nil, apperrors.BadRequest("body is required")
	}
	return s.social.CreateComment(ctx, targetType, targetID, user.ID, in.Body)
}

func (s *SocialService) ListComments(ctx context.Context, targetType string, targetID uuid.UUID, limit int) ([]domain.Comment, error) {
	return s.social.ListComments(ctx, targetType, targetID, limit)
}

func (s *SocialService) DeleteComment(ctx context.Context, firebaseUID string, id uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	return s.social.DeleteComment(ctx, id, user.ID)
}

func (s *SocialService) Like(ctx context.Context, firebaseUID, targetType string, targetID uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	return s.social.Like(ctx, user.ID, targetType, targetID)
}

func (s *SocialService) Unlike(ctx context.Context, firebaseUID, targetType string, targetID uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	return s.social.Unlike(ctx, user.ID, targetType, targetID)
}

func (s *SocialService) CreateGroup(ctx context.Context, firebaseUID string, in domain.CreateGroupInput) (*domain.Group, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	return s.social.CreateGroup(ctx, user.ID, in)
}

func (s *SocialService) GetGroup(ctx context.Context, id uuid.UUID) (*domain.Group, error) {
	return s.social.GetGroup(ctx, id)
}

func (s *SocialService) UpdateGroup(ctx context.Context, firebaseUID string, id uuid.UUID, in domain.UpdateGroupInput) (*domain.Group, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	g, err := s.social.GetGroup(ctx, id)
	if err != nil {
		return nil, err
	}
	if g.OwnerID != user.ID {
		return nil, apperrors.Forbidden("not the group owner")
	}
	return s.social.UpdateGroup(ctx, id, in)
}

func (s *SocialService) DeleteGroup(ctx context.Context, firebaseUID string, id uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	g, err := s.social.GetGroup(ctx, id)
	if err != nil {
		return err
	}
	if g.OwnerID != user.ID {
		return apperrors.Forbidden("not the group owner")
	}
	return s.social.DeleteGroup(ctx, id)
}

func (s *SocialService) JoinGroup(ctx context.Context, firebaseUID string, groupID uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	if _, err := s.social.GetGroup(ctx, groupID); err != nil {
		return err
	}
	return s.social.JoinGroup(ctx, groupID, user.ID)
}

func (s *SocialService) ListNotifications(ctx context.Context, firebaseUID string, limit int) ([]domain.Notification, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	return s.social.ListNotifications(ctx, user.ID, limit)
}

func (s *SocialService) MarkNotificationRead(ctx context.Context, firebaseUID string, id uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	return s.social.MarkNotificationRead(ctx, id, user.ID)
}

func (s *SocialService) RegisterDevice(ctx context.Context, firebaseUID string, in domain.RegisterDeviceInput) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	if in.FCMToken == "" || in.Platform == "" {
		return apperrors.BadRequest("fcm_token and platform are required")
	}
	return s.social.RegisterDevice(ctx, user.ID, in)
}
