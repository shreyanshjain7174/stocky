-- Migration: 002_create_stocks.sql
-- Description: Create stocks table for storing stock symbols and metadata

CREATE TABLE IF NOT EXISTS stocks (
    symbol VARCHAR(20) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Seed Indian stock symbols
INSERT INTO stocks (symbol, name) VALUES
    ('RELIANCE', 'Reliance Industries Ltd'),
    ('TCS', 'Tata Consultancy Services Ltd'),
    ('INFOSYS', 'Infosys Ltd'),
    ('HDFCBANK', 'HDFC Bank Ltd'),
    ('ICICIBANK', 'ICICI Bank Ltd'),
    ('HINDUNILVR', 'Hindustan Unilever Ltd'),
    ('BHARTIARTL', 'Bharti Airtel Ltd'),
    ('ITC', 'ITC Ltd'),
    ('KOTAKBANK', 'Kotak Mahindra Bank Ltd'),
    ('LT', 'Larsen & Toubro Ltd')
ON CONFLICT (symbol) DO NOTHING;
