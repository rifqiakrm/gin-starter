BEGIN;

CREATE TABLE IF NOT EXISTS auth.user_permissions (
    id uuid PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by uuid,
    updated_at TIMESTAMPTZ,
    updated_by uuid,
    deleted_at TIMESTAMPTZ,
    deleted_by uuid,

    user_id uuid REFERENCES auth.users(id) ON DELETE CASCADE,
    permission_id uuid REFERENCES auth.permissions(id) ON DELETE CASCADE
    );

COMMIT;