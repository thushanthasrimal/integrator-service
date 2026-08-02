-- Baseline existing threads as read so only new inbound messages raise badges.
UPDATE listing_conversations
SET buyer_last_read_at = COALESCE(buyer_last_read_at, NOW()),
    seller_last_read_at = COALESCE(seller_last_read_at, NOW());
