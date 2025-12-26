-- Migration: 004_create_accounts.sql
-- Description: Create accounts table for double-entry ledger system

CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    account_type VARCHAR(50) NOT NULL,
    stock_symbol VARCHAR(20) REFERENCES stocks(symbol),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(user_id, account_type, stock_symbol)
);

-- Index for account lookups
CREATE INDEX IF NOT EXISTS idx_accounts_user ON accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_accounts_type ON accounts(account_type);

-- Create system accounts for company-level tracking (user_id is NULL for system accounts)
INSERT INTO accounts (id, user_id, account_type, stock_symbol) VALUES
    ('00000000-0000-0000-0000-000000000001', NULL, 'COMPANY_CASH', NULL),
    ('00000000-0000-0000-0000-000000000002', NULL, 'BROKERAGE_FEE', NULL),
    ('00000000-0000-0000-0000-000000000003', NULL, 'STT', NULL),
    ('00000000-0000-0000-0000-000000000004', NULL, 'GST', NULL)
ON CONFLICT DO NOTHING;

-- Comments on account types
COMMENT ON TABLE accounts IS 'Accounts for double-entry ledger. Types: USER_STOCK (per stock), COMPANY_CASH, BROKERAGE_FEE, STT, GST';
