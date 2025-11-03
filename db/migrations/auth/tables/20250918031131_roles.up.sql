BEGIN;

CREATE TABLE IF NOT EXISTS auth.roles (
    id uuid PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by uuid,
    updated_at TIMESTAMPTZ,
    updated_by uuid,
    deleted_at TIMESTAMPTZ,
    deleted_by uuid,

    org_unit_id uuid,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT
    );

COMMIT;