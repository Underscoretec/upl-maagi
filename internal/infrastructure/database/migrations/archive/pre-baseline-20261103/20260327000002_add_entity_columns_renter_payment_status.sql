-- Migration: Add missing Entity columns to owner.renter_payment_status
-- Purpose: The RenterPaymentStatus struct embeds domain.Entity which includes
--          tenant_id, created_by, updated_by columns. The original table DDL
--          omitted these, causing "column tenant_id does not exist" errors
--          whenever GORM auto-generates SELECT/WHERE clauses.
-- Date: 2026-03-27

-- +goose Up

-- Step 1: Add the missing columns (nullable first for backfill)
ALTER TABLE owner.renter_payment_status
  ADD COLUMN IF NOT EXISTS tenant_id  UUID,
  ADD COLUMN IF NOT EXISTS created_by UUID,
  ADD COLUMN IF NOT EXISTS updated_by UUID;

-- Step 2: Backfill tenant_id from the owning owner record
UPDATE owner.renter_payment_status rps
SET tenant_id = o.tenant_id
FROM owner.owners o
WHERE o.id = rps.owner_id
  AND rps.tenant_id IS NULL;

-- Step 3: Backfill created_by / updated_by from the owner's user_id (the person who created them)
UPDATE owner.renter_payment_status rps
SET
  created_by = COALESCE(o.user_id, o.id),
  updated_by = COALESCE(o.user_id, o.id)
FROM owner.owners o
WHERE o.id = rps.owner_id
  AND rps.created_by IS NULL;

-- Step 4: Set NOT NULL constraints now that all rows are backfilled
-- +goose StatementBegin
DO $$
BEGIN
  -- Only set NOT NULL if the column exists and has no NULLs remaining
  IF NOT EXISTS (
    SELECT 1 FROM owner.renter_payment_status WHERE tenant_id IS NULL
  ) THEN
    ALTER TABLE owner.renter_payment_status ALTER COLUMN tenant_id SET NOT NULL;
  ELSE
    RAISE WARNING 'renter_payment_status: some rows still have NULL tenant_id after backfill';
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM owner.renter_payment_status WHERE created_by IS NULL
  ) THEN
    ALTER TABLE owner.renter_payment_status ALTER COLUMN created_by SET NOT NULL;
  END IF;

  IF NOT EXISTS (
    SELECT 1 FROM owner.renter_payment_status WHERE updated_by IS NULL
  ) THEN
    ALTER TABLE owner.renter_payment_status ALTER COLUMN updated_by SET NOT NULL;
  END IF;
END $$;
-- +goose StatementEnd

-- Step 5: Add index on tenant_id for RLS and query performance
CREATE INDEX IF NOT EXISTS idx_renter_payment_status_tenant
  ON owner.renter_payment_status(tenant_id);

-- Step 6: Enable RLS if not already enabled, and add tenant isolation policy
-- +goose StatementBegin
DO $$
BEGIN
  -- Enable RLS
  ALTER TABLE owner.renter_payment_status ENABLE ROW LEVEL SECURITY;

  -- Drop existing policy if any, then create
  DROP POLICY IF EXISTS renter_payment_status_tenant_isolation ON owner.renter_payment_status;

  CREATE POLICY renter_payment_status_tenant_isolation ON owner.renter_payment_status
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());

EXCEPTION WHEN OTHERS THEN
  RAISE WARNING 'Could not set up RLS for renter_payment_status: %', SQLERRM;
END $$;
-- +goose StatementEnd

-- +goose Down

-- Remove RLS policy
-- +goose StatementBegin
DO $$
BEGIN
  DROP POLICY IF EXISTS renter_payment_status_tenant_isolation ON owner.renter_payment_status;
  ALTER TABLE owner.renter_payment_status DISABLE ROW LEVEL SECURITY;
EXCEPTION WHEN OTHERS THEN
  RAISE WARNING 'Could not remove RLS for renter_payment_status: %', SQLERRM;
END $$;
-- +goose StatementEnd

DROP INDEX IF EXISTS owner.idx_renter_payment_status_tenant;

ALTER TABLE owner.renter_payment_status
  DROP COLUMN IF EXISTS tenant_id,
  DROP COLUMN IF EXISTS created_by,
  DROP COLUMN IF EXISTS updated_by;
