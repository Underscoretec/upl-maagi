-- Migration: payment links sent with a rent notice
-- Purpose: when a rent notice is issued, the renter gets a payment link with it
--   (an agency setting, on by default). statement_id ties such a link to its
--   notice so each notice sends at most one link, even if the event is replayed.
--   NULL for links the agency sends by hand.
-- Date: 2026-11-15
-- Additive, idempotent, migration_role-runnable (migration_role owns the table).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payment_links
    ADD COLUMN IF NOT EXISTS statement_id uuid;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS uq_payment_links_statement
    ON financial.payment_links (tenant_id, statement_id)
    WHERE statement_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN financial.payment_links.statement_id IS
    'Rent notice (financial.renter_statements.id) this link was sent with; NULL for links sent by hand.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS financial.uq_payment_links_statement;
ALTER TABLE financial.payment_links DROP COLUMN IF EXISTS statement_id;
-- +goose StatementEnd
