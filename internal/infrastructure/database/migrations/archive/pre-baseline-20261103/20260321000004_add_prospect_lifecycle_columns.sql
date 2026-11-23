-- +goose Up
-- +goose StatementBegin
-- Migration: Add configurable-workflow lifecycle timestamp columns to rental.prospects
-- Purpose: The configurable prospect-to-renter workflow introduces three optional
--          stages — lease_created, payment_received, and keys_handed_over — that
--          have no corresponding timestamp columns in the existing prospects table.
--          This migration adds those columns so the application layer can record
--          the exact moment each stage was reached.
--          ADD COLUMN IF NOT EXISTS makes the migration idempotent.
-- Date: 2026-03-21

ALTER TABLE rental.prospects
    ADD COLUMN IF NOT EXISTS lease_created_at    TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS payment_received_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS keys_handed_over_at TIMESTAMPTZ;

COMMENT ON COLUMN rental.prospects.lease_created_at    IS 'Timestamp when the draft lease was created for this prospect (optional workflow stage)';
COMMENT ON COLUMN rental.prospects.payment_received_at IS 'Timestamp when the security deposit or first payment was received from this prospect (optional workflow stage)';
COMMENT ON COLUMN rental.prospects.keys_handed_over_at IS 'Timestamp when the property keys were physically handed over to the prospect (optional workflow stage; used in markets that require a formal key handover step)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove lifecycle timestamp columns added by this migration

ALTER TABLE rental.prospects
    DROP COLUMN IF EXISTS lease_created_at,
    DROP COLUMN IF EXISTS payment_received_at,
    DROP COLUMN IF EXISTS keys_handed_over_at;

-- +goose StatementEnd
