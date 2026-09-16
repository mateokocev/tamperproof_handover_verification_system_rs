CREATE SCHEMA IF NOT EXISTS oms;
SET search_path TO oms;

CREATE TABLE shipments (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_ref         TEXT UNIQUE NOT NULL,
    orderer_party_id  UUID NOT NULL,
    provider_party_id UUID NOT NULL,
    current_status    TEXT NOT NULL DEFAULT 'CREATED',
    current_custodian TEXT NOT NULL,
    last_event_hash   BYTEA,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE status_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shipment_id     UUID NOT NULL REFERENCES shipments(id),
    sequence_no     INT NOT NULL,
    prev_event_hash BYTEA,
    status          TEXT NOT NULL
        CHECK (status IN ('CREATED', 'RECEIVED', 'PREPARED', 'PICKED_UP', 'IN_TRANSIT', 'DELIVERED')),
    from_address    TEXT,
    to_address      TEXT NOT NULL,
    weight_grams    BIGINT,
    payload         TEXT NOT NULL DEFAULT '{}',
    event_hash      BYTEA NOT NULL UNIQUE,
    sig_to          TEXT NOT NULL,
    sig_from        TEXT,
    emitted_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (shipment_id, sequence_no)
);

CREATE INDEX idx_status_events_shipment ON status_events (shipment_id, sequence_no);

CREATE TABLE event_outbox (
    id           BIGSERIAL PRIMARY KEY,
    event_id     UUID NOT NULL REFERENCES status_events(id),
    topic        TEXT NOT NULL,
    payload      JSONB NOT NULL,
    published_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_outbox_unpublished ON event_outbox (created_at) WHERE published_at IS NULL;
