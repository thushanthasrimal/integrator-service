CREATE TABLE IF NOT EXISTS listing_conversations (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID NOT NULL REFERENCES marketplace_listings(id) ON DELETE CASCADE,
    buyer_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    seller_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (listing_id, buyer_id)
);

CREATE INDEX IF NOT EXISTS idx_listing_conversations_buyer
    ON listing_conversations (buyer_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_listing_conversations_seller
    ON listing_conversations (seller_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_listing_conversations_listing
    ON listing_conversations (listing_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS listing_messages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID NOT NULL REFERENCES listing_conversations(id) ON DELETE CASCADE,
    sender_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body            TEXT NOT NULL CHECK (char_length(trim(body)) > 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_listing_messages_conversation
    ON listing_messages (conversation_id, created_at ASC);

-- Migrate existing one-shot inquiries into conversations + first messages.
INSERT INTO listing_conversations (listing_id, buyer_id, seller_id, created_at, updated_at)
SELECT DISTINCT ON (listing_id, buyer_id)
    listing_id,
    buyer_id,
    seller_id,
    created_at,
    created_at
FROM listing_inquiries
ORDER BY listing_id, buyer_id, created_at ASC
ON CONFLICT (listing_id, buyer_id) DO NOTHING;

INSERT INTO listing_messages (conversation_id, sender_id, body, created_at)
SELECT
    c.id,
    i.buyer_id,
    i.message,
    i.created_at
FROM listing_inquiries i
JOIN listing_conversations c
  ON c.listing_id = i.listing_id
 AND c.buyer_id = i.buyer_id
WHERE NOT EXISTS (
    SELECT 1
    FROM listing_messages m
    WHERE m.conversation_id = c.id
      AND m.sender_id = i.buyer_id
      AND m.body = i.message
      AND m.created_at = i.created_at
);

UPDATE listing_conversations c
SET updated_at = COALESCE((
    SELECT MAX(m.created_at)
    FROM listing_messages m
    WHERE m.conversation_id = c.id
), c.created_at);
