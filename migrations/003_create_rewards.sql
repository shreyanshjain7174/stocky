-- Migration: 003_create_rewards.sql
-- Description: Create rewards table for tracking stock reward events

CREATE TABLE IF NOT EXISTS rewards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    stock_symbol VARCHAR(20) NOT NULL REFERENCES stocks(symbol),
    quantity NUMERIC(18, 6) NOT NULL CHECK (quantity > 0),
    price_at_reward NUMERIC(18, 4) NOT NULL CHECK (price_at_reward > 0),
    reason VARCHAR(50) NOT NULL,
    idempotency_key VARCHAR(255) UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Composite index for user's rewards by date (most common query)
CREATE INDEX IF NOT EXISTS idx_rewards_user_date ON rewards(user_id, created_at DESC);

-- Index for idempotency key lookups
CREATE INDEX IF NOT EXISTS idx_rewards_idempotency ON rewards(idempotency_key) WHERE idempotency_key IS NOT NULL;

-- Index for stock-based queries
CREATE INDEX IF NOT EXISTS idx_rewards_stock ON rewards(stock_symbol);

-- Comment on reward reasons
COMMENT ON COLUMN rewards.reason IS 'Reason for reward: ONBOARDING, REFERRAL, MILESTONE, TRADING, BONUS';
