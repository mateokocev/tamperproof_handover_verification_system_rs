CREATE SCHEMA IF NOT EXISTS audit;
SET search_path TO audit;

CREATE TABLE audit_records (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id      UUID NOT NULL,
    event_hash    BYTEA NOT NULL UNIQUE,
    from_address  TEXT,
    to_address    TEXT NOT NULL,
    chain_tx_hash BYTEA,
    block_number  BIGINT,
    status        TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'SUBMITTED', 'CONFIRMED', 'FAILED')),
    retry_count   INT NOT NULL DEFAULT 0,
    last_error    TEXT,
    submitted_at  TIMESTAMPTZ,
    confirmed_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_status ON audit_records (status);
