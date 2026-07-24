package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	PaymentTypeVerification = "VERIFICATION"
	PaymentTypeListing        = "LISTING"

	PaymentStatusPending   = "PENDING"
	PaymentStatusSuccess   = "SUCCESS"
	PaymentStatusFailed    = "FAILED"
	PaymentStatusCancelled = "CANCELLED"
)

// Payment is a PayHere payment record.
type Payment struct {
	ID               uuid.UUID       `json:"id"`
	UserID           uuid.UUID       `json:"user_id"`
	VehicleID        *uuid.UUID      `json:"vehicle_id,omitempty"`
	ReferenceID      uuid.UUID       `json:"reference_id"`
	PaymentType      string          `json:"payment_type"`
	Amount           decimal.Decimal `json:"amount"`
	Currency         string          `json:"currency"`
	Status           string          `json:"status"`
	PayHereOrderID   string          `json:"payhere_order_id"`
	PayHerePaymentID *string         `json:"payhere_payment_id,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	PaidAt           *time.Time      `json:"paid_at,omitempty"`
}

// CreateVerificationPaymentInput starts verification checkout.
type CreateVerificationPaymentInput struct {
	VerificationRequestID uuid.UUID `json:"verification_request_id"`
}

// CreateListingPaymentInput starts listing checkout.
type CreateListingPaymentInput struct {
	ListingID uuid.UUID `json:"listing_id"`
}

// MockCompleteListingPaymentInput activates a listing without PayHere (Phase 1 / dev).
type MockCompleteListingPaymentInput struct {
	ListingID uuid.UUID `json:"listing_id"`
}

// PayHereCheckoutPayload is returned to the mobile client.
type PayHereCheckoutPayload struct {
	CheckoutURL string `json:"checkout_url"`
	MerchantID  string `json:"merchant_id"`
	ReturnURL   string `json:"return_url"`
	CancelURL   string `json:"cancel_url"`
	NotifyURL   string `json:"notify_url"`
	OrderID     string `json:"order_id"`
	Items       string `json:"items"`
	Currency    string `json:"currency"`
	Amount      string `json:"amount"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Address     string `json:"address"`
	City        string `json:"city"`
	Country     string `json:"country"`
	Hash        string `json:"hash"`
}

// PayHereWebhookPayload is the notify callback body.
type PayHereWebhookPayload struct {
	MerchantID      string `form:"merchant_id"`
	OrderID         string `form:"order_id"`
	PaymentID       string `form:"payment_id"`
	PayHereAmount   string `form:"payhere_amount"`
	PayHereCurrency string `form:"payhere_currency"`
	StatusCode      string `form:"status_code"`
	MD5Sig          string `form:"md5sig"`
	Raw             json.RawMessage
}
