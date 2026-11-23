-- +goose Up
-- Per-transition audit log for rental.rent_payments. One row inserted at every
-- meaningful state change (recording a sync payment, staging a pending cheque,
-- clearing, reversing, refunding, applying a late fee). Drives the operator-
-- facing payment timeline drawer — the rent_payments row only carries cumulative
-- state, so without this log multi-payment scenarios collapse into a single
-- "encaissé" event with the latest method.

CREATE TABLE IF NOT EXISTS rental.rent_payment_events (
    id                   UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    tenant_id            UUID        NOT NULL,
    rent_payment_id      UUID        NOT NULL REFERENCES rental.rent_payments(id) ON DELETE CASCADE,

    event_type           TEXT        NOT NULL CHECK (event_type IN (
        'payment_recorded',
        'pending_recorded',
        'cleared',
        'reversed',
        'refunded',
        'late_fee_applied'
    )),

    -- Money in minor units; currency is the same as the rent_payment row's.
    amount               NUMERIC     NOT NULL DEFAULT 0,
    currency             TEXT        NOT NULL DEFAULT '',

    -- Payment method context (populated for payment_recorded / pending_recorded).
    payment_method       TEXT        NOT NULL DEFAULT '',
    transaction_id       TEXT        NOT NULL DEFAULT '',

    -- Cheque-specific (only when payment_method = check).
    cheque_bank          TEXT        NOT NULL DEFAULT '',
    cheque_number        TEXT        NOT NULL DEFAULT '',

    -- Transition-specific.
    clearance_reference  TEXT        NOT NULL DEFAULT '',
    reversal_reason      TEXT        NOT NULL DEFAULT '',

    notes                TEXT        NOT NULL DEFAULT '',

    actor_id             UUID        NOT NULL,
    occurred_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_rent_payment_events_payment_id
    ON rental.rent_payment_events(rent_payment_id, occurred_at);

CREATE INDEX IF NOT EXISTS idx_rent_payment_events_tenant_occurred
    ON rental.rent_payment_events(tenant_id, occurred_at);

ALTER TABLE rental.rent_payment_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.rent_payment_events FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON rental.rent_payment_events
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON rental.rent_payment_events;
DROP INDEX IF EXISTS rental.idx_rent_payment_events_tenant_occurred;
DROP INDEX IF EXISTS rental.idx_rent_payment_events_payment_id;
DROP TABLE IF EXISTS rental.rent_payment_events;
