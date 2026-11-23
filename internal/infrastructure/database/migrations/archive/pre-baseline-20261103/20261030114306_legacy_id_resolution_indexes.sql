-- Migration: partial expression indexes for server-side legacy-id resolution
-- Purpose: the import's LegacyEntityResolver maps a legacy source id → MAAGI entity via the entity
--   `metadata` JSONB (removing the export/bundle round-trip — see
--   docs/proposals/agency/bulk-import/legacy-migration/internal-legacy-id-resolution.md). These partial
--   expression indexes keep the per-tenant prefetch (and any per-row lookup) fast while staying tiny —
--   only import-created rows carry the legacy_* keys.
-- Date: 2026-10-30
--
-- Idempotent; migration_role-runnable (indexes on existing tables it owns).

-- +goose Up
CREATE INDEX IF NOT EXISTS idx_renters_legacy_renter_id
  ON rental.renters ((metadata->>'legacy_renter_id'))
  WHERE metadata ? 'legacy_renter_id';

CREATE INDEX IF NOT EXISTS idx_leases_legacy_unit_id
  ON rental.leases ((metadata->>'legacy_unit_id'))
  WHERE metadata ? 'legacy_unit_id';

CREATE INDEX IF NOT EXISTS idx_leases_legacy_lease_id
  ON rental.leases ((metadata->>'legacy_lease_id'))
  WHERE metadata ? 'legacy_lease_id';

CREATE INDEX IF NOT EXISTS idx_leases_legacy_lease_number
  ON rental.leases ((metadata->>'legacy_lease_number'))
  WHERE metadata ? 'legacy_lease_number';

CREATE INDEX IF NOT EXISTS idx_properties_legacy_property_id
  ON property.properties ((import_metadata->>'legacy_property_id'))
  WHERE import_metadata ? 'legacy_property_id';

CREATE INDEX IF NOT EXISTS idx_owners_legacy_owner_id
  ON owner.owners ((metadata->>'legacy_owner_id'))
  WHERE metadata ? 'legacy_owner_id';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_renters_legacy_renter_id;
DROP INDEX IF EXISTS rental.idx_leases_legacy_unit_id;
DROP INDEX IF EXISTS rental.idx_leases_legacy_lease_id;
DROP INDEX IF EXISTS rental.idx_leases_legacy_lease_number;
DROP INDEX IF EXISTS property.idx_properties_legacy_property_id;
DROP INDEX IF EXISTS owner.idx_owners_legacy_owner_id;
