-- +goose Up
-- Migration: Rename tenant_payment_status and fix owner_rental_incomes columns
-- Purpose:
--   1. Rename owner.tenant_payment_status to owner.renter_payment_status and
--      its tenant_id column to renter_id (was FK to rental.renters, not organizations).
--   2. Fix owner.owner_rental_incomes column names that were not renamed by 20260317000003.
--   3. Fix the RLS policy on owner_rental_incomes to use the correct column.
-- Date: 2026-03-18

-- ========== 1. Rename table and column ==========

ALTER TABLE owner.tenant_payment_status RENAME TO renter_payment_status;
ALTER TABLE owner.renter_payment_status RENAME COLUMN tenant_id TO renter_id;

-- Rename indexes to match new table name
ALTER INDEX IF EXISTS idx_tenant_payment_owner RENAME TO idx_renter_payment_owner;
ALTER INDEX IF EXISTS idx_tenant_payment_property RENAME TO idx_renter_payment_property;
ALTER INDEX IF EXISTS idx_tenant_payment_status_filter RENAME TO idx_renter_payment_status_filter;
ALTER INDEX IF EXISTS idx_tenant_payment_month RENAME TO idx_renter_payment_month;

-- ========== 2. Fix owner_rental_incomes columns ==========
-- Migration 20260317000003 should have renamed these but did not take effect.
-- tenant_id currently holds the renter FK; tenant_id_system holds the org tenant.

-- +goose StatementBegin
DO $fix_rental_incomes$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'owner' AND table_name = 'owner_rental_incomes'
          AND column_name = 'tenant_id_system'
    ) THEN
        ALTER TABLE owner.owner_rental_incomes RENAME COLUMN tenant_id TO renter_id;
        ALTER TABLE owner.owner_rental_incomes RENAME COLUMN tenant_id_system TO tenant_id;
    END IF;
END $fix_rental_incomes$;
-- +goose StatementEnd

-- ========== 3. Fix RLS policy on owner_rental_incomes ==========
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_rental_incomes;
CREATE POLICY tenant_isolation ON owner.owner_rental_incomes
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down

-- Revert RLS policy
DROP POLICY IF EXISTS tenant_isolation ON owner.owner_rental_incomes;

-- Revert owner_rental_incomes column names
-- +goose StatementBegin
DO $revert_rental_incomes$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'owner' AND table_name = 'owner_rental_incomes'
          AND column_name = 'renter_id'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'owner' AND table_name = 'owner_rental_incomes'
          AND column_name = 'tenant_id_system'
    ) THEN
        ALTER TABLE owner.owner_rental_incomes RENAME COLUMN tenant_id TO tenant_id_system;
        ALTER TABLE owner.owner_rental_incomes RENAME COLUMN renter_id TO tenant_id;
    END IF;
END $revert_rental_incomes$;
-- +goose StatementEnd

-- Recreate policy with old column name
CREATE POLICY tenant_isolation ON owner.owner_rental_incomes
    FOR ALL USING (tenant_id_system = app.current_tenant());

-- Revert table rename
ALTER INDEX IF EXISTS idx_renter_payment_owner RENAME TO idx_tenant_payment_owner;
ALTER INDEX IF EXISTS idx_renter_payment_property RENAME TO idx_tenant_payment_property;
ALTER INDEX IF EXISTS idx_renter_payment_status_filter RENAME TO idx_tenant_payment_status_filter;
ALTER INDEX IF EXISTS idx_renter_payment_month RENAME TO idx_tenant_payment_month;

ALTER TABLE owner.renter_payment_status RENAME COLUMN renter_id TO tenant_id;
ALTER TABLE owner.renter_payment_status RENAME TO tenant_payment_status;
