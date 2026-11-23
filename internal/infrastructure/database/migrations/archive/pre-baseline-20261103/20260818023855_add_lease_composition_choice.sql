-- +goose Up
-- Migration: Add first_payment_composition_choice to rental.leases
-- Purpose: G5 fee composition — the regulatory track an operator picks for a
--          lease's first-payment fees. In Côte d'Ivoire this is the
--          "enregistrement" (registration + stamp duty) vs "legalisation"
--          (flat legalization fee) split for residential leases below the
--          500,000 XOF band; ≥500k and commercial leases are always on the
--          registration track. Track-specific catalog fees gate on this value
--          via their applies_when predicate (first_payment_composition_choice).
--
--          Default 'enregistrement' is the standard track (legalisation is the
--          opt-in exception). Harmless for non-CIV tenants — their fee catalog
--          carries no track-specific applies_when, so the value is never read.
-- Date: 2026-08-18
-- Refs: docs/proposals/customizations/01-framework-proposal.md (Gap 1);
--       docs/proposals/agency/financial/invoice/07-go-forward-generation.md §1.3

ALTER TABLE rental.leases
    ADD COLUMN IF NOT EXISTS first_payment_composition_choice VARCHAR(20) NOT NULL DEFAULT 'enregistrement';

COMMENT ON COLUMN rental.leases.first_payment_composition_choice IS
    'Regulatory track for G5 first-payment fee composition (e.g. CIV enregistrement (default) | legalisation). Consumed by applies_when predicates on track-specific catalog fees; meaningless for tenants without track-specific fees.';

-- +goose Down
ALTER TABLE rental.leases DROP COLUMN IF EXISTS first_payment_composition_choice;
