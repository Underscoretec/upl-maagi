-- Migration: move owner_statement_attribution_mode from dedicated column into settings JSONB
-- Purpose: align with the platform convention where every tenant-tunable knob lives in
--   tenant.organizations.settings. The dedicated column was added by migration
--   20260528122332; this migration backfills the value into the JSONB blob and drops
--   the column so only one storage location exists.
-- Date: 2026-05-28

-- +goose Up

UPDATE tenant.organizations
SET settings = jsonb_set(
  CASE
    WHEN settings ? 'accounting' THEN settings
    ELSE jsonb_set(COALESCE(settings, '{}'::jsonb), '{accounting}', '{}'::jsonb, true)
  END,
  '{accounting,owner_statement_attribution_mode}',
  to_jsonb(COALESCE(owner_statement_attribution_mode, 'clearance'))
);

ALTER TABLE tenant.organizations DROP COLUMN IF EXISTS owner_statement_attribution_mode;

-- +goose Down

ALTER TABLE tenant.organizations
  ADD COLUMN IF NOT EXISTS owner_statement_attribution_mode TEXT DEFAULT 'clearance';

UPDATE tenant.organizations
SET owner_statement_attribution_mode = COALESCE(settings->'accounting'->>'owner_statement_attribution_mode', 'clearance');

UPDATE tenant.organizations
SET settings = settings #- '{accounting,owner_statement_attribution_mode}';
