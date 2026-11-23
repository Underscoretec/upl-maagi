-- Migration: Add owner_statement_attribution_mode to tenant.organizations
-- Purpose: Per-tenant configurable attribution mode for owner statement aggregation.
--   'clearance' (default) — payment is counted when cleared; matches Phase A
--     hard-coded behaviour and existing assembler semantics.
--   'deposit' — payment is counted in the period it was recorded (PaidDate if
--     non-nil, DueDate otherwise); preferred by agencies that reconcile against
--     bank-statement dates.
-- Phase A.5 of the owner-statements-unification plan. See
--   docs/implementation/agency/owner-statements-unification/decisions.md Q2.
-- Date: 2026-05-28
-- RLS note: additive column on existing RLS-enabled table tenant.organizations.
--   Existing tenant_isolation policy (FORCE ROW LEVEL SECURITY) is unchanged.

-- +goose Up

ALTER TABLE tenant.organizations
    ADD COLUMN IF NOT EXISTS owner_statement_attribution_mode VARCHAR(20)
        NOT NULL DEFAULT 'clearance'
        CHECK (owner_statement_attribution_mode IN ('clearance', 'deposit'));

COMMENT ON COLUMN tenant.organizations.owner_statement_attribution_mode IS
    'Controls per-tenant attribution mode for owner statement aggregation. '
    '''clearance'' (default): payment counted when cleared by the bank. '
    '''deposit'': payment counted in the period it was recorded (PaidDate or DueDate). '
    'Introduced by Phase A.5 of the owner-statements-unification plan.';

-- +goose Down

ALTER TABLE tenant.organizations
    DROP COLUMN IF EXISTS owner_statement_attribution_mode;
