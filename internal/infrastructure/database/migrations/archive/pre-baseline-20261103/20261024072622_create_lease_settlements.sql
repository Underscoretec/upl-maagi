-- +goose Up
-- Migration: Create the move-out final settlement ("solde de tout compte") tables.
-- Purpose: s3 of docs/proposals/agency/move-out-inspection-and-settlement.md — the
--   agency-produced Ressources/Dépenses ledger persisted per move-out: the security
--   deposit (sole Ressource) + expense lines (unpaid rent, charges, utility bills,
--   restoration works), with a signed net solde (refund OR owed). Composes the
--   existing SettlementService math; this is the persisted governance record that
--   SettlementCalculation (ephemeral) never was.
-- Date: 2026-10-24
--
-- Conventions mirror rental.move_events: forced RLS via app.current_tenant(),
-- app_user CRUD via rental-schema default privileges (no inline GRANT). Money is
-- JSONB (the Money value object). Idempotent DDL; migration_role-runnable.

CREATE TABLE IF NOT EXISTS rental.lease_settlements (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id           UUID NOT NULL,
    lease_id            UUID NOT NULL REFERENCES rental.leases(id) ON DELETE CASCADE,
    move_event_id       UUID REFERENCES rental.move_events(id) ON DELETE SET NULL,
    renter_id           UUID,
    property_id         UUID,
    security_deposit    JSONB NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'draft',
    refund_deadline     DATE,
    exit_inspection_ref TEXT NOT NULL DEFAULT '',
    notes               TEXT NOT NULL DEFAULT '',
    finalized_at        TIMESTAMP WITH TIME ZONE,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by          UUID NOT NULL,
    updated_by          UUID NOT NULL,
    CONSTRAINT lease_settlements_status_check CHECK (status IN ('draft', 'shared', 'finalized')),
    -- One settlement per move-out handover.
    CONSTRAINT lease_settlements_unique_move_event UNIQUE (tenant_id, move_event_id)
);

CREATE INDEX IF NOT EXISTS idx_lease_settlements_lease ON rental.lease_settlements (tenant_id, lease_id);

CREATE TABLE IF NOT EXISTS rental.lease_settlement_lines (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id         UUID NOT NULL,
    settlement_id     UUID NOT NULL REFERENCES rental.lease_settlements(id) ON DELETE CASCADE,
    section           VARCHAR(24) NOT NULL,
    label             TEXT NOT NULL,
    amount            JSONB NOT NULL,
    source            VARCHAR(10) NOT NULL DEFAULT 'manual',
    bareme_ref        TEXT NOT NULL DEFAULT '',
    evidence_file_id  UUID,
    work_order_id     UUID,
    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by        UUID NOT NULL,
    updated_by        UUID NOT NULL,
    CONSTRAINT lease_settlement_lines_section_check CHECK (section IN ('unpaid_rent', 'charges', 'utility_bills', 'restoration_works', 'other')),
    CONSTRAINT lease_settlement_lines_source_check CHECK (source IN ('auto', 'manual'))
);

CREATE INDEX IF NOT EXISTS idx_lease_settlement_lines_settlement ON rental.lease_settlement_lines (settlement_id);

-- +goose StatementBegin
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['lease_settlements', 'lease_settlement_lines'] LOOP
        EXECUTE format('ALTER TABLE rental.%I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE rental.%I FORCE ROW LEVEL SECURITY', t);
        IF NOT EXISTS (SELECT 1 FROM pg_policies WHERE schemaname = 'rental' AND tablename = t AND policyname = 'tenant_isolation') THEN
            EXECUTE format('CREATE POLICY tenant_isolation ON rental.%I FOR ALL USING (tenant_id = app.current_tenant())', t);
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

COMMENT ON TABLE rental.lease_settlements IS
    'Move-out final settlement (solde de tout compte): agency-produced Ressources/Dépenses ledger with a signed net solde (refund to renter or owed by renter). Composes SettlementService math.';

-- +goose Down
DROP TABLE IF EXISTS rental.lease_settlement_lines;
DROP TABLE IF EXISTS rental.lease_settlements;
