package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository"
	"github.com/noventra/gearhound/services/api/internal/storage"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// VerificationService handles verification flows.
type VerificationService struct {
	verification *repository.VerificationRepository
	vehicles     *repository.VehicleRepository
	users        *repository.UserRepository
	social       *repository.SocialRepository
	storage      *storage.S3Storage
}

func NewVerificationService(
	verification *repository.VerificationRepository,
	vehicles *repository.VehicleRepository,
	users *repository.UserRepository,
	social *repository.SocialRepository,
	s3 *storage.S3Storage,
) *VerificationService {
	return &VerificationService{
		verification: verification,
		vehicles:     vehicles,
		users:        users,
		social:       social,
		storage:      s3,
	}
}

func (s *VerificationService) resolveUser(ctx context.Context, firebaseUID string) (*domain.User, error) {
	user, err := s.users.GetByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		if isNotFound(err) {
			return nil, apperrors.Unauthorized("user profile not synced")
		}
		return nil, err
	}
	return user, nil
}

func (s *VerificationService) ListNearbyCenters(ctx context.Context, q domain.NearbyCentersQuery) ([]domain.InspectionCenter, error) {
	if q.Radius <= 0 {
		q.Radius = 25
	}
	return s.verification.ListNearby(ctx, q.Lat, q.Lng, q.Radius, q.Limit)
}

func (s *VerificationService) GetCenter(ctx context.Context, id uuid.UUID) (*domain.InspectionCenter, error) {
	return s.verification.GetCenter(ctx, id)
}

func (s *VerificationService) CreateRequest(ctx context.Context, firebaseUID string, in domain.CreateVerificationRequestInput) (*domain.VerificationRequest, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	v, err := s.vehicles.GetByID(ctx, in.VehicleID)
	if err != nil {
		return nil, err
	}
	if v.OwnerID != user.ID {
		return nil, apperrors.Forbidden("not the vehicle owner")
	}
	return s.verification.CreateRequest(ctx, user.ID, in)
}

func (s *VerificationService) ListRequests(ctx context.Context, firebaseUID string) ([]domain.VerificationRequest, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	return s.verification.ListByUser(ctx, user.ID)
}

func (s *VerificationService) GetRequest(ctx context.Context, firebaseUID string, id uuid.UUID) (*domain.VerificationRequest, error) {
	user, err := s.resolveUser(ctx, firebaseUID)
	if err != nil {
		return nil, err
	}
	vr, err := s.verification.GetRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	if vr.UserID != user.ID && user.Role != domain.RoleAdmin {
		return nil, apperrors.Forbidden("access denied")
	}
	return vr, nil
}

func (s *VerificationService) PresignDocument(ctx context.Context, firebaseUID string, requestID uuid.UUID, in domain.PresignUploadInput) (*domain.PresignUploadResponse, error) {
	vr, err := s.GetRequest(ctx, firebaseUID, requestID)
	if err != nil {
		return nil, err
	}
	key := s.storage.BuildKey("verification/"+requestID.String(), in.Filename)
	url, exp, err := s.storage.PresignPut(ctx, key, in.ContentType)
	if err != nil {
		return nil, apperrors.Internal("failed to presign upload", err)
	}
	_ = vr
	return &domain.PresignUploadResponse{UploadURL: url, S3Key: key, ExpiresIn: exp}, nil
}

func (s *VerificationService) ConfirmDocument(ctx context.Context, firebaseUID string, requestID uuid.UUID, in domain.ConfirmUploadInput) (*domain.VerificationRequest, error) {
	vr, err := s.GetRequest(ctx, firebaseUID, requestID)
	if err != nil {
		return nil, err
	}
	if vr.Status != domain.VerificationRequestPending {
		return nil, apperrors.BadRequest("documents can only be added while pending review")
	}
	var report, invoice *string
	var images, other []string
	switch in.DocType {
	case "report":
		report = &in.S3Key
	case "invoice":
		invoice = &in.S3Key
	case "image":
		images = append(vr.InspectionImagesS3, in.S3Key)
	case "other":
		other = append(vr.OtherDocsS3, in.S3Key)
	default:
		other = append(vr.OtherDocsS3, in.S3Key)
	}
	if err := s.verification.UpdateRequestDocs(ctx, requestID, report, invoice, images, other); err != nil {
		return nil, err
	}
	return s.verification.GetRequest(ctx, requestID)
}

func (s *VerificationService) Approve(ctx context.Context, adminID uuid.UUID, id uuid.UUID) (*domain.VerificationRequest, error) {
	vr, err := s.verification.ApproveRequest(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = s.social.CreateNotification(ctx, vr.UserID, "verification.approved", map[string]any{
		"verification_request_id": vr.ID,
		"message":                 "Your verification request was approved. Please complete payment to activate VERIFIED badge.",
	})
	_ = s.social.WriteAudit(ctx, adminID, "verification.approve", "verification_request", id, nil)
	return vr, nil
}

func (s *VerificationService) Reject(ctx context.Context, adminID uuid.UUID, id uuid.UUID, notes string) (*domain.VerificationRequest, error) {
	vr, err := s.verification.RejectRequest(ctx, id, notes)
	if err != nil {
		return nil, err
	}
	_ = s.social.CreateNotification(ctx, vr.UserID, "verification.rejected", map[string]any{
		"verification_request_id": vr.ID,
		"admin_notes":             notes,
	})
	_ = s.social.WriteAudit(ctx, adminID, "verification.reject", "verification_request", id, map[string]any{"notes": notes})
	return vr, nil
}

func (s *VerificationService) CreateCenter(ctx context.Context, adminID uuid.UUID, in domain.CreateInspectionCenterInput) (*domain.InspectionCenter, error) {
	c, err := s.verification.CreateCenter(ctx, in)
	if err != nil {
		return nil, err
	}
	_ = s.social.WriteAudit(ctx, adminID, "inspection_center.create", "inspection_center", c.ID, nil)
	return c, nil
}
