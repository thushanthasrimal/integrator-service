package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

// VehicleRepository persists vehicles and related data.
type VehicleRepository struct {
	db *postgres.DB
}

func NewVehicleRepository(db *postgres.DB) *VehicleRepository {
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) Create(ctx context.Context, ownerID uuid.UUID, in domain.CreateVehicleInput) (*domain.Vehicle, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		INSERT INTO vehicles (owner_id, brand, model, year, chassis_no, engine_no, mileage, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, owner_id, brand, model, year, chassis_no, engine_no, mileage, description,
		          verification_status, is_verified, verified_at, verified_expires_at, created_at, updated_at
	`
	row := r.db.Pool.QueryRow(ctx, q, ownerID, in.Brand, in.Model, in.Year, in.ChassisNo, in.EngineNo, in.Mileage, in.Description)
	return scanVehicle(row)
}

func (r *VehicleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Vehicle, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, owner_id, brand, model, year, chassis_no, engine_no, mileage, description,
		       verification_status, is_verified, verified_at, verified_expires_at, created_at, updated_at
		FROM vehicles WHERE id = $1
	`
	return scanVehicle(r.db.Pool.QueryRow(ctx, q, id))
}

func (r *VehicleRepository) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]domain.Vehicle, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, owner_id, brand, model, year, chassis_no, engine_no, mileage, description,
		       verification_status, is_verified, verified_at, verified_expires_at, created_at, updated_at
		FROM vehicles WHERE owner_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.db.Pool.Query(ctx, q, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVehicleRows(rows)
}

func (r *VehicleRepository) Update(ctx context.Context, id uuid.UUID, in domain.UpdateVehicleInput) (*domain.Vehicle, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	v, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	brand, model, year, chassis, engine, mileage, desc := v.Brand, v.Model, v.Year, v.ChassisNo, v.EngineNo, v.Mileage, v.Description
	if in.Brand != nil {
		brand = *in.Brand
	}
	if in.Model != nil {
		model = *in.Model
	}
	if in.Year != nil {
		year = *in.Year
	}
	if in.ChassisNo != nil {
		chassis = in.ChassisNo
	}
	if in.EngineNo != nil {
		engine = in.EngineNo
	}
	if in.Mileage != nil {
		mileage = in.Mileage
	}
	if in.Description != nil {
		desc = in.Description
	}
	const q = `
		UPDATE vehicles SET brand=$2, model=$3, year=$4, chassis_no=$5, engine_no=$6, mileage=$7,
			description=$8, updated_at=NOW()
		WHERE id=$1
		RETURNING id, owner_id, brand, model, year, chassis_no, engine_no, mileage, description,
		          verification_status, is_verified, verified_at, verified_expires_at, created_at, updated_at
	`
	return scanVehicle(r.db.Pool.QueryRow(ctx, q, id, brand, model, year, chassis, engine, mileage, desc))
}

func (r *VehicleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM vehicles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("vehicle not found")
	}
	return nil
}

func (r *VehicleRepository) SetVerified(ctx context.Context, vehicleID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE vehicles SET is_verified=true, verification_status=$2, verified_at=NOW(), updated_at=NOW()
		WHERE id=$1`, vehicleID, domain.VerificationStatusVerified)
	return err
}

func (r *VehicleRepository) AddMedia(ctx context.Context, vehicleID uuid.UUID, s3Key, mediaType string, sortOrder int) (*domain.VehicleMedia, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		INSERT INTO vehicle_media (vehicle_id, s3_key, media_type, sort_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id, vehicle_id, s3_key, media_type, sort_order, created_at
	`
	var m domain.VehicleMedia
	err := r.db.Pool.QueryRow(ctx, q, vehicleID, s3Key, mediaType, sortOrder).Scan(
		&m.ID, &m.VehicleID, &m.S3Key, &m.MediaType, &m.SortOrder, &m.CreatedAt,
	)
	return &m, err
}

func (r *VehicleRepository) ListMedia(ctx context.Context, vehicleID uuid.UUID) ([]domain.VehicleMedia, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, vehicle_id, s3_key, media_type, sort_order, created_at
		FROM vehicle_media WHERE vehicle_id=$1 ORDER BY sort_order, created_at`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.VehicleMedia
	for rows.Next() {
		var m domain.VehicleMedia
		if err := rows.Scan(&m.ID, &m.VehicleID, &m.S3Key, &m.MediaType, &m.SortOrder, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *VehicleRepository) AddDocument(ctx context.Context, vehicleID uuid.UUID, docType, s3Key string) (*domain.VehicleDocument, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var d domain.VehicleDocument
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO vehicle_documents (vehicle_id, doc_type, s3_key)
		VALUES ($1, $2, $3)
		RETURNING id, vehicle_id, doc_type, s3_key, verified, created_at`,
		vehicleID, docType, s3Key,
	).Scan(&d.ID, &d.VehicleID, &d.DocType, &d.S3Key, &d.Verified, &d.CreatedAt)
	return &d, err
}

func (r *VehicleRepository) ListDocuments(ctx context.Context, vehicleID uuid.UUID) ([]domain.VehicleDocument, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, vehicle_id, doc_type, s3_key, verified, created_at
		FROM vehicle_documents WHERE vehicle_id=$1 ORDER BY created_at`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.VehicleDocument
	for rows.Next() {
		var d domain.VehicleDocument
		if err := rows.Scan(&d.ID, &d.VehicleID, &d.DocType, &d.S3Key, &d.Verified, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *VehicleRepository) CreateModification(ctx context.Context, vehicleID uuid.UUID, in domain.CreateModificationInput) (*domain.VehicleModification, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var installed *time.Time
	if in.InstalledAt != nil && *in.InstalledAt != "" {
		t, err := time.Parse("2006-01-02", *in.InstalledAt)
		if err == nil {
			installed = &t
		}
	}
	var m domain.VehicleModification
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO vehicle_modifications (vehicle_id, title, description, installed_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, vehicle_id, title, description, installed_at, created_at, updated_at`,
		vehicleID, in.Title, in.Description, installed,
	).Scan(&m.ID, &m.VehicleID, &m.Title, &m.Description, &m.InstalledAt, &m.CreatedAt, &m.UpdatedAt)
	return &m, err
}

func (r *VehicleRepository) GetModification(ctx context.Context, id uuid.UUID) (*domain.VehicleModification, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var m domain.VehicleModification
	err := r.db.Pool.QueryRow(ctx, `
		SELECT id, vehicle_id, title, description, installed_at, created_at, updated_at
		FROM vehicle_modifications WHERE id=$1`, id,
	).Scan(&m.ID, &m.VehicleID, &m.Title, &m.Description, &m.InstalledAt, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("modification not found")
	}
	return &m, err
}

func (r *VehicleRepository) ListModifications(ctx context.Context, vehicleID uuid.UUID) ([]domain.VehicleModification, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, vehicle_id, title, description, installed_at, created_at, updated_at
		FROM vehicle_modifications WHERE vehicle_id=$1 ORDER BY created_at DESC`, vehicleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.VehicleModification
	for rows.Next() {
		var m domain.VehicleModification
		if err := rows.Scan(&m.ID, &m.VehicleID, &m.Title, &m.Description, &m.InstalledAt, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *VehicleRepository) UpdateModification(ctx context.Context, id uuid.UUID, in domain.UpdateModificationInput) (*domain.VehicleModification, error) {
	m, err := r.GetModification(ctx, id)
	if err != nil {
		return nil, err
	}
	title, desc, installed := m.Title, m.Description, m.InstalledAt
	if in.Title != nil {
		title = *in.Title
	}
	if in.Description != nil {
		desc = in.Description
	}
	if in.InstalledAt != nil && *in.InstalledAt != "" {
		t, err := time.Parse("2006-01-02", *in.InstalledAt)
		if err == nil {
			installed = &t
		}
	}
	err = r.db.Pool.QueryRow(ctx, `
		UPDATE vehicle_modifications SET title=$2, description=$3, installed_at=$4, updated_at=NOW()
		WHERE id=$1
		RETURNING id, vehicle_id, title, description, installed_at, created_at, updated_at`,
		id, title, desc, installed,
	).Scan(&m.ID, &m.VehicleID, &m.Title, &m.Description, &m.InstalledAt, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *VehicleRepository) DeleteModification(ctx context.Context, id uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	tag, err := r.db.Pool.Exec(ctx, `DELETE FROM vehicle_modifications WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperrors.NotFound("modification not found")
	}
	return nil
}

func scanVehicle(row pgx.Row) (*domain.Vehicle, error) {
	var v domain.Vehicle
	err := row.Scan(
		&v.ID, &v.OwnerID, &v.Brand, &v.Model, &v.Year, &v.ChassisNo, &v.EngineNo, &v.Mileage, &v.Description,
		&v.VerificationStatus, &v.IsVerified, &v.VerifiedAt, &v.VerifiedExpiresAt, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("vehicle not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan vehicle: %w", err)
	}
	v.ShowVerifiedBadge = domain.ComputeShowVerifiedBadge(&v)
	return &v, nil
}

func scanVehicleRows(rows pgx.Rows) ([]domain.Vehicle, error) {
	var out []domain.Vehicle
	for rows.Next() {
		var v domain.Vehicle
		if err := rows.Scan(
			&v.ID, &v.OwnerID, &v.Brand, &v.Model, &v.Year, &v.ChassisNo, &v.EngineNo, &v.Mileage, &v.Description,
			&v.VerificationStatus, &v.IsVerified, &v.VerifiedAt, &v.VerifiedExpiresAt, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, err
		}
		v.ShowVerifiedBadge = domain.ComputeShowVerifiedBadge(&v)
		out = append(out, v)
	}
	return out, rows.Err()
}
