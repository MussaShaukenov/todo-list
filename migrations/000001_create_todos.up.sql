CREATE TABLE IF NOT EXISTS todos (
    id          UUID PRIMARY KEY,
    title       TEXT        NOT NULL CHECK (length(btrim(title)) > 0),
    description TEXT        NOT NULL DEFAULT '',
    status      TEXT        NOT NULL DEFAULT 'todo'
        CHECK (status IN ('todo', 'in_progress', 'done')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_todos_status ON todos (status);
