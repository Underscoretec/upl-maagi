-- Migration: Prospect proformas — versioned negotiation documents for the prospect-to-renter flow.
-- Purpose: the proforma is the first document negotiated with a prospect. Its terms live on a draft
--   lease (created at proforma time); this table carries the negotiation state per VERSION: draft →
--   issued (sent, valid until) → pending_approval (terms differ from the agency defaults) → agreed,
--   or superseded / expired / withdrawn. The agreed version's composed lines + total are snapshotted
--   so the contract and first invoice can be checked against exactly what the prospect accepted.
--   See docs/proposals/agency/leases/create-lease-ux-consolidation.md §3.
-- Date: 2026-11-14
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS rental.prospect_proformas (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        uuid NOT NULL,
    prospect_id      uuid NOT NULL,
    lease_id         uuid NOT NULL,                  -- the draft lease carrying the terms
    version          integer NOT NULL CHECK (version >= 1),
    status           text NOT NULL CHECK (status IN
                        ('draft','issued','pending_approval','agreed','superseded','expired','withdrawn')),
    issued_at        timestamptz,
    valid_until      timestamptz,
    extended_from    timestamptz,                    -- previous valid_until when the agent extended it
    extend_reason    text NOT NULL DEFAULT '',
    accepted_at      timestamptz,                    -- prospect acceptance recorded by the agent
    agreed_at        timestamptz,
    justification    text NOT NULL DEFAULT '',       -- agent's justification when approval is required
    approval         jsonb,                          -- approval decision record (approver, decision, note, at)
    snapshot         jsonb,                          -- composed lines + totals at issue / agreement
    total_minor      bigint,
    currency         text NOT NULL DEFAULT '',
    note             text NOT NULL DEFAULT '',       -- e.g. the approver's rejection note on a superseded version
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    created_by       uuid,
    updated_by       uuid,
    CONSTRAINT prospect_proformas_version_uniq UNIQUE (tenant_id, prospect_id, version)
);
-- +goose StatementEnd

-- +goose StatementBegin
-- Current-version lookup and the expiry sweep (issued / pending past valid_until).
CREATE INDEX IF NOT EXISTS idx_prospect_proformas_prospect
    ON rental.prospect_proformas (tenant_id, prospect_id, version DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_prospect_proformas_open_validity
    ON rental.prospect_proformas (valid_until)
    WHERE status IN ('issued','pending_approval');
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.prospect_proformas ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.prospect_proformas FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON rental.prospect_proformas;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON rental.prospect_proformas
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON rental.prospect_proformas TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON rental.prospect_proformas TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rental.prospect_proformas;
-- +goose StatementEnd
