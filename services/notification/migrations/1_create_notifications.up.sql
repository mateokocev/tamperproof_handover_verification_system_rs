CREATE SCHEMA IF NOT EXISTS notify;
SET search_path TO notify;

CREATE TABLE recipients (
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    address TEXT NOT NULL,
    channel TEXT NOT NULL CHECK (channel IN ('EMAIL', 'SMS')),
    target  TEXT NOT NULL
);

CREATE TABLE notifications (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id     UUID NOT NULL,
    recipient_id UUID NOT NULL REFERENCES recipients(id),
    channel      TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'PENDING'
        CHECK (status IN ('PENDING', 'SENT', 'FAILED')),
    sent_at      TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (event_id, recipient_id)
);
