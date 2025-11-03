BEGIN;

CREATE TABLE IF NOT EXISTS auth.roles_permissions (
    id uuid PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by uuid,
    updated_at TIMESTAMPTZ,
    updated_by uuid,
    deleted_at TIMESTAMPTZ,
    deleted_by uuid,

    role_id UUID NOT NULL REFERENCES auth.roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES auth.permissions(id) ON DELETE CASCADE
    );

COMMIT;