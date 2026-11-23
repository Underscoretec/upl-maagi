-- +goose Up
-- +goose StatementBegin
-- Migration: Invoice references Renter.ID instead of User.ID
-- Purpose: Fix architectural flaw - Invoice should reference Renter entity for rental invoices
-- Part of: Renter terminology & architecture refactor
-- Date: 2025-12-17

-- Step 1: Add renter_id column (nullable since not all invoices are rental-related)
ALTER TABLE financial.invoices ADD COLUMN IF NOT EXISTS renter_id UUID;

-- Step 2: Populate renter_id from lease relationship for rental invoices
UPDATE financial.invoices i
SET renter_id = l.renter_id
FROM rental.leases l
WHERE i.lease_id = l.id
  AND i.renter_id IS NULL
  AND l.renter_id IS NOT NULL;

-- Step 3: For invoices with customer_id that might be renters, try to match
UPDATE financial.invoices i
SET renter_id = r.id
FROM rental.renters r
WHERE i.renter_id IS NULL
  AND i.customer_id IS NOT NULL
  AND i.customer_id = r.user_id
  AND i.tenant_id = r.tenant_id;

-- Step 4: Add foreign key constraint (allowing NULL for non-rental invoices)
ALTER TABLE financial.invoices
    ADD CONSTRAINT fk_invoices_renter
    FOREIGN KEY (renter_id)
    REFERENCES rental.renters(id)
    ON DELETE SET NULL;

-- Step 5: Create index for renter_id
CREATE INDEX IF NOT EXISTS idx_invoices_renter ON financial.invoices(renter_id) WHERE renter_id IS NOT NULL;

-- Step 6: Add comment
COMMENT ON COLUMN financial.invoices.renter_id IS 'Foreign key to rental.renters - the renter for rental-related invoices';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove renter_id column from invoices

-- Drop foreign key constraint
ALTER TABLE financial.invoices DROP CONSTRAINT IF EXISTS fk_invoices_renter;

-- Drop index
DROP INDEX IF EXISTS financial.idx_invoices_renter;

-- Drop renter_id column
ALTER TABLE financial.invoices DROP COLUMN IF EXISTS renter_id;

-- +goose StatementEnd
