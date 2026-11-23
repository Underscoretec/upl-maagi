-- Migration: Backfill tenant.organizations.settings.temporal_enabled = true
-- Purpose: Switch the per-tenant flag's semantics from "opt-IN to Temporal"
--          to "opt-OUT of Temporal". Default is now true; per-tenant
--          opt-outs flip the value to false explicitly.
-- Strategy: See docs/architecture/temporal-workflow-orchestration.md §7.
-- Date: 2026-06-14

-- +goose Up

-- Set temporal_enabled=true on every row that doesn't already have a
-- value (either because the key is missing, or because it was set to a
-- null value at insert time). Idempotent — rows that already carry
-- temporal_enabled=true stay true, and any deliberate opt-OUT (false)
-- is preserved.
UPDATE tenant.organizations
SET settings = jsonb_set(
  COALESCE(settings, '{}'::jsonb),
  '{temporal_enabled}',
  'true'::jsonb,
  true  -- create_missing: insert the key when absent
)
WHERE NOT (settings ? 'temporal_enabled')
   OR settings->>'temporal_enabled' IS NULL;

-- The JSONB column has no per-key default at the SQL level (the column
-- default is the literal '{}'). The Go-side default that fills the field
-- on new tenant creation is set in internal/modules/tenant/domain/tenant.go
-- (NewTenant: Settings.TemporalEnabled = true).

-- +goose Down

-- Revert is destructive: it would re-mute the cluster for every tenant
-- that had been migrated to true by this migration. We don't ship a Down
-- because the only safe rollback is per-tenant via the API
-- (PATCH /api/v1/tenants/:id/feature-flags {"temporal_enabled": false})
-- or the emergency global kill switch (TEMPORAL_GLOBAL_DISABLED env).
SELECT 1;
