-- Migration: 001_create_users.sql
-- Description: Create users table for storing user information

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for email lookups
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Seed a test user for development
INSERT INTO users (id, name, email) VALUES
    ('550e8400-e29b-41d4-a716-446655440000', 'Test User', 'test@example.com')
ON CONFLICT (email) DO NOTHING;
