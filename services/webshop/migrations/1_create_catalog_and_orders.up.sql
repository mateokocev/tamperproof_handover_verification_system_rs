CREATE SCHEMA IF NOT EXISTS webshop;
SET search_path TO webshop;

CREATE TABLE materials (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code       TEXT UNIQUE NOT NULL,
    name       TEXT NOT NULL,
    controlled BOOLEAN NOT NULL DEFAULT FALSE,
    unit       TEXT NOT NULL DEFAULT 'unit'
);

CREATE TABLE orders (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_ref         TEXT UNIQUE NOT NULL,
    orderer_party_id  UUID NOT NULL,
    provider_party_id UUID NOT NULL,
    initiator_address TEXT NOT NULL,
    signature         TEXT NOT NULL,
    payload_hash      BYTEA NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id    UUID NOT NULL REFERENCES orders(id),
    material_id UUID NOT NULL,
    quantity    INT NOT NULL CHECK (quantity > 0),
    batch_no    TEXT
);
