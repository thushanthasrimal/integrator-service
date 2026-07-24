package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/noventra/gearhound/services/api/internal/domain"
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
	"github.com/noventra/gearhound/services/api/pkg/pagination"
	"github.com/shopspring/decimal"
)

// MarketplaceRepository handles listings and bids.
type MarketplaceRepository struct {
	db *postgres.DB
}

func NewMarketplaceRepository(db *postgres.DB) *MarketplaceRepository {
	return &MarketplaceRepository{db: db}
}

func (r *MarketplaceRepository) Create(ctx context.Context, sellerID uuid.UUID, in domain.CreateListingInput) (*domain.MarketplaceListing, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	currency := in.Currency
	if currency == "" {
		currency = "LKR"
	}
	const q = `
		INSERT INTO marketplace_listings (vehicle_id, seller_id, price, currency, auction_enabled, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, vehicle_id, seller_id, price, currency, auction_enabled, status,
		          listing_fee_paid, published_at, expires_at, created_at, updated_at
	`
	return scanListing(r.db.Pool.QueryRow(ctx, q, in.VehicleID, sellerID, in.Price, currency, in.AuctionEnabled, domain.ListingStatusDraft))
}

func (r *MarketplaceRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.MarketplaceListing, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		SELECT id, vehicle_id, seller_id, price, currency, auction_enabled, status,
		       listing_fee_paid, published_at, expires_at, created_at, updated_at
		FROM marketplace_listings WHERE id = $1
	`
	return scanListing(r.db.Pool.QueryRow(ctx, q, id))
}

func (r *MarketplaceRepository) Update(ctx context.Context, id uuid.UUID, in domain.UpdateListingInput) (*domain.MarketplaceListing, error) {
	l, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	price, currency, auction := l.Price, l.Currency, l.AuctionEnabled
	if in.Price != nil {
		price = *in.Price
	}
	if in.Currency != nil {
		currency = *in.Currency
	}
	if in.AuctionEnabled != nil {
		auction = *in.AuctionEnabled
	}
	const q = `
		UPDATE marketplace_listings SET price=$2, currency=$3, auction_enabled=$4, updated_at=NOW()
		WHERE id=$1
		RETURNING id, vehicle_id, seller_id, price, currency, auction_enabled, status,
		          listing_fee_paid, published_at, expires_at, created_at, updated_at
	`
	return scanListing(r.db.Pool.QueryRow(ctx, q, id, price, currency, auction))
}

func (r *MarketplaceRepository) SetStatus(ctx context.Context, id uuid.UUID, status string) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `UPDATE marketplace_listings SET status=$2, updated_at=NOW() WHERE id=$1`, id, status)
	return err
}

func (r *MarketplaceRepository) PublishPending(ctx context.Context, id uuid.UUID) (*domain.MarketplaceListing, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	const q = `
		UPDATE marketplace_listings SET status=$2, updated_at=NOW()
		WHERE id=$1 AND status=$3
		RETURNING id, vehicle_id, seller_id, price, currency, auction_enabled, status,
		          listing_fee_paid, published_at, expires_at, created_at, updated_at
	`
	row := r.db.Pool.QueryRow(ctx, q, id, domain.ListingStatusPaymentPending, domain.ListingStatusDraft)
	l, err := scanListing(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.BadRequest("listing must be in DRAFT status to publish")
	}
	return l, err
}

func (r *MarketplaceRepository) ActivateListing(ctx context.Context, id uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		UPDATE marketplace_listings
		SET status=$2, listing_fee_paid=true, published_at=NOW(), updated_at=NOW()
		WHERE id=$1`, id, domain.ListingStatusActive)
	return err
}

func (r *MarketplaceRepository) Search(ctx context.Context, f domain.ListingFilters, viewerID *uuid.UUID) ([]domain.MarketplaceListing, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	limit := pagination.NormalizeLimit(f.Limit)
	var args []any
	var conds []string
	conds = append(conds, "ml.status = 'ACTIVE'")
	argN := 1
	if f.Brand != "" {
		conds = append(conds, fmt.Sprintf("v.brand ILIKE $%d", argN))
		args = append(args, "%"+f.Brand+"%")
		argN++
	}
	if f.Model != "" {
		conds = append(conds, fmt.Sprintf("v.model ILIKE $%d", argN))
		args = append(args, "%"+f.Model+"%")
		argN++
	}
	if f.YearMin != nil {
		conds = append(conds, fmt.Sprintf("v.year >= $%d", argN))
		args = append(args, *f.YearMin)
		argN++
	}
	if f.YearMax != nil {
		conds = append(conds, fmt.Sprintf("v.year <= $%d", argN))
		args = append(args, *f.YearMax)
		argN++
	}
	if f.PriceMin != nil {
		conds = append(conds, fmt.Sprintf("ml.price >= $%d", argN))
		args = append(args, *f.PriceMin)
		argN++
	}
	if f.PriceMax != nil {
		conds = append(conds, fmt.Sprintf("ml.price <= $%d", argN))
		args = append(args, *f.PriceMax)
		argN++
	}
	if f.VerifiedOnly {
		conds = append(conds, "v.is_verified = true")
	}
	if f.AuctionOnly {
		conds = append(conds, "ml.auction_enabled = true")
	}
	if f.Cursor != "" {
		if cursorID, err := uuid.Parse(f.Cursor); err == nil {
			conds = append(conds, fmt.Sprintf("ml.created_at < (SELECT created_at FROM marketplace_listings WHERE id = $%d)", argN))
			args = append(args, cursorID)
			argN++
		}
	}
	_ = viewerID
	q := fmt.Sprintf(`
		SELECT ml.id, ml.vehicle_id, ml.seller_id, ml.price, ml.currency, ml.auction_enabled, ml.status,
		       ml.listing_fee_paid, ml.published_at, ml.expires_at, ml.created_at, ml.updated_at
		FROM marketplace_listings ml
		JOIN vehicles v ON v.id = ml.vehicle_id
		WHERE %s
		ORDER BY ml.created_at DESC
		LIMIT %d`, strings.Join(conds, " AND "), limit)
	rows, err := r.db.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.MarketplaceListing
	for rows.Next() {
		l, err := scanListingRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *l)
	}
	return out, rows.Err()
}

func (r *MarketplaceRepository) Save(ctx context.Context, userID, listingID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO saved_listings (user_id, listing_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING`, userID, listingID)
	return err
}

func (r *MarketplaceRepository) Unsave(ctx context.Context, userID, listingID uuid.UUID) error {
	if err := requireDB(r.db); err != nil {
		return err
	}
	_, err := r.db.Pool.Exec(ctx, `DELETE FROM saved_listings WHERE user_id=$1 AND listing_id=$2`, userID, listingID)
	return err
}

func (r *MarketplaceRepository) PlaceBid(ctx context.Context, listingID, userID uuid.UUID, amount decimal.Decimal) (*domain.Bid, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var b domain.Bid
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO bids (listing_id, user_id, amount) VALUES ($1, $2, $3)
		RETURNING id, listing_id, user_id, amount, created_at`,
		listingID, userID, amount,
	).Scan(&b.ID, &b.ListingID, &b.UserID, &b.Amount, &b.CreatedAt)
	return &b, err
}

func (r *MarketplaceRepository) ListBids(ctx context.Context, listingID uuid.UUID) ([]domain.Bid, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, listing_id, user_id, amount, created_at
		FROM bids WHERE listing_id=$1 ORDER BY amount DESC, created_at DESC`, listingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Bid
	for rows.Next() {
		var b domain.Bid
		if err := rows.Scan(&b.ID, &b.ListingID, &b.UserID, &b.Amount, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *MarketplaceRepository) CreateInquiry(ctx context.Context, listingID, buyerID, sellerID uuid.UUID, message string) (*domain.ListingInquiry, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var inq domain.ListingInquiry
	err := r.db.Pool.QueryRow(ctx, `
		INSERT INTO listing_inquiries (listing_id, buyer_id, seller_id, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, listing_id, buyer_id, seller_id, message, created_at`,
		listingID, buyerID, sellerID, message,
	).Scan(&inq.ID, &inq.ListingID, &inq.BuyerID, &inq.SellerID, &inq.Message, &inq.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create inquiry: %w", err)
	}
	return &inq, nil
}

func (r *MarketplaceRepository) ListInquiriesForListing(ctx context.Context, listingID uuid.UUID) ([]domain.ListingInquiry, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	rows, err := r.db.Pool.Query(ctx, `
		SELECT id, listing_id, buyer_id, seller_id, message, created_at
		FROM listing_inquiries WHERE listing_id=$1 ORDER BY created_at DESC`, listingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInquiries(rows)
}

func (r *MarketplaceRepository) ListInquiriesForUser(ctx context.Context, userID uuid.UUID, role string) ([]domain.ListingInquiry, error) {
	if err := requireDB(r.db); err != nil {
		return nil, err
	}
	var q string
	switch role {
	case "sent":
		q = `SELECT id, listing_id, buyer_id, seller_id, message, created_at
			FROM listing_inquiries WHERE buyer_id=$1 ORDER BY created_at DESC`
	case "received":
		q = `SELECT id, listing_id, buyer_id, seller_id, message, created_at
			FROM listing_inquiries WHERE seller_id=$1 ORDER BY created_at DESC`
	default:
		q = `SELECT id, listing_id, buyer_id, seller_id, message, created_at
			FROM listing_inquiries WHERE buyer_id=$1 OR seller_id=$1 ORDER BY created_at DESC`
	}
	rows, err := r.db.Pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInquiries(rows)
}

func scanInquiries(rows pgx.Rows) ([]domain.ListingInquiry, error) {
	var out []domain.ListingInquiry
	for rows.Next() {
		var inq domain.ListingInquiry
		if err := rows.Scan(&inq.ID, &inq.ListingID, &inq.BuyerID, &inq.SellerID, &inq.Message, &inq.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, inq)
	}
	return out, rows.Err()
}

func scanListing(row pgx.Row) (*domain.MarketplaceListing, error) {
	var l domain.MarketplaceListing
	err := row.Scan(
		&l.ID, &l.VehicleID, &l.SellerID, &l.Price, &l.Currency, &l.AuctionEnabled, &l.Status,
		&l.ListingFeePaid, &l.PublishedAt, &l.ExpiresAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.NotFound("listing not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan listing: %w", err)
	}
	return &l, nil
}

func scanListingRow(rows pgx.Rows) (*domain.MarketplaceListing, error) {
	var l domain.MarketplaceListing
	err := rows.Scan(
		&l.ID, &l.VehicleID, &l.SellerID, &l.Price, &l.Currency, &l.AuctionEnabled, &l.Status,
		&l.ListingFeePaid, &l.PublishedAt, &l.ExpiresAt, &l.CreatedAt, &l.UpdatedAt,
	)
	return &l, err
}
