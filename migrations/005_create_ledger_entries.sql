-- Migration: 005_create_ledger_entries.sql
-- Description: Create ledger_entries table for double-entry accounting

CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    entry_type VARCHAR(10) NOT NULL CHECK (entry_type IN ('DEBIT', 'CREDIT')),
    stock_quantity NUMERIC(18, 6) DEFAULT 0,
    inr_amount NUMERIC(18, 4) DEFAULT 0,
    description TEXT,
    reward_id UUID REFERENCES rewards(id) ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for transaction lookups (to get all entries in a transaction)
CREATE INDEX IF NOT EXISTS idx_ledger_transaction ON ledger_entries(transaction_id);

-- Index for account-based queries
CREATE INDEX IF NOT EXISTS idx_ledger_account ON ledger_entries(account_id, created_at DESC);

-- Index for reward-based lookups
CREATE INDEX IF NOT EXISTS idx_ledger_reward ON ledger_entries(reward_id) WHERE reward_id IS NOT NULL;

-- Comments
COMMENT ON TABLE ledger_entries IS 'Double-entry ledger. Each transaction has multiple entries where SUM(DEBITS) = SUM(CREDITS)';
COMMENT ON COLUMN ledger_entries.transaction_id IS 'Groups related entries. All entries with same transaction_id form one balanced transaction';
