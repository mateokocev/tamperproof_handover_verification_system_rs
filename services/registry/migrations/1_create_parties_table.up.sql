CREATE SCHEMA IF NOT EXISTS registry;
SET search_path TO registry;

CREATE TABLE parties (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    legal_name      TEXT NOT NULL,
    license_no      TEXT UNIQUE NOT NULL,
    wallet_address  TEXT UNIQUE NOT NULL,
    role_descriptor TEXT NOT NULL
        CHECK (role_descriptor IN ('ORDERING_BODY', 'SALE_BODY', 'COURIER')),
    status          TEXT NOT NULL DEFAULT 'ACTIVE'
        CHECK (status IN ('ACTIVE', 'SUSPENDED', 'REVOKED')),
    registered_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
