-- +goose Up
-- +goose StatementBegin

-- Migration: Add engagement_id FK to existing tables
-- Purpose: Link leases, renter accounts, ledger entries, and maintenance requests to engagements
-- Date: 2026-02-20

-- 1. Add engagement_id to rental.leases
ALTER TABLE rental.leases
ADD COLUMN IF NOT EXISTS engagement_id UUID;

CREATE INDEX IF NOT EXISTS idx_leases_engagement_id
ON rental.leases(engagement_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_leases_engagement'
        AND table_schema = 'rental'
    ) THEN
        ALTER TABLE rental.leases
        ADD CONSTRAINT fk_leases_engagement
        FOREIGN KEY (engagement_id)
        REFERENCES engagement.engagements(id)
        ON DELETE SET NULL;
    END IF;
END $$;

COMMENT ON COLUMN rental.leases.engagement_id IS 'FK to engagement that this lease belongs to (rental engagement)';

-- 2. Add engagement_id to financial.renter_accounts
ALTER TABLE financial.renter_accounts
ADD COLUMN IF NOT EXISTS engagement_id UUID;

CREATE INDEX IF NOT EXISTS idx_renter_accounts_engagement_id
ON financial.renter_accounts(engagement_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_renter_accounts_engagement'
        AND table_schema = 'financial'
    ) THEN
        ALTER TABLE financial.renter_accounts
        ADD CONSTRAINT fk_renter_accounts_engagement
        FOREIGN KEY (engagement_id)
        REFERENCES engagement.engagements(id)
        ON DELETE SET NULL;
    END IF;
END $$;

COMMENT ON COLUMN financial.renter_accounts.engagement_id IS 'FK to engagement that this renter account belongs to';

-- 3. Add engagement_id to financial.ledger_entries
ALTER TABLE financial.ledger_entries
ADD COLUMN IF NOT EXISTS engagement_id UUID;

CREATE INDEX IF NOT EXISTS idx_ledger_entries_engagement_id
ON financial.ledger_entries(engagement_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_ledger_entries_engagement'
        AND table_schema = 'financial'
    ) THEN
        ALTER TABLE financial.ledger_entries
        ADD CONSTRAINT fk_ledger_entries_engagement
        FOREIGN KEY (engagement_id)
        REFERENCES engagement.engagements(id)
        ON DELETE SET NULL;
    END IF;
END $$;

COMMENT ON COLUMN financial.ledger_entries.engagement_id IS 'FK to engagement providing context for this ledger entry';

-- 4. Add engagement_id to maintenance.maintenance_requests
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS engagement_id UUID;

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_engagement_id
ON maintenance.maintenance_requests(engagement_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_maintenance_requests_engagement'
        AND table_schema = 'maintenance'
    ) THEN
        ALTER TABLE maintenance.maintenance_requests
        ADD CONSTRAINT fk_maintenance_requests_engagement
        FOREIGN KEY (engagement_id)
        REFERENCES engagement.engagements(id)
        ON DELETE SET NULL;
    END IF;
END $$;

COMMENT ON COLUMN maintenance.maintenance_requests.engagement_id IS 'FK to engagement that this maintenance request belongs to';

-- 5. Data backfill: Create RENTAL engagements for properties with active leases
-- For each unique (tenant_id, property_id) that has an active lease, create a rental engagement
-- owner_id is resolved from the property table (every property has an owner)
INSERT INTO engagement.engagements (id, tenant_id, property_id, owner_id, engagement_type, status, start_date, created_by, updated_by, created_at, updated_at, version)
SELECT DISTINCT ON (l.tenant_id, l.property_id)
    uuid_generate_v4(),
    l.tenant_id,
    l.property_id,
    p.owner_id,
    'rental',
    'active',
    l.start_date,
    l.created_by,
    l.created_by,
    NOW(),
    NOW(),
    1
FROM rental.leases l
INNER JOIN property.properties p ON p.id = l.property_id
WHERE l.status IN ('active', 'pending')
AND NOT EXISTS (
    SELECT 1 FROM engagement.engagements e
    WHERE e.tenant_id = l.tenant_id
    AND e.property_id = l.property_id
    AND e.engagement_type = 'rental'
    AND e.status = 'active'
)
ORDER BY l.tenant_id, l.property_id, l.created_at ASC;

-- 6. Backfill engagement_id on rental.leases
UPDATE rental.leases l
SET engagement_id = e.id
FROM engagement.engagements e
WHERE e.tenant_id = l.tenant_id
AND e.property_id = l.property_id
AND e.engagement_type = 'rental'
AND e.status = 'active'
AND l.engagement_id IS NULL;

-- 7. Backfill engagement_id on financial.renter_accounts via their lease
UPDATE financial.renter_accounts ra
SET engagement_id = l.engagement_id
FROM rental.leases l
WHERE l.id = ra.lease_id
AND l.engagement_id IS NOT NULL
AND ra.engagement_id IS NULL;

-- 8. Backfill engagement_id on financial.ledger_entries from renter accounts
UPDATE financial.ledger_entries le
SET engagement_id = ra.engagement_id
FROM financial.renter_accounts ra
WHERE ra.id = le.account_id
AND le.account_type = 'renter'
AND ra.engagement_id IS NOT NULL
AND le.engagement_id IS NULL;

-- 9. Backfill engagement_id on financial.ledger_entries from owner accounts via property
UPDATE financial.ledger_entries le
SET engagement_id = e.id
FROM engagement.engagements e
WHERE le.property_id = e.property_id
AND le.tenant_id = e.tenant_id
AND e.engagement_type = 'rental'
AND e.status = 'active'
AND le.account_type = 'owner'
AND le.engagement_id IS NULL
AND le.property_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove engagement_id from maintenance.maintenance_requests
ALTER TABLE maintenance.maintenance_requests DROP CONSTRAINT IF EXISTS fk_maintenance_requests_engagement;
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_engagement_id;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS engagement_id;

-- Remove engagement_id from financial.ledger_entries
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS fk_ledger_entries_engagement;
DROP INDEX IF EXISTS financial.idx_ledger_entries_engagement_id;
ALTER TABLE financial.ledger_entries DROP COLUMN IF EXISTS engagement_id;

-- Remove engagement_id from financial.renter_accounts
ALTER TABLE financial.renter_accounts DROP CONSTRAINT IF EXISTS fk_renter_accounts_engagement;
DROP INDEX IF EXISTS financial.idx_renter_accounts_engagement_id;
ALTER TABLE financial.renter_accounts DROP COLUMN IF EXISTS engagement_id;

-- Remove engagement_id from rental.leases
ALTER TABLE rental.leases DROP CONSTRAINT IF EXISTS fk_leases_engagement;
DROP INDEX IF EXISTS rental.idx_leases_engagement_id;
ALTER TABLE rental.leases DROP COLUMN IF EXISTS engagement_id;

-- Remove backfilled engagements (only those that were auto-created by this migration)
-- Note: This is a best-effort cleanup. Manual engagements created after migration won't be affected.
DELETE FROM engagement.engagements WHERE version = 1 AND notes IS NULL;

-- +goose StatementEnd
