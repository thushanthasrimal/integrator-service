package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const (
	ListingStatusDraft          = "DRAFT"
	ListingStatusPaymentPending = "PAYMENT_PENDING"
	ListingStatusActive         = "ACTIVE"
	ListingStatusExpired        = "EXPIRED"
	ListingStatusSold           = "SOLD"
	ListingStatusRemoved        = "REMOVED"
)

// MarketplaceListing is a vehicle for sale.
type MarketplaceListing struct {
	ID              uuid.UUID       `json:"id"`
	VehicleID       uuid.UUID       `json:"vehicle_id"`
	SellerID        uuid.UUID       `json:"seller_id"`
	Price           decimal.Decimal `json:"price"`
	Currency        string          `json:"currency"`
	AuctionEnabled  bool            `json:"auction_enabled"`
	Status          string          `json:"status"`
	ListingFeePaid  bool            `json:"listing_fee_paid"`
	PublishedAt     *time.Time      `json:"published_at,omitempty"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	Vehicle         *Vehicle        `json:"vehicle,omitempty"`
}

// CreateListingInput creates a draft listing.
type CreateListingInput struct {
	VehicleID      uuid.UUID       `json:"vehicle_id"`
	Price          decimal.Decimal `json:"price"`
	Currency       string          `json:"currency"`
	AuctionEnabled bool            `json:"auction_enabled"`
}

// UpdateListingInput updates a listing.
type UpdateListingInput struct {
	Price          *decimal.Decimal `json:"price"`
	Currency       *string          `json:"currency"`
	AuctionEnabled *bool            `json:"auction_enabled"`
}

// ListingFilters for search.
type ListingFilters struct {
	Brand        string
	Model        string
	YearMin      *int
	YearMax      *int
	PriceMin     *decimal.Decimal
	PriceMax     *decimal.Decimal
	VerifiedOnly bool
	AuctionOnly  bool
	Cursor       string
	Limit        int
}

// Bid is an auction bid.
type Bid struct {
	ID        uuid.UUID       `json:"id"`
	ListingID uuid.UUID       `json:"listing_id"`
	UserID    uuid.UUID       `json:"user_id"`
	Amount    decimal.Decimal `json:"amount"`
	CreatedAt time.Time       `json:"created_at"`
}

// PlaceBidInput places a bid.
type PlaceBidInput struct {
	Amount decimal.Decimal `json:"amount"`
}

// ListingInquiry is a buyer message to a listing seller.
type ListingInquiry struct {
	ID        uuid.UUID `json:"id"`
	ListingID uuid.UUID `json:"listing_id"`
	BuyerID   uuid.UUID `json:"buyer_id"`
	SellerID  uuid.UUID `json:"seller_id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateListingInquiryInput is the buyer contact-seller payload.
type CreateListingInquiryInput struct {
	Message string `json:"message"`
}
