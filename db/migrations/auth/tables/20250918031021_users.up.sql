BEGIN;

CREATE TABLE IF NOT EXISTS auth.users (
    id uuid PRIMARY KEY NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by uuid,
    updated_at TIMESTAMPTZ,
    updated_by uuid,
    deleted_at TIMESTAMPTZ,
    deleted_by uuid,

    org_unit_id uuid,
    employee_id VARCHAR(100),
    name VARCHAR(100) NOT NULL,
    title VARCHAR(50),
    email VARCHAR(150) UNIQUE NOT NULL,
    username VARCHAR(25) UNIQUE,
    password TEXT NOT NULL,
    phone_number VARCHAR(13),
    dob DATE,
    address TEXT,
    photo TEXT,
    photo_transparent TEXT,
    forgot_password_token TEXT,
    otp VARCHAR(6),
    status VARCHAR(50) NOT NULL
);

COMMIT;