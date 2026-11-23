-- Migration: Align owner.owners.tax_management_preference DEFAULT with its CHECK
-- Purpose: 20250829131600 added the column with DEFAULT 'agency_managed'. 20251021000006
--          tightened the CHECK to IN ('owner','agency','exempt') and normalized existing
--          rows, but left the column DEFAULT at 'agency_managed' — a value the new CHECK
--          rejects. A default-relying INSERT (one that omits the column) would therefore
--          fail. Dormant today (every insert path sets the column, coalescing to 'agency'),
--          but a latent trap for any future/raw insert. This aligns the default with the
--          CHECK and defensively normalizes any stray legacy values.
-- Date: 2026-10-02

-- +goose Up
ALTER TABLE owner.owners ALTER COLUMN tax_management_preference SET DEFAULT 'agency';

-- Defensive normalization (idempotent; 20251021000006 already did this, so these are
-- no-ops unless rows were introduced with legacy values since).
UPDATE owner.owners SET tax_management_preference = 'agency'
  WHERE tax_management_preference = 'agency_managed';
UPDATE owner.owners SET tax_management_preference = 'owner'
  WHERE tax_management_preference IN ('owner_managed', 'self_managed');

-- +goose Down
-- Restore the (mismatched) prior default. Note: this reinstates the latent trap.
ALTER TABLE owner.owners ALTER COLUMN tax_management_preference SET DEFAULT 'agency_managed';
