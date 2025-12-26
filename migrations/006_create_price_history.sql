-- Migration: 006_create_price_history.sql
-- Description: Create price_history table for storing historical stock prices

CREATE TABLE IF NOT EXISTS price_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stock_symbol VARCHAR(20) NOT NULL REFERENCES stocks(symbol),
    price NUMERIC(18, 4) NOT NULL CHECK (price > 0),
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for getting latest price for a stock
CREATE INDEX IF NOT EXISTS idx_price_symbol_date ON price_history(stock_symbol, recorded_at DESC);

-- Index for date-based queries (end-of-day prices)
CREATE INDEX IF NOT EXISTS idx_price_date ON price_history(recorded_at);

-- Seed some initial prices for testing
INSERT INTO price_history (stock_symbol, price, recorded_at) VALUES
    ('RELIANCE', 2450.75, NOW()),
    ('TCS', 3825.50, NOW()),
    ('INFOSYS', 1456.25, NOW()),
    ('HDFCBANK', 1678.00, NOW()),
    ('ICICIBANK', 1245.50, NOW()),
    ('HINDUNILVR', 2534.75, NOW()),
    ('BHARTIARTL', 1567.25, NOW()),
    ('ITC', 465.80, NOW()),
    ('KOTAKBANK', 1876.40, NOW()),
    ('LT', 3456.90, NOW());

-- Comments
COMMENT ON TABLE price_history IS 'Historical stock prices. Updated hourly by background job';
