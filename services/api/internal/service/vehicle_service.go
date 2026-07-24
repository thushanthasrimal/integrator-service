package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/internal/storage"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// VehicleService handles vehicle business logic.
type VehicleService struct {
	vehicles *repository.VehicleRepository
	users    *repository.UserRepository
	storage  *storage.S3Storage
}

func NewVehicleService(vehicles *repository.VehicleRepository, users *repository.UserRepository, s3 *storage.S3Storage) *VehicleService {
	return &VehicleService{vehicles: vehicles, users: users, storage: s3}
}

func (s *VehicleService) resolveUser(ctx context.Context, firebaseUID string) (*domain.User, error) {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.Unauthorized("user profile not synced")
		}
		return nil, err
	}
	return user, nil
}

func (s *VehicleService) Create(ctx context.Context, firebaseUID string, in domain.CreateVehicleInput) (*domain.Vehicle, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	if in.Brand == "" || in.Model == "" || in.Year == 0 {
		return nil, apperrors.BadRequest("brand, model, and year are required")
	}
	return s.vehicles.Create(ctx, user.ID, in)
}

func (s *VehicleService) GetByID(ctx context.Context, id uuid.UUID, includeRelated bool) (*domain.Vehicle, error) {
	v, err := s.vehicles.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if includeRelated {
		v.Media, _ = s.vehicles.ListMedia(ctx, id)
		v.Documents, _ = s.vehicles.ListDocuments(ctx, id)
		v.Modifications, _ = s.vehicles.ListModifications(ctx, id)
	}
	return v, nil
}

func (s *VehicleService) ListMine(ctx context.Context, firebaseUID string) ([]domain.Vehicle, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	return s.vehicles.ListByOwner(ctx, user.ID)
}

func (s *VehicleService) Update(ctx context.Context, firebaseUID string, id uuid.UUID, in domain.UpdateVehicleInput) (*domain.Vehicle, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	v, err := s.vehicles.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if v.OwnerID != user.ID {
		return nil, apperrors.Forbidden("not the vehicle owner")
	}
	return s.vehicles.Update(ctx, id, in)
}

func (s *VehicleService) Delete(ctx context.Context, firebaseUID string, id uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	v, err := s.vehicles.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if v.OwnerID != user.ID {
		return apperrors.Forbidden("not the vehicle owner")
	}
	return s.vehicles.Delete(ctx, id)
}

func (s *VehicleService) PresignMedia(ctx context.Context, firebaseUID string, vehicleID uuid.UUID, in domain.PresignUploadInput) (*domain.PresignUploadResponse, error) {
	if err := s.ensureOwner(ctx, firebaseUID, vehicleID); err != nil {
		return nil, err
	}
	mediaType := in.MediaType
	if mediaType == "" {
		mediaType = "photo"
	}
	key := s.storage.BuildKey(fmt.Sprintf("vehicles/%s/media", vehicleID), in.Filename)
	url, exp, err := s.storage.PresignPut(ctx, key, in.ContentType)
	if err != nil {
		return nil, apperrors.Internal("failed to presign upload", err)
	}
	return &domain.PresignUploadResponse{UploadURL: url, S3Key: key, ExpiresIn: exp}, nil
}

func (s *VehicleService) ConfirmMedia(ctx context.Context, firebaseUID string, vehicleID uuid.UUID, in domain.ConfirmUploadInput) (*domain.VehicleMedia, error) {
	if err := s.ensureOwner(ctx, firebaseUID, vehicleID); err != nil {
		return nil, err
	}
	sortOrder := 0
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}
	mediaType := in.MediaType
	if mediaType == "" {
		mediaType = "photo"
	}
	return s.vehicles.AddMedia(ctx, vehicleID, in.S3Key, mediaType, sortOrder)
}

func (s *VehicleService) PresignDocument(ctx context.Context, firebaseUID string, vehicleID uuid.UUID, in domain.PresignUploadInput) (*domain.PresignUploadResponse, error) {
	if err := s.ensureOwner(ctx, firebaseUID, vehicleID); err != nil {
		return nil, err
	}
	key := s.storage.BuildKey(fmt.Sprintf("vehicles/%s/documents", vehicleID), in.Filename)
	url, exp, err := s.storage.PresignPut(ctx, key, in.ContentType)
	if err != nil {
		return nil, apperrors.Internal("failed to presign upload", err)
	}
	return &domain.PresignUploadResponse{UploadURL: url, S3Key: key, ExpiresIn: exp}, nil
}

func (s *VehicleService) ConfirmDocument(ctx context.Context, firebaseUID string, vehicleID uuid.UUID, in domain.ConfirmUploadInput) (*domain.VehicleDocument, error) {
	if err := s.ensureOwner(ctx, firebaseUID, vehicleID); err != nil {
		return nil, err
	}
	docType := in.DocType
	if docType == "" {
		docType = "other"
	}
	return s.vehicles.AddDocument(ctx, vehicleID, docType, in.S3Key)
}

func (s *VehicleService) GetVerificationInfo(ctx context.Context, vehicleID uuid.UUID) (*domain.VehicleVerificationInfo, error) {
	v, err := s.vehicles.GetByID(ctx, vehicleID)
	if err != nil {
		return nil, err
	}
	return &domain.VehicleVerificationInfo{
		VehicleID:            v.ID,
		IsVerified:           v.IsVerified,
		ShowVerifiedBadge:    v.ShowVerifiedBadge,
		VerifiedAt:           v.VerifiedAt,
		VerifiedExpiresAt:    v.VerifiedExpiresAt,
		VerificationStatus:   v.VerificationStatus,
	}, nil
}

func (s *VehicleService) CreateModification(ctx context.Context, firebaseUID string, vehicleID uuid.UUID, in domain.CreateModificationInput) (*domain.VehicleModification, error) {
	if err := s.ensureOwner(ctx, firebaseUID, vehicleID); err != nil {
		return nil, err
	}
	return s.vehicles.CreateModification(ctx, vehicleID, in)
}

func (s *VehicleService) UpdateModification(ctx context.Context, firebaseUID string, modID uuid.UUID, in domain.UpdateModificationInput) (*domain.VehicleModification, error) {
	m, err := s.vehicles.GetModification(ctx, modID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureOwner(ctx, firebaseUID, m.VehicleID); err != nil {
		return nil, err
	}
	return s.vehicles.UpdateModification(ctx, modID, in)
}

func (s *VehicleService) DeleteModification(ctx context.Context, firebaseUID string, modID uuid.UUID) error {
	m, err := s.vehicles.GetModification(ctx, modID)
	if err != nil {
		return err
	}
	if err := s.ensureOwner(ctx, firebaseUID, m.VehicleID); err != nil {
		return err
	}
	return s.vehicles.DeleteModification(ctx, modID)
}

func (s *VehicleService) ensureOwner(ctx context.Context, firebaseUID string, vehicleID uuid.UUID) error {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return err
	}
	v, err := s.vehicles.GetByID(ctx, vehicleID)
	if err != nil {
		return err
	}
	if v.OwnerID != user.ID {
		return apperrors.Forbidden("not the vehicle owner")
	}
	return nil
}
