-- Migration: Engagement commission type (percent | fixed)
-- Purpose: the engagement recorded commission only as a percentage (commission_rate).
--   Agencies also charge a fixed commission per period, so add a commission_type
--   discriminator and a commission_amount for the fixed case. Existing rows keep
--   their percentage (commission_type defaults to 'percent').
-- Date: 2026-11-12
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE engagement.engagements
    ADD COLUMN IF NOT EXISTS commission_type text NOT NULL DEFAULT 'percent',
    ADD COLUMN IF NOT EXISTS commission_amount numeric;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN engagement.engagements.commission_type IS 'Commission basis: percent (of rent, uses commission_rate) | fixed (uses commission_amount per period)';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN engagement.engagements.commission_amount IS 'Fixed commission amount per period (major units, tenant currency) when commission_type = fixed';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE engagement.engagements
    DROP COLUMN IF EXISTS commission_type,
    DROP COLUMN IF EXISTS commission_amount;
-- +goose StatementEnd
