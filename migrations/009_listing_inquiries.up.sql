CREATE TABLE IF NOT EXISTS listing_inquiries (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID NOT NULL REFERENCES marketplace_listings(id) ON DELETE CASCADE,
    buyer_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seller_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    message    TEXT NOT NULL CHECK (char_length(trim(message)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_listing_inquiries_listing ON listing_inquiries (listing_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_listing_inquiries_buyer ON listing_inquiries (buyer_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_listing_inquiries_seller ON listing_inquiries (seller_id, created_at DESC);
