-- Migration: payment links — when a link was first opened, and to whom it was sent
-- Purpose: the agency sees the state of a lease's link (sent to whom, opened, paid,
--   expired, replaced). sent_to holds the MASKED recipient only (e.g. "•••• 56",
--   "a•••@example.com"); the full contact stays on the renter record.
-- Date: 2026-11-15
-- Additive, idempotent, migration_role-runnable (migration_role owns the table).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payment_links
    ADD COLUMN IF NOT EXISTS opened_at timestamptz,
    ADD COLUMN IF NOT EXISTS sent_to text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_payment_links_lease_created
    ON financial.payment_links (tenant_id, lease_id, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS financial.idx_payment_links_lease_created;
ALTER TABLE financial.payment_links
    DROP COLUMN IF EXISTS sent_to,
    DROP COLUMN IF EXISTS opened_at;
-- +goose StatementEnd
