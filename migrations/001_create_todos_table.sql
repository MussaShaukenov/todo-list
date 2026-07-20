-- Migration: Create todos table
-- This migration creates the initial todos table with the following fields:
-- - id: primary key (auto-incrementing)
-- - title: required text field for todo title
-- - description: optional text field for todo description
-- - status: enum-like field for todo status (pending, completed)
-- - created_at: timestamp when todo was created
-- - updated_at: timestamp when todo was last updated

CREATE TABLE IF NOT EXISTS todos (
    id BIGSERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create an index on status for faster filtering
CREATE INDEX IF NOT EXISTS idx_todos_status ON todos(status);
