-- +goose Up
-- The first payment is the special onboarding payment collected at lease-creation
-- time (per the Côte d'Ivoire convention and the locked proposal): N months
-- security deposit + M months prepaid rent + agency fees, bundled into one
-- artefact. It is NOT a row in the recurring rent schedule — the recurring
-- schedule begins AFTER the prepaid months elapse.
--
-- 1:1 with rental.leases. Lifecycle:
--   pending_collection (default at lease creation)
--   -> collected (operator records receipt)  OR  waived (operator opts out)
--
-- Lease activation is gated on this row being collected or waived.

CREATE TABLE IF NOT EXISTS rental.lease_first_payments (
    id                   UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    tenant_id            UUID        NOT NULL REFERENCES tenant.organizations(id),
    lease_id             UUID        NOT NULL UNIQUE REFERENCES rental.leases(id) ON DELETE CASCADE,

    -- Resolved first-payment composition, frozen at lease-creation time
    -- (per Q3 — snapshot, not live-derived). Holds: deposit_months,
    -- prepaid_rent_months_resolved, monthly_rent, currency, fees[] with
    -- {code, label_resolved, amount, kind} per locale at creation.
    snapshot             JSONB       NOT NULL,

    -- Frozen total derived from snapshot, persisted as the source of truth
    -- for billing + receipt rendering.  Shape: {amount, currency}.
    total_amount         JSONB       NOT NULL,

    status               VARCHAR(32) NOT NULL DEFAULT 'pending_collection',

    -- Populated when status transitions to collected.
    collected_at         TIMESTAMPTZ,
    collected_by         UUID,
    payment_method       VARCHAR(32),
    payment_reference    TEXT,

    notes                TEXT,

    -- Audit fields, mirroring the rest of the rental schema.
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by           UUID        NOT NULL,
    updated_by           UUID        NOT NULL,
    version              INT         NOT NULL DEFAULT 1,

    CONSTRAINT lease_first_payments_status_chk
        CHECK (status IN ('pending_collection', 'collected', 'waived')),

    -- When status is collected, the collection fields must be populated;
    -- enforced in the DB so application bugs cannot leave a row in an
    -- inconsistent state.
    CONSTRAINT lease_first_payments_collected_completeness_chk
        CHECK (
            status <> 'collected'
            OR (collected_at IS NOT NULL
                AND collected_by IS NOT NULL
                AND payment_method IS NOT NULL)
        )
);

-- Partial index for the operator inbox query ("which leases are awaiting
-- their first payment?"). Skips fully-collected / waived rows.
CREATE INDEX IF NOT EXISTS idx_lease_first_payments_tenant_status
    ON rental.lease_first_payments(tenant_id, status)
    WHERE status = 'pending_collection';

ALTER TABLE rental.lease_first_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE rental.lease_first_payments FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON rental.lease_first_payments
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON rental.lease_first_payments;
DROP INDEX IF EXISTS rental.idx_lease_first_payments_tenant_status;
DROP TABLE IF EXISTS rental.lease_first_payments;
