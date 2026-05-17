package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// VerificationRepository handles inspection centers and verification requests.
type VerificationRepository struct {
	db *postgres.DB
}

func NewVerificationRepository(db *postgres.DB) *VerificationRepository {
	return &VerificationRepository{db: db}
}

func (r *VerificationRepository) ListNearby(ctx context.Context, lat, lng, radiusKm float64, limit int) ([]domain.InspectionCenter, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	// Approximate bounding box then filter by haversine in SQL.
	delta := radiusKm / 111.0
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, name, location, latitude, longitude, rating, verified_partner, status, created_at
		FROM inspection_centers
		WHERE status = 'ACTIVE'
		  AND latitude BETWEEN $1 AND $2
		  AND longitude BETWEEN $3 AND $4
		LIMIT $5`,
		lat-delta, lat+delta, lng-delta, lng+delta, limit*3,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.InspectionCenter
	for rows.Next() {
		c, err := scanCenter(rows)
		if err != nil {
			return nil, err
		}
		dist := haversineKm(lat, lng, c.Latitude, c.Longitude)
		if dist <= radiusKm {
			c.DistanceKm = &dist
			out = append(out, c)
		}
		if len(out) >= limit {
			break
		}
	}
	return out, rows.Err()
}

func (r *VerificationRepository) GetCenter(ctx context.Context, id uuid.UUID) (*domain.InspectionCenter, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	row := r.db.Pool.QueryRow(ctx, `
		SELECT id, name, location, latitude, longitude, rating, verified_partner, status, created_at
		FROM inspection_centers WHERE id=$1`, id)
	var c domain.InspectionCenter
	err := row.Scan(&c.ID, &c.Name, &c.Location, &c.Latitude, &c.Longitude, &c.Rating, &c.VerifiedPartner, &c.Status, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("inspection center not found")
	}
	return &c, err
}

func (r *VerificationRepository) CreateCenter(ctx context.Context, in domain.CreateInspectionCenterInput) (*domain.InspectionCenter, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var c domain.InspectionCenter
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO inspection_centers (name, location, latitude, longitude, rating, verified_partner)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, location, latitude, longitude, rating, verified_partner, status, created_at`,
		in.Name, in.Location, in.Latitude, in.Longitude, in.Rating, in.VerifiedPartner,
	).Scan(&c.ID, &c.Name, &c.Location, &c.Latitude, &c.Longitude, &c.Rating, &c.VerifiedPartner, &c.Status, &c.CreatedAt)
	return &c, err
}

func (r *VerificationRepository) CreateRequest(ctx context.Context, userID uuid.UUID, in domain.CreateVerificationRequestInput) (*domain.VerificationRequest, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var inspectionDate *time.Time
	if in.InspectionDate != nil && *in.InspectionDate != "" {
		t, err := time.Parse("2006-01-02", *in.InspectionDate)
		if err == nil {
			inspectionDate = &t
		}
	}
	const q = `
		INSERT INTO verification_requests (vehicle_id, user_id, inspection_center_id, inspection_date, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, vehicle_id, user_id, inspection_center_id, inspection_date,
		          report_document_s3, inspection_images_s3, invoice_s3, other_docs_s3,
		          status, admin_notes, created_at, reviewed_at
	`
	return scanVerificationRequest(r.db.Pool.QueryRow(ctx, q,
		in.VehicleID, userID, in.InspectionCenterID, inspectionDate, domain.VerificationRequestPending,
	))
}

func (r *VerificationRepository) GetRequest(ctx context.Context, id uuid.UUID) (*domain.VerificationRequest, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, vehicle_id, user_id, inspection_center_id, inspection_date,
		       report_document_s3, inspection_images_s3, invoice_s3, other_docs_s3,
		       status, admin_notes, created_at, reviewed_at
		FROM verification_requests WHERE id=$1
	`
	return scanVerificationRequest(r.db.Pool.QueryRow(ctx, q, id))
}

func (r *VerificationRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]domain.VerificationRequest, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, vehicle_id, user_id, inspection_center_id, inspection_date,
		       report_document_s3, inspection_images_s3, invoice_s3, other_docs_s3,
		       status, admin_notes, created_at, reviewed_at
		FROM verification_requests WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.VerificationRequest
	for rows.Next() {
		vr, err := scanVerificationRequestRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *vr)
	}
	return out, rows.Err()
}

func (r *VerificationRepository) UpdateRequestDocs(ctx context.Context, id uuid.UUID, report, invoice *string, images, other []string) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	imgJSON, _ := json.Marshal(images)
	otherJSON, _ := json.Marshal(other)
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE verification_requests
		SET report_document_s3=COALESCE($2, report_document_s3),
		    invoice_s3=COALESCE($3, invoice_s3),
		    inspection_images_s3=CASE WHEN $4::jsonb = '[]'::jsonb THEN inspection_images_s3 ELSE $4::jsonb END,
		    other_docs_s3=CASE WHEN $5::jsonb = '[]'::jsonb THEN other_docs_s3 ELSE $5::jsonb END
		WHERE id=$1`, id, report, invoice, string(imgJSON), string(otherJSON))
	return err
}

func (r *VerificationRepository) ApproveRequest(ctx context.Context, id uuid.UUID) (*domain.VerificationRequest, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		UPDATE verification_requests
		SET status=$2, reviewed_at=NOW()
		WHERE id=$1 AND status=$3
		RETURNING id, vehicle_id, user_id, inspection_center_id, inspection_date,
		          report_document_s3, inspection_images_s3, invoice_s3, other_docs_s3,
		          status, admin_notes, created_at, reviewed_at
	`
	vr, err := scanVerificationRequest(r.db.Pool.QueryRow(ctx, q, id, domain.VerificationRequestApprovedPayment, domain.VerificationRequestPending))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.BadRequest("request must be pending review")
	}
	return vr, err
}

func (r *VerificationRepository) RejectRequest(ctx context.Context, id uuid.UUID, notes string) (*domain.VerificationRequest, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		UPDATE verification_requests
		SET status=$2, admin_notes=$3, reviewed_at=NOW()
		WHERE id=$1 AND status=$4
		RETURNING id, vehicle_id, user_id, inspection_center_id, inspection_date,
		          report_document_s3, inspection_images_s3, invoice_s3, other_docs_s3,
		          status, admin_notes, created_at, reviewed_at
	`
	return scanVerificationRequest(r.db.Pool.QueryRow(ctx, q, id, domain.VerificationRequestRejected, notes, domain.VerificationRequestPending))
}

func (r *VerificationRepository) MarkVerified(ctx context.Context, id uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE verification_requests SET status=$2, reviewed_at=NOW()
		WHERE id=$1`, id, domain.VerificationRequestVerified)
	return err
}

func scanCenter(rows pgx.Rows) (domain.InspectionCenter, error) {
	var c domain.InspectionCenter
	err := rows.Scan(&c.ID, &c.Name, &c.Location, &c.Latitude, &c.Longitude, &c.Rating, &c.VerifiedPartner, &c.Status, &c.CreatedAt)
	return c, err
}

func scanVerificationRequest(row pgx.Row) (*domain.VerificationRequest, error) {
	var vr domain.VerificationRequest
	var imagesJSON, otherJSON []byte
	err := row.Scan(
		&vr.ID, &vr.VehicleID, &vr.UserID, &vr.InspectionCenterID, &vr.InspectionDate,
		&vr.ReportDocumentS3, &imagesJSON, &vr.InvoiceS3, &otherJSON,
		&vr.Status, &vr.AdminNotes, &vr.CreatedAt, &vr.ReviewedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("verification request not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan verification request: %w", err)
	}
	_ = json.Unmarshal(imagesJSON, &vr.InspectionImagesS3)
	_ = json.Unmarshal(otherJSON, &vr.OtherDocsS3)
	return &vr, nil
}

func scanVerificationRequestRow(rows pgx.Rows) (*domain.VerificationRequest, error) {
	var vr domain.VerificationRequest
	var imagesJSON, otherJSON []byte
	err := rows.Scan(
		&vr.ID, &vr.VehicleID, &vr.UserID, &vr.InspectionCenterID, &vr.InspectionDate,
		&vr.ReportDocumentS3, &imagesJSON, &vr.InvoiceS3, &otherJSON,
		&vr.Status, &vr.AdminNotes, &vr.CreatedAt, &vr.ReviewedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(imagesJSON, &vr.InspectionImagesS3)
	_ = json.Unmarshal(otherJSON, &vr.OtherDocsS3)
	return &vr, nil
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}
