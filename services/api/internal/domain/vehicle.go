package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	VerificationStatusUnverified = "UNVERIFIED"
	VerificationStatusPending    = "PENDING_REVIEW"
	VerificationStatusVerified   = "VERIFIED"
)

// Vehicle is a user's vehicle profile.
type Vehicle struct {
	ID                 uuid.UUID  `json:"id"`
	OwnerID            uuid.UUID  `json:"owner_id"`
	Brand              string     `json:"brand"`
	Model              string     `json:"model"`
	Year               int        `json:"year"`
	ChassisNo          *string    `json:"chassis_no,omitempty"`
	EngineNo           *string    `json:"engine_no,omitempty"`
	Mileage            *int       `json:"mileage,omitempty"`
	Description        *string    `json:"description,omitempty"`
	VerificationStatus string     `json:"verification_status"`
	IsVerified         bool       `json:"is_verified"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	VerifiedExpiresAt  *time.Time `json:"verified_expires_at,omitempty"`
	ShowVerifiedBadge  bool       `json:"show_verified_badge"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	Media              []VehicleMedia       `json:"media,omitempty"`
	Documents          []VehicleDocument    `json:"documents,omitempty"`
	Modifications      []VehicleModification `json:"modifications,omitempty"`
}

// VehicleMedia is a photo or video reference.
type VehicleMedia struct {
	ID        uuid.UUID `json:"id"`
	VehicleID uuid.UUID `json:"vehicle_id"`
	S3Key     string    `json:"s3_key"`
	MediaType string    `json:"media_type"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	// URL is a short-lived signed GET URL for displaying the media.
	URL string `json:"url,omitempty"`
}

// VehicleDocument is an uploaded document reference.
type VehicleDocument struct {
	ID        uuid.UUID `json:"id"`
	VehicleID uuid.UUID `json:"vehicle_id"`
	DocType   string    `json:"doc_type"`
	S3Key     string    `json:"s3_key"`
	Verified  bool      `json:"verified"`
	CreatedAt time.Time `json:"created_at"`
}

// VehicleModification is a modification record.
type VehicleModification struct {
	ID           uuid.UUID  `json:"id"`
	VehicleID    uuid.UUID  `json:"vehicle_id"`
	Title        string     `json:"title"`
	Description  *string    `json:"description,omitempty"`
	InstalledAt  *time.Time `json:"installed_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// CreateVehicleInput is the payload for creating a vehicle.
type CreateVehicleInput struct {
	Brand       string  `json:"brand"`
	Model       string  `json:"model"`
	Year        int     `json:"year"`
	ChassisNo   *string `json:"chassis_no"`
	EngineNo    *string `json:"engine_no"`
	Mileage     *int    `json:"mileage"`
	Description *string `json:"description"`
}

// UpdateVehicleInput is the payload for updating a vehicle.
type UpdateVehicleInput struct {
	Brand       *string `json:"brand"`
	Model       *string `json:"model"`
	Year        *int    `json:"year"`
	ChassisNo   *string `json:"chassis_no"`
	EngineNo    *string `json:"engine_no"`
	Mileage     *int    `json:"mileage"`
	Description *string `json:"description"`
}

// CreateModificationInput creates a modification.
type CreateModificationInput struct {
	Title       string  `json:"title"`
	Description *string `json:"description"`
	InstalledAt *string `json:"installed_at"`
}

// UpdateModificationInput updates a modification.
type UpdateModificationInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	InstalledAt *string `json:"installed_at"`
}

// PresignUploadInput requests a presigned upload URL.
type PresignUploadInput struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	MediaType   string `json:"media_type"`
	DocType     string `json:"doc_type"`
}

// PresignUploadResponse returns upload instructions.
type PresignUploadResponse struct {
	UploadURL string `json:"upload_url"`
	S3Key     string `json:"s3_key"`
	ExpiresIn int    `json:"expires_in"`
}

// ConfirmUploadInput confirms an upload completed.
type ConfirmUploadInput struct {
	S3Key       string `json:"s3_key"`
	MediaType   string `json:"media_type"`
	DocType     string `json:"doc_type"`
	SortOrder   *int   `json:"sort_order"`
}

// VehicleVerificationInfo is public verification state for a vehicle.
type VehicleVerificationInfo struct {
	VehicleID          uuid.UUID  `json:"vehicle_id"`
	IsVerified         bool       `json:"is_verified"`
	ShowVerifiedBadge  bool       `json:"show_verified_badge"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	VerifiedExpiresAt  *time.Time `json:"verified_expires_at,omitempty"`
	VerificationStatus string     `json:"verification_status"`
}

func ComputeShowVerifiedBadge(v *Vehicle) bool {
	if v == nil || !v.IsVerified {
		return false
	}
	if v.VerifiedExpiresAt != nil && v.VerifiedExpiresAt.Before(time.Now()) {
		return false
	}
	return true
}
