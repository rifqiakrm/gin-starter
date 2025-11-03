BEGIN;

CREATE TABLE IF NOT EXISTS auth.permissions (
    id uuid PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by uuid,
    updated_at TIMESTAMPTZ,
    updated_by uuid,
    deleted_at TIMESTAMPTZ,
    deleted_by uuid,

    key VARCHAR(100) UNIQUE NOT NULL,
    description TEXT
    );

COMMIT;