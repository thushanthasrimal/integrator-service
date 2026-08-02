ALTER TABLE listing_conversations
    DROP COLUMN IF EXISTS buyer_last_read_at,
    DROP COLUMN IF EXISTS seller_last_read_at;
