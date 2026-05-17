CREATE TABLE IF NOT EXISTS marketplace_listings (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id        UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    seller_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    price             NUMERIC(14, 2) NOT NULL CHECK (price >= 0),
    currency          VARCHAR(3) NOT NULL DEFAULT 'LKR',
    auction_enabled   BOOLEAN NOT NULL DEFAULT FALSE,
    status            VARCHAR(30) NOT NULL DEFAULT 'DRAFT'
        CHECK (status IN ('DRAFT', 'PAYMENT_PENDING', 'ACTIVE', 'EXPIRED', 'SOLD', 'REMOVED')),
    listing_fee_paid  BOOLEAN NOT NULL DEFAULT FALSE,
    published_at      TIMESTAMPTZ,
    expires_at        TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_marketplace_listings_active_vehicle
    ON marketplace_listings (vehicle_id)
    WHERE status IN ('ACTIVE', 'PAYMENT_PENDING');

CREATE INDEX IF NOT EXISTS idx_marketplace_listings_status ON marketplace_listings (status);
CREATE INDEX IF NOT EXISTS idx_marketplace_listings_seller ON marketplace_listings (seller_id);

CREATE TABLE IF NOT EXISTS saved_listings (
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    listing_id UUID NOT NULL REFERENCES marketplace_listings(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, listing_id)
);

CREATE TABLE IF NOT EXISTS bids (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID NOT NULL REFERENCES marketplace_listings(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount     NUMERIC(14, 2) NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_bids_listing_id ON bids (listing_id, created_at DESC);
