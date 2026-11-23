-- +goose Up
-- Migration: Create the move-in / move-out (handover) tables
-- Purpose: Increment 1 of the Move-ins/Move-outs operations workspace
--   (docs/proposals/agency/move-ins-move-outs-operations-workspace.md). A MoveEvent
--   is one handover for a lease (move_in | move_out) with a small lifecycle and its
--   handover artifacts: a condition report (etat des lieux) with line items, meter
--   readings, and key custody records. Modeled as its own aggregate rather than
--   bloating rental.leases.status (which has no handover states).
-- Date: 2026-10-19
--
-- Conventions mirror financial.receipts: forced RLS tenant isolation via
-- app.current_tenant(), app_user CRUD granted by the rental-schema default
-- privileges (no inline GRANT needed). Photos reference the files module by id
-- (no blobs here). Idempotent DDL; migration_role-runnable.

CREATE TABLE IF NOT EXISTS rental.move_events (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id     UUID NOT NULL,
    lease_id      UUID NOT NULL REFERENCES rental.leases(id) ON DELETE CASCADE,
    direction     VARCHAR(10) NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'scheduled',
    scheduled_at  TIMESTAMP WITH TIME ZONE,
    started_at    TIMESTAMP WITH TIME ZONE,
    completed_at  TIMESTAMP WITH TIME ZONE,
    assignee_id   UUID,
    notes         TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at    TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by    UUID NOT NULL,
    updated_by    UUID NOT NULL,
    CONSTRAINT move_events_direction_check CHECK (direction IN ('move_in', 'move_out')),
    CONSTRAINT move_events_status_check CHECK (status IN ('scheduled', 'in_progress', 'inspection_done', 'completed', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_move_events_tenant ON rental.move_events(tenant_id);
CREATE INDEX IF NOT EXISTS idx_move_events_tenant_lease ON rental.move_events(tenant_id, lease_id);
CREATE INDEX IF NOT EXISTS idx_move_events_tenant_status ON rental.move_events(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_move_events_tenant_scheduled ON rental.move_events(tenant_id, scheduled_at);

CREATE TABLE IF NOT EXISTS rental.condition_reports (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id      UUID NOT NULL,
    move_event_id  UUID NOT NULL REFERENCES rental.move_events(id) ON DELETE CASCADE,
    kind           VARCHAR(10) NOT NULL,
    signed_by      UUID,
    signed_at      TIMESTAMP WITH TIME ZONE,
    acceptance     JSONB,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    CONSTRAINT condition_reports_kind_check CHECK (kind IN ('entry', 'exit'))
);

CREATE INDEX IF NOT EXISTS idx_condition_reports_tenant_event ON rental.condition_reports(tenant_id, move_event_id);

CREATE TABLE IF NOT EXISTS rental.condition_report_items (
    id                   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id            UUID NOT NULL,
    condition_report_id  UUID NOT NULL REFERENCES rental.condition_reports(id) ON DELETE CASCADE,
    area                 VARCHAR(255) NOT NULL DEFAULT '',
    item                 VARCHAR(255) NOT NULL DEFAULT '',
    condition            VARCHAR(30) NOT NULL DEFAULT '',
    notes                TEXT NOT NULL DEFAULT '',
    photo_file_ids       UUID[] NOT NULL DEFAULT '{}',
    created_at           TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at           TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_condition_report_items_tenant_report ON rental.condition_report_items(tenant_id, condition_report_id);

CREATE TABLE IF NOT EXISTS rental.meter_readings (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id      UUID NOT NULL,
    move_event_id  UUID NOT NULL REFERENCES rental.move_events(id) ON DELETE CASCADE,
    utility        VARCHAR(20) NOT NULL,
    value          NUMERIC NOT NULL,
    unit           VARCHAR(20) NOT NULL DEFAULT '',
    read_at        TIMESTAMP WITH TIME ZONE,
    photo_file_id  UUID,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_meter_readings_tenant_event ON rental.meter_readings(tenant_id, move_event_id);

CREATE TABLE IF NOT EXISTS rental.key_custody (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id      UUID NOT NULL,
    move_event_id  UUID NOT NULL REFERENCES rental.move_events(id) ON DELETE CASCADE,
    label          VARCHAR(255) NOT NULL DEFAULT '',
    count          INTEGER NOT NULL DEFAULT 1,
    holder_id      UUID,
    action         VARCHAR(20) NOT NULL,
    occurred_at    TIMESTAMP WITH TIME ZONE,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by     UUID NOT NULL,
    updated_by     UUID NOT NULL,
    CONSTRAINT key_custody_action_check CHECK (action IN ('handed_over', 'returned'))
);

CREATE INDEX IF NOT EXISTS idx_key_custody_tenant_event ON rental.key_custody(tenant_id, move_event_id);

-- RLS: tenant isolation via app.current_tenant() + FORCE (repo convention), all 5 tables.
-- +goose StatementBegin
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['move_events','condition_reports','condition_report_items','meter_readings','key_custody']
    LOOP
        EXECUTE format('ALTER TABLE rental.%I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE rental.%I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON rental.%I FOR ALL USING (tenant_id = app.current_tenant())', t);
    END LOOP;
END $$;
-- +goose StatementEnd

COMMENT ON TABLE rental.move_events IS
    'A move-in/move-out handover for a lease (arrears-style case): lifecycle (scheduled/in_progress/inspection_done/completed/cancelled) owning a condition report, meter readings and key custody. Gates lease activation (move-in) and deposit settlement (move-out).';

-- +goose Down
-- +goose StatementBegin
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['key_custody','meter_readings','condition_report_items','condition_reports','move_events']
    LOOP
        EXECUTE format('DROP TABLE IF EXISTS rental.%I CASCADE', t);
    END LOOP;
END $$;
-- +goose StatementEnd
