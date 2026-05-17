package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	VerificationRequestPending           = "PENDING_REVIEW"
	VerificationRequestApprovedPayment   = "APPROVED_PAYMENT_PENDING"
	VerificationRequestRejected          = "REJECTED"
	VerificationRequestVerified          = "VERIFIED"
)

// InspectionCenter is a partner garage on the map.
type InspectionCenter struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Location        string    `json:"location"`
	Latitude        float64   `json:"latitude"`
	Longitude       float64   `json:"longitude"`
	Rating          float64   `json:"rating"`
	VerifiedPartner bool      `json:"verified_partner"`
	Status          string    `json:"status"`
	DistanceKm      *float64  `json:"distance_km,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// VerificationRequest is a vehicle verification submission.
type VerificationRequest struct {
	ID                  uuid.UUID  `json:"id"`
	VehicleID           uuid.UUID  `json:"vehicle_id"`
	UserID              uuid.UUID  `json:"user_id"`
	InspectionCenterID  *uuid.UUID `json:"inspection_center_id,omitempty"`
	InspectionDate      *time.Time `json:"inspection_date,omitempty"`
	ReportDocumentS3    *string    `json:"report_document_s3,omitempty"`
	InspectionImagesS3  []string   `json:"inspection_images_s3"`
	InvoiceS3           *string    `json:"invoice_s3,omitempty"`
	OtherDocsS3         []string   `json:"other_docs_s3"`
	Status              string     `json:"status"`
	AdminNotes          *string    `json:"admin_notes,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	ReviewedAt          *time.Time `json:"reviewed_at,omitempty"`
}

// CreateVerificationRequestInput starts a verification request.
type CreateVerificationRequestInput struct {
	VehicleID          uuid.UUID  `json:"vehicle_id"`
	InspectionCenterID *uuid.UUID `json:"inspection_center_id"`
	InspectionDate     *string    `json:"inspection_date"`
}

// CreateInspectionCenterInput is admin-only.
type CreateInspectionCenterInput struct {
	Name            string  `json:"name"`
	Location        string  `json:"location"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Rating          float64 `json:"rating"`
	VerifiedPartner bool    `json:"verified_partner"`
}

// RejectVerificationInput is admin rejection payload.
type RejectVerificationInput struct {
	AdminNotes string `json:"admin_notes"`
}

// NearbyCentersQuery query params.
type NearbyCentersQuery struct {
	Lat    float64
	Lng    float64
	Radius float64
	Limit  int
}
